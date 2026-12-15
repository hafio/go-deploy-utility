package kube_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// findAnswer is a `get -o json` answer of four objects whose kinds hold their pod spec in
// three places, one of them with an init container, and one kind with none.
const findAnswer = `{"apiVersion":"v1","kind":"List","items":[
{"kind":"Deployment","metadata":{"name":"solace-a","namespace":"n1","labels":{"app":"solace","tier":"b"}},
 "spec":{"template":{"spec":{"containers":[{"image":"docker.io/solace/solace-pubsub-standard:10.8@sha256:ab"}]}}}},
{"kind":"Pod","metadata":{"name":"web-0","namespace":"n1","labels":{"app":"web"}},
 "spec":{"initContainers":[{"image":"localhost:5000/ns/initbox:1"}],"containers":[{"image":"nginx:1"}]}},
{"kind":"CronJob","metadata":{"name":"nightly","namespace":"n2"},
 "spec":{"jobTemplate":{"spec":{"template":{"spec":{"containers":[{"image":"reg/backup:2"}]}}}}}},
{"kind":"Service","metadata":{"name":"svc","namespace":"n2","labels":{"app":"solace"}},"spec":{"template":{"spec":{"containers":[{"image":"reg/backup:2"}]}}}}
]}`

// namesOf is the metadata.name of each item of a List document, and fails t when the
// document is not the List shape.
func namesOf(t *testing.T, doc []byte) []string {
	t.Helper()
	var l struct {
		APIVersion, Kind string
		Items            []struct{ Metadata struct{ Name string } }
	}
	if err := json.Unmarshal(doc, &l); err != nil || l.APIVersion != "v1" || l.Kind != "List" || l.Items == nil {
		t.Fatalf("answer %s is not a List document: %v", doc, err)
	}
	var names []string
	for _, i := range l.Items {
		names = append(names, i.Metadata.Name)
	}
	return names
}

// TestFindMatches: each key keeps the objects that match it, in listing order and without
// repeats; any key keeps an item; image names read the pod spec of a Pod, a Deployment and
// a CronJob (init containers included) and nothing of a kind that has none; a label is a key
// or an exact key=value; name part and image name are compared as described.
func TestFindMatches(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		f    kube.Find
		want string // names joined by ","
	}{
		{"label key", kube.Find{Label: "app"}, "solace-a,web-0,svc"},
		{"label value", kube.Find{Label: "app=solace"}, "solace-a,svc"},
		{"label wrong value", kube.Find{Label: "app=sol"}, ""},
		{"name part", kube.Find{NameContains: "solace"}, "solace-a"},
		{"image deployment", kube.Find{ImageNames: []string{"solace-pubsub-standard"}}, "solace-a"},
		{"image pod container", kube.Find{ImageNames: []string{"nginx"}}, "web-0"},
		{"image init container", kube.Find{ImageNames: []string{"initbox"}}, "web-0"},
		{"image cronjob", kube.Find{ImageNames: []string{"backup"}}, "nightly"},
		{"image partial", kube.Find{ImageNames: []string{"solace-pubsub"}}, ""},
		{"any key, once", kube.Find{Label: "app=solace", NameContains: "solace", ImageNames: []string{"nginx"}},
			"solace-a,web-0,svc"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: findAnswer}))
			doc, res, err := r.client.Find(ctx, "deployments", tt.f)
			if err != nil {
				t.Fatalf("Find: %v", err)
			}
			if got := strings.Join(namesOf(t, doc), ","); got != tt.want {
				t.Errorf("items = %q, want %q", got, tt.want)
			}
			assertArgvs(t, r, res, kc("get", "deployments", "--all-namespaces", "-o", "json"))
		})
	}
}

// TestFindSkipsItemsItCannotRead: an item that is not an object, a workload without a pod
// template and a pod whose containers are not a list match no image and are left out, with
// no error.
func TestFindSkipsItemsItCannotRead(t *testing.T) {
	answer := `{"items":[1,` +
		`{"kind":"Deployment","metadata":{"name":"d"},"spec":{}},` +
		`{"kind":"Pod","metadata":{"name":"p"},"spec":{"containers":"x"}}]}`
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: answer}))
	doc, _, err := r.client.Find(context.Background(), "pods", kube.Find{ImageNames: []string{"x"}})
	if want := `{"apiVersion":"v1","kind":"List","items":[]}`; err != nil || string(doc) != want {
		t.Errorf("Find = %s, %v; want %s", doc, err, want)
	}
}

// TestFindKeepsItemsUnchangedAndReadsOneNamespace: the matched items are the answer's own
// bytes, so a parser of `get -o json` reads them; a namespace gives -n and no
// --all-namespaces; no selector is passed.
func TestFindKeepsItemsUnchangedAndReadsOneNamespace(t *testing.T) {
	ctx := context.Background()
	item := `{"kind":"Pod","metadata":{"name":"p","labels":{"a":"b"},"x":1.50},"spec":{"z":[1,2]}}`
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: `{"items":[` + item + `,{"metadata":{"name":"q"}}]}`}))
	doc, res, err := r.client.Find(ctx, "pods", kube.Find{Label: "a=b", Namespace: "n1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"apiVersion":"v1","kind":"List","items":[` + item + `]}`; string(doc) != want {
		t.Errorf("doc = %s, want %s", doc, want)
	}
	assertArgvs(t, r, res, kc("get", "pods", "-n", "n1", "-o", "json"))
	for _, a := range r.fake.Calls()[0].Argv {
		if a == "-l" || a == "--selector" {
			t.Errorf("argv %q passes a selector", r.fake.Calls()[0].Argv)
		}
	}

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: `{"items":[]}`}))
	doc, _, err = r.client.Find(ctx, "pods", kube.Find{NameContains: "x"})
	if want := `{"apiVersion":"v1","kind":"List","items":[]}`; err != nil || string(doc) != want {
		t.Errorf("empty = %s, %v; want %s", doc, err, want)
	}
}

// TestFindRefusals: a Secret kind in any spelling, a bad kind, no key, a bad label and a bad
// namespace are refused before anything runs, and the error shows none of them.
func TestFindRefusals(t *testing.T) {
	ctx := context.Background()
	ok := kube.Find{NameContains: "x"}
	for _, tt := range []struct {
		name, kind string
		f          kube.Find
	}{
		{"secret", "secrets", ok},
		{"secret singular upper", "Secret", ok},
		{"secret with group", "secrets.v1." + marker, ok},
		{"kind with space", marker + " x", ok},
		{"kind with dash", "-" + marker, ok},
		{"kind with comma", "pods," + marker, ok},
		{"kind with slash", "pods/" + marker, ok},
		{"kind empty", "", ok},
		{"no key", "pods", kube.Find{Namespace: "n"}},
		{"bad label", "pods", kube.Find{Label: "-" + marker}},
		{"bad label value", "pods", kube.Find{Label: "k=" + marker + " x"}},
		{"bad namespace", "pods", kube.Find{NameContains: "x", Namespace: "N_" + marker}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			doc, res, err := r.client.Find(ctx, tt.kind, tt.f)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if doc != nil {
				t.Errorf("doc = %s, want none", doc)
			}
		})
	}
}

// TestFindFailures: a refused read is runner.ErrRefused and IsForbidden; an answer that is
// no JSON document is ErrUnanswered with no text shown; another failure is plain.
func TestFindFailures(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	doc, _, err := r.client.Find(ctx, "pods", kube.Find{NameContains: "x"})
	if !errors.Is(err, runner.ErrRefused) || !kube.IsForbidden(err) || doc != nil {
		t.Errorf("Find = %s, %v; want ErrRefused and IsForbidden", doc, err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "No resources " + marker}))
	_, _, err = r.client.Find(ctx, "pods", kube.Find{NameContains: "x"})
	if !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want ErrUnanswered", err)
	}
	assertNoMarker(t, err)
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	_, _, err = r.client.Find(ctx, "pods", kube.Find{NameContains: "x"})
	if e := asError(t, err); e.Kind != nil || kube.IsForbidden(err) {
		t.Errorf("Error = %+v, want a plain failure that is not forbidden", e)
	}
}

// TestIsForbidden: a kept stderr that is an RBAC refusal, or the kind ErrRefused, is
// forbidden; any other error, a wrapped one included, is not, and nil is not.
func TestIsForbidden(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"plain", errors.New(forbidden), false},
		{"stderr", &runner.Error{Stderr: forbidden, Code: 1}, true},
		{"stderr line", &runner.Error{Stderr: "pods is forbidden: User \"u\"", Code: 1}, true},
		{"kind", &runner.Error{Kind: runner.ErrRefused}, true},
		{"wrapped", errors.Join(errors.New("x"), &runner.Error{Stderr: forbidden}), true},
		{"other", &runner.Error{Stderr: "not found", Code: 1}, false},
	} {
		if got := kube.IsForbidden(tt.err); got != tt.want {
			t.Errorf("%s: IsForbidden = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestConfigNotice: empty, kubectl and oc (bare names) give no notice; any other program,
// an absolute path to kubectl included, gives the one sentence.
func TestConfigNotice(t *testing.T) {
	for _, tt := range [][2]string{
		{"", ""}, {"kubectl", ""}, {"oc", ""},
		{"/usr/bin/kubectl", "running /usr/bin/kubectl in place of kubectl"},
		{"microk8s.kubectl", "running microk8s.kubectl in place of kubectl"},
		{`C:\k\kubectl.exe`, `running C:\k\kubectl.exe in place of kubectl`},
		{"/opt/openshift/bin/oc", "running /opt/openshift/bin/oc in place of kubectl"},
	} {
		if got := (kube.Config{CLI: tt[0]}).Notice(); got != tt[1] {
			t.Errorf("Notice(%q) = %q, want %q", tt[0], got, tt[1])
		}
	}
}

// TestCLIRunsTheProgram: Config.CLI is Argv[0] of every command, a Windows path with a
// space included, and the ops name its base name.
func TestCLIRunsTheProgram(t *testing.T) {
	const win = `C:\Program Files\Kubernetes\kubectl.exe`
	r := newRig(t, kube.Config{CLI: win}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	res, err := r.client.Run(context.Background(), []string{"version"}, kube.RunOptions{})
	if len(res.Argv) != 2 || res.Argv[0] != win {
		t.Errorf("argv = %q, want the path first", res.Argv)
	}
	if e := asError(t, err); !strings.HasPrefix(e.Op, "kubectl ") {
		t.Errorf("Op = %q, want the base name", e.Op)
	}
}

// TestExecOutputKeepsStdoutOnFailure: a pod command that ran and exited non-zero returns
// its stdout beside the error, on the client and on the bound target; a refusal returns
// none.
func TestExecOutputKeepsStdoutOnFailure(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "rejected chunk 3\n", Stderr: "bad\n", Code: 2}))
	for name, call := range map[string]func() ([]byte, runner.Result, error){
		"client": func() ([]byte, runner.Result, error) { return r.client.ExecOutput(ctx, p, nil, "import") },
		"target": func() ([]byte, runner.Result, error) { return r.client.Pod(p).ExecOutput(ctx, nil, "import") },
	} {
		out, res, err := call()
		if e := asError(t, err); e.Code != 2 || string(out) != "rejected chunk 3\n" || res.ExitCode != 2 {
			t.Errorf("%s: out = %q, Error = %+v; want the stdout and code 2", name, out, e)
		}
	}
	r = newRig(t, kube.Config{}, nil)
	out, res, err := r.client.Pod(kube.Pod{}).ExecOutput(ctx, nil, "import")
	assertRefused(t, r, res, err)
	if out != nil {
		t.Errorf("refused ExecOutput = %q, want nil", out)
	}
}
