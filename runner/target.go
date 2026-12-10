package runner

import (
	"context"
	"os"
	"time"
)

// AttachOptions says how an interactive session is wired to the operator's terminal.
type AttachOptions struct {
	// Stdin keeps the session's standard input open, which an engine asks for as -i
	// (docker, podman) or --stdin (kubectl).
	Stdin bool

	// TTY allocates a pseudo-terminal in the container, which an engine asks for as -t
	// or --tty. A terminal needs input to be of any use, so TTY without Stdin is refused.
	TTY bool

	// In, Out and Err are handed to the child as they are, not through pipes, so a
	// terminal stays a terminal. All three are required.
	In, Out, Err *os.File
}

// LogOptions says what a Logs call asks the engine for.
type LogOptions struct {
	// Follow keeps streaming until the context is done.
	Follow bool

	// Timestamps prefixes each line with the time the engine recorded it.
	Timestamps bool

	// Previous reads the log of the last terminated container of the target instead of
	// the running one (kubectl logs --previous).
	Previous bool

	// Tail limits the output to the last Tail lines; 0 asks for the engine's default,
	// which is every line.
	Tail int

	// Since limits the output to what the engine logged within the last Since; 0 asks
	// for no limit.
	Since time.Duration

	// FromNow prints no line already logged, which with Follow shows only what comes
	// next: --tail 0 on every engine and on kubectl. Tail cannot say it, since 0 asks for
	// every line. It is refused together with a Tail.
	FromNow bool
}

// Target is one container, pod or container-in-pod. containercli and kube bind it.
// Every method returns the Result of the command it ran, a failure included, and a
// *Error that says why; a session that ran is not an error (see Attach).
type Target interface {
	// Exec runs argv in the target with both streams on the client's writers.
	Exec(ctx context.Context, argv ...string) (Result, error)

	// ExecOutput runs argv in the target, feeds it stdin when non-nil, and returns what
	// it wrote to stdout.
	ExecOutput(ctx context.Context, stdin []byte, argv ...string) ([]byte, Result, error)

	// Attach runs argv in the target as an interactive session on the files of o. It
	// takes no context: the operator's terminal owns the session and nothing here
	// interrupts it. A session that ran returns a nil error whatever its exit code, which
	// is Result.ExitCode for the tool to return; only a session that never ran is an
	// error, of kind ErrNotStarted.
	Attach(o AttachOptions, argv ...string) (Result, error)

	// Upload writes body to dest in the target, creating the parent directories first
	// when mkdir is set.
	Upload(ctx context.Context, dest string, body []byte, mkdir bool) (Result, error)

	// CopyTo copies the local file or directory to dest in the target.
	CopyTo(ctx context.Context, local, dest string) (Result, error)

	// CopyFrom copies remote in the target to the local path.
	CopyFrom(ctx context.Context, remote, local string) (Result, error)

	// Logs streams the target's log to the client's stdout as o says.
	Logs(ctx context.Context, o LogOptions) (Result, error)
}
