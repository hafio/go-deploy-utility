package podman_test

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const (
	listArgvTemplate = "{{.Name}}"
	rowsTemplate     = "{{.Spec.Name}} {{json .Spec.Labels}}"
	idsTemplate      = "{{.Spec.Name}} {{.ID}}"
)

// lsArgv is the argv of the secret listing.
func lsArgv() []string { return podmanArgv("secret", "ls", "--format", listArgvTemplate) }

// labelsInspectArgv is the argv of the one inspect that reads every label.
func labelsInspectArgv(names ...string) []string {
	return append(podmanArgv("secret", "inspect", "--format", rowsTemplate), names...)
}

// idsInspectArgv is the argv of the inspect that reads IDs.
func idsInspectArgv(names ...string) []string {
	return append(podmanArgv("secret", "inspect", "--format", idsTemplate), names...)
}

// ownedLabels are the labels fullID writes on a secret.
func ownedLabels() podman.Labels {
	return podman.Labels{
		"app.kubernetes.io/managed-by":     "solmq-conn-util",
		"services.solace.com/product":      "solmq-conn-util",
		"services.solace.com/solution":     "messaging",
		"services.solace.com/developed-by": "professional-services",
		"deploy.solace.com/instance":       "primary",
	}
}

const (
	ownedJSON = `{"app.kubernetes.io/managed-by":"solmq-conn-util","services.solace.com/product":"solmq-conn-util",` +
		`"services.solace.com/solution":"messaging","services.solace.com/developed-by":"professional-services",` +
		`"deploy.solace.com/instance":"primary"}`
	otherJSON = `{"services.solace.com/product":"solace-util","deploy.solace.com/instance":"edge"}`
)

// TestSecretLabelsDecodes: ls then one inspect of every listed name, each row decoded at
// its first space, null (a secret made by hand) as an empty Labels, blank lines ignored.
func TestSecretLabelsDecodes(t *testing.T) {
	r := newRig(t, runnertest.Seq(
		runnertest.Reply{Stdout: "app-user\n\napp-password\nhand-made\n"},
		runnertest.Reply{Stdout: "app-user " + ownedJSON + "\napp-password " + otherJSON + "\nhand-made null\n"}))
	got, res, err := r.client.SecretLabels(context.Background())
	if err != nil {
		t.Fatalf("SecretLabels: %v", err)
	}
	want := map[string]podman.Labels{
		"app-user":     ownedLabels(),
		"app-password": {"services.solace.com/product": "solace-util", "deploy.solace.com/instance": "edge"},
		"hand-made":    {},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("labels = %v, want %v", got, want)
	}
	if got["hand-made"] == nil {
		t.Error("a secret with no labels is an empty Labels, not nil")
	}
	assertArgvs(t, r, res, lsArgv(), labelsInspectArgv("app-user", "app-password", "hand-made"))
	if !podman.Owned(got["app-user"], fullID()) || podman.Owned(got["app-password"], fullID()) ||
		podman.Owned(got["hand-made"], fullID()) {
		t.Error("only the secret deployed by the identity is owned")
	}

	r = newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "a\n"},
		runnertest.Reply{Stdout: "a null\n", Stderr: "WARN[0000] a warning\n", Code: 1}))
	if got, res, err := r.client.SecretLabels(context.Background()); err != nil || len(got) != 1 || res.ExitCode != 1 {
		t.Errorf("a row for every name at exit 1: SecretLabels = %v, %v with code %d; want the row, a nil error "+
			"and the code in the Result", got, err, res.ExitCode)
	}
}

// TestSecretLabelsNoSecrets: an empty store is an empty map, the ls Result and a nil error,
// and no inspect runs.
func TestSecretLabelsNoSecrets(t *testing.T) {
	for name, out := range map[string]string{"nothing": "", "blank lines": "\n \n"} {
		r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: out}))
		got, res, err := r.client.SecretLabels(context.Background())
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("%s: SecretLabels = %v, %v; want an empty map and a nil error", name, got, err)
		}
		assertArgvs(t, r, res, lsArgv())
	}
}

// TestSecretLabelsPartial: inspect printed fewer rows than names and exited 1 (a secret
// vanished between the two commands): ErrPartial with the rows read, the code and the
// stderr kept. Fewer rows with exit 0, and a row that cannot be decoded or names a secret
// that was not listed, are partial too.
func TestSecretLabelsPartial(t *testing.T) {
	const list = "a\nb\nc\n"
	for name, tt := range map[string]struct {
		reply runnertest.Reply
		want  []string
		code  int
	}{
		"exit 1":           {runnertest.Reply{Stdout: "a null\nc null\n", Stderr: "no such secret b\n", Code: 1}, []string{"a", "c"}, 1},
		"exit 0":           {runnertest.Reply{Stdout: "a null\n"}, []string{"a"}, 0},
		"undecodable row":  {runnertest.Reply{Stdout: "a null\nb {broken\nc null\n"}, []string{"a", "c"}, 0},
		"no space in row":  {runnertest.Reply{Stdout: "a null\nb\nc null\n"}, []string{"a", "c"}, 0},
		"label not string": {runnertest.Reply{Stdout: "a null\nb {\"k\":1}\nc null\n"}, []string{"a", "c"}, 0},
		"unlisted row":     {runnertest.Reply{Stdout: "a null\nz null\nc null\n"}, []string{"a", "c"}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: list}, tt.reply))
			got, res, err := r.client.SecretLabels(context.Background())
			if !errors.Is(err, runner.ErrPartial) {
				t.Fatalf("err = %v, want ErrPartial", err)
			}
			keys := make([]string, 0, len(got))
			for k := range maps.Keys(got) {
				keys = append(keys, k)
			}
			if len(keys) != len(tt.want) {
				t.Errorf("rows = %v, want %v", keys, tt.want)
			}
			for _, k := range tt.want {
				if _, ok := got[k]; !ok {
					t.Errorf("rows = %v, want %q among them", keys, k)
				}
			}
			if e := asError(t, err); e.Code != tt.code || e.Stderr != tt.reply.Stderr || e.Op != "podman secret inspect" {
				t.Errorf("Error = %+v, want op podman secret inspect, code %d and stderr %q", e, tt.code, tt.reply.Stderr)
			}
			assertArgvs(t, r, res, lsArgv(), labelsInspectArgv("a", "b", "c"))
		})
	}
}

// TestSecretLabelsDropsInvalidName: a listed name that fails the store-name rule is left
// out, never put back on argv, never shown, and makes the answer ErrPartial; when no name
// is left, no inspect runs.
func TestSecretLabelsDropsInvalidName(t *testing.T) {
	r := newRig(t, runnertest.Seq(
		runnertest.Reply{Stdout: "good\n--hunter2\nbad name hunter2\n"},
		runnertest.Reply{Stdout: "good null\n"}))
	got, res, err := r.client.SecretLabels(context.Background())
	if !errors.Is(err, runner.ErrPartial) || len(got) != 1 {
		t.Fatalf("SecretLabels = %v, %v; want the good row and ErrPartial", got, err)
	}
	if strings.Contains(err.Error(), "hunter2") || !strings.Contains(err.Error(), "2 listed") {
		t.Errorf("err = %q, want a count of the names left out and not the names", err)
	}
	assertArgvs(t, r, res, lsArgv(), labelsInspectArgv("good"))

	r = newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "--hunter2\n"}))
	got, res, err = r.client.SecretLabels(context.Background())
	if !errors.Is(err, runner.ErrPartial) || len(got) != 0 {
		t.Fatalf("SecretLabels = %v, %v; want no rows and ErrPartial", got, err)
	}
	assertArgvs(t, r, res, lsArgv())
}

// TestSecretLabelsFailures: a failed ls, a failed inspect with no row, an inspect that
// printed nothing, and a runner that only echoes are errors, with no rows.
func TestSecretLabelsFailures(t *testing.T) {
	ctx := context.Background()
	for name, tt := range map[string]struct {
		script func(int, runnertest.Call) runnertest.Reply
		kind   error
		code   int
		op     string
	}{
		"ls fails":               {runnertest.Seq(runnertest.Reply{Stderr: "denied\n", Code: 125}), nil, 125, "podman secret ls"},
		"ls not started":         {runnertest.Seq(runnertest.Reply{Err: errors.New("exec failed")}), runner.ErrNotStarted, -1, "podman secret ls"},
		"inspect fails":          {runnertest.Seq(runnertest.Reply{Stdout: "a\n"}, runnertest.Reply{Stderr: "denied\n", Code: 125}), nil, 125, "podman secret inspect"},
		"inspect prints nothing": {runnertest.Seq(runnertest.Reply{Stdout: "a\n"}), runner.ErrUnanswered, 0, "podman secret inspect"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, tt.script)
			got, _, err := r.client.SecretLabels(ctx)
			e := asError(t, err)
			if got != nil || e.Kind != tt.kind || e.Code != tt.code || e.Op != tt.op {
				t.Errorf("SecretLabels = %v, %+v; want no rows, kind %v, code %d, op %q", got, e, tt.kind, tt.code, tt.op)
			}
		})
	}

	var printed bytes.Buffer
	c, err := podman.New(runner.Setup{Runner: runner.Echo{W: &printed}}, podman.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := c.SecretLabels(ctx); got != nil || !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("SecretLabels under Echo = %v, %v; want no rows and ErrUnanswered", got, err)
	}
}

// TestOwned: product and instance compare; a third-party secret, an empty identity and
// nil Labels are not owned.
func TestOwned(t *testing.T) {
	id := fullID()
	for name, tt := range map[string]struct {
		l    podman.Labels
		id   workload.Identity
		want bool
	}{
		"deployed by the identity":     {ownedLabels(), id, true},
		"managed-by is not read":       {podman.Labels{"services.solace.com/product": "solmq-conn-util", "deploy.solace.com/instance": "primary"}, id, true},
		"other instance":               {ownedLabels(), workload.Identity{Tool: "solmq-conn-util", Instance: "edge"}, false},
		"other tool":                   {ownedLabels(), minID(), false},
		"product only":                 {podman.Labels{"services.solace.com/product": "solmq-conn-util"}, id, false},
		"instance only":                {podman.Labels{"deploy.solace.com/instance": "primary"}, id, false},
		"third-party secret":           {podman.Labels{"io.containers.foo": "bar"}, id, false},
		"no labels":                    {podman.Labels{}, id, false},
		"nil labels":                   {nil, id, false},
		"empty tool":                   {podman.Labels{"deploy.solace.com/instance": "primary"}, workload.Identity{Instance: "primary"}, false},
		"empty instance":               {podman.Labels{"services.solace.com/product": "solmq-conn-util"}, workload.Identity{Tool: "solmq-conn-util"}, false},
		"empty identity, empty labels": {podman.Labels{"services.solace.com/product": "", "deploy.solace.com/instance": ""}, workload.Identity{}, false},
	} {
		if got := podman.Owned(tt.l, tt.id); got != tt.want {
			t.Errorf("%s: Owned = %v, want %v", name, got, tt.want)
		}
	}

	// What CreateSecret writes is what Owned reads: the keys come from Identity.Labels.
	for _, id := range []workload.Identity{fullID(), minID()} {
		l := podman.Labels{}
		for _, kv := range id.Labels() {
			l[kv.Key] = kv.Value
		}
		if !podman.Owned(l, id) {
			t.Errorf("Owned is false for the labels Identity.Labels writes for %+v", id)
		}
	}
}

// TestSecretIDs: one inspect of every name, each row decoded at its first space; a row for
// a name that was not asked about, or with no ID, is ignored.
func TestSecretIDs(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "a 1111\nb 2222\nz 9999\n"}))
	got, res, err := r.client.SecretIDs(context.Background(), "a", "b")
	if err != nil {
		t.Fatalf("SecretIDs: %v", err)
	}
	if want := map[string]string{"a": "1111", "b": "2222"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
	assertArgvs(t, r, res, idsInspectArgv("a", "b"))

	r = newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "a 1111\nb 2222\n", Stderr: "WARN[0000] a warning\n", Code: 1}))
	got, res, err = r.client.SecretIDs(context.Background(), "a", "b")
	if err != nil || len(got) != 2 || res.ExitCode != 1 {
		t.Errorf("every ID read at exit 1: SecretIDs = %v, %v with code %d; want both IDs, a nil error and the "+
			"code in the Result", got, err, res.ExitCode)
	}

	r = newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "a 1111\nb \n", Stderr: "no such secret b\n", Code: 1}))
	got, _, err = r.client.SecretIDs(context.Background(), "a", "b")
	if !errors.Is(err, runner.ErrPartial) || !reflect.DeepEqual(got, map[string]string{"a": "1111"}) {
		t.Errorf("a row with no ID: SecretIDs = %v, %v; want the row with an ID and ErrPartial", got, err)
	}
}

// TestSecretIDsPartial: some names missing is ErrPartial with the ones found, the message
// naming each missing name once, and the code and stderr kept.
func TestSecretIDsPartial(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "a 1111\n", Stderr: "Error: no such secret b\n", Code: 125}))
	got, res, err := r.client.SecretIDs(context.Background(), "a", "b", "c", "b")
	if !errors.Is(err, runner.ErrPartial) {
		t.Fatalf("err = %v, want ErrPartial", err)
	}
	if want := map[string]string{"a": "1111"}; !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
	e := asError(t, err)
	if e.Code != 125 || e.Stderr != "Error: no such secret b\n" || e.Op != "podman secret inspect" {
		t.Errorf("Error = %+v, want op podman secret inspect, code 125 and the stderr", e)
	}
	if !strings.Contains(err.Error(), "b, c") || strings.Contains(err.Error(), "b, c, b") {
		t.Errorf("err = %q, want it to name the missing secrets b and c once each", err)
	}
	assertArgvs(t, r, res, idsInspectArgv("a", "b", "c", "b"))
}

// TestSecretIDsNoneFound: none found with podman's "no such secret" is ErrNotFound, with
// any other stderr a plain failure, with exit 0 and nothing printed ErrUnanswered, and a
// program that never started stays ErrNotStarted. A caller counts every one as changed.
func TestSecretIDsNoneFound(t *testing.T) {
	for name, tt := range map[string]struct {
		reply runnertest.Reply
		kind  error
		code  int
	}{
		"no such secret":  {runnertest.Reply{Stderr: "Error: inspecting secret: no secret with name or id \"a\": No Such Secret\n", Code: 125}, runner.ErrNotFound, 125},
		"other failure":   {runnertest.Reply{Stderr: "permission denied\n", Code: 125}, nil, 125},
		"no stderr":       {runnertest.Reply{Code: 125}, nil, 125},
		"nothing printed": {runnertest.Reply{}, runner.ErrUnanswered, 0},
		"never started":   {runnertest.Reply{Err: errors.New("exec failed")}, runner.ErrNotStarted, -1},
		"cancelled":       {runnertest.Reply{Err: context.Canceled}, nil, 1},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(tt.reply))
			got, res, err := r.client.SecretIDs(context.Background(), "a")
			if got != nil || err == nil {
				t.Fatalf("SecretIDs = %v, %v; want no map and an error", got, err)
			}
			if e := asError(t, err); e.Kind != tt.kind || e.Code != tt.code || e.Stderr != tt.reply.Stderr {
				t.Errorf("Error = %+v, want kind %v, code %d and stderr %q", e, tt.kind, tt.code, tt.reply.Stderr)
			}
			if res.ExitCode != tt.code {
				t.Errorf("Result.ExitCode = %d, want %d", res.ExitCode, tt.code)
			}
		})
	}
}

// TestSecretIDsNoNamesRunsNothing: no names is an empty map and the not-run Result.
func TestSecretIDsNoNamesRunsNothing(t *testing.T) {
	r := newRig(t, nil)
	got, res, err := r.client.SecretIDs(context.Background())
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("SecretIDs = %v, %v; want an empty map and a nil error", got, err)
	}
	if want := (runner.Result{Stdin: -1, ExitCode: -1}); !reflect.DeepEqual(res, want) || len(r.fake.Calls()) != 0 {
		t.Errorf("Result = %+v with %d commands, want the not-run one and none", res, len(r.fake.Calls()))
	}
}

// TestSecretIDsRefusesBadName: one bad name among good ones runs nothing, and is not shown.
func TestSecretIDsRefusesBadName(t *testing.T) {
	for name, bad := range badNames() {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, nil)
			got, res, err := r.client.SecretIDs(context.Background(), "good", bad)
			if got != nil {
				t.Errorf("ids = %v, want none", got)
			}
			assertRefused(t, r, res, err)
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("err = %q, which shows the name", err)
			}
		})
	}
}
