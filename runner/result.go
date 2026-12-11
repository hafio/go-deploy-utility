package runner

import (
	"fmt"
	"strings"
	"time"
)

// Result describes the last command a client method ran. It comes back with a failure
// too, so a tool can print what was attempted. It holds no stdin bytes and no
// environment value, only their description, so it is safe to log.
type Result struct {
	// Argv is the program and its arguments as built: Argv[0] is the name the builder
	// wrote, not the path it was resolved to.
	Argv []string

	// Stdin is the byte count of the command's standard input, or -1 when it had none.
	Stdin int

	// EnvKeys are the names of the extra environment entries the command ran with, in
	// order. Their values are never kept.
	EnvKeys []string

	// ExitCode is the child's exit code, never negative after a command ran: a child
	// killed by a signal, and a run that was cancelled, are 1. -1 means the command
	// never started.
	ExitCode int

	// Duration is how long the runner took, measured around the one call.
	Duration time.Duration
}

// String renders the command the way Echo prints it, without the leading "+ ":
// "kubectl apply -f -  <<< (412 bytes on stdin)  <<< (env: TOKEN=***)". The stdin bytes
// and every environment value stay out, so the line can go to a log or a ticket.
func (r Result) String() string {
	var b strings.Builder
	if len(r.Argv) > 0 {
		b.WriteString(DisplayQuote(r.Argv[0], r.Argv[1:]...))
	}
	if r.Stdin >= 0 {
		fmt.Fprintf(&b, "  <<< (%d bytes on stdin)", r.Stdin)
	}
	if len(r.EnvKeys) > 0 {
		masked := make([]string, len(r.EnvKeys))
		for i, k := range r.EnvKeys {
			masked[i] = quoteTok(k) + "=***"
		}
		b.WriteString("  <<< (env: " + strings.Join(masked, " ") + ")")
	}
	return b.String()
}
