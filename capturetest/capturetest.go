// Package capturetest runs a function with the process's os.Stdout, os.Stderr or both
// replaced by a pipe and returns what was written to it, for a test of code that prints
// to the real streams. Stdout and Stderr capture one stream, Both captures the two at
// once and returns them apart.
//
// The pipe is drained while the function runs, so output larger than the pipe's buffer
// does not block the writer. The real stream is put back when the function returns, and
// also when it panics (the panic goes on), so a failing test cannot leave a pipe behind. A
// pipe or read error fails the test.
//
// The streams are process-wide, so a test that captures must not run in parallel, and no
// other goroutine may print while it does. A call that a runnertest.Fake records during
// the capture is still marked streamed, since the Fake reads os.Stdout when the call is
// made and keeps the answer, so it reads true after the capture is over too.
//
// The package imports the standard library only.
package capturetest

import (
	"errors"
	"io"
	"os"
	"testing"
)

// Stdout returns what fn wrote to os.Stdout.
func Stdout(t testing.TB, fn func()) string {
	t.Helper()
	out, _ := capture(t, true, false, fn)
	return out
}

// Stderr returns what fn wrote to os.Stderr.
func Stderr(t testing.TB, fn func()) string {
	t.Helper()
	_, errOut := capture(t, false, true, fn)
	return errOut
}

// Both returns what fn wrote to os.Stdout and to os.Stderr, apart.
func Both(t testing.TB, fn func()) (stdout, stderr string) {
	t.Helper()
	return capture(t, true, true, fn)
}

// drained is what the read end of a pipe delivered.
type drained struct {
	text string
	err  error
}

// stream is one captured stream: the file it replaces, the original, the write end that
// takes its place and a channel that delivers what the read end drained.
type stream struct {
	target **os.File
	orig   *os.File
	w      *os.File
	done   chan drained
}

// start replaces *target with a pipe and drains the read end in a goroutine.
func start(t testing.TB, target **os.File) *stream {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("capturetest: creating the pipe: %v", err)
	}
	s := &stream{target: target, orig: *target, w: w, done: make(chan drained, 1)}
	go func() {
		b, err := io.ReadAll(r)
		_ = r.Close()
		s.done <- drained{string(b), err}
	}()
	*target = w
	return s
}

// stop puts the real stream back, closes the write end and returns what was drained.
func (s *stream) stop() drained {
	*s.target = s.orig
	_ = s.w.Close()
	return <-s.done
}

// capture runs fn with the chosen streams replaced.
func capture(t testing.TB, out, errOut bool, fn func()) (stdout, stderr string) {
	t.Helper()
	var (
		so, se   *stream
		readFail error
	)
	restore := func() {
		if so != nil {
			d := so.stop()
			stdout, readFail, so = d.text, errors.Join(readFail, d.err), nil
		}
		if se != nil {
			d := se.stop()
			stderr, readFail, se = d.text, errors.Join(readFail, d.err), nil
		}
	}
	defer restore()
	if out {
		so = start(t, &os.Stdout)
	}
	if errOut {
		se = start(t, &os.Stderr)
	}
	fn()
	restore()
	if readFail != nil {
		t.Fatalf("capturetest: reading the captured output: %v", readFail)
	}
	return stdout, stderr
}
