// Package watch is the refresh loop behind `status --watch` in solmq-conn-util and
// solace-util. On a terminal each refresh redraws the screen in place; anywhere
// else (a pipe, a file, a console without escape processing) each refresh is
// appended under a timestamped section line, so no escape bytes reach a log. A
// refresh that fails is reported and retried, unless it is a usage error
// (exitcode.IsUsage), which no retry can fix: that ends the loop with the error
// unchanged. Ctrl-C ends the loop with success.
//
// Loop writes the header and then lets the refresh print as it goes. LoopFrames
// collects each refresh first and draws it only once it is complete, so the last
// frame stays on screen while the next is collected; use it when a refresh is slow.
package watch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/internal/terminal"
)

const (
	// ClearScreen moves the cursor home and clears the screen.
	ClearScreen = "\x1b[H\x1b[2J"

	// DefaultInterval, MinInterval and MaxInterval bound the refresh interval.
	DefaultInterval = 5 * time.Second
	MinInterval     = time.Second
	MaxInterval     = time.Hour

	timeLayout   = "2006-01-02 15:04:05"
	sectionWidth = 60
)

// checkInterval refuses an interval outside MinInterval to MaxInterval, as a usage
// error.
func checkInterval(d time.Duration) error {
	if d < MinInterval || d > MaxInterval {
		return exitcode.Usagef("watch: the interval %s is outside %s to %s; pick a refresh interval in that range",
			d, MinInterval, MaxInterval)
	}
	return nil
}

// Options configure Loop and LoopFrames.
type Options struct {
	// Every is the pause after each refresh; it must be from MinInterval to MaxInterval.
	Every time.Duration

	// Title follows "Every <interval>: " in the redraw header, such as
	// "solace-util broker status --all".
	Title string

	// Redraw clears the screen before each refresh; otherwise each refresh is
	// appended under a section line. Pass CanRedraw(os.Stdout).
	Redraw bool

	// Out receives the header or section line. Under Loop the refresh writes its
	// own output; under LoopFrames Out receives each whole frame in one Write.
	Out io.Writer

	// Warn receives the message for a failed refresh, on the tool's own warning
	// channel. It must be set.
	Warn func(msg string)

	// now is the clock, time.Now when nil; the package's tests set it.
	now func() time.Time

	// Sleep pauses for d or until ctx is done, returning an error then; a timer wait
	// when nil.
	Sleep func(ctx context.Context, d time.Duration) error
}

// Loop refreshes until ctx is done, which ends it with nil: run it under
// signal.NotifyContext(ctx, os.Interrupt), and Ctrl-C exits 0. Each pass writes the
// header (or the section line), calls refresh with the pass's time, and sleeps
// Every. A refresh error goes to Warn and the loop carries on; a refresh that
// reports its own failure returns nil, so nothing is printed twice. An error that
// is a usage error (exitcode.IsUsage) ends the loop and is returned unchanged,
// with no Warn and no pause, because no retry can fix it; the header of that pass
// is already out. An error returned after ctx is done is the interruption itself
// and ends the loop quietly with nil, usage error or not.
//
// Options that cannot work are an error before anything runs: an interval out of range
// is a usage error (exitcode.IsUsage), and no Out, Warn or refresh is a plain one.
func Loop(ctx context.Context, o Options, refresh func(now time.Time) error) error {
	return loop(ctx, o, refresh != nil, func(t time.Time) error {
		io.WriteString(o.Out, o.head(t))
		return refresh(t)
	})
}

// LoopFrames is Loop for a refresh that writes its frame to the writer it is given
// instead of printing it. Use it instead of Loop when a refresh is slow, such as a
// status report that runs commands inside containers: Loop clears the screen
// before the refresh runs, so the screen sits blank for the whole collection. Loop
// stays the choice for a refresh that is quick or streams its own output.
//
// Each pass collects the refresh into a buffer and then writes the clear-screen,
// the header and the frame to Out in a single Write, or off a terminal the
// section line and the frame; the time shown is when the pass started. Nothing is
// written before the first refresh returns, and the last frame stays on screen
// until the next is complete. A refresh that returns once ctx is done was cut
// short, so it writes nothing at all, not even the header, and the loop ends with
// nil: Ctrl-C leaves the last complete frame in place. A refresh that returns a
// usage error (exitcode.IsUsage) draws nothing either, dropping what it wrote to
// its frame, so the last complete frame stays, and the loop ends with that error
// unchanged. Any other refresh error is written first, with the header and
// whatever the refresh wrote before failing, and then goes to Warn, so no clear
// can wipe the message. Otherwise it is Loop: the same Options, checks, pause,
// retry and quiet end.
//
// The frame writer may be written from several goroutines at once. A write that arrives
// after the refresh returned is dropped, so it cannot land in a later frame.
func LoopFrames(ctx context.Context, o Options, refresh func(now time.Time, frame io.Writer) error) error {
	var screen bytes.Buffer
	return loop(ctx, o, refresh != nil, func(t time.Time) error {
		frame := &frameWriter{}
		err := refresh(t, frame)
		body := frame.finish()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if exitcode.IsUsage(err) {
			return err
		}
		screen.Reset()
		screen.WriteString(o.head(t))
		screen.Write(body)
		o.Out.Write(screen.Bytes())
		return err
	})
}

// frameWriter is one pass's frame: safe for several goroutines, and closed by finish so a
// late write from a goroutine the refresh left behind is dropped.
type frameWriter struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	done bool
}

func (f *frameWriter) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.done {
		f.buf.Write(p)
	}
	return len(p), nil
}

// finish closes the writer and returns what it holds.
func (f *frameWriter) finish() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.done = true
	return f.buf.Bytes()
}

// loop checks o and then makes one pass per interval until ctx is done. set says
// whether the caller's refresh function is present. A pass error goes to Warn,
// unless ctx is done, which ends the loop with nil, or it is a usage error, which
// ends the loop with that error unchanged (the ctx check comes first). The error
// text is trimmed first: one that carries a command's stderr often ends in a
// newline, which would push the retry onto a line of its own.
func loop(ctx context.Context, o Options, set bool, pass func(t time.Time) error) error {
	if err := checkInterval(o.Every); err != nil {
		return err
	}
	if o.Out == nil || o.Warn == nil || !set {
		return errors.New("watch: Options.Out, Options.Warn and the refresh function must all be set")
	}
	now, sleep := o.now, o.Sleep
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = pause
	}
	for {
		if err := pass(now()); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if exitcode.IsUsage(err) {
				return err
			}
			o.Warn(fmt.Sprintf("%s -- trying again in %s", strings.TrimSpace(err.Error()), o.Every))
		}
		if sleep(ctx, o.Every) != nil {
			return nil
		}
	}
}

// head is the clear-screen and header for a pass started at t, or the section
// line when o does not redraw.
func (o Options) head(t time.Time) string {
	if o.Redraw {
		return fmt.Sprintf("%sEvery %s: %s   %s   Ctrl-C to stop\n\n", ClearScreen, o.Every, o.Title,
			t.Format(timeLayout))
	}
	return section(t.Format(timeLayout)) + "\n"
}

// section is "=== <title> " padded with '=' to sectionWidth.
func section(title string) string {
	head := "=== " + title + " "
	if pad := sectionWidth - len(head); pad > 0 {
		head += strings.Repeat("=", pad)
	}
	return head
}

// pause waits d, or until ctx is done, when it returns ctx's error.
func pause(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// CanRedraw reports whether f is a terminal that can take ClearScreen: a character
// device and, on Windows, a console with escape processing switched on (this turns
// it on when it can). Anything else gets appended sections instead.
func CanRedraw(f *os.File) bool {
	return terminal.IsCharDevice(f) && enableVT(f)
}

// enableVT reports whether f's terminal interprets escape sequences, switching a Windows
// console to do so when it can. The mode is left as it is set and never restored, as the
// loop's output stays on screen after it ends.
func enableVT(f *os.File) bool {
	on, _ := terminal.EnableVT(f)
	return on
}
