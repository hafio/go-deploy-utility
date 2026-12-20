package podman_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const idsTemplate = "{{.Spec.Name}} {{.ID}}"

// idsInspectArgv is the argv of the inspect that reads IDs.
func idsInspectArgv(names ...string) []string {
	return append(podmanArgv("secret", "inspect", "--format", idsTemplate), names...)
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
