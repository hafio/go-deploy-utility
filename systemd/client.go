package systemd

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Config is what a Client is built from.
type Config struct {
	// User selects the per-user manager (`systemctl --user`), which a rootless
	// deployment uses; the system manager is used otherwise.
	User bool

	// Env holds KEY=VALUE entries every command carries, usually rootless.Session.Env().
	Env []string
}

// Client runs the systemctl and loginctl commands one operation at a time, through the
// runner.Runner of the runner.Setup it was built from. It holds three cores, one per
// program and manager: systemctl for the configured manager, systemctl for the system
// manager (ShowOptions.System), and loginctl. It caches nothing.
type Client struct {
	mgr   clientcore.Core
	sys   clientcore.Core
	login clientcore.Core
}

// New builds a Client. The error is the plain check's: a Setup with no Runner or a
// typed-nil writer, or an Env entry that is not KEY=VALUE (the entry is not shown).
func New(s runner.Setup, c Config) (*Client, error) {
	var mgrFlags []string
	if c.User {
		mgrFlags = []string{"--user"}
	}
	cl := &Client{}
	for _, p := range []struct {
		program string
		flags   []string
		core    *clientcore.Core
	}{
		{"systemctl", mgrFlags, &cl.mgr},
		{"systemctl", nil, &cl.sys},
		{"loginctl", nil, &cl.login},
	} {
		core, err := clientcore.New(s, p.program, p.flags, c.Env)
		if err != nil {
			return nil, err
		}
		*p.core = core
	}
	return cl, nil
}

// With returns a copy of c that writes to stdout and stderr; nil discards a stream. The
// original is unchanged.
func (c *Client) With(stdout, stderr io.Writer) *Client {
	return &Client{mgr: c.mgr.With(stdout, stderr), sys: c.sys.With(stdout, stderr),
		login: c.login.With(stdout, stderr)}
}

// DaemonReload makes the manager reread its units, which runs podman's quadlet generator
// over a unit just written or removed.
func (c *Client) DaemonReload(ctx context.Context) (runner.Result, error) {
	return c.mgr.Act(ctx, "systemctl daemon-reload", clientcore.Cmd{Args: []string{"daemon-reload"}})
}

// Start starts unit. On a unit that is already active it does nothing, so a changed unit
// needs Restart.
func (c *Client) Start(ctx context.Context, unit string) (runner.Result, error) {
	return c.unitVerb(ctx, "start", unit)
}

// Stop stops unit.
func (c *Client) Stop(ctx context.Context, unit string) (runner.Result, error) {
	return c.unitVerb(ctx, "stop", unit)
}

// Restart restarts unit, or starts it if it is not running.
func (c *Client) Restart(ctx context.Context, unit string) (runner.Result, error) {
	return c.unitVerb(ctx, "restart", unit)
}

func (c *Client) unitVerb(ctx context.Context, verb, unit string) (runner.Result, error) {
	op := "systemctl " + verb
	if err := ValidUnit(unit); err != nil {
		return refused(op, err)
	}
	return c.mgr.Act(ctx, op, clientcore.Cmd{Args: []string{verb, unit}})
}

// RunOptions are the extras of Run and Output.
type RunOptions struct {
	// Stdin, when non-nil, is fed to the command.
	Stdin []byte
}

// Run is `systemctl [--user] <args...>` for arguments a tool supplies, with both streams
// on the writers. The arguments are checked first (none, or a control character, is
// refused) and nothing starts when one is refused.
func (c *Client) Run(ctx context.Context, args []string, o RunOptions) (runner.Result, error) {
	return c.mgr.Run(ctx, "systemctl run", clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// Output is Run for a command whose stdout the caller wants back; stderr goes to the
// writer. The arguments are checked the same way.
func (c *Client) Output(ctx context.Context, args []string, o RunOptions) ([]byte, runner.Result, error) {
	return c.mgr.Output(ctx, "systemctl output", clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// refused is the Result and error of a call that ran no command: kind ErrNotStarted,
// code -1, the cause saying which rule refused the argument and never showing it.
func refused(op string, cause error) (runner.Result, error) {
	return runner.Result{Stdin: -1, ExitCode: -1}, notStarted(op, cause)
}

func notStarted(op string, cause error) *runner.Error {
	return &runner.Error{Op: op, Kind: runner.ErrNotStarted, Code: -1, Err: cause}
}

// unanswered is the error of a command that gave nothing to answer with. It keeps the
// exit code and the stderr of the failure e it follows (nil when the command succeeded
// and printed nothing) and its cause, then says what to do next.
func unanswered(op string, e *runner.Error, what, hint string) *runner.Error {
	u := &runner.Error{Op: op, Kind: runner.ErrUnanswered}
	if e == nil {
		u.Err = errors.New(what + "; " + hint)
		return u
	}
	u.Code, u.Stderr = e.Code, e.Stderr
	u.Err = fmt.Errorf("%s: %w; %s", what, e.Err, hint)
	return u
}

// answerless turns what a read that has no answer returned into its error: a command
// that ran (a plain failure, or a success that printed nothing) is unanswered; a command
// that never started, that the runner only echoed, or that was cancelled keeps the
// core's error, so a cancel is never blamed on the manager or logind.
func answerless(op string, err error, what, hint string) error {
	if err == nil {
		return unanswered(op, nil, what, hint)
	}
	var e *runner.Error
	if errors.As(err, &e) && e.Kind == nil && !cancelled(err) {
		return unanswered(op, e, what, hint)
	}
	return err
}

// cancelled reports whether err says the context ended while the command ran.
func cancelled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
