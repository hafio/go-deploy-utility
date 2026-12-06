package runner

import "errors"

// The kinds of a client's failure, carried in Error.Kind. Each is a plain sentinel
// whose text names no value, so a message built from one can be shown anywhere. A
// method reports a plain failure, which none of them describes, with a nil Kind.
var (
	// ErrRefused: the engine or API said the caller may not do this.
	ErrRefused = errors.New("refused")

	// ErrNotFound: the thing the method was about is not there.
	ErrNotFound = errors.New("not found")

	// ErrUnanswered: the command ran but printed nothing to answer the question, so
	// the method has no answer to give (and gives none rather than an empty one).
	ErrUnanswered = errors.New("unanswered")

	// ErrTimedOut: a bounded method's context ended before the command did.
	ErrTimedOut = errors.New("timed out")

	// ErrUnsupported: the engine or release does not have what the method needs.
	ErrUnsupported = errors.New("unsupported")

	// ErrNoContext: the cluster context the method was asked to use does not exist.
	ErrNoContext = errors.New("no such context")

	// ErrPartial: part of the work was done and part was not; the method's doc says
	// what it still returns.
	ErrPartial = errors.New("partly done")

	// ErrNotStarted: no command ran, because the arguments were refused, the program
	// could not be found or started, or the context was already done.
	ErrNotStarted = errors.New("not started")
)

// Error is a client method's failure. It carries enough for a tool to decide what to
// do (the Kind, the code, the exact stderr) and nothing that is not safe to print:
// never the command's stdout, an argument value or an environment value.
type Error struct {
	// Op names the method, such as "podman secret create".
	Op string

	// Kind is one of the Err values above, or nil for a plain failure.
	Kind error

	// Stderr is what the command wrote to stderr, byte for byte (the last 64 KiB). It
	// is empty when the method streamed stderr, when the stderr writer was a terminal
	// (capturing would have turned it into a pipe), and for a call that reads a secret.
	Stderr string

	// Code is the child's exit code, or -1 when no command started.
	Code int

	// Err is the cause: usually the runner's error wrapping *exec.ExitError, or
	// ctx.Err() for a cancelled run.
	Err error
}

// Error reads "Op: cause", or "Op: kind" when there is no cause.
func (e *Error) Error() string {
	switch {
	case e.Err != nil:
		return e.Op + ": " + e.Err.Error()
	case e.Kind != nil:
		return e.Op + ": " + e.Kind.Error()
	}
	return e.Op
}

// Unwrap returns the cause, so errors.Is(err, context.Canceled) and errors.As for the
// runner's own errors see through an Error.
func (e *Error) Unwrap() error { return e.Err }

// Is reports whether t is this error's Kind, so errors.Is(err, ErrRefused) holds for a
// refusal and for no other kind.
func (e *Error) Is(t error) bool { return e.Kind != nil && t == e.Kind }

// ExitCode returns Code. It is the method exitcode.ChildStatus reads, so a tool that
// wraps an Error in exitcode.ChildExit passes a session's status through.
func (e *Error) ExitCode() int { return e.Code }
