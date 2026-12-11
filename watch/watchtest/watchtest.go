// Package watchtest is the Sleep a watch test hands to watch.Options. StopAfter records
// each pause and ends the loop at the nth, so a test runs a fixed number of passes
// without waiting.
//
// It imports the standard library only. It starts no timer and never really sleeps.
package watchtest

import (
	"context"
	"sync"
	"time"
)

// StopAfter returns a Sleep for watch.Options and a function that reads the pauses it was
// asked for so far, in order (a copy). Before the nth call, sleep records d and returns
// nil. On the nth call and after, it records d and ends the loop: it calls cancel, when
// one is given, and returns the context's error, or context.Canceled when cancel belongs
// to another context and this one is still live; with a nil cancel it returns
// context.Canceled. Either way Loop and LoopFrames end with nil.
func StopAfter(n int, cancel context.CancelFunc) (sleep func(context.Context, time.Duration) error,
	slept func() []time.Duration) {
	var mu sync.Mutex
	var pauses []time.Duration
	sleep = func(ctx context.Context, d time.Duration) error {
		mu.Lock()
		pauses = append(pauses, d)
		stop := len(pauses) >= n
		mu.Unlock()
		switch {
		case !stop:
			return nil
		case cancel == nil:
			return context.Canceled
		}
		cancel()
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.Canceled
	}
	slept = func() []time.Duration {
		mu.Lock()
		defer mu.Unlock()
		return append([]time.Duration{}, pauses...)
	}
	return sleep, slept
}
