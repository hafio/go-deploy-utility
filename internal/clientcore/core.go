// Package clientcore is the executor core every client of the module shares: it builds
// the command from the client's program, flags and environment, runs it on the
// runner.Runner of a runner.Setup, and hands back the one thing the method's stream
// class allows, a runner.Result and a classified runner.Error. It is internal, so no
// tool imports it and no client can drift from it.
//
// The five stream classes fix what a method does with the command's two streams:
//
//	Act     ACT  stdout and stderr both go to the writers; stderr is also kept for the error
//	Answer  ANS  stdout comes back as bytes and stderr goes to the writer
//	Probe   PRB  stdout is dropped and stderr goes to the writer
//	Stream  STR  both go to the writers and nothing is kept
//	Secret  SEC  stdout comes back as bytes and reaches nothing else; stderr is not kept
//
// Attach is the odd one out: an interactive session has no streams for the core to
// route, because the child gets the operator's own files, so it keeps nothing and
// returns the child's exit code with a nil error.
//
// The core decides nothing about the command (the client does) and never prints: it
// writes to the two writers it was given and to nothing else.
package clientcore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/internal/build"
	"github.com/hafio/go-deploy-utility/internal/terminal"
	"github.com/hafio/go-deploy-utility/runner"
)

// maxLine is the longest stderr line an Error's text shows, in characters.
const maxLine = 512

// Cmd is one command of a method: arguments after the client's program and flags, the
// stdin bytes and extra environment entries of this call, and how its failure is read.
type Cmd struct {
	// Args follow the client's program and flags.
	Args []string

	// Stdin, when non-nil, is fed to the command (an empty non-nil slice is fed too).
	Stdin []byte

	// Env holds KEY=VALUE entries added to the client's own for this call.
	Env []string

	// Rules map a failure to a kind, first match wins; none leaves a plain failure.
	Rules []Rule

	// Bounded says the method waits on a deadline, so a cancelled run is
	// runner.ErrTimedOut rather than a plain failure wrapping ctx.Err().
	Bounded bool

	// AnyExit is read by Answer only, for a command whose stdout is its answer whatever
	// its exit code is (systemctl is-active exits non-zero for every state but active).
	// When the command started and exited non-zero, Answer returns the stdout it collected
	// (nil if none) together with the classified *runner.Error, and the method decides.
	// A command that never started or was cancelled returns nil, runner.Echo is still
	// ErrUnanswered, and every other class ignores the field; Secret never returns bytes
	// on a failure.
	AnyExit bool

	// KeepStderr keeps the stderr tail even when the stderr writer is a live terminal,
	// so a rule can name a refusal there; stderr still reaches the writer, through a
	// pipe, which costs a terminal-aware program its colour and progress bars. The
	// three classes that keep stderr read it (Act, Answer, Probe); the others ignore it.
	KeepStderr bool
}

// seams are what a test replaces: the clock Result.Duration is measured with, the test
// of whether stderr is a live terminal, and the two things an attached session does to
// the process around the child (the console mode and the Ctrl-C catcher).
type seams struct {
	now            func() time.Time
	isTerm         func(*os.File) bool
	enableVT       func(*os.File) (bool, func())
	catchInterrupt func() func()
}

// Core runs one client's commands. A Core is a value; With returns a copy for one call
// and every copy shares the same State.
type Core struct {
	run     runner.Runner
	stdout  io.Writer
	stderr  io.Writer
	program string
	flags   []string
	env     []string
	shared  *State
	sm      seams
}

// New checks the Setup and the client's program and environment once, and returns the
// Core. The error is the plain check's, unwrapped and unmarked, so a tool decides what
// exit it earns. program is the bare name the runner resolves on PATH; flags go after
// it on every command; env is KEY=VALUE entries every command carries. A stderr writer
// is a live terminal when terminal.IsTerminal says so, so any redirect (a file, a pipe,
// /dev/null) keeps the stderr tail for Error.Stderr.
func New(s runner.Setup, program string, flags, env []string) (Core, error) {
	return newCore(s, program, flags, env, seams{
		now:            time.Now,
		isTerm:         terminal.IsTerminal,
		enableVT:       terminal.EnableVT,
		catchInterrupt: terminal.CatchInterrupt,
	})
}

func newCore(s runner.Setup, program string, flags, env []string, sm seams) (Core, error) {
	if err := s.Check(); err != nil {
		return Core{}, err
	}
	if err := (runner.Cmd{Argv: []string{program}, Env: env}).Check(); err != nil {
		return Core{}, err
	}
	return Core{
		run:     s.Runner,
		stdout:  s.Stdout,
		stderr:  s.Stderr,
		program: program,
		flags:   slices.Clone(flags),
		env:     slices.Clone(env),
		shared:  &State{},
		sm:      sm,
	}, nil
}

// With returns a copy of c that writes to stdout and stderr; nil discards a stream. The
// original is unchanged and the copy shares its State.
func (c Core) With(stdout, stderr io.Writer) Core {
	c.stdout, c.stderr = stdout, stderr
	return c
}

// WithFlags returns a copy of c whose commands carry flags after the ones it already
// has, and whose State is a new one: it shares nothing with c. It is how a client
// returns a new client pinned to a context it only learned by running a command.
func (c Core) WithFlags(flags ...string) Core {
	c.flags = slices.Concat(c.flags, flags)
	c.shared = &State{}
	return c
}

// Shared is the pointer a client hangs its cached state on.
func (c Core) Shared() *State { return c.shared }

// Act runs k and writes both streams to the writers; stderr is also kept, tail only,
// for Error.Stderr unless the writer is a terminal.
func (c Core) Act(ctx context.Context, op string, k Cmd) (runner.Result, error) {
	_, res, err := c.do(ctx, op, k, classAct)
	return res, err
}

// Answer runs k and returns what it wrote to stdout (nil when it wrote nothing, nil on
// failure unless k.AnyExit asks for the bytes of a command that exited non-zero);
// stderr goes to the writer. Under runner.Echo nothing runs, so there is no
// answer: the error is runner.ErrUnanswered, never an empty answer.
func (c Core) Answer(ctx context.Context, op string, k Cmd) ([]byte, runner.Result, error) {
	return c.do(ctx, op, k, classAnswer)
}

// Probe runs k for its exit status alone: stdout is dropped and stderr goes to the writer.
func (c Core) Probe(ctx context.Context, op string, k Cmd) (runner.Result, error) {
	_, res, err := c.do(ctx, op, k, classProbe)
	return res, err
}

// Stream runs k with both streams on the writers and keeps no copy of either, so a
// long stream costs no memory and Error.Stderr is empty.
func (c Core) Stream(ctx context.Context, op string, k Cmd) (runner.Result, error) {
	_, res, err := c.do(ctx, op, k, classStream)
	return res, err
}

// Secret runs k and returns what it wrote to stdout. The bytes live in a private buffer
// that is wiped when this returns; they reach no writer, Result or error, and stderr is
// not kept for Error.Stderr either.
func (c Core) Secret(ctx context.Context, op string, k Cmd) ([]byte, runner.Result, error) {
	return c.do(ctx, op, k, classSecret)
}

// Run is Act for arguments a tool supplies: they are checked first (CheckArgs) and
// nothing starts when one is refused.
func (c Core) Run(ctx context.Context, op string, k Cmd) (runner.Result, error) {
	if err := CheckArgs(op, k.Args); err != nil {
		return refusedResult(), err
	}
	return c.Act(ctx, op, k)
}

// Output is Answer for arguments a tool supplies, checked the same way as Run.
func (c Core) Output(ctx context.Context, op string, k Cmd) ([]byte, runner.Result, error) {
	if err := CheckArgs(op, k.Args); err != nil {
		return nil, refusedResult(), err
	}
	return c.Answer(ctx, op, k)
}

// CheckArgs refuses the arguments of a command a tool wrote: none at all, or one that
// holds a control character. Nothing else is refused, because an argument may carry
// spaces and braces (a format template, a JSONPath). The error is a *runner.Error of
// kind ErrNotStarted and never shows an argument.
func CheckArgs(op string, args []string) error {
	if len(args) == 0 {
		return notStarted(op, errors.New("no arguments; name the subcommand to run"))
	}
	for i, a := range args {
		if j := strings.IndexFunc(a, charset.IsControl); j >= 0 {
			r, _ := utf8.DecodeRuneInString(a[j:])
			return notStarted(op, fmt.Errorf("argument %d contains a control character (0x%02x) at offset %d",
				i, r, j))
		}
	}
	return nil
}

type class int

const (
	classAct class = iota
	classAnswer
	classProbe
	classStream
	classSecret
)

// command builds k's runner.Cmd from the client's program, flags and environment, and the
// Result that describes it before it runs: the argv, no stdin and no exit code yet.
func (c Core) command(k Cmd) (runner.Cmd, runner.Result) {
	cmd := runner.Cmd{Argv: slices.Concat([]string{c.program}, c.flags, k.Args), Env: slices.Concat(c.env, k.Env)}
	if k.Stdin != nil {
		cmd.Stdin = build.Stdin(k.Stdin)
	}
	return cmd, runner.Result{Argv: slices.Clone(cmd.Argv), Stdin: -1, ExitCode: -1}
}

// envKeys is the key of every KEY=VALUE entry, for a Result that names the environment
// and shows no value.
func envKeys(env []string) []string {
	var keys []string
	for _, e := range env {
		key, _, _ := strings.Cut(e, "=")
		keys = append(keys, key)
	}
	return keys
}

// do is the one place a command with streams runs (Attach runs a session). It returns
// stdout bytes for the two classes that keep them and nil for the rest.
func (c Core) do(ctx context.Context, op string, k Cmd, cl class) ([]byte, runner.Result, error) {
	cmd, res := c.command(k)
	if err := c.precheck(ctx, cmd); err != nil {
		return nil, res, notStarted(op, err)
	}
	if cmd.Stdin != nil {
		res.Stdin = len(cmd.Stdin)
	}
	res.EnvKeys = envKeys(cmd.Env)

	var (
		out     io.Writer
		answer  bytes.Buffer
		secret  secretBuf
		keep    tail
		keeping bool
	)
	errW := c.stderr
	switch cl {
	case classAct, classStream:
		out = c.stdout
	case classAnswer:
		out = &answer
	case classSecret:
		out = &secret
	}
	// stderr is also kept for Error.Stderr in the three classes that say why they
	// failed, unless it is a live terminal: capturing needs a pipe, and a pipe would
	// turn an engine's progress bars off. KeepStderr overrides that for a method whose
	// rules must read the refusal.
	if cl == classAct || cl == classAnswer || cl == classProbe {
		if f, isFile := c.stderr.(*os.File); k.KeepStderr || !isFile || !c.sm.isTerm(f) {
			keeping = true
			errW = &keep
			if c.stderr != nil {
				errW = io.MultiWriter(c.stderr, &keep)
			}
		}
	}

	start := c.sm.now()
	err := c.run.Run(ctx, cmd, out, errW)
	res.Duration = c.sm.now().Sub(start)

	if err != nil {
		secret.take() // wipes whatever a failed secret read had collected
		e := Classify(err, keep.String(), k.Rules...)
		e.Op = op
		if k.Bounded && cancelled(err) {
			e.Kind = runner.ErrTimedOut
		}
		if keeping && c.stderr == nil && e.Code > 0 {
			if line := lastLine(keep.String()); line != "" {
				e.Err = fmt.Errorf("%w: %s", err, line)
			}
		}
		res.ExitCode = e.Code
		if k.AnyExit && cl == classAnswer && e.Code > 0 && !cancelled(err) {
			return answer.Bytes(), res, e
		}
		return nil, res, e
	}
	res.ExitCode = 0
	switch cl {
	case classAnswer:
		if echoes(c.run) {
			return nil, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
				Err: errors.New("the runner only echoes commands, so there is no answer")}
		}
		return answer.Bytes(), res, nil
	case classSecret:
		return secret.take(), res, nil
	}
	return nil, res, nil
}

// maxUnwrap bounds the walk through wrapping Runners, so a wrapper whose Unwrap names
// itself cannot hang a call.
const maxUnwrap = 16

// echoes reports whether r only echoes commands: it is runner.Echo, or a wrapper around
// one that names the Runner it wraps through an Unwrap() runner.Runner method, as a
// tool's narrowing wrapper does.
func echoes(r runner.Runner) bool {
	for range maxUnwrap {
		switch v := r.(type) {
		case runner.Echo, *runner.Echo:
			return true
		case interface{ Unwrap() runner.Runner }:
			r = v.Unwrap()
		default:
			return false
		}
	}
	return false
}

// precheck refuses what must not start: a writer that is a typed-nil *os.File (checked
// here too, because a writer the core wraps would hide it from the runner), a command
// the runner would refuse (a malformed environment entry, which is never shown), and a
// context that is already done.
func (c Core) precheck(ctx context.Context, cmd runner.Cmd) error {
	if err := (runner.Setup{Runner: c.run, Stdout: c.stdout, Stderr: c.stderr}).Check(); err != nil {
		return err
	}
	if err := cmd.Check(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("not started: %w", err)
	}
	return nil
}

// notStarted is the error of a call that ran no command.
func notStarted(op string, cause error) *runner.Error {
	return &runner.Error{Op: op, Kind: runner.ErrNotStarted, Code: -1, Err: cause}
}

// refusedResult is the Result of a call that ran no command.
func refusedResult() runner.Result { return runner.Result{Stdin: -1, ExitCode: -1} }

// lastLine is the last non-empty line of a command's stderr, cleaned of control
// characters and cut at maxLine, for an error text that has no other way to say why.
func lastLine(stderr string) string {
	lines := strings.Split(runner.PrintableLines(stderr), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > maxLine {
			line = string(r[:maxLine]) + "..."
		}
		return line
	}
	return ""
}
