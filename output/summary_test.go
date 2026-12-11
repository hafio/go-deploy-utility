package output_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/go-deploy-utility/output"
)

// closing is the closing line of a summary of t, read through a sink of its own.
func closing(t *output.Tally) string {
	s, buf := newSink()
	_ = s.Summary("", t)
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	return lines[len(lines)-1]
}

// TestSummaryPrintsTheDashedLineAndEveryTally pins both lines: the dashed line is 60 columns
// and the closing line reads the four tallies in the order ok, warn, skip, fail.
func TestSummaryPrintsTheDashedLineAndEveryTally(t *testing.T) {
	s, buf := newSink()
	var tally output.Tally
	c := s.Counting(&tally)
	c.OK("a")
	c.OK("b")
	c.OK("c")
	c.Warn("d")
	c.Skip("e")
	buf.Reset()
	if err := c.Summary("validate", &tally); err != nil {
		t.Errorf("Summary = %v, want nil when no row failed", err)
	}
	want := text(
		"--- summary "+strings.Repeat("-", 48),
		"[ ok ] validate: 3 ok, 1 warn, 1 skip, 0 fail",
	)
	if got := buf.String(); got != want {
		t.Errorf("Summary printed %q, want %q", got, want)
	}
	if first := strings.SplitN(buf.String(), "\n", 2)[0]; len(first) != output.SectionWidth {
		t.Errorf("dashed line is %d columns, want %d", len(first), output.SectionWidth)
	}
}

// TestSummaryIsTaggedFailAndReturnsTheFailureWhenARowFailed pins the tag, the error type and its
// text for one row, for several rows and for an empty what.
func TestSummaryIsTaggedFailAndReturnsTheFailureWhenARowFailed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		what   string
		fails  int
		line   string
		errMsg string
	}{
		{"one row", "validate", 1, "[fail] validate: 0 ok, 0 warn, 0 skip, 1 fail",
			"validate: 1 row failed; see the rows marked [fail] above"},
		{"two rows", "validate", 2, "[fail] validate: 0 ok, 0 warn, 0 skip, 2 fail",
			"validate: 2 rows failed; see the rows marked [fail] above"},
		{"no what", "", 2, "[fail] 0 ok, 0 warn, 0 skip, 2 fail",
			"2 rows failed; see the rows marked [fail] above"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, buf := newSink()
			var tally output.Tally
			c := s.Counting(&tally)
			for range tc.fails {
				c.Fail("x")
			}
			buf.Reset()
			err := c.Summary(tc.what, &tally)
			var failed *output.FailedError
			if !errors.As(err, &failed) {
				t.Fatalf("Summary = %v (%T), want a *output.FailedError", err, err)
			}
			if failed.What != tc.what || failed.Failed != tc.fails {
				t.Errorf("FailedError = %+v, want What %q and Failed %d", *failed, tc.what, tc.fails)
			}
			if err.Error() != tc.errMsg {
				t.Errorf("error text = %q, want %q", err.Error(), tc.errMsg)
			}
			if lines := strings.Split(buf.String(), "\n"); lines[1] != tc.line {
				t.Errorf("closing line = %q, want %q", lines[1], tc.line)
			}
			if !tally.Failed() {
				t.Error("Failed = false after a [fail] row")
			}
		})
	}
}

// TestSummaryIsOneWrite pins rule 1 for the summary: the two lines are one Write through a
// writer, and one call per line through a line function.
func TestSummaryIsOneWrite(t *testing.T) {
	var tally output.Tally
	w := &countingWriter{}
	_ = output.New(w).Counting(&tally).Summary("v", &tally)
	if w.writes != 1 {
		t.Errorf("Summary made %d writes, want 1", w.writes)
	}
	if got, want := w.buf.String(), text("--- summary "+strings.Repeat("-", 48),
		"[ ok ] v: 0 ok, 0 warn, 0 skip, 0 fail"); got != want {
		t.Errorf("Summary wrote %q, want %q", got, want)
	}
	calls := 0
	_ = output.NewFunc(func(format string, args ...any) { calls++ }).Summary("v", &tally)
	if calls != 2 {
		t.Errorf("Summary called the line function %d times, want 2 (one per line)", calls)
	}
}

// TestSummaryEscapesWhatAndTakesAnEmptyOne: what is data, so a control character is shown
// escaped and a percent sign is no verb; an empty what leaves the prefix out.
func TestSummaryEscapesWhatAndTakesAnEmptyOne(t *testing.T) {
	for _, tc := range []struct {
		name, what, line string
	}{
		{"control character", "a\x1bb", `[ ok ] a\x1bb: 0 ok, 0 warn, 0 skip, 0 fail`},
		{"percent sign", "50%s", "[ ok ] 50%s: 0 ok, 0 warn, 0 skip, 0 fail"},
		{"empty", "", "[ ok ] 0 ok, 0 warn, 0 skip, 0 fail"},
	} {
		s, buf := newSink()
		var tally output.Tally
		_ = s.Summary(tc.what, &tally)
		lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
		if len(lines) != 2 || lines[1] != tc.line {
			t.Errorf("%s: Summary printed %q, want the closing line %q", tc.name, lines, tc.line)
		}
	}
}

// TestCountingCountsEveryTaggedRow: OK, Warn, Skip and Fail, KVRowAt at each tagged level and
// each TaggedTable row are counted under their level.
func TestCountingCountsEveryTaggedRow(t *testing.T) {
	s, _ := newSink()
	var tally output.Tally
	c := s.Counting(&tally)
	c.OK("a")
	c.Warn("b")
	c.Skip("c")
	c.Fail("d")
	c.KVRowAt(output.LevelOK, 1, "k", "v")
	c.KVRowAt(output.LevelWarn, 1, "k", "v")
	c.KVRowAt(output.LevelSkip, 1, "k", "v")
	c.KVRowAt(output.LevelFail, 1, "k", "v")
	c.TaggedTable([]string{"A"}, []output.Row{
		{Level: output.LevelOK, Cells: []string{"1"}},
		{Level: output.LevelOK, Cells: []string{"2"}},
		{Level: output.LevelWarn, Cells: []string{"3"}},
		{Level: output.LevelSkip, Cells: []string{"4"}},
		{Level: output.LevelFail, Cells: []string{"5"}},
	})
	if got, want := closing(&tally), "[fail] 4 ok, 3 warn, 3 skip, 3 fail"; got != want {
		t.Errorf("tally = %q, want %q", got, want)
	}
}

// TestCountingLeavesOutWhatIsNotARow: nothing but a tagged row counts. The closing lines of
// Result and of a summary are not rows, and a level the package does not know is not counted.
func TestCountingLeavesOutWhatIsNotARow(t *testing.T) {
	s, buf := newSink()
	var tally output.Tally
	c := s.Counting(&tally)
	c.Info("a")
	c.KVRowAt(output.LevelInfo, 1, "k", "v")
	c.KVRowAt(output.LevelNone, 1, "k", "v")
	c.KVRowAt(output.Level(99), 1, "k", "v")
	c.TaggedTable([]string{"A"}, []output.Row{
		{Level: output.LevelInfo, Cells: []string{"1"}},
		{Level: output.LevelNone, Cells: []string{"2"}},
		{Level: output.Level(99), Cells: []string{"3"}},
	})
	c.Line("a")
	c.Step("a")
	c.Section("a")
	c.KVBlock([]output.KV{{Key: "k", Value: "v"}})
	c.KVRow(1, "k", "v")
	c.Table([]string{"A"}, [][]string{{"1"}})
	c.Result("a", nil)
	c.Result("a", errors.New("e"))
	zero := "[ ok ] 0 ok, 0 warn, 0 skip, 0 fail"
	if got := closing(&tally); got != zero {
		t.Errorf("tally = %q, want %q", got, zero)
	}
	if tally.Failed() {
		t.Error("Failed = true with nothing counted")
	}
	// A summary is not a row either: the second one still reads zeros.
	_ = c.Summary("first", &tally)
	buf.Reset()
	if err := c.Summary("second", &tally); err != nil {
		t.Errorf("second Summary = %v, want nil", err)
	}
	if got, want := buf.String(), text("--- summary "+strings.Repeat("-", 48),
		"[ ok ] second: 0 ok, 0 warn, 0 skip, 0 fail"); got != want {
		t.Errorf("second Summary printed %q, want %q", got, want)
	}
}

// TestASinkThatDiscardsStillCounts: a nil *Sink, a sink over a nil writer and a sink over a nil
// function print nothing, count all the same, and Summary still returns the failure.
func TestASinkThatDiscardsStillCounts(t *testing.T) {
	var nilSink *output.Sink
	for _, tc := range []struct {
		name string
		s    *output.Sink
	}{
		{"nil sink", nilSink},
		{"nil writer", output.New(nil)},
		{"nil func", output.NewFunc(nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tally output.Tally
			c := tc.s.Counting(&tally)
			c.Fail("x")
			c.KVRowAt(output.LevelFail, 1, "k", "v")
			c.TaggedTable(nil, []output.Row{{Level: output.LevelFail, Cells: []string{"1"}}})
			if !tally.Failed() {
				t.Error("Failed = false after a [fail] row")
			}
			err := c.Summary("check", &tally)
			var failed *output.FailedError
			if !errors.As(err, &failed) || failed.Failed != 3 {
				t.Errorf("Summary = %v, want a *output.FailedError for 3 rows", err)
			}
		})
	}
}

// TestSeveralSinksCountIntoOneTally: a writer sink and a function sink over one tally add up,
// and each still prints to its own place.
func TestSeveralSinksCountIntoOneTally(t *testing.T) {
	var tally output.Tally
	w, buf := newSink()
	var lines []string
	f := output.NewFunc(func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) })
	w.Counting(&tally).OK("a")
	f.Counting(&tally).Warn("b")
	w.Counting(&tally).Fail("c")
	if got, want := closing(&tally), "[fail] 1 ok, 1 warn, 0 skip, 1 fail"; got != want {
		t.Errorf("tally = %q, want %q", got, want)
	}
	if got, want := buf.String(), text("[ ok ] a", "[fail] c"); got != want {
		t.Errorf("writer sink printed %q, want %q", got, want)
	}
	if len(lines) != 1 || lines[0] != "[warn] b" {
		t.Errorf("function sink printed %q, want one [warn] line", lines)
	}
}

// TestANilTallyCountsNothing: Counting(nil) is the sink itself, a summary of a nil tally reads
// four zeros and returns nil, and a nil tally has not failed.
func TestANilTallyCountsNothing(t *testing.T) {
	s, buf := newSink()
	if got := s.Counting(nil); got != s {
		t.Errorf("Counting(nil) = %p, want the sink itself (%p)", got, s)
	}
	var nilSink *output.Sink
	if got := nilSink.Counting(nil); got != nil {
		t.Errorf("Counting(nil) on a nil sink = %p, want nil", got)
	}
	s.Counting(nil).Fail("x")
	if got, want := buf.String(), "[fail] x\n"; got != want {
		t.Errorf("a sink that counts nothing printed %q, want %q", got, want)
	}
	buf.Reset()
	if err := s.Summary("what", nil); err != nil {
		t.Errorf("Summary with a nil tally = %v, want nil", err)
	}
	if got, want := buf.String(), text("--- summary "+strings.Repeat("-", 48),
		"[ ok ] what: 0 ok, 0 warn, 0 skip, 0 fail"); got != want {
		t.Errorf("Summary with a nil tally printed %q, want %q", got, want)
	}
	var nilTally *output.Tally
	if nilTally.Failed() {
		t.Error("a nil Tally reports Failed")
	}
}

// TestPrintedKnowsTheSummaryFailure: a *FailedError is printed, directly or wrapped; any other
// error and nil are not.
func TestPrintedKnowsTheSummaryFailure(t *testing.T) {
	failed := &output.FailedError{What: "validate", Failed: 1}
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"direct", failed, true},
		{"wrapped", fmt.Errorf("run: %w", failed), true},
		{"another error", errors.New("boom"), false},
		{"nil", nil, false},
	} {
		if got := output.Printed(tc.err); got != tc.want {
			t.Errorf("%s: Printed = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestTheTallyCountsFromSeveralGoroutines is for the race run: goroutines print through one
// counting sink over a nil writer (so no writer is shared) and every row is counted once.
func TestTheTallyCountsFromSeveralGoroutines(t *testing.T) {
	const goroutines, rows = 8, 100
	var tally output.Tally
	c := output.New(nil).Counting(&tally)
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range rows {
				c.OK("x")
				c.Warn("x")
				c.Skip("x")
				c.Fail("x")
			}
		}()
	}
	wg.Wait()
	n := goroutines * rows
	if got, want := closing(&tally), fmt.Sprintf("[fail] %d ok, %d warn, %d skip, %d fail", n, n, n, n); got != want {
		t.Errorf("tally = %q, want %q", got, want)
	}
	err := c.Summary("x", &tally)
	var failed *output.FailedError
	if !errors.As(err, &failed) || failed.Failed != n {
		t.Errorf("Summary = %v, want a *output.FailedError for %d rows", err, n)
	}
}
