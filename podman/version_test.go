package podman_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// versionReads counts the `podman version` calls the fake has seen.
func versionReads(r rig) int {
	n := 0
	for _, c := range r.fake.Calls() {
		if c.Argv[1] == "version" {
			n++
		}
	}
	return n
}

// TestClientVersionTrimmed: Version returns what podman printed without the newline, and
// reads it with the fixed `version --format` argv.
func TestClientVersionTrimmed(t *testing.T) {
	r := newRig(t, runnertest.Seq(v47))
	got, err := r.client.Version(context.Background())
	if err != nil || got != "5.8.2" {
		t.Fatalf("Version = %q, %v, want 5.8.2 and no error", got, err)
	}
	calls := r.fake.Calls()
	if len(calls) != 1 || len(calls[0].Argv) != 4 || calls[0].Argv[1] != "version" {
		t.Errorf("commands = %v, want the one version read", calls)
	}
}

// TestClientVersionSharedWithSecrets: Version and the 4.7 question of the secrets are
// answered by one `podman version` call, in either order and through a copy made by With.
func TestClientVersionSharedWithSecrets(t *testing.T) {
	ctx := context.Background()
	t.Run("version then secret", func(t *testing.T) {
		r := newRig(t, runnertest.Seq(v47))
		if _, err := r.client.Version(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := r.client.CreateSecret(ctx, "a", []byte("1"), minID()); err != nil {
			t.Fatal(err)
		}
		if n := versionReads(r); n != 1 {
			t.Errorf("%d version reads, want 1", n)
		}
		if n := len(r.fake.Calls()); n != 2 {
			t.Errorf("%d commands ran, want 2: the version and a --replace create", n)
		}
	})
	t.Run("secret then version", func(t *testing.T) {
		r := newRig(t, runnertest.Seq(v47))
		if _, err := r.client.CreateSecret(ctx, "a", []byte("1"), minID()); err != nil {
			t.Fatal(err)
		}
		got, err := r.client.Version(ctx)
		if err != nil || got != "5.8.2" {
			t.Fatalf("Version = %q, %v, want 5.8.2 and no error", got, err)
		}
		if n := versionReads(r); n != 1 {
			t.Errorf("%d version reads, want 1", n)
		}
	})
	t.Run("copy from With", func(t *testing.T) {
		r := newRig(t, runnertest.Seq(v47))
		if _, err := r.client.With(nil, nil).Version(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := r.client.Version(ctx); err != nil {
			t.Fatal(err)
		}
		if n := versionReads(r); n != 1 {
			t.Errorf("%d version reads, want 1: the copy shares the read", n)
		}
	})
}

// TestClientVersionFailedReadIsReturnedNotRepeated: a failed read is the error of every
// call to Version, runs once, and still counts as below 4.7 for the secrets.
func TestClientVersionFailedReadIsReturnedNotRepeated(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stderr: "boom\n", Code: 125}))
	for range 2 {
		got, err := r.client.Version(ctx)
		if err == nil || got != "" {
			t.Fatalf("Version = %q, %v, want no version and an error", got, err)
		}
		if e := asError(t, err); e.Code != 125 {
			t.Errorf("Error.Code = %d, want 125", e.Code)
		}
	}
	if n := versionReads(r); n != 1 {
		t.Errorf("%d version reads, want 1: a failed read is not repeated", n)
	}
	res, err := r.client.CreateSecret(ctx, secretName, []byte("v"), minID())
	if err != nil {
		t.Fatalf("CreateSecret: %v; a failed version read is not reported there", err)
	}
	assertArgvs(t, r, res, versionArgv(), rmArgv(secretName), createArgv(false, threeLabels, secretName))
}

// TestClientVersionUnansweredUnderEcho: nothing runs under Echo, so Version reports that
// there is no answer, and the secrets fall back to remove-then-create as before.
func TestClientVersionUnansweredUnderEcho(t *testing.T) {
	ctx := context.Background()
	var printed bytes.Buffer
	c, err := podman.New(runner.Setup{Runner: runner.Echo{W: &printed}}, podman.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := c.Version(ctx); err == nil || got != "" || !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("Version under Echo = %q, %v, want no version and ErrUnanswered", got, err)
	}
	if _, err := c.CreateSecret(ctx, secretName, []byte("hunter2"), minID()); err != nil {
		t.Fatalf("CreateSecret under Echo: %v", err)
	}
}
