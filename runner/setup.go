package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// Setup is what a client needs to run commands: the Runner and the two writers its
// methods write to. A tool builds one and hands it to each client's New.
type Setup struct {
	// Runner executes every command. It is required; there is no default, so a client
	// never runs anything the tool did not choose a runner for.
	Runner Runner

	// Stdout and Stderr receive the child's streams. nil discards a stream. A real
	// *os.File is handed to the child as it is, so a terminal stays a terminal; any
	// other writer is piped.
	Stdout io.Writer
	Stderr io.Writer
}

// Check reports a Setup no client may use: a nil Runner, or a typed-nil *os.File as a
// writer, which would reach the child as a broken descriptor rather than the null
// device a nil io.Writer gives (the rule CheckRun applies to one call).
func (s Setup) Check() error {
	if s.Runner == nil {
		return errors.New("runner: Setup.Runner is nil; set it to the Runner that executes commands " +
			"(runner.Exec{} for real ones)")
	}
	for _, w := range []struct {
		name string
		w    io.Writer
	}{{"Stdout", s.Stdout}, {"Stderr", s.Stderr}} {
		if f, ok := w.w.(*os.File); ok && f == nil {
			return fmt.Errorf("runner: Setup.%s is a nil *os.File; leave it a nil io.Writer to discard the "+
				"stream, or pass an open file", w.name)
		}
	}
	return nil
}
