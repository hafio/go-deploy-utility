// Package exitcode is the exit-status contract both tools follow: 0 the command
// did what it was asked, 1 it was asked for something sensible and could not do
// it, 2 the request itself was wrong. A script that retries on a transient
// cluster failure must not retry a typo, and one code for both makes that
// undecidable.
//
// The line between 1 and 2 is whether the tool refused before acting because of
// what it was given. That is the command line, the env file, and the files and
// environment variables the env file names, so a missing, unreadable or invalid env
// file is a 2. A 1 means something ran and failed, or the live system said no: a
// preflight, a host check, a deploy. The caller decides which errors are usage
// errors by marking them with Usagef or AsUsage; an unmarked error is a failure. The package never prints and never
// exits: a tool's main calls os.Exit(exitcode.Code(err)) itself, and a tool whose
// handlers return an int uses the constants directly. The rows of the contract a
// tool reaches with nothing real behind it are held by the test package
// exitcode/exitcodetest, which each tool's tests run.
package exitcode

import (
	"errors"
	"fmt"
)

// The three exit statuses. They are public contract: scripts branch on them.
const (
	OK      = 0
	Failure = 1
	Usage   = 2
)

// usageError marks an error as being about the command line rather than about the
// world. It is a wrapper rather than a sentinel because every one of these errors
// says something specific -- which flag, which word, which platform -- and the
// classification must not cost that message.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// Usagef builds a usage error. A %w verb in format keeps the cause in the chain.
func Usagef(format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...)}
}

// AsUsage marks an error produced elsewhere -- a flag parser, an argument
// validator, a value parser -- as a usage error, passing nil through and never
// double-wrapping.
func AsUsage(err error) error {
	if err == nil || IsUsage(err) {
		return err
	}
	return usageError{err}
}

// IsUsage reports whether err carries the usage marker anywhere in its chain.
func IsUsage(err error) bool {
	var u usageError
	return errors.As(err, &u)
}

// childExitError marks an error whose OWN exit status is the answer, so the tool
// reports the child's code rather than its own 1. It is for commands that hand the
// terminal over to an interactive session, where the operator's last command inside
// the session is what they are asking about, and collapsing every non-zero session
// to 1 throws that away.
//
// It is deliberately not for anything else. Every other command runs kubectl or a
// container engine as an implementation detail, and leaking those codes would make
// a tool's contract "whatever the engine felt like", which is unusable in a script
// and impossible to document.
//
// A passed-through status can of course BE 2, and then it is indistinguishable from
// the tool's own usage code. That is inherent to a passthrough rather than a defect:
// the operator asked for the session's answer, which is also why the passthrough is
// confined to the commands that hand the terminal over.
type childExitError struct{ err error }

func (e childExitError) Error() string { return e.err.Error() }
func (e childExitError) Unwrap() error { return e.err }

// ChildExit marks an interactive session's failure for status passthrough. nil
// stays nil; the message and the cause are kept.
func ChildExit(err error) error {
	if err == nil {
		return nil
	}
	return childExitError{err}
}

// exitedError is a child's non-zero exit status as a value, for a runner that hands back
// the code rather than an *exec.ExitError, as runner.Exec.Attach does. It reads the way
// os/exec words a status, so a message does not depend on which runner produced it.
type exitedError struct {
	name string
	code int
}

func (e exitedError) Error() string { return fmt.Sprintf("%s: exit status %d", e.name, e.code) }

// ExitCode is the method ChildStatus reads, the one *exec.ExitError has too.
func (e exitedError) ExitCode() int { return e.code }

// Exited turns a child's exit code into an error: nil for 0, otherwise one reading
// "<name>: exit status <code>" that carries the code. It is not marked, so it is a
// Failure until the caller wraps it in ChildExit: a session's status passes through
// only where the caller says it should.
func Exited(name string, code int) error {
	if code == 0 {
		return nil
	}
	return exitedError{name, code}
}

// Code classifies an error into the exit status the process should end with: nil
// is OK, a usage error is Usage (checked first, so it beats a child status), a
// ChildExit-marked session with a positive status passes that status through, and
// anything else is Failure. The result is never negative and never 0 for a non-nil
// error.
func Code(err error) int {
	switch {
	case err == nil:
		return OK
	case IsUsage(err):
		return Usage
	default:
		if code, ok := ChildStatus(err); ok {
			return code
		}
		return Failure
	}
}

// ChildStatus reads the exit status out of a ChildExit-marked error that carries one:
// a real *exec.ExitError, or an Exited error. ok is false for an unmarked error, for a
// marked error with no exit status behind it, and for a child killed by a signal; code
// is meaningful only when ok is true.
//
// A child killed by a signal reports -1, which os.Exit cannot take, so the status is
// returned with `code > 0` as the ok answer rather than through a branch: the
// signalled case is unreachable on Windows (TerminateProcess sets a real status), so
// a branch for it would be code no local coverage run could ever enter. One
// expression says the same thing and is exercised by every caller that gets here.
func ChildStatus(err error) (code int, ok bool) {
	var marked childExitError
	if !errors.As(err, &marked) {
		return 0, false
	}
	var st interface{ ExitCode() int }
	if !errors.As(err, &st) {
		return 0, false
	}
	code = st.ExitCode()
	return code, code > 0
}
