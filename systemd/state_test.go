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

// TestStateReadsStdoutIgnoresExit: a printed word is the state with a nil error whatever
// the exit code, trimmed, with the code in Result.ExitCode and the argv in the Result.
func TestStateReadsStdoutIgnoresExit(t *testing.T) {
	for _, tt := range []struct {
		name    string
		reply   runnertest.Reply
		want    systemd.UnitState
		code    int
		stopped bool
		active  bool
	}{
		{"inactive exits 3", runnertest.Reply{Stdout: "inactive\n", Code: 3}, "inactive", 3, true, false},
		{"failed exits 3", runnertest.Reply{Stdout: "failed\n", Code: 3}, "failed", 3, true, false},
		{"activating exits 3", runnertest.Reply{Stdout: "activating\n", Code: 3}, "activating", 3, false, false},
		{"active exits 0", runnertest.Reply{Stdout: "active\n"}, "active", 0, false, true},
		{"trimmed", runnertest.Reply{Stdout: "  active \r\n"}, "active", 0, false, true},
		{"stderr is no state", runnertest.Reply{Stdout: "inactive\n", Stderr: "warning\n", Code: 3}, "inactive", 3, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, true, runnertest.Seq(tt.reply))
			got, res, err := r.client.State(context.Background(), unit)
			if err != nil || got != tt.want {
				t.Fatalf("State = %q, %v; want %q and a nil error", got, err, tt.want)
			}
			if got.Stopped() != tt.stopped || got.Active() != tt.active {
				t.Errorf("Stopped %v, Active %v; want %v and %v", got.Stopped(), got.Active(), tt.stopped, tt.active)
			}
			if res.ExitCode != tt.code {
				t.Errorf("Result.ExitCode = %d, want %d", res.ExitCode, tt.code)
			}
			assertCall(t, r, res, systemctlArgv(true, "is-active", unit))
			if tt.reply.Stderr != "" && r.stderr.String() != tt.reply.Stderr {
				t.Errorf("stderr writer = %q, want %q", r.stderr, tt.reply.Stderr)
			}
		})
	}
}

// TestStateEmptyIsUnanswered: nothing printed is ErrUnanswered, never a state word, with
// the exit code, the stderr and the cause kept and a hint on what to check.
func TestStateEmptyIsUnanswered(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		code  int
		cause string
	}{
		{"exit 3 and stderr", runnertest.Reply{Stderr: "Failed to connect to bus\n", Code: 3}, 3, "exit status 3"},
		{"exit 1 and blank stdout", runnertest.Reply{Stdout: " \n", Stderr: "boom\n", Code: 1}, 1, "exit status 1"},
		{"exit 0 and nothing", runnertest.Reply{}, 0, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, true, runnertest.Seq(tt.reply))
			got, res, err := r.client.State(context.Background(), unit)
			if got != "" || !errors.Is(err, runner.ErrUnanswered) {
				t.Fatalf("State = %q, %v; want no state and ErrUnanswered", got, err)
			}
			e := asError(t, err)
			if e.Code != tt.code || res.ExitCode != tt.code || e.Stderr != tt.reply.Stderr {
				t.Errorf("Error code %d, Result code %d, stderr %q; want %d and %q", e.Code, res.ExitCode, e.Stderr,
					tt.code, tt.reply.Stderr)
			}
			if tt.cause != "" && !strings.Contains(e.Err.Error(), tt.cause) {
				t.Errorf("cause = %q, want it to keep %q", e.Err, tt.cause)
			}
			if !strings.Contains(err.Error(), "XDG_RUNTIME_DIR") {
				t.Errorf("err = %q, want it to say what to check", err)
			}
		})
	}
}

// TestStateNeverStartedIsNotAnAnswer: a systemctl that cannot start, a done context, a run
// cancelled midway and a runner that only echoes keep the core's error, and none is a
// state.
func TestStateNeverStartedIsNotAnAnswer(t *testing.T) {
	t.Run("systemctl missing", func(t *testing.T) {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Err: errors.New("systemctl: not found on PATH")}))
		got, _, err := r.client.State(context.Background(), unit)
		if got != "" || !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("State = %q, %v; want ErrNotStarted", got, err)
		}
	})
	t.Run("done context", func(t *testing.T) {
		r := newRig(t, true, nil)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got, _, err := r.client.State(ctx, unit)
		if got != "" || !errors.Is(err, runner.ErrNotStarted) || !errors.Is(err, context.Canceled) {
			t.Errorf("State = %q, %v; want ErrNotStarted wrapping the context error", got, err)
		}
		if n := len(r.fake.Calls()); n != 0 {
			t.Errorf("%d commands ran, want none", n)
		}
	})
	t.Run("cancelled while running", func(t *testing.T) {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Err: fmt.Errorf("systemctl: %w", context.Canceled)}))
		got, _, err := r.client.State(context.Background(), unit)
		if got != "" || errors.Is(err, runner.ErrUnanswered) || !errors.Is(err, context.Canceled) {
			t.Errorf("State = %q, %v; want the core's error wrapping context.Canceled, not ErrUnanswered", got, err)
		}
		if strings.Contains(err.Error(), "XDG_RUNTIME_DIR") {
			t.Errorf("err = %q, a cancel must not blame the manager", err)
		}
	})
	t.Run("echo", func(t *testing.T) {
		var printed strings.Builder
		c, err := systemd.New(runner.Setup{Runner: runner.Echo{W: &printed}}, systemd.Config{User: true})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		got, _, err := c.State(context.Background(), unit)
		if got != "" || !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("State = %q, %v; want ErrUnanswered", got, err)
		}
		if want := "+ systemctl --user is-active " + unit + "\n"; printed.String() != want {
			t.Errorf("echoed %q, want %q", printed.String(), want)
		}
	})
}

// TestStateUnknownIsStopped: older systemd says unknown, with exit 4, for a unit it does
// not have; that is stopped, not active, and no error.
func TestStateUnknownIsStopped(t *testing.T) {
	r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: "unknown\n", Code: 4}))
	got, res, err := r.client.State(context.Background(), unit)
	if err != nil || !got.Stopped() || got.Active() {
		t.Errorf("State = %q, %v; want a nil error and Stopped, not Active", got, err)
	}
	if res.ExitCode != 4 {
		t.Errorf("Result.ExitCode = %d, want 4", res.ExitCode)
	}
}

// TestStateRefusesBadUnit: a bad unit name is ErrNotStarted with no command run, and
// there is no state.
func TestStateRefusesBadUnit(t *testing.T) {
	for name, bad := range badUnits() {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, true, nil)
			got, res, err := r.client.State(context.Background(), bad)
			if got != "" {
				t.Errorf("State = %q, want none", got)
			}
			assertRefused(t, r, res, err)
		})
	}
}

// TestUnitStateActive: active and reloading are active; activating, deactivating and the
// stopped words are not.
func TestUnitStateActive(t *testing.T) {
	for state, want := range map[systemd.UnitState]bool{
		"active": true, "reloading": true, "activating": false, "deactivating": false,
		"inactive": false, "failed": false, "unknown": false, "": false,
	} {
		if got := state.Active(); got != want {
			t.Errorf("%q.Active() = %v, want %v", state, got, want)
		}
	}
}

// TestUnitStateStopped: inactive, failed and unknown confirm the unit is down; any other
// word, and an empty one, leave it possibly running.
func TestUnitStateStopped(t *testing.T) {
	for state, want := range map[systemd.UnitState]bool{
		"inactive": true, "failed": true, "unknown": true,
		"active": false, "reloading": false, "activating": false, "deactivating": false, "": false,
	} {
		if got := state.Stopped(); got != want {
			t.Errorf("%q.Stopped() = %v, want %v", state, got, want)
		}
	}
}
