package podman

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Config is what a Client is built from.
type Config struct {
	// CLI is the podman program: empty means `podman`; otherwise one program, a bare name
	// resolved on PATH or an absolute path (Windows ones too), run directly. It does not
	// start with '-' and is no privilege-escalation wrapper. Notice words the case where
	// it is not `podman`.
	CLI string

	// Env holds KEY=VALUE entries every command carries, usually rootless.Session.Env().
	Env []string
}

// Client runs the podman commands one operation at a time, through the runner.Runner
// of the runner.Setup it was built from. The program is Config.CLI, or `podman` resolved on
// PATH; podman is local only. A Client is safe for concurrent use, and With
// returns a copy for one call that shares the cached podman version.
type Client struct {
	core clientcore.Core
	ver  *versionCache
}

// Check holds Config.CLI to the program rule (clientcore.CheckProgram): a
// *clientcore.ConfigError that never shows the value, or nil. It builds nothing.
func (c Config) Check() error { return clientcore.CheckProgram(c.CLI) }

// Notice is the sentence a tool prints when the program is not the standard one: "running
// <CLI> in place of podman", and "" for an empty CLI or `podman`.
func (c Config) Notice() string { return clientcore.Notice(c.CLI, "podman") }

// New builds a Client. The error is Config.Check's, or the plain check's: a Setup with no
// Runner or a typed-nil writer, or an Env entry that is not KEY=VALUE (the entry is not
// shown).
func New(s runner.Setup, c Config) (*Client, error) {
	if err := c.Check(); err != nil {
		return nil, err
	}
	cli := c.CLI
	if cli == "" {
		cli = "podman"
	}
	core, err := clientcore.New(s, cli, nil, c.Env)
	if err != nil {
		return nil, err
	}
	return &Client{core: core, ver: &versionCache{}}, nil
}

// With returns a copy of c that writes to stdout and stderr; nil discards a stream. The
// original is unchanged and the copy shares its cached version.
func (c *Client) With(stdout, stderr io.Writer) *Client {
	return &Client{core: c.core.With(stdout, stderr), ver: c.ver}
}

// RunOptions are the extras of Run and Output.
type RunOptions struct {
	// Stdin, when non-nil, is fed to the command.
	Stdin []byte
}

// Run is `podman <args...>` for arguments a tool supplies, with both streams on the
// writers. The arguments are checked first (none, or a control character, is refused)
// and nothing starts when one is refused.
func (c *Client) Run(ctx context.Context, args []string, o RunOptions) (runner.Result, error) {
	return c.core.Run(ctx, "podman (Run)", clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// Output is Run for a command whose stdout the caller wants back; stderr goes to the
// writer. The arguments are checked the same way.
func (c *Client) Output(ctx context.Context, args []string, o RunOptions) ([]byte, runner.Result, error) {
	return c.core.Output(ctx, "podman (Output)", clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// Unshare is `podman unshare <argv...>`: argv runs in the user namespace rootless
// podman maps, as the tool uses it to test whether a bind source is writable there.
// The arguments are checked first (none, or a control character, is refused). A
// non-zero exit is a plain failure carrying its code, and Result.ExitCode has it too.
func (c *Client) Unshare(ctx context.Context, argv ...string) (runner.Result, error) {
	const op = "podman unshare"
	if err := clientcore.CheckArgs(op, argv); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: append([]string{"unshare"}, argv...)})
}

// notRun is the Result of a call that ran no command: no stdin and no exit code.
func notRun() runner.Result { return runner.Result{Stdin: -1, ExitCode: -1} }

// refused is the Result and error of a call that ran no command: kind ErrNotStarted,
// code -1, the cause saying which rule refused the argument and never showing it.
func refused(op string, cause error) (runner.Result, error) {
	return notRun(), notStarted(op, cause)
}

func notStarted(op string, cause error) *runner.Error {
	return &runner.Error{Op: op, Kind: runner.ErrNotStarted, Code: -1, Err: cause}
}

// checkName holds a secret name to the store-name rule before anything runs, as a
// refusal that never shows the name.
func checkName(op, name string) error {
	if f := workload.CheckSecretName(workload.SinkQuadlet, name); f != nil {
		return notStarted(op, f)
	}
	return nil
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
// core's error, so a cancel is never blamed on podman.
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
