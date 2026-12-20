// Package runnertest is the recording fake both tools test against instead of starting
// processes. A Fake implements runner.Runner: it records every call, answers each from
// its Script, and writes the scripted output to whatever writers the caller passed, so
// runner.Output and every capture helper over Run work against it unchanged.
//
// Scripts match by position (Seq, for tests that know the call order) or by argv content
// (FailOn and Match, or any function of the Call, for tests that know only which command
// matters). A Recorder is the pair of writers a test hands to Fake.Setup and reads back.
//
// A Fake applies the same checks as runner.Exec first. A refused call is neither recorded
// nor passed to the Script, so a builder bug fails a tool test the way it would fail in
// production.
package runnertest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/runner"
)

// Call is one recorded call. Argv, Stdin and Env are copies, so a caller that reuses its
// slices cannot rewrite the record.
type Call struct {
	Argv  []string
	Stdin []byte // nil when the Cmd had none
	Env   []string

	// Stdout and Stderr are the writers passed to Run, so a test can tell a streamed
	// call (os.Stdout) from a captured one. Both are nil for Attach.
	Stdout, Stderr io.Writer

	// Attach is true for a call made through Attach.
	Attach bool

	// streamed is set by Fake.Run when the stdout it was handed was the process's os.Stdout
	// at that moment. It is kept on the record, so it holds after a test swaps os.Stdout.
	streamed bool
}

// Has reports whether any argv token contains sub, so "rm" is found in "--format". Use
// HasToken to match a whole token.
func (c Call) Has(sub string) bool {
	for _, a := range c.Argv {
		if strings.Contains(a, sub) {
			return true
		}
	}
	return false
}

// HasToken reports whether some argv element equals token.
func (c Call) HasToken(token string) bool {
	return slices.Contains(c.Argv, token)
}

// HasTokens reports whether tokens appear as whole argv elements in the given order, not
// necessarily next to each other. No tokens is true.
func (c Call) HasTokens(tokens ...string) bool {
	i := 0
	for _, a := range c.Argv {
		if i < len(tokens) && a == tokens[i] {
			i++
		}
	}
	return i == len(tokens)
}

// Streamed reports whether the call's stdout was the process's os.Stdout when a Fake
// recorded the call, as a call that streams has it. It is fixed at that moment, so it holds
// after a test swaps os.Stdout back. A captured call, an attached one and a Call built by
// hand (not recorded by a Fake) report false. It is the test ByKind uses.
func (c Call) Streamed() bool { return c.streamed }

// Name is the program, Argv[0], or "" for a call with no argv.
func (c Call) Name() string {
	if len(c.Argv) == 0 {
		return ""
	}
	return c.Argv[0]
}

// Args is the arguments, Argv[1:], or nil for a call with fewer than two tokens.
func (c Call) Args() []string {
	if len(c.Argv) < 2 {
		return nil
	}
	return c.Argv[1:]
}

// Captured reports whether the call was a Run that was neither streamed nor attached: its
// stdout went to a writer that is not the process's os.Stdout.
func (c Call) Captured() bool { return !c.Attach && !c.streamed }

// Kind names how the call ran, for a failure message and for Fake.Dump: "captured",
// "streamed" or "attached", followed by "+stdin" when the call carried stdin (a non-nil
// Stdin, empty included) and then "+env" when it carried environment entries, so
// "captured+stdin", "streamed+env" and "streamed+stdin+env" are all words it can give. The
// stdin and env themselves are never part of it.
func (c Call) Kind() string {
	kind := "captured"
	switch {
	case c.Attach:
		kind = "attached"
	case c.streamed:
		kind = "streamed"
	}
	if c.Stdin != nil {
		kind += "+stdin"
	}
	if len(c.Env) > 0 {
		kind += "+env"
	}
	return kind
}

// HasPrefix reports whether the argv starts with the given tokens, each a whole token. No
// tokens is true.
func (c Call) HasPrefix(argv ...string) bool {
	return len(c.Argv) >= len(argv) && slices.Equal(c.Argv[:len(argv)], argv)
}

// String renders the argv for a failure message, quoted as Echo prints it.
func (c Call) String() string {
	if len(c.Argv) == 0 {
		return ""
	}
	return runner.DisplayQuote(c.Argv[0], c.Argv[1:]...)
}

func (c Call) clone() Call {
	c.Argv = cloneStrings(c.Argv)
	c.Env = cloneStrings(c.Env)
	if c.Stdin != nil {
		c.Stdin = append([]byte{}, c.Stdin...)
	}
	return c
}

func cloneStrings(s []string) []string {
	if s == nil {
		return nil
	}
	return append([]string{}, s...)
}

// Reply is a Script's answer to one call.
type Reply struct {
	// Stdout and Stderr are written to the caller's writers (Run only).
	Stdout, Stderr string

	// Err is returned as the call's error.
	Err error

	// Code is the exit code Attach returns. Run returns a non-zero Code, when Err is
	// nil, as an exitcode.Exited error, which carries the code in ExitCode() the way
	// a real *exec.ExitError does, so a test needs no helper process to get one. A
	// non-nil Err wins.
	Code int
}

// Script answers call n (zero-based, in arrival order) with a Reply. A function literal
// of this shape assigns to a Script without a conversion.
type Script func(n int, c Call) Reply

// Fake is a recording runner.Runner. The zero value answers every call with the zero
// Reply. A Fake is safe for concurrent use; use it by pointer.
type Fake struct {
	// Script answers call n (zero-based, in arrival order). nil answers every call
	// with the zero Reply. It runs outside the Fake's lock, so it may call Calls.
	Script Script

	// ContextScript, when non-nil, answers Run in place of Script and is handed the
	// context of the call, so a script can wait for a cancel. It runs outside the lock
	// like Script. Attach has no context, so it never calls ContextScript and keeps
	// using Script.
	ContextScript func(ctx context.Context, n int, c Call) Reply

	// NoAttach, when set, makes every Attach record the call and fail with an error that
	// names the command, without asking Script and before the files are checked, so an
	// interactive call a test did not expect cannot pass quietly.
	NoAttach bool

	mu    sync.Mutex
	calls []Call
}

// record stores c and returns its index.
func (f *Fake) record(c Call) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, c.clone())
	return len(f.calls) - 1
}

func (f *Fake) reply(n int, c Call) Reply {
	if f.Script == nil {
		return Reply{}
	}
	return f.Script(n, c.clone())
}

// Run implements runner.Runner. A done ctx is refused as runner.Exec refuses it: the call
// is not recorded.
func (f *Fake) Run(ctx context.Context, c runner.Cmd, stdout, stderr io.Writer) error {
	if err := runner.CheckRun(c, stdout, stderr); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: not started: %w", c.Argv[0], err)
	}
	call := Call{Argv: c.Argv, Stdin: c.Stdin, Env: c.Env, Stdout: stdout, Stderr: stderr,
		streamed: stdout == io.Writer(os.Stdout)}
	n := f.record(call)
	var r Reply
	if f.ContextScript != nil {
		r = f.ContextScript(ctx, n, call.clone())
	} else {
		r = f.reply(n, call)
	}
	if r.Stdout != "" && stdout != nil {
		_, _ = io.WriteString(stdout, r.Stdout)
	}
	if r.Stderr != "" && stderr != nil {
		_, _ = io.WriteString(stderr, r.Stderr)
	}
	if r.Err == nil {
		return exitcode.Exited(c.Argv[0], r.Code)
	}
	return r.Err
}

// Attach implements runner.Runner. The files are not touched. With NoAttach set the call
// is recorded and refused before any check or Script.
func (f *Fake) Attach(c runner.Cmd, stdin, stdout, stderr *os.File) (int, error) {
	if f.NoAttach {
		call := Call{Argv: c.Argv, Env: c.Env, Attach: true}
		f.record(call)
		return 0, fmt.Errorf("runnertest: unexpected Attach: %s", call)
	}
	if err := runner.CheckAttach(c, stdin, stdout, stderr); err != nil {
		return 0, err
	}
	call := Call{Argv: c.Argv, Env: c.Env, Attach: true}
	r := f.reply(f.record(call), call)
	return r.Code, r.Err
}

// Setup returns a runner.Setup that runs on f and writes to the two given writers, which
// are passed through as they are (nil discards a stream). It is how a test builds the
// first argument of a client's New.
func (f *Fake) Setup(stdout, stderr io.Writer) runner.Setup {
	return runner.Setup{Runner: f, Stdout: stdout, Stderr: stderr}
}

// Calls returns a copy of every recorded call, in arrival order.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Call, len(f.calls))
	for i, c := range f.calls {
		out[i] = c.clone()
	}
	return out
}

// Last returns a copy of the last recorded call, or the zero Call when there is none.
func (f *Fake) Last() Call {
	calls := f.Calls()
	if len(calls) == 0 {
		return Call{}
	}
	return calls[len(calls)-1]
}

// Dump renders every recorded call for a failure message: one line per call, ending in a
// newline, as "N. <kind> <argv>", with N counted from 0 as the Script's n and the index
// into Calls are, the kind from Call.Kind and the argv quoted as Call.String quotes it.
// Stdin is never shown, since it may hold a secret, and neither is the environment. No
// calls give "".
func (f *Fake) Dump() string {
	var b strings.Builder
	for i, c := range f.Calls() {
		fmt.Fprintf(&b, "%d. %s %s\n", i, c.Kind(), c)
	}
	return b.String()
}

// CallsWith returns a copy of every recorded call that holds tokens by the rule of
// Call.HasTokens (whole tokens, in the given order), in arrival order.
func (f *Fake) CallsWith(tokens ...string) []Call {
	var out []Call
	for _, c := range f.Calls() {
		if c.HasTokens(tokens...) {
			out = append(out, c)
		}
	}
	return out
}

// Seq answers call n with replies[n], and every call past the end with the zero Reply.
func Seq(replies ...Reply) Script {
	replies = append([]Reply{}, replies...)
	return func(n int, _ Call) Reply {
		if n < len(replies) {
			return replies[n]
		}
		return Reply{}
	}
}

// SeqThen answers call n with replies[n], and every call past the end with rest, handed
// the same n and the call. With a nil rest a call past the end gets the zero Reply. The
// replies are copied. It is how a test queues the answers it cares about ahead of the
// default answers of the clients' test packages.
func SeqThen(rest Script, replies ...Reply) Script {
	replies = append([]Reply{}, replies...)
	return func(n int, c Call) Reply {
		if n < len(replies) {
			return replies[n]
		}
		if rest == nil {
			return Reply{}
		}
		return rest(n, c)
	}
}

// ByKind sends an attached call to attached, a streamed call (Call.Streamed) to streamed,
// and every other call to captured. Each script counts its own calls from zero, so a test
// queues the answers of each kind apart from the others. A nil script answers the zero
// Reply. It is safe for concurrent calls.
func ByKind(captured, streamed, attached Script) Script {
	var (
		mu     sync.Mutex
		counts [3]int
	)
	return func(_ int, c Call) Reply {
		kind, s := 0, captured
		switch {
		case c.Attach:
			kind, s = 2, attached
		case c.Streamed():
			kind, s = 1, streamed
		}
		mu.Lock()
		n := counts[kind]
		counts[kind]++
		mu.Unlock()
		if s == nil {
			return Reply{}
		}
		return s(n, c)
	}
}

// FailOn answers a call whose argv has a token equal to token with err, and every other
// call with the zero Reply. It matches a whole token, so "rm" does not match "--format".
func FailOn(token string, err error) Script {
	return func(_ int, c Call) Reply {
		if c.HasToken(token) {
			return Reply{Err: err}
		}
		return Reply{}
	}
}

// SameCalls reports whether a and b hold the same calls in the same order, comparing each
// call's Argv, Stdin and Env. The writers and the Attach and streamed marks are not
// compared, and a nil and an empty slice are the same.
func SameCalls(a, b []Call) bool {
	return slices.EqualFunc(a, b, func(x, y Call) bool {
		return slices.Equal(x.Argv, y.Argv) && slices.Equal(x.Stdin, y.Stdin) && slices.Equal(x.Env, y.Env)
	})
}

// exitError is a command that ran and failed: it carries the test's message and a status,
// through the ExitCode method a real *exec.ExitError and exitcode.Exited have too, which is
// what the clients read to tell a command that ran and failed from one that never started.
type exitError struct {
	msg   string
	code  int
	cause error // nil for Exit; AsExit sets it, so errors.Is and errors.As reach the cause
}

func (e exitError) Error() string { return e.msg }

// Unwrap is the cause AsExit kept, nil for an error made by Exit.
func (e exitError) Unwrap() error { return e.cause }

// ExitCode is the method the clients read the status through.
func (e exitError) ExitCode() int { return e.code }

// Exit returns an error with the test's own message that carries the exit status code, as
// a command that ran and failed does. A code below 1 is read by the clients as 1. It wraps
// nothing; AsExit is the one that keeps a cause.
func Exit(msg string, code int) error { return exitError{msg: msg, code: code} }

// AsExit makes err a command's failure: nil stays nil, an error that already carries an
// exit status (an ExitCode method anywhere in its chain) is returned as it is, and any
// other becomes an exit status 1 with its text that wraps it, so errors.Is and errors.As
// still reach the cause.
func AsExit(err error) error {
	if err == nil {
		return nil
	}
	var st interface{ ExitCode() int }
	if errors.As(err, &st) {
		return err
	}
	return exitError{msg: err.Error(), code: 1, cause: err}
}

// Fail is the Reply of a command that failed and said why, as a real engine does: out on
// both streams and AsExit(err) as the error, so the cause of a plain err is kept. A nil err gives exit status 1 in Code, so the
// Reply is a failure all the same.
func Fail(out string, err error) Reply {
	r := Reply{Stdout: out, Stderr: out, Err: AsExit(err)}
	if r.Err == nil {
		r.Code = 1
	}
	return r
}

// FailFrom answers like rest, except that every call from index from on (the Script's n)
// fails with Fail, its output the text of err. err must not be nil. A nil rest answers
// the zero Reply before from.
func FailFrom(rest Script, from int, err error) Script {
	return func(n int, c Call) Reply {
		if n >= from {
			return Fail(err.Error(), err)
		}
		if rest == nil {
			return Reply{}
		}
		return rest(n, c)
	}
}

// Rule is one answer of Match.
type Rule struct {
	Tokens []string // every one a whole token of the argv, in this order
	Reply  Reply
}

// Match answers a call with the Reply of the first rule whose Tokens the call holds
// (Call.HasTokens). A call no rule matches goes to rest, and with a nil rest gets the zero
// Reply. The rules are copied.
func Match(rest Script, rules ...Rule) Script {
	rules = append([]Rule{}, rules...)
	return func(n int, c Call) Reply {
		for _, r := range rules {
			if c.HasTokens(r.Tokens...) {
				return r.Reply
			}
		}
		if rest == nil {
			return Reply{}
		}
		return rest(n, c)
	}
}

// Recorder is a pair of writers that keep what they are given, in the order of the writes
// across both streams. The zero value is ready and safe for several goroutines; use it by
// pointer. A test hands Stdout and Stderr to Fake.Setup and reads the text afterwards.
type Recorder struct {
	mu     sync.Mutex
	writes []recorded
}

// recorded is one write and the stream it went to.
type recorded struct {
	stderr bool
	text   string
}

// recWriter is one stream of a Recorder.
type recWriter struct {
	r      *Recorder
	stderr bool
}

// Write keeps a copy of p.
func (w recWriter) Write(p []byte) (int, error) {
	w.r.mu.Lock()
	defer w.r.mu.Unlock()
	w.r.writes = append(w.r.writes, recorded{stderr: w.stderr, text: string(p)})
	return len(p), nil
}

// Stdout is the writer for the standard output stream.
func (r *Recorder) Stdout() io.Writer { return recWriter{r: r} }

// Stderr is the writer for the standard error stream.
func (r *Recorder) Stderr() io.Writer { return recWriter{r: r, stderr: true} }

// Out is what was written to Stdout.
func (r *Recorder) Out() string { return r.join(func(w recorded) bool { return !w.stderr }) }

// Err is what was written to Stderr.
func (r *Recorder) Err() string { return r.join(func(w recorded) bool { return w.stderr }) }

// All is every write, from both streams, in the order they arrived.
func (r *Recorder) All() string { return r.join(func(recorded) bool { return true }) }

func (r *Recorder) join(keep func(recorded) bool) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	for _, w := range r.writes {
		if keep(w) {
			b.WriteString(w.text)
		}
	}
	return b.String()
}

// AssertResult fails t when res did not describe the command argv: the Result a client
// method returns names the argv that ran, whether the method succeeded or not.
func AssertResult(t testing.TB, res runner.Result, argv []string) {
	t.Helper()
	if !slices.Equal(res.Argv, argv) {
		t.Errorf("Result.Argv = %q, want %q", res.Argv, argv)
	}
}
