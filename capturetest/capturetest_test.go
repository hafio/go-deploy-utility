package capturetest_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/capturetest"
)

// TestStdout: what fn writes to os.Stdout comes back.
func TestStdout(t *testing.T) {
	got := capturetest.Stdout(t, func() {
		fmt.Fprint(os.Stdout, "one\n")
		fmt.Fprint(os.Stdout, "two\n")
	})
	if got != "one\ntwo\n" {
		t.Errorf("Stdout = %q, want both lines", got)
	}
}

// TestStderr: what fn writes to os.Stderr comes back.
func TestStderr(t *testing.T) {
	got := capturetest.Stderr(t, func() { fmt.Fprint(os.Stderr, "warn\n") })
	if got != "warn\n" {
		t.Errorf("Stderr = %q, want the line", got)
	}
}

// TestBoth: the two streams come back apart, and a stream fn did not write is empty.
func TestBoth(t *testing.T) {
	out, errOut := capturetest.Both(t, func() {
		fmt.Fprint(os.Stdout, "out\n")
		fmt.Fprint(os.Stderr, "err\n")
	})
	if out != "out\n" || errOut != "err\n" {
		t.Errorf("Both = %q, %q, want out and err apart", out, errOut)
	}
	out, errOut = capturetest.Both(t, func() {})
	if out != "" || errOut != "" {
		t.Errorf("Both of nothing = %q, %q, want both empty", out, errOut)
	}
}

// TestRestoresTheStreams: os.Stdout and os.Stderr are the same files after a capture as
// before, and during it they are not.
func TestRestoresTheStreams(t *testing.T) {
	stdout, stderr := os.Stdout, os.Stderr
	var during, duringErr *os.File
	capturetest.Both(t, func() { during, duringErr = os.Stdout, os.Stderr })
	if during == stdout || duringErr == stderr {
		t.Error("a stream was not replaced while fn ran")
	}
	if os.Stdout != stdout || os.Stderr != stderr {
		t.Error("a stream was not put back after fn returned")
	}
}

// TestLargeOutputDoesNotBlock: more output than a pipe holds is drained as it is written.
func TestLargeOutputDoesNotBlock(t *testing.T) {
	line := strings.Repeat("x", 1023) + "\n"
	const lines = 2048
	got := capturetest.Stdout(t, func() {
		for range lines {
			fmt.Fprint(os.Stdout, line)
		}
	})
	if len(got) != lines*len(line) {
		t.Errorf("captured %d bytes, want %d", len(got), lines*len(line))
	}
}

// TestRestoresOnPanic: a panic in fn goes on, and both streams are put back first.
func TestRestoresOnPanic(t *testing.T) {
	stdout, stderr := os.Stdout, os.Stderr
	var got any
	func() {
		defer func() { got = recover() }()
		capturetest.Both(t, func() { panic("boom") })
	}()
	if got != "boom" {
		t.Errorf("recovered %v, want the panic of fn", got)
	}
	if os.Stdout != stdout || os.Stderr != stderr {
		t.Error("a stream was not put back after a panic")
	}
}
