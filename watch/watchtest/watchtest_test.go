package watchtest_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/watch"
	"github.com/hafio/go-deploy-utility/watch/watchtest"
)

// TestStopAfterRecordsPauses: the pauses are recorded in order and nil is returned before
// the nth, the nth and every later one end the loop with the context's error, and the
// slice read is a copy.
func TestStopAfterRecordsPauses(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	sleep, slept := watchtest.StopAfter(3, cancel)
	if got := slept(); len(got) != 0 {
		t.Errorf("slept before any call = %v, want none", got)
	}
	for i, d := range []time.Duration{time.Second, 2 * time.Second} {
		if err := sleep(ctx, d); err != nil {
			t.Errorf("sleep %d = %v, want nil before the nth", i+1, err)
		}
	}
	if ctx.Err() != nil {
		t.Error("the context ended before the nth pause")
	}
	if err := sleep(ctx, 3*time.Second); err != context.Canceled || ctx.Err() == nil {
		t.Errorf("nth sleep = %v, context error %v; want it cancelled", err, ctx.Err())
	}
	if err := sleep(ctx, 4*time.Second); err != context.Canceled {
		t.Errorf("sleep after the nth = %v, want context.Canceled", err)
	}
	got := slept()
	want := []time.Duration{time.Second, 2 * time.Second, 3 * time.Second, 4 * time.Second}
	if len(got) != len(want) {
		t.Fatalf("slept = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("slept = %v, want %v", got, want)
		}
	}
	got[0] = 0
	if slept()[0] != time.Second {
		t.Error("slept returned the record itself, not a copy")
	}
}

// run drives LoopFrames with sleep and returns how many passes ran and the loop's error.
func run(ctx context.Context, sleep func(context.Context, time.Duration) error) (int, error) {
	var out bytes.Buffer
	passes := 0
	err := watch.LoopFrames(ctx, watch.Options{
		Every: time.Second,
		Out:   &out,
		Warn:  func(string) {},
		Sleep: sleep,
	}, func(time.Time, io.Writer) error {
		passes++
		return nil
	})
	return passes, err
}

// TestStopAfterEndsLoopFrames: with a cancel, LoopFrames makes n passes and ends with nil,
// and the pauses are the interval each time.
func TestStopAfterEndsLoopFrames(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sleep, slept := watchtest.StopAfter(3, cancel)
	passes, err := run(ctx, sleep)
	if err != nil || passes != 3 {
		t.Errorf("LoopFrames = %v after %d passes, want nil after 3", err, passes)
	}
	if got := slept(); len(got) != 3 || got[0] != time.Second || got[2] != time.Second {
		t.Errorf("slept = %v, want three pauses of 1s", got)
	}
}

// TestStopAfterNilCancel: without a cancel the nth pause returns context.Canceled and the
// loop ends the same way.
func TestStopAfterNilCancel(t *testing.T) {
	sleep, slept := watchtest.StopAfter(2, nil)
	passes, err := run(context.Background(), sleep)
	if err != nil || passes != 2 || len(slept()) != 2 {
		t.Errorf("LoopFrames = %v after %d passes and %d pauses, want nil after 2 and 2", err, passes, len(slept()))
	}
}

// TestStopAfterCancelOfAnotherContext: a cancel that belongs to another context still ends
// the loop, since the nth pause returns context.Canceled when its own context is live.
func TestStopAfterCancelOfAnotherContext(t *testing.T) {
	other, cancel := context.WithCancel(context.Background())
	sleep, _ := watchtest.StopAfter(1, cancel)
	passes, err := run(context.Background(), sleep)
	if err != nil || passes != 1 {
		t.Errorf("LoopFrames = %v after %d passes, want nil after 1", err, passes)
	}
	if other.Err() == nil {
		t.Error("the cancel handed to StopAfter was not called")
	}
}
