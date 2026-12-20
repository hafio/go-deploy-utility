package containercli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// The compose words of Config.Compose, and the two programs they run.
const (
	composePlugin     = "plugin"
	composeStandalone = "standalone"
	standaloneProgram = "docker-compose"
)

// Config is what a Client is built from.
type Config struct {
	// Engine is Docker or Podman.
	Engine Engine

	// CLI is the engine's program, on Docker and on Podman: empty means the engine's own
	// (`docker`, `podman`); otherwise one program, a bare name resolved on PATH or an
	// absolute path (Windows ones too), run directly. It does not start with '-' and is
	// no privilege-escalation wrapper. Notice words the case where it is not the standard
	// program. The compose plugin runs `<CLI> compose`.
	CLI string

	// Compose is how Docker runs compose: `plugin` (`<cli> compose`, the default) or
	// `standalone` (the `docker-compose` binary, whatever CLI is). Podman takes none,
	// since its deployments are quadlet units.
	Compose string

	// Context is the docker context every engine command runs against, written
	// `--context=<name>` after the program. It holds no control character and does not
	// start with `-`. Podman takes none, and standalone compose cannot honour one.
	Context string

	// Rootless says the engine runs without root, which picks engineHint's wording.
	Rootless bool

	// Env holds KEY=VALUE entries every command carries.
	Env []string
}

// Client runs the docker and podman commands one operation at a time, through the
// runner.Runner of the runner.Setup it was built from. The engine program is Config.CLI,
// or `docker` or `podman` resolved on PATH; standalone compose is `docker-compose`. A Client is safe for concurrent use and caches nothing; With
// returns a copy for one call.
type Client struct {
	engine   Engine
	rootless bool

	// dockerContext is Config.Context, which Endpoint names when it asks which engine
	// the context points at.
	dockerContext string

	// program is the engine program as an Op and a hint name it (docker, podman, or the
	// base name of Config.CLI), and composeProgram the compose command as an Op spells it
	// (`docker compose` or `docker-compose`; empty on podman).
	program        string
	composeProgram string

	core    clientcore.Core
	compose clientcore.Core
}

// Check holds the Config fields to the rules New holds: the engine, and per engine the
// CLI, Compose and Context words. A refusal of one field is a *clientcore.ConfigError;
// the Podman one names two fields and is plain. No error shows a value (a program, a
// context). It builds nothing and runs nothing.
func (c Config) Check() error {
	switch c.Engine {
	case Docker:
		if err := clientcore.CheckProgram(c.CLI); err != nil {
			return err
		}
		if c.Compose != "" && c.Compose != composePlugin && c.Compose != composeStandalone {
			return &clientcore.ConfigError{Field: "Compose", Rule: "must be empty, plugin or standalone"}
		}
		if c.Context != "" {
			if c.Compose == composeStandalone {
				return &clientcore.ConfigError{Field: "Context", Rule: "cannot be used with standalone compose, which has no " +
					"context flag; use the compose plugin or leave the context out"}
			}
			return checkContext(c.Context)
		}
	case Podman:
		if err := clientcore.CheckProgram(c.CLI); err != nil {
			return err
		}
		if c.Compose != "" || c.Context != "" {
			return errors.New("Config.Compose and Config.Context are Docker words and would be " +
				"ignored for Podman; leave them empty")
		}
	default:
		return &clientcore.ConfigError{Field: "Engine", Rule: "must be docker or podman"}
	}
	return nil
}

// Notice is the sentence a tool prints when the engine program is not the standard one:
// "running <CLI> in place of <engine>", and "" for an empty CLI or the engine's own name.
func (c Config) Notice() string { return clientcore.Notice(c.CLI, string(c.Engine)) }

// New builds a Client. The error is Config.Check's, or the plain check's of the Setup or
// the Env. Podman takes no Compose or Context, since they would be ignored without a
// word.
func New(s runner.Setup, c Config) (*Client, error) {
	if err := c.Check(); err != nil {
		return nil, err
	}
	var flags []string
	cli := c.CLI
	if cli == "" {
		cli = string(c.Engine)
	}
	cl := &Client{engine: c.Engine, rootless: c.Rootless, program: clientcore.ProgramName(cli)}
	if c.Engine == Docker && c.Context != "" {
		flags = []string{"--context=" + c.Context}
		cl.dockerContext = c.Context
	}
	core, err := clientcore.New(s, cli, flags, c.Env)
	if err != nil {
		return nil, err
	}
	cl.core = core
	if c.Engine == Docker {
		cl.composeProgram = cl.program + " compose"
		if c.Compose == composeStandalone {
			cl.composeProgram = standaloneProgram
			cl.compose, err = clientcore.New(s, standaloneProgram, nil, c.Env)
		} else {
			cl.compose, err = clientcore.New(s, cli, append(flags, "compose"), c.Env)
		}
		if err != nil {
			return nil, err
		}
	}
	return cl, nil
}

// checkContext holds a context name to the rule that keeps it one flag: no control
// character, and no leading '-'. The error never shows the name.
func checkContext(name string) error {
	if i := strings.IndexFunc(name, charset.IsControl); i >= 0 {
		return &clientcore.ConfigError{Field: "Context",
			Rule: fmt.Sprintf("contains a control character at offset %d (the value is not shown)", i)}
	}
	if strings.HasPrefix(name, "-") {
		return &clientcore.ConfigError{Field: "Context", Rule: "starts with '-', which the engine would read as a flag " +
			"(the value is not shown)"}
	}
	return nil
}

// With returns a copy of c that writes to stdout and stderr, through both of its cores;
// nil discards a stream. The original is unchanged.
func (c *Client) With(stdout, stderr io.Writer) *Client {
	cp := *c
	cp.core = c.core.With(stdout, stderr)
	cp.compose = c.compose.With(stdout, stderr)
	return &cp
}

// op is the Op of an engine method, such as "docker info".
func (c *Client) op(verb string) string { return c.program + " " + verb }

// composeCore is the core that runs compose, and the Op of the method that names verb
// (`docker compose up`, `docker-compose up`): for the plugin it is the engine core with
// `compose` as its first argument, for the standalone binary a core of its own with
// no flags and the same environment. On Podman there is no compose, so the error is
// ErrUnsupported before anything runs; a method returns it with notRun().
func (c *Client) composeCore(verb string) (clientcore.Core, string, error) {
	if c.engine != Docker {
		return clientcore.Core{}, "", &runner.Error{Op: c.program + " compose " + verb,
			Kind: runner.ErrUnsupported, Code: -1,
			Err: errors.New("compose is a Docker command: Podman deployments run as quadlet units, " +
				"so there is no compose to run")}
	}
	return c.compose, c.composeProgram + " " + verb, nil
}

// RunOptions are the extras of Run and Output.
type RunOptions struct {
	// Stdin, when non-nil, is fed to the command.
	Stdin []byte
}

// Run is `<engine> <args...>` for arguments a tool supplies, with both streams on the
// writers. The arguments are checked first (none, or a control character, is refused)
// and nothing starts when one is refused.
func (c *Client) Run(ctx context.Context, args []string, o RunOptions) (runner.Result, error) {
	return c.core.Run(ctx, c.op("(Run)"), clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// Output is Run for a command whose stdout the caller wants back; stderr goes to the
// writer. The arguments are checked the same way.
func (c *Client) Output(ctx context.Context, args []string, o RunOptions) ([]byte, runner.Result, error) {
	return c.core.Output(ctx, c.op("(Output)"), clientcore.Cmd{Args: args, Stdin: o.Stdin})
}

// Info is `<engine> info`, the preflight that runs before any other engine command. A
// command that ran and failed is runner.ErrUnanswered: "cannot talk to the <Title>
// engine: <cause>; <hint>", the hint being engineHint's, and it keeps the exit code and
// the stderr. A command that never started, or was cancelled, keeps the core's error.
func (c *Client) Info(ctx context.Context) (runner.Result, error) {
	op := c.op("info")
	res, err := c.core.Probe(ctx, op, clientcore.Cmd{Args: []string{"info"}})
	if err == nil {
		return res, nil
	}
	return res, answerless(op, err, "cannot talk to the "+c.engine.Title()+" engine",
		engineHint(c.engine, c.rootless))
}

// ComposeVersion is `<compose> version`, the probe that says whether compose can run
// here. A command that ran and failed is runner.ErrUnsupported: "the compose command
// did not answer (<argv> failed): <cause>; install the docker compose plugin, or use
// the standalone docker-compose binary", with no config key named (a tool adds its
// own). A standalone binary that is not on PATH never started, so it is
// runner.ErrNotStarted, as is a cancelled run's core error. On Podman it is
// runner.ErrUnsupported before anything runs.
func (c *Client) ComposeVersion(ctx context.Context) (runner.Result, error) {
	core, op, err := c.composeCore("version")
	if err != nil {
		return notRun(), err
	}
	res, err := core.Probe(ctx, op, clientcore.Cmd{Args: []string{"version"}})
	if e := ranAndFailed(err); e != nil {
		return res, failedAs(runner.ErrUnsupported, op, e,
			fmt.Sprintf("the compose command did not answer (%s failed)", strings.Join(res.Argv, " ")),
			"install the docker compose plugin, or use the standalone docker-compose binary")
	}
	return res, err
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

// checkContainerName holds a container name to the engine grammar (ValidName) before
// anything runs, as a refusal that never shows the name. Every method that takes the
// name of a container calls it first.
func checkContainerName(op, name string) error {
	if !ValidName(name) {
		return notStarted(op, errors.New("a container name must be letters, digits, '_', '.' and '-', "+
			"starting with a letter or digit (the value is not shown)"))
	}
	return nil
}

// CheckName checks the name of a container a tool creates: a DNS label of at most 63
// characters, which is workload.CheckName's rule. The error does not echo the name.
func CheckName(name string) error {
	if f := workload.CheckName(name); f != nil {
		return f
	}
	return nil
}

// ranAndFailed is err as the *runner.Error of a command that ran and failed plainly, or
// nil when err is nil, no command ran (a kind is set), or the context ended while it ran.
func ranAndFailed(err error) *runner.Error {
	var e *runner.Error
	if errors.As(err, &e) && e.Kind == nil && !cancelled(err) {
		return e
	}
	return nil
}

// failedAs is the error of a command that gave nothing to answer with, of the given kind.
// It keeps the exit code and the stderr of the failure e it follows (nil when the command
// succeeded and printed nothing) and its cause, then says what to do next.
func failedAs(kind error, op string, e *runner.Error, what, hint string) *runner.Error {
	u := &runner.Error{Op: op, Kind: kind}
	if e == nil {
		u.Err = errors.New(what + "; " + hint)
		return u
	}
	u.Code, u.Stderr = e.Code, e.Stderr
	u.Err = fmt.Errorf("%s: %w; %s", what, e.Err, hint)
	return u
}

// unanswered is failedAs with kind runner.ErrUnanswered.
func unanswered(op string, e *runner.Error, what, hint string) *runner.Error {
	return failedAs(runner.ErrUnanswered, op, e, what, hint)
}

// answerless turns what a read that has no answer returned into its error: a command
// that ran (a plain failure) is unanswered; a command that never started, that the
// runner only echoed, or that was cancelled keeps the core's error, so a cancel is
// never blamed on the engine. A nil err is a command that succeeded and printed
// nothing, which is unanswered too.
func answerless(op string, err error, what, hint string) error {
	if err == nil {
		return unanswered(op, nil, what, hint)
	}
	if e := ranAndFailed(err); e != nil {
		return unanswered(op, e, what, hint)
	}
	return err
}

// ended is the error of a read whose printed answer, not its exit code, decided the
// result: the given kind with msg as the cause, keeping the code and the stderr of the
// failure e that ended the read (nil when the command exited 0).
func ended(op string, kind, e error, msg string) *runner.Error {
	p := &runner.Error{Op: op, Kind: kind, Err: errors.New(msg)}
	var re *runner.Error
	if errors.As(e, &re) {
		p.Code, p.Stderr = re.Code, re.Stderr
		p.Err = fmt.Errorf("%s: %w", msg, re.Err)
	}
	return p
}

// cancelled reports whether err says the context ended while the command ran.
func cancelled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
