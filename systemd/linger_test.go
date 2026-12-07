package systemd_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
	"github.com/hafio/go-deploy-utility/systemd"
)

// TestLingerReadsYesNo: the word after Linger= comes back as it is, odd answers too, and
// loginctl runs with no --user even on a user-manager client.
func TestLingerReadsYesNo(t *testing.T) {
	for out, want := range map[string]string{
		"Linger=yes\n": "yes",
		"Linger=no\n":  "no",
		" Linger=yes ": "yes",
		"odd answer":   "odd answer",
	} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
		got, res, err := r.client.Linger(context.Background(), 1000)
		if err != nil || got != want {
			t.Fatalf("Linger(%q) = %q, %v; want %q", out, got, err, want)
		}
		assertCall(t, r, res, []string{"loginctl", "show-user", "1000", "--property=Linger"})
	}
}

// TestLingerNegativeUIDRefused: a negative uid is ErrNotStarted with no command run.
func TestLingerNegativeUIDRefused(t *testing.T) {
	r := newRig(t, true, nil)
	got, res, err := r.client.Linger(context.Background(), -1)
	if got != "" {
		t.Errorf("Linger = %q, want none", got)
	}
	assertRefused(t, r, res, err)
}

// TestLingerUnansweredCarriesLogindHint: a read that ran and failed and an empty answer are
// ErrUnanswered with the exit code, the stderr and the cause kept, and both say that
// rootless units need logind and a login session.
func TestLingerUnansweredCarriesLogindHint(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		code  int
		cause string
	}{
		{"exit 1 with stderr", runnertest.Reply{Stderr: "User 1000 is not logged in or lingering.\n", Code: 1}, 1,
			"exit status 1"},
		{"exit 0 with nothing", runnertest.Reply{}, 0, ""},
		{"empty value", runnertest.Reply{Stdout: "Linger=\n"}, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, true, runnertest.Seq(tt.reply))
			got, res, err := r.client.Linger(context.Background(), 1000)
			if got != "" || !errors.Is(err, runner.ErrUnanswered) {
				t.Fatalf("Linger = %q, %v; want no word and ErrUnanswered", got, err)
			}
			e := asError(t, err)
			if e.Code != tt.code || res.ExitCode != tt.code || e.Stderr != tt.reply.Stderr {
				t.Errorf("Error code %d, Result code %d, stderr %q; want %d and %q", e.Code, res.ExitCode, e.Stderr,
					tt.code, tt.reply.Stderr)
			}
			if tt.cause != "" && !strings.Contains(e.Err.Error(), tt.cause) {
				t.Errorf("cause = %q, want it to keep %q", e.Err, tt.cause)
			}
			for _, phrase := range []string{"logind", "systemd host", "login session"} {
				if !strings.Contains(err.Error(), phrase) {
					t.Errorf("err = %q, want the hint to say %q", err, phrase)
				}
			}
		})
	}
}

// TestLingerNeverStartedIsNotAnAnswer: a loginctl that cannot start stays ErrNotStarted, a
// run cancelled midway keeps the core's error without the logind hint, and a runner that
// only echoes is ErrUnanswered from the core.
func TestLingerNeverStartedIsNotAnAnswer(t *testing.T) {
	r := newRig(t, true, runnertest.Seq(runnertest.Reply{Err: errors.New("loginctl: not found on PATH")}))
	got, _, err := r.client.Linger(context.Background(), 1000)
	if got != "" || !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("Linger = %q, %v; want ErrNotStarted", got, err)
	}

	r = newRig(t, true, runnertest.Seq(runnertest.Reply{Err: fmt.Errorf("loginctl: %w", context.DeadlineExceeded)}))
	got, _, err = r.client.Linger(context.Background(), 1000)
	if got != "" || errors.Is(err, runner.ErrUnanswered) || !errors.Is(err, context.DeadlineExceeded) ||
		strings.Contains(err.Error(), "logind") {
		t.Errorf("Linger cancelled = %q, %v; want the core's error without the logind hint", got, err)
	}

	var printed strings.Builder
	c, err := systemd.New(runner.Setup{Runner: runner.Echo{W: &printed}}, systemd.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, _, err = c.Linger(context.Background(), 1000)
	if got != "" || !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("Linger under Echo = %q, %v; want ErrUnanswered", got, err)
	}
}

// TestEnableLingerArgv: `loginctl enable-linger` names no user, for either manager.
func TestEnableLingerArgv(t *testing.T) {
	for _, user := range []bool{true, false} {
		r := newRig(t, user, nil)
		res, err := r.client.EnableLinger(context.Background())
		if err != nil {
			t.Fatalf("EnableLinger: %v", err)
		}
		assertCall(t, r, res, []string{"loginctl", "enable-linger"})
	}
}

// TestEnableLingerFailure: a refusal (polkit) is a plain failure, not one of the marked
// kinds, with the code, the stderr and the cause kept for the tool to warn with.
func TestEnableLingerFailure(t *testing.T) {
	r := newRig(t, true, runnertest.Seq(failed))
	res, err := r.client.EnableLinger(context.Background())
	assertPlainFailure(t, err)
	if res.ExitCode != 1 || !strings.Contains(asError(t, err).Err.Error(), "exit status 1") {
		t.Errorf("Result.ExitCode = %d, cause = %v; want 1 and the exit status", res.ExitCode, err)
	}
}
