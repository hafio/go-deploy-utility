package podman_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestUnshareArgv: `podman unshare` comes first and the arguments follow it in order, with
// both streams on the writers.
func TestUnshareArgv(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "out\n", Stderr: "warn\n"}))
	res, err := r.client.Unshare(context.Background(), "test", "-w", "/srv/data")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, podmanArgv("unshare", "test", "-w", "/srv/data"))
	if r.stdout.String() != "out\n" || r.stderr.String() != "warn\n" {
		t.Errorf("writers hold %q and %q, want both streams", r.stdout, r.stderr)
	}
}

// TestUnshareExitCodeInResult: a non-zero exit is a plain failure carrying its code, with
// the code in the Result too (the tool reads any error as "not writable").
func TestUnshareExitCodeInResult(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stderr: "not writable\n", Code: 1}))
	res, err := r.client.Unshare(context.Background(), "test", "-w", "/srv/data")
	if err == nil {
		t.Fatal("a non-zero exit must be an error")
	}
	e := asError(t, err)
	if e.Kind != nil || e.Code != 1 || e.Stderr != "not writable\n" || e.Op != "podman unshare" {
		t.Errorf("Error = %+v, want a plain failure of op podman unshare with code 1 and the stderr", e)
	}
	if res.ExitCode != 1 {
		t.Errorf("Result.ExitCode = %d, want 1", res.ExitCode)
	}
}

// TestUnshareRefusesEmpty: no arguments, or a control character, is ErrNotStarted with no
// command run and no argument shown.
func TestUnshareRefusesEmpty(t *testing.T) {
	for name, args := range map[string][]string{
		"none":              nil,
		"control character": {"test", "-w", "/srv/\x1bdata"},
	} {
		r := newRig(t, nil)
		res, err := r.client.Unshare(context.Background(), args...)
		assertRefused(t, r, res, err)
		if !errors.Is(err, runner.ErrNotStarted) || strings.Contains(err.Error(), "\x1b") {
			t.Errorf("%s: err = %q, want ErrNotStarted and no argument shown", name, err)
		}
	}
}
