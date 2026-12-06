package terminal

import (
	"os"
	"os/signal"
)

// CatchInterrupt stops this process reacting to Ctrl-C until the returned function is
// called. Call it for the life of an attached session, and call the returned function
// when the session ends; calling it more than once is harmless, because signal.Stop on
// a channel that is already stopped does nothing.
//
// Ctrl-C typed at an attached shell belongs to the shell, not to the tool. Without this,
// Go's default handling kills the parent: on unix os/exec leaves the child in the
// parent's process group, so the terminal signals both; on Windows a console Ctrl-C
// raises CTRL_C_EVENT in every process attached to the console, which os/signal surfaces
// as the same os.Interrupt. Either way the child already has its own copy straight from
// the terminal and needs nothing forwarded to it. The only thing to fix is the parent
// dying first, which would take the session down with it before the engine could
// restore the console mode it changed.
//
// signal.Notify rather than signal.Ignore, and the difference is load-bearing:
// signal.Ignore sets the disposition to SIG_IGN, and SIG_IGN is inherited across exec,
// so the shell in the container would come up unable to be interrupted at all. A Go
// handler is reset to the default by exec instead.
//
// No draining goroutine: this notifies in order not to act. Delivery to a notified
// channel is a non-blocking send, so a buffered channel nobody reads simply drops every
// signal, which is the whole intent. No build tag either: os/signal already maps
// CTRL_C_EVENT onto os.Interrupt, so one spelling serves both platforms.
//
// What it covers is narrower than it looks. Once the engine has the terminal it puts the
// local terminal into raw mode, so Ctrl-C becomes a plain 0x03 byte on the child's stdin
// and the remote pty turns it into a signal for whatever runs inside the container,
// which is the behaviour wanted. This covers the gap before raw mode is set, a run where
// the engine could not get a terminal at all, and keeping the parent alive long enough
// for the engine to put the console back as it found it.
func CatchInterrupt() func() { return catchInterrupt(signal.Notify, signal.Stop) }

// catchInterrupt is CatchInterrupt over its two os/signal calls, so a test can see what
// was asked of them: once the catcher is stopped a signal sent to the test process would
// kill it, and os/signal cannot report the disposition.
func catchInterrupt(notify func(chan<- os.Signal, ...os.Signal), stop func(chan<- os.Signal)) func() {
	sigs := make(chan os.Signal, 1)
	notify(sigs, os.Interrupt)
	return func() { stop(sigs) }
}
