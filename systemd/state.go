package systemd

import (
	"context"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// UnitState is the state word `systemctl is-active` printed, trimmed: "active",
// "reloading", "inactive", "failed", "activating" and the rest. It is never empty.
type UnitState string

// Active reports whether the state is one `systemctl is-active` exits 0 for: active, or
// reloading. Deploy restarts such a unit to load a changed one and starts any other.
func (s UnitState) Active() bool { return s == "active" || s == "reloading" }

// Stopped reports whether the state confirms the unit is not running: inactive, failed
// or unknown (older systemd says unknown for a unit it does not have). Any other word
// leaves it possibly running, so a teardown that must know refuses rather than guessing.
// An empty answer is never a state (State returns runner.ErrUnanswered for it).
func (s UnitState) Stopped() bool { return s == "inactive" || s == "failed" || s == "unknown" }

// State asks for unit's state. `systemctl is-active` exits non-zero for every state but an
// active one, so State reads what it printed on stdout and ignores the exit code: a
// printed word is the UnitState with a nil error, whatever the code, and Result.ExitCode
// carries the code either way. Nothing printed means the probe failed and says nothing
// about the unit, so the error is runner.ErrUnanswered, keeping the exit code, the stderr
// and the cause, and the state is empty.
func (c *Client) State(ctx context.Context, unit string) (UnitState, runner.Result, error) {
	const op = "systemctl is-active"
	if err := ValidUnit(unit); err != nil {
		res, e := refused(op, err)
		return "", res, e
	}
	out, res, err := c.mgr.Answer(ctx, op, clientcore.Cmd{Args: []string{"is-active", unit}, AnyExit: true})
	if s := strings.TrimSpace(string(out)); s != "" {
		return UnitState(s), res, nil
	}
	return "", res, answerless(op, err, "systemctl printed no state word",
		"is-active prints one for every unit it can ask about, so the manager was not reached; check that "+
			"systemd is running and, for a user manager, that XDG_RUNTIME_DIR and DBUS_SESSION_BUS_ADDRESS are set")
}
