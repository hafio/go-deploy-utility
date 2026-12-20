package kube

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// The private helpers every Client method is written with. A method refuses what it
// is given before it runs anything, with a refusal that names the field or the rule and
// never shows the value, and it runs its command through command, so each one keeps the
// stderr that names a refusal.

// op is the Op of a method, such as "kubectl apply".
func (c *Client) op(verb string) string { return c.program + " " + verb }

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

// checkNamespace holds a required namespace to the DNS label rule, as a refusal that
// never shows it. A method that takes one calls it before anything runs; the error is
// nil, or a *runner.Error returned as an error.
func checkNamespace(op, ns string) error {
	if !workload.ValidDNSLabel(ns) {
		return notStarted(op, errors.New("the namespace must be a DNS label: 1 to 63 lower-case letters, "+
			"digits and '-', starting and ending with a letter or digit (the value is not shown)"))
	}
	return nil
}

// checkOptionalNamespace is checkNamespace for a namespace that may be empty, which
// leaves -n out so the context's namespace applies.
func checkOptionalNamespace(op, ns string) error {
	if ns == "" {
		return nil
	}
	return checkNamespace(op, ns)
}

// checkObjectName holds the name of an object to the DNS subdomain rule.
func checkObjectName(op, name string) error {
	if !workload.ValidDNSSubdomain(name) {
		return notStarted(op, errors.New("the object name must be a DNS subdomain: lower-case letters, digits, "+
			"'-' and '.', at most 253 characters (the value is not shown)"))
	}
	return nil
}

// checkKind holds a kind to ValidKind.
func checkKind(op, kind string) error {
	if !ValidKind(kind) {
		return notStarted(op, errors.New("the kind must be lower-case letters, digits, '.' and '-', starting "+
			"with a letter (the value is not shown)"))
	}
	return nil
}

// command is the clientcore.Cmd of a method: the arguments after the program and its
// flags, the stdin, and the rules that read the kept stderr, a Forbidden first and then
// extra. KeepStderr is always set (the ACT, ANS and PRB classes), so a rule can name a
// refusal even when stderr is a live terminal. A method that waits on a deadline sets
// Bounded on the result.
func command(args []string, stdin []byte, extra ...clientcore.Rule) clientcore.Cmd {
	return clientcore.Cmd{Args: args, Stdin: stdin, Rules: rules(extra...), KeepStderr: true}
}

// rules is the refusal rule followed by extra.
func rules(extra ...clientcore.Rule) []clientcore.Rule {
	refusal := clientcore.Rule{Kind: runner.ErrRefused, Match: func(_ int, stderr string) bool {
		return Forbidden(stderr)
	}}
	return append([]clientcore.Rule{refusal}, extra...)
}

// timedOutRule maps kubectl's own wait that ran out to runner.ErrTimedOut.
func timedOutRule() clientcore.Rule {
	return clientcore.Rule{Kind: runner.ErrTimedOut, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "timed out waiting for the condition")
	}}
}

// notFoundRule maps kubectl's NotFound line to runner.ErrNotFound, for Get alone.
func notFoundRule() clientcore.Rule {
	return clientcore.Rule{Kind: runner.ErrNotFound, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "Error from server (NotFound)")
	}}
}

// wholeSeconds is d as the value of a --timeout flag: whole seconds, rounded up, such as
// "300s". Zero is def, and a negative d is an error (the caller refuses with it).
func wholeSeconds(d, def time.Duration) (string, error) {
	if d < 0 {
		return "", errors.New("the timeout is negative; give a positive duration, or zero for the default")
	}
	if d == 0 {
		d = def
	}
	n := d / time.Second
	if d%time.Second != 0 {
		n++
	}
	return strconv.FormatInt(int64(n), 10) + "s", nil
}
