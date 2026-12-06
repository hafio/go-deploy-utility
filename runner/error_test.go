package runner_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/runner"
)

// kinds is every sentinel, so a test can check that one matches and the rest do not.
func kinds() []error {
	return []error{runner.ErrRefused, runner.ErrNotFound, runner.ErrUnanswered, runner.ErrTimedOut,
		runner.ErrUnsupported, runner.ErrNoContext, runner.ErrPartial, runner.ErrNotStarted}
}

// TestErrorIsKind: errors.Is matches an Error's Kind and no other, through wrapping; a
// plain failure matches none, and Is(nil) is false even when the Kind is nil.
func TestErrorIsKind(t *testing.T) {
	for _, k := range kinds() {
		err := fmt.Errorf("deploy: %w", &runner.Error{Op: "x", Kind: k})
		for _, other := range kinds() {
			if got, want := errors.Is(err, other), other == k; got != want {
				t.Errorf("Kind %q: errors.Is(err, %q) = %v, want %v", k, other, got, want)
			}
		}
	}
	plain := &runner.Error{Op: "x", Err: errors.New("failed")}
	for _, k := range kinds() {
		if errors.Is(plain, k) {
			t.Errorf("a plain failure matched %q", k)
		}
	}
	if plain.Is(nil) {
		t.Error("Is(nil) is true for a plain failure")
	}
}

// TestErrorUnwrapKeepsCause: the cause stays reachable, so a cancelled run is still
// context.Canceled and the runner's own error type is still found by errors.As.
func TestErrorUnwrapKeepsCause(t *testing.T) {
	cancelled := &runner.Error{Op: "x", Err: fmt.Errorf("kubectl: stopped: %w", context.Canceled), Code: 1}
	if !errors.Is(cancelled, context.Canceled) {
		t.Error("errors.Is(err, context.Canceled) is false")
	}
	if cancelled.Unwrap() == nil {
		t.Error("Unwrap() = nil, want the cause")
	}
	pe := &fs.PathError{Op: "fork/exec", Path: "kubectl", Err: errors.New("denied")}
	var got *fs.PathError
	if err := (&runner.Error{Op: "x", Err: pe, Code: -1}); !errors.As(err, &got) || got != pe {
		t.Errorf("errors.As found %v, want the cause itself", got)
	}
	if (&runner.Error{Op: "x", Kind: runner.ErrNotFound}).Unwrap() != nil {
		t.Error("Unwrap() of an Error with no cause is not nil")
	}
}

// TestErrorExitCodeFeedsChildStatus: a session's Error, marked by ChildExit, passes its
// code through; unmarked it is a plain failure, and -1 (never started) passes nothing.
func TestErrorExitCodeFeedsChildStatus(t *testing.T) {
	err := &runner.Error{Op: "kubectl exec", Code: 7}
	if err.ExitCode() != 7 {
		t.Errorf("ExitCode() = %d, want 7", err.ExitCode())
	}
	if code, ok := exitcode.ChildStatus(exitcode.ChildExit(err)); code != 7 || !ok {
		t.Errorf("ChildStatus(ChildExit(err)) = %d, %v; want 7, true", code, ok)
	}
	if code := exitcode.Code(exitcode.ChildExit(err)); code != 7 {
		t.Errorf("Code(ChildExit(err)) = %d, want 7", code)
	}
	if code := exitcode.Code(err); code != exitcode.Failure {
		t.Errorf("Code(err) = %d, want %d: only a marked error passes a status through", code, exitcode.Failure)
	}
	if _, ok := exitcode.ChildStatus(exitcode.ChildExit(&runner.Error{Code: -1})); ok {
		t.Error("a never-started Error passed a status through")
	}
}

// TestErrorTextForms: the text is "Op: cause", or "Op: kind" without a cause, or the Op
// alone.
func TestErrorTextForms(t *testing.T) {
	tests := []struct {
		name string
		err  *runner.Error
		want string
	}{
		{"cause", &runner.Error{Op: "podman info", Err: errors.New("podman: exit status 125"), Kind: runner.ErrRefused},
			"podman info: podman: exit status 125"},
		{"kind", &runner.Error{Op: "podman info", Kind: runner.ErrNotFound}, "podman info: not found"},
		{"op only", &runner.Error{Op: "podman info"}, "podman info"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
