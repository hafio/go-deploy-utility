package nsgate

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// secretValue stands for a value that must never leave kubectl: a Secret's data.
const secretValue = "hunter2"

// forbidden is kubectl's RBAC refusal as it prints it.
const forbidden = "Error from server (Forbidden): secrets is forbidden: User \"u\" cannot list resource\n"

// asError is err as the *runner.Error every failure of Read is.
func asError(t *testing.T, err error) *runner.Error {
	t.Helper()
	var e *runner.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a *runner.Error", err)
	}
	return e
}

// assertZero fails t unless l is the zero Listing.
func assertZero(t *testing.T, l Listing) {
	t.Helper()
	if !reflect.DeepEqual(l, Listing{}) {
		t.Errorf("Listing = %+v, want the zero Listing", l)
	}
}

// assertRefused fails t unless err is a refusal: kind ErrNotStarted, code -1, op get, the
// not-run Result and no command run.
func assertRefused(t *testing.T, r rig, res runner.Result, err error) {
	t.Helper()
	if !errors.Is(err, runner.ErrNotStarted) {
		t.Fatalf("err = %v, want kind ErrNotStarted", err)
	}
	if e := asError(t, err); e.Code != -1 || e.Op != "get" {
		t.Errorf("Error = code %d op %q, want -1 and get", e.Code, e.Op)
	}
	if !reflect.DeepEqual(res, runner.Result{Stdin: -1, ExitCode: -1}) {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// secretsDoc is a namespace whose Secret and ConfigMap hold values, in every field a
// value can be in, including the annotation that holds a whole object.
func secretsDoc() string {
	return listing(
		fxv1("Pod", "web-0", "", ""),
		fxv1("Secret", "db", `"annotations": {"kubectl.kubernetes.io/last-applied-configuration": `+
			`"{\"data\":{\"p\":\"LASTAPPLIED-`+secretValue+`\"}}", "kubernetes.io/service-account.name": "builder"}`,
			`"type": "Opaque", "data": {"password": "DATA-`+secretValue+`"}, "stringData": {"token": "STRING-`+
				secretValue+`"}`),
		fxv1("ConfigMap", "settings", "", `"data": {"k": "CM-`+secretValue+`"}, "binaryData": {"b": "BIN-`+
			secretValue+`"}`),
	)
}

// TestListTemplateRoundTrip: a usual List, executed the way kubectl executes the
// template, reads back as the objects it holds, with the group, owners, type and the one
// annotation.
func TestListTemplateRoundTrip(t *testing.T) {
	doc := listing(
		fx("apps/v1", "Deployment", "web", `"uid": "d1"`, ""),
		fx("apps/v1", "ReplicaSet", "web-7c9", `"uid": "r1", "ownerReferences": [{"kind": "Deployment", "name": "web", "uid": "d1"}]`, ""),
		fxv1("Pod", "web-7c9-x", `"ownerReferences": [{"kind": "ReplicaSet", "name": "web-7c9", "uid": "r1"}]`, ""),
		fxv1("Service", "web", "", ""),
		fxv1("Event", "web.17", `"deletionTimestamp": "2026-12-10T01:00:00Z"`, ""),
		fxv1("Secret", "tok", `"annotations": {"kubernetes.io/service-account.name": "default", "other": "x"}`,
			`"type": "kubernetes.io/service-account-token"`),
	)
	got, ok := parseItems([]byte(execTemplate(t, doc)))
	if !ok {
		t.Fatal("parseItems: the executed template does not read back")
	}
	want := []entry{
		{group: "apps", kind: "Deployment", name: "web", uid: "d1"},
		{group: "apps", kind: "ReplicaSet", name: "web-7c9", uid: "r1", owners: []ref{{"Deployment", "web", "d1"}}},
		{core: true, kind: "Pod", name: "web-7c9-x", owners: []ref{{"ReplicaSet", "web-7c9", "r1"}}},
		{core: true, kind: "Service", name: "web"},
		{core: true, kind: "Event", name: "web.17", deleted: "2026-12-10T01:00:00Z"},
		{core: true, kind: "Secret", name: "tok", typ: "kubernetes.io/service-account-token", saName: "default"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("items = %+v\nwant %+v", got, want)
	}
}

// TestListTemplateOptionalFields: an item that lacks any optional field, or holds it as
// null, still executes (a failing template is the one case where kubectl prints the
// objects), and the reader takes what is absent as empty.
func TestListTemplateOptionalFields(t *testing.T) {
	for _, c := range []struct {
		name string
		doc  string
		want []entry // nil: the reader refuses the answer
	}{
		{"no uid", listing(fxv1("Pod", "p", "", "")), []entry{{core: true, kind: "Pod", name: "p"}}},
		{"no ownerReferences", listing(fxv1("Pod", "p", `"uid": "u1"`, "")),
			[]entry{{core: true, kind: "Pod", name: "p", uid: "u1"}}},
		{"no annotations", listing(fxv1("Secret", "s", "", `"type": "Opaque"`)),
			[]entry{{core: true, kind: "Secret", name: "s", typ: "Opaque"}}},
		{"another annotation only", listing(fxv1("Pod", "p", `"annotations": {"a": "b"}`, "")),
			[]entry{{core: true, kind: "Pod", name: "p"}}},
		{"no deletionTimestamp", listing(fxv1("Pod", "p", `"uid": "u1"`, "")),
			[]entry{{core: true, kind: "Pod", name: "p", uid: "u1"}}},
		{"no type", listing(fxv1("Secret", "s", "", "")), []entry{{core: true, kind: "Secret", name: "s"}}},
		{"null fields", listing(fxv1("Pod", "p", `"uid": null, "ownerReferences": null, "annotations": null, `+
			`"deletionTimestamp": null`, `"type": null`)), []entry{{core: true, kind: "Pod", name: "p"}}},
		{"a type that is no string", listing(
			fx("example.com/v1", "Widget", "w", "", `"type": {"a": "b\tc", "n": 1}`),
			fx("example.com/v1", "Widget", "x", "", `"type": 7`)),
			[]entry{{group: "example.com", kind: "Widget", name: "w"}, {group: "example.com", kind: "Widget", name: "x"}}},
		{"an owner with no uid", listing(fxv1("Pod", "p", `"ownerReferences": [{"kind": "StatefulSet", "name": "s"}]`, "")),
			[]entry{{core: true, kind: "Pod", name: "p", owners: []ref{{Kind: "StatefulSet", Name: "s"}}}}},
		{"no apiVersion", listing(fx("", "Pod", "p", "", "")), []entry{{kind: "Pod", name: "p"}}},
		{"no metadata at all", listing(`{"apiVersion": "v1", "kind": "Pod"}`), nil},
		{"no items", `{"kind": "List"}`, []entry{}},
		{"no top kind", `{"items": []}`, nil},
	} {
		out := execTemplate(t, c.doc)
		got, ok := parseItems([]byte(out))
		switch {
		case c.want == nil && ok:
			t.Errorf("%s: parseItems = %+v, want the answer refused", c.name, got)
		case c.want != nil && (!ok || !slices.EqualFunc(got, c.want, func(a, b entry) bool {
			return reflect.DeepEqual(a, b)
		})):
			t.Errorf("%s: parseItems = %+v, %v, want %+v", c.name, got, ok, c.want)
		}
	}
}

// TestListTemplateNeverPrintsValues: a Secret's data and stringData, a ConfigMap's data
// and binaryData and the last-applied annotation are not in the output, nor is any
// annotation but the service account's.
func TestListTemplateNeverPrintsValues(t *testing.T) {
	out := execTemplate(t, secretsDoc())
	for _, bad := range []string{secretValue, "LASTAPPLIED", "last-applied", "password", "token", "binaryData"} {
		if strings.Contains(out, bad) {
			t.Errorf("the output holds %q:\n%s", bad, out)
		}
	}
	if !strings.Contains(out, `"db"`) || !strings.Contains(out, `"settings"`) {
		t.Errorf("the output lacks the names:\n%s", out)
	}
}

// TestListTemplateKeepsHostileNamesOnOneLine: a name, uid or owner holding a tab, a
// newline or a double quote stays one field on one line and reads back as it was.
func TestListTemplateKeepsHostileNamesOnOneLine(t *testing.T) {
	const hostile = "a\tb\nc\"d"
	doc := listing(fxv1("Pod", hostile, `"uid": "u\t1", "ownerReferences": [{"kind": "K\nx", "name": "`+
		`o\"w", "uid": "\tz"}]`, ""))
	out := execTemplate(t, doc)
	if lines := strings.Split(out, "\n"); len(lines) != 4 || lines[3] != "" {
		t.Fatalf("the output is %d lines, want List, one item and end:\n%q", len(lines), out)
	}
	got, ok := parseItems([]byte(out))
	if !ok || len(got) != 1 {
		t.Fatalf("parseItems = %+v, %v", got, ok)
	}
	want := entry{core: true, kind: "Pod", name: hostile, uid: "u\t1", owners: []ref{{"K\nx", `o"w`, "\tz"}}}
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("item = %+v, want %+v", got[0], want)
	}
}

// TestListTemplateText: the template is plain ASCII with no control character, so no
// argument check refuses it, and it names no field that holds a value. (metadata contains
// the letters of data, so the fields are named with their dot.)
func TestListTemplateText(t *testing.T) {
	for i, r := range listTemplate {
		if r < 0x20 || r > 0x7e {
			t.Errorf("template byte %d is %U, want printable ASCII only", i, r)
		}
	}
	for _, bad := range []string{".data", ".stringData", ".binaryData", `"data"`, "stringData", "binaryData",
		"index", "len ", "last-applied"} {
		if strings.Contains(listTemplate, bad) {
			t.Errorf("the template holds %q", bad)
		}
	}
}

// TestReadMetadataOnly: the get call carries the template and --allow-missing-template-keys,
// never -o json, and the answer, made by executing the template over a namespace whose
// Secret and ConfigMap hold values, shows none of them anywhere: not in the Listing, the
// Result, the error, or either writer.
func TestReadMetadataOnly(t *testing.T) {
	r := newRig(t, answers(t, "pods\nsecrets\nconfigmaps\n", secretsDoc()))
	l, res, err := Read(context.Background(), r.client, "prod")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	calls := r.fake.Calls()
	if len(calls) != 2 {
		t.Fatalf("%d commands ran, want 2: %v", len(calls), calls)
	}
	get := calls[1].Argv
	if !slices.Equal(get, getArgv("pods,secrets,configmaps", "prod")) {
		t.Errorf("get argv = %q", get)
	}
	for _, a := range get {
		if strings.Contains(a, "json") {
			t.Errorf("get argv holds %q, want a template and no JSON", a)
		}
	}
	if !slices.Contains(get, "--allow-missing-template-keys=true") {
		t.Errorf("get argv = %q, want --allow-missing-template-keys=true", get)
	}
	shown := fmt.Sprintf("%+v|%+v|%q|%q", l, res, r.stdout.String(), r.stderr.String())
	if strings.Contains(shown, secretValue) {
		t.Errorf("a value reached the Listing, Result or writers: %s", shown)
	}
	if got, want := strs(l.Occupants(nil)), []string{"configmap/settings", "pod/web-0", "secret/db"}; !slices.Equal(got, want) {
		t.Errorf("Occupants = %v, want %v", got, want)
	}
	runnertest.AssertResult(t, res, getArgv("pods,secrets,configmaps", "prod"))
}

// TestReadArgv: the exact argv of both calls, and the Result is the last call's.
func TestReadArgv(t *testing.T) {
	r := newRig(t, answers(t, "pods\nsecrets\n", listing()))
	_, res, err := Read(context.Background(), r.client, "prod")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	calls := r.fake.Calls()
	if len(calls) != 2 || !slices.Equal(calls[0].Argv, kindsArgv()) || !slices.Equal(calls[1].Argv, getArgv("pods,secrets", "prod")) {
		t.Errorf("commands = %v", calls)
	}
	runnertest.AssertResult(t, res, getArgv("pods,secrets", "prod"))
}

// TestReadKindsDropRepeatsKeepOrder: repeats in the api-resources answer are dropped and
// the order of the first sightings is kept.
func TestReadKindsDropRepeatsKeepOrder(t *testing.T) {
	r := newRig(t, answers(t, "secrets\npods\n\n  secrets \r\npods\ndeployments.apps\n", listing()))
	if _, _, err := Read(context.Background(), r.client, "prod"); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := r.fake.Calls()[1].Argv[2]; got != "secrets,pods,deployments.apps" {
		t.Errorf("kinds = %q, want secrets,pods,deployments.apps", got)
	}
}

// TestReadRefusals: a nil client and a namespace that is no DNS label run nothing, and
// the value is not shown.
func TestReadRefusals(t *testing.T) {
	r := newRig(t, nil)
	l, res, err := Read(context.Background(), nil, "prod")
	assertRefused(t, r, res, err)
	assertZero(t, l)
	for _, ns := range []string{"", "Hunter2", "pr od", "-x", "x-", "a;b", "a\nb", strings.Repeat("a", 64)} {
		l, res, err := Read(context.Background(), r.client, ns)
		assertRefused(t, r, res, err)
		assertZero(t, l)
		if ns != "" && strings.Contains(err.Error(), ns) {
			t.Errorf("err = %q, which shows the refused namespace %q", err, ns)
		}
	}
}

// TestReadKindsGrammar: an api-resources line that is no resource name, or no line at all,
// is ErrUnanswered, no second call is made, and the line is not shown.
func TestReadKindsGrammar(t *testing.T) {
	for _, c := range []struct{ name, out string }{
		{"a line with a space", "pods\nBad Line\n"},
		{"upper case", "Pods\n"},
		{"a shell character", "pods;rm\n"},
		{"an edge dot", ".pods\n"},
		{"empty", ""},
		{"blank lines", "\n  \n"},
	} {
		name, out := c.name, c.out
		r := newRig(t, func(int, runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: out} })
		l, res, err := Read(context.Background(), r.client, "prod")
		if !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("%s: err = %v, want kind ErrUnanswered", name, err)
			continue
		}
		if e := asError(t, err); e.Op != "api-resources" {
			t.Errorf("%s: Op = %q, want api-resources", name, e.Op)
		}
		for _, shown := range []string{"Bad", "rm", "Pods", ".pods"} {
			if strings.Contains(err.Error(), shown) {
				t.Errorf("%s: err = %q, which shows the answer", name, err)
			}
		}
		assertZero(t, l)
		runnertest.AssertResult(t, res, kindsArgv())
		if n := len(r.fake.Calls()); n != 1 {
			t.Errorf("%s: %d commands ran, want only api-resources", name, n)
		}
	}
}

// TestReadRefusesUnreadableListing: a get answer that is not exactly the template's output
// is ErrUnanswered with the zero Listing, and the text shows none of it: no first line, a
// top kind that is not List, no last line, a line that does not parse (wrong marker, wrong
// field count), an object with no name or kind, and the raw object kubectl prints when a
// template fails.
func TestReadRefusesUnreadableListing(t *testing.T) {
	for _, c := range []struct{ name, out string }{
		{"empty", ""},
		{"a top kind that is not List", "\"Pod\"\nend\n"},
		{"no top kind", "%!q(<nil>)\nend\n"},
		{"no end line", "\"List\"\n\"v1\"\t\"Pod\"\tn\t\"p\"\t\"\"\t\"\"\n"},
		{"a cut answer", "\"List\"\n\"v1\"\t\"Pod\"\tn\t\"p\"\t\"\"\t\"\"\nen"},
		{"a wrong marker", "\"List\"\n\"v1\"\t\"Pod\"\tx\t\"p\"\nend\n"},
		{"too few fields", "\"List\"\n\"v1\"\t\"Pod\"\tn\t\"p\"\nend\n"},
		{"an owner cut short", "\"List\"\n\"v1\"\t\"Pod\"\tn\t\"p\"\t\"\"\t\"\"\to\t\"K\"\nend\n"},
		{"an unparsable line", "\"List\"\ngarbage\nend\n"},
		{"an empty line", "\"List\"\n\nend\n"},
		{"no name", "\"List\"\n\"v1\"\t\"Pod\"\tn\t%!q(<nil>)\t\"\"\t\"\"\nend\n"},
		{"no metadata", "\"List\"\n\"v1\"\t\"Pod\"\nend\n"},
		{"no kind", "\"List\"\n\"v1\"\t%!q(<nil>)\tn\t\"p\"\t\"\"\t\"\"\nend\n"},
		{"the raw object JSON", `{"kind":"List","items":[{"kind":"Secret","data":{"p":"` + secretValue + `"}}]}`},
	} {
		name, out := c.name, c.out
		r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
			if c.Argv[1] == "api-resources" {
				return runnertest.Reply{Stdout: "pods\n"}
			}
			return runnertest.Reply{Stdout: out}
		})
		l, res, err := Read(context.Background(), r.client, "prod")
		if !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("%s: err = %v, want kind ErrUnanswered", name, err)
			continue
		}
		if e := asError(t, err); e.Op != "get" {
			t.Errorf("%s: Op = %q, want get", name, e.Op)
		}
		if strings.Contains(err.Error(), secretValue) || strings.Contains(err.Error(), "Pod") {
			t.Errorf("%s: err = %q, which shows the answer", name, err)
		}
		assertZero(t, l)
		runnertest.AssertResult(t, res, getArgv("pods", "prod"))
	}
}

// TestReadEmptyNamespace: the template's output for a namespace with no object is a listing
// with no occupant, not an error.
func TestReadEmptyNamespace(t *testing.T) {
	r := newRig(t, answers(t, "pods\n", listing()))
	l, _, err := Read(context.Background(), r.client, "prod")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := l.Occupants(nil); len(got) != 0 {
		t.Errorf("Occupants = %v, want none", got)
	}
}

// TestReadPartialKeepsNamespace: a command that exited non-zero, even after printing the
// rest, is ErrPartial with the code and stderr kept, the zero Listing and a text that says
// the namespace is kept; a failing api-resources makes no second call.
func TestReadPartialKeepsNamespace(t *testing.T) {
	t.Run("get refused for one kind", func(t *testing.T) {
		out := execTemplate(t, listing(fxv1("Pod", "web-0", "", "")))
		r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
			if c.Argv[1] == "api-resources" {
				return runnertest.Reply{Stdout: "pods\nsecrets\n"}
			}
			return runnertest.Reply{Stdout: out, Stderr: forbidden, Code: 1}
		})
		l, res, err := Read(context.Background(), r.client, "prod")
		if !errors.Is(err, runner.ErrPartial) {
			t.Fatalf("err = %v, want kind ErrPartial", err)
		}
		e := asError(t, err)
		if e.Op != "get" || e.Code != 1 || e.Stderr != forbidden {
			t.Errorf("Error = op %q code %d stderr %q, want get, 1 and kubectl's stderr", e.Op, e.Code, e.Stderr)
		}
		if !strings.Contains(err.Error(), "incomplete") || !strings.Contains(err.Error(), "kept") {
			t.Errorf("err = %q, want it to say the listing is incomplete and the namespace kept", err)
		}
		if strings.Contains(err.Error(), "web-0") {
			t.Errorf("err = %q, which shows the answer", err)
		}
		assertZero(t, l)
		if got := l.Occupants(nil); len(got) != 0 {
			t.Errorf("Occupants = %v of a listing that was not read", got)
		}
		runnertest.AssertResult(t, res, getArgv("pods,secrets", "prod"))
	})
	t.Run("api-resources partly down", func(t *testing.T) {
		stderr := "error: unable to retrieve the complete list of server APIs: metrics.k8s.io/v1beta1: gone\n"
		r := newRig(t, func(int, runnertest.Call) runnertest.Reply {
			return runnertest.Reply{Stdout: "pods\nsecrets\n", Stderr: stderr, Code: 1}
		})
		l, res, err := Read(context.Background(), r.client, "prod")
		if !errors.Is(err, runner.ErrPartial) {
			t.Fatalf("err = %v, want kind ErrPartial", err)
		}
		if e := asError(t, err); e.Op != "api-resources" || e.Code != 1 || e.Stderr != stderr {
			t.Errorf("Error = op %q code %d stderr %q, want api-resources, 1 and kubectl's stderr", e.Op, e.Code, e.Stderr)
		}
		assertZero(t, l)
		runnertest.AssertResult(t, res, kindsArgv())
		if n := len(r.fake.Calls()); n != 1 {
			t.Errorf("%d commands ran, want only api-resources", n)
		}
	})
}

// TestReadEchoUnchanged: a runner that only echoes has no listing to give, so the client's
// ErrUnanswered comes back as it is (never ErrPartial), after the first call alone.
func TestReadEchoUnchanged(t *testing.T) {
	var echoed strings.Builder
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &echoed}}, kube.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	l, _, err := Read(context.Background(), c, "prod")
	if !errors.Is(err, runner.ErrUnanswered) || errors.Is(err, runner.ErrPartial) {
		t.Errorf("err = %v, want the client's ErrUnanswered", err)
	}
	if e := asError(t, err); e.Op == "api-resources" || e.Op == "get" {
		t.Errorf("Op = %q, want the client's own error, not one Read built", e.Op)
	}
	assertZero(t, l)
	if got := echoed.String(); !strings.Contains(got, "api-resources") || strings.Contains(got, "go-template") {
		t.Errorf("echoed = %q, want the first command only", got)
	}
}

// TestReadCancelledContext: a context that has ended stops the first command before it
// starts, and the client's error comes back as it is.
func TestReadCancelledContext(t *testing.T) {
	r := newRig(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l, _, err := Read(ctx, r.client, "prod")
	if !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrPartial) {
		t.Errorf("err = %v, want the client's ErrNotStarted", err)
	}
	if e := asError(t, err); e.Op == "api-resources" || e.Op == "get" {
		t.Errorf("Op = %q, want the client's own error, not one Read built", e.Op)
	}
	assertZero(t, l)
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran under a done context, want none: %v", len(calls), calls)
	}
}

// TestReadKeepsBothStreamsOffTheWriters: both calls are quiet, so neither stdout nor
// stderr of either reaches the client's writers.
func TestReadKeepsBothStreamsOffTheWriters(t *testing.T) {
	out := execTemplate(t, listing(fxv1("Pod", "web-0", "", "")))
	r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Argv[1] == "api-resources" {
			return runnertest.Reply{Stdout: "pods\n", Stderr: "warning: discovery\n"}
		}
		return runnertest.Reply{Stdout: out, Stderr: "warning: get\n"}
	})
	if _, _, err := Read(context.Background(), r.client, "prod"); err != nil {
		t.Fatalf("Read: %v", err)
	}
	if r.stdout.Len() != 0 || r.stderr.Len() != 0 {
		t.Errorf("writers hold stdout %q and stderr %q, want nothing", r.stdout, r.stderr)
	}
}
