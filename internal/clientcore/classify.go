package clientcore

import (
	"context"
	"errors"

	"github.com/hafio/go-deploy-utility/runner"
)

// Rule maps one failure to a kind. A method lists its rules in Cmd.Rules, and the first
// whose Match is true sets Error.Kind; the core knows no engine's wording.
type Rule struct {
	// Kind is one of the runner.Err values.
	Kind error

	// Match is given the exit code and the captured stderr text, which is empty when
	// stderr was streamed or went to a terminal.
	Match func(code int, stderr string) bool
}

// Classify turns a failed run into an *runner.Error, without an Op. err must be the
// runner's error. The code is the child's exit status, at least 1; a cancelled run
// is 1 as well; an error that carries neither means no command started, which is -1
// and runner.ErrNotStarted, and no rule is tried. Otherwise the first rule that
// matches sets the Kind, and none leaves a plain failure.
func Classify(err error, stderr string, rules ...Rule) *runner.Error {
	e := &runner.Error{Stderr: stderr, Err: err, Code: -1}
	var st interface{ ExitCode() int }
	switch {
	case errors.As(err, &st):
		e.Code = max(st.ExitCode(), 1)
	case cancelled(err):
		e.Code = 1
	default:
		e.Kind = runner.ErrNotStarted
		return e
	}
	for _, r := range rules {
		if r.Match(e.Code, stderr) {
			e.Kind = r.Kind
			break
		}
	}
	return e
}

// cancelled reports whether err says the context ended.
func cancelled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
