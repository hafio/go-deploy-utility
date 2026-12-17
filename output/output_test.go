package output_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/output"
)

// newSink returns a Sink over a buffer plus the buffer, the shape every test here uses:
// assert on exactly what a terminal would have received.
func newSink() (*output.Sink, *bytes.Buffer) {
	var buf bytes.Buffer
	return output.New(&buf), &buf
}

// text is the output of the given lines, each ended by a newline.
func text(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

// spaces is n spaces.
func spaces(n int) string { return strings.Repeat(" ", n) }

// countingWriter counts its Write calls: one message must be one write.
type countingWriter struct {
	writes int
	buf    bytes.Buffer
}

func (c *countingWriter) Write(p []byte) (int, error) {
	c.writes++
	return c.buf.Write(p)
}

// TestTagsShareOneWidth is the invariant the whole tag set exists for: a column of mixed
// outcomes must not jog sideways. Every tag is six columns, and every message starts in
// column 8.
func TestTagsShareOneWidth(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(s *output.Sink)
	}{
		{"ok", func(s *output.Sink) { s.OK("x") }},
		{"warn", func(s *output.Sink) { s.Warn("x") }},
		{"fail", func(s *output.Sink) { s.Fail("x") }},
		{"info", func(s *output.Sink) { s.Info("x") }},
		{"skip", func(s *output.Sink) { s.Skip("x") }},
	} {
		s, buf := newSink()
		tc.call(s)
		line := buf.String()
		if line[0] != '[' || line[5] != ']' || line[6] != ' ' || strings.Index(line, "x") != 7 {
			t.Errorf("%s = %q, want a six-column bracket tag, a space and the message in column 8",
				tc.name, line)
		}
	}
}

// TestStepKeepsTheArrowPrefix pins the step mark: four spaces, two colons and a space.
func TestStepKeepsTheArrowPrefix(t *testing.T) {
	s, buf := newSink()
	s.Step("using %s: %s", "kubectl", "/usr/bin/kubectl")
	if got, want := buf.String(), "    :: using kubectl: /usr/bin/kubectl\n"; got != want {
		t.Errorf("Step = %q, want %q", got, want)
	}
}

// TestLeveledLinesCarryTheTagAndNoArrow is the house rule made testable: a line is a step
// OR a tagged result, never both.
func TestLeveledLinesCarryTheTagAndNoArrow(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(s *output.Sink)
		want string
	}{
		{"ok", func(s *output.Sink) { s.OK("dns: %s", "primary01") }, "[ ok ] dns: primary01\n"},
		{"warn", func(s *output.Sink) { s.Warn("no labels for %s", "backup") }, "[warn] no labels for backup\n"},
		{"fail", func(s *output.Sink) { s.Fail("copy %s: %v", "a.txt", "denied") }, "[fail] copy a.txt: denied\n"},
		{"info", func(s *output.Sink) { s.Info("reverting %s", "mate") }, "[info] reverting mate\n"},
		{"skip", func(s *output.Sink) { s.Skip("p4: %s", "podman only") }, "[skip] p4: podman only\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, buf := newSink()
			tc.call(s)
			got := buf.String()
			if got != tc.want {
				t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
			}
			if strings.Contains(got, "::") {
				t.Errorf("%s = %q, must not carry the step mark as well as a tag", tc.name, got)
			}
		})
	}
}

// TestLineAddsNoPrefix proves the raw end of the chain stays raw.
func TestLineAddsNoPrefix(t *testing.T) {
	s, buf := newSink()
	s.Line("plain %d", 7)
	if got, want := buf.String(), "plain 7\n"; got != want {
		t.Errorf("Line = %q, want %q", got, want)
	}
}

// TestNewFuncRoutesThroughTheGivenLineSink is the seam a client's progress channel uses: a
// Sink built over another Sink's Line must still add its own marks exactly once.
func TestNewFuncRoutesThroughTheGivenLineSink(t *testing.T) {
	var buf bytes.Buffer
	outer := output.New(&buf)
	inner := output.NewFunc(outer.Line)
	inner.Step("phase")
	inner.Warn("careful")
	if got, want := buf.String(), "    :: phase\n[warn] careful\n"; got != want {
		t.Errorf("through line sink = %q, want %q", got, want)
	}
}

// TestNilSinksDiscard covers every "nobody wired a sink" path: a nil *Sink, a Sink over a nil
// writer and a Sink over a nil func all stay silent instead of panicking.
func TestNilSinksDiscard(t *testing.T) {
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
			s := tc.s
			// Every method, since each one is a separate chance to dereference.
			s.Line("x")
			s.Step("x")
			s.OK("x")
			s.Warn("x")
			s.Fail("x")
			s.Info("x")
			s.Skip("x")
			s.Result("x", nil)
			s.Result("x", errors.New("e"))
			s.Section("x")
			s.KVBlock([]output.KV{{Key: "k", Value: "v"}})
			s.KVRow(1, "k", "v")
			s.KVRowAt(output.LevelOK, 1, "k", "v")
			s.Table([]string{"A"}, [][]string{{"1"}})
			s.TaggedTable([]string{"A"}, []output.Row{{Level: output.LevelOK, Cells: []string{"1"}}})
		})
	}
}

// TestSectionPadsToWidth pins the report header shape, including the deliberate refusal to
// truncate: a clipped title names nothing.
func TestSectionPadsToWidth(t *testing.T) {
	s, buf := newSink()
	s.Section("Broker deployment (kubernetes)")
	line := strings.TrimSuffix(buf.String(), "\n")
	if len(line) != output.SectionWidth {
		t.Errorf("Section line = %q, len %d, want %d", line, len(line), output.SectionWidth)
	}
	if !strings.HasPrefix(line, "=== Broker deployment (kubernetes) =") {
		t.Errorf("Section = %q, want the title between the borders", line)
	}

	buf.Reset()
	long := strings.Repeat("x", output.SectionWidth+10)
	s.Section(long)
	if got := buf.String(); got != "=== "+long+"\n" {
		t.Errorf("long Section = %q, want the title whole and untruncated", got)
	}
}

// TestKVBlockAlignsOnTheLongestKey is the point of the helper: the column is computed, so no
// caller hand-counts spaces again.
func TestKVBlockAlignsOnTheLongestKey(t *testing.T) {
	s, buf := newSink()
	s.KVBlock([]output.KV{
		{Key: "name", Value: "solace-dev"},
		{Key: "storage class", Value: "gp3"},
		{Key: "ns", Value: "solace"},
	})
	want := text(
		"name          : solace-dev",
		"storage class : gp3",
		"ns            : solace",
	)
	if got := buf.String(); got != want {
		t.Errorf("KVBlock =\n%q\nwant\n%q", got, want)
	}

	// No rows must not emit a stray blank line into a report.
	buf.Reset()
	s.KVBlock(nil)
	if got := buf.String(); got != "" {
		t.Errorf("empty KVBlock = %q, want nothing", got)
	}
}

// TestKVRowHonorsAnExplicitWidth covers the multi-call report case: rows emitted from
// different call sites line up because they name one width, and a key wider than the column
// still gets its single separating space.
func TestKVRowHonorsAnExplicitWidth(t *testing.T) {
	s, buf := newSink()
	s.KVRow(15, "operator ns", "pubsubplus-operator-system")
	s.KVRow(15, "storage class", "skipped (preview)")
	want := text(
		"operator ns     : pubsubplus-operator-system",
		"storage class   : skipped (preview)",
	)
	if got := buf.String(); got != want {
		t.Errorf("KVRow =\n%q\nwant\n%q", got, want)
	}

	buf.Reset()
	s.KVRow(3, "muchlongerkey", "v")
	if got, want := buf.String(), "muchlongerkey : v\n"; got != want {
		t.Errorf("over-wide key = %q, want %q", got, want)
	}
}

// TestTableComputesColumnWidths covers the header/row width interaction and the deliberate
// lack of trailing whitespace on the last column.
func TestTableComputesColumnWidths(t *testing.T) {
	s, buf := newSink()
	s.Table([]string{"NAME", "IMAGE", "STATUS"}, [][]string{
		{"solace-dev", "solace/pubsubplus-standard:10.10", "Up 3 minutes"},
		{"x", "y", "Exited"},
	})
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("Table wrote %d lines, want 3: %q", len(lines), buf.String())
	}
	for i, l := range lines {
		if strings.HasSuffix(l, " ") {
			t.Errorf("line %d = %q, want no trailing whitespace on the last column", i, l)
		}
	}
	// The widest cell in a column sets the column, so the next one starts at the same offset
	// on every line.
	off := strings.Index(lines[0], "STATUS")
	if off <= 0 || strings.Index(lines[1], "Up 3 minutes") != off || strings.Index(lines[2], "Exited") != off {
		t.Errorf("column 3 offsets differ across\n%q", buf.String())
	}

	// A header with no rows is still a header.
	buf.Reset()
	s.Table([]string{"A", "B"}, nil)
	if got, want := buf.String(), "A  B\n"; got != want {
		t.Errorf("header-only Table = %q, want %q", got, want)
	}

	// A row shorter than the header is filled, and does not pad past its own cells.
	buf.Reset()
	s.Table([]string{"A", "BBBB"}, [][]string{{"1"}})
	if got, want := buf.String(), "A  BBBB\n1  -\n"; got != want {
		t.Errorf("ragged Table = %q, want %q", got, want)
	}
}

// TestLevelTagsMapToTheHouseTags pins the Level -> tag mapping through a tagged row.
func TestLevelTagsMapToTheHouseTags(t *testing.T) {
	for _, tc := range []struct {
		l    output.Level
		want string
	}{
		{output.LevelInfo, "[info] k : v\n"},
		{output.LevelOK, "[ ok ] k : v\n"},
		{output.LevelWarn, "[warn] k : v\n"},
		{output.LevelFail, "[fail] k : v\n"},
		{output.LevelSkip, "[skip] k : v\n"},
	} {
		s, buf := newSink()
		s.KVRowAt(tc.l, 1, "k", "v")
		if got := buf.String(); got != tc.want {
			t.Errorf("Level(%d) = %q, want %q", tc.l, got, tc.want)
		}
	}
}

// TestLevelOrderKeepsSkipBelowFail pins the ordering the worst-of idiom relies on
// ("if row.Level > worst"): LevelSkip must NOT outrank LevelFail, or one row nobody checked
// would mask a real failure in any summary built that way. LevelNone ranks below all.
func TestLevelOrderKeepsSkipBelowFail(t *testing.T) {
	if !(output.LevelNone < output.LevelInfo && output.LevelInfo < output.LevelOK &&
		output.LevelOK < output.LevelWarn && output.LevelWarn < output.LevelSkip &&
		output.LevelSkip < output.LevelFail) {
		t.Errorf("Level order = None=%d Info=%d OK=%d Warn=%d Skip=%d Fail=%d, want None < Info < OK < Warn < Skip < Fail",
			output.LevelNone, output.LevelInfo, output.LevelOK, output.LevelWarn, output.LevelSkip, output.LevelFail)
	}
	if output.LevelInfo != 0 {
		t.Errorf("LevelInfo = %d, want the zero value", output.LevelInfo)
	}
}

// TestKVRowAtLeadsWithTheTag covers the tagged report row: the tag leads, the key column
// still aligns, and the separator stays the house " : ".
func TestKVRowAtLeadsWithTheTag(t *testing.T) {
	s, buf := newSink()
	s.KVRowAt(output.LevelInfo, 14, "namespace", "solace")
	s.KVRowAt(output.LevelOK, 14, "storage class", "standard")
	want := text(
		"[info] namespace      : solace",
		"[ ok ] storage class  : standard",
	)
	if got := buf.String(); got != want {
		t.Errorf("KVRowAt =\n%q\nwant\n%q", got, want)
	}
}

// TestTaggedTableAlignsUnderTheTagColumn is the property that makes a tagged table readable:
// the header sits over the CELLS, not over the tags, and every column is computed from header
// and rows together.
func TestTaggedTableAlignsUnderTheTagColumn(t *testing.T) {
	s, buf := newSink()
	s.TaggedTable([]string{"NAME", "ROLE", "READY"}, []output.Row{
		{Level: output.LevelOK, Cells: []string{"solace-prod-pubsubplus-p-0", "primary", "3/3"}},
		{Level: output.LevelWarn, Cells: []string{"x", "monitor", "0/1"}},
	})
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("wrote %d lines, want header + 2 rows:\n%s", len(lines), buf.String())
	}
	// The header is indented by exactly the tag column, so NAME starts where the first cell of
	// every row starts.
	if col := strings.Index(lines[0], "NAME"); col != 7 {
		t.Errorf("header starts at %d, want 7, the width of a tag and its space", col)
	}
	for i, l := range lines[1:] {
		if !strings.HasPrefix(l[7:], "solace") && !strings.HasPrefix(l[7:], "x") {
			t.Errorf("row %d does not start its first cell in column 8: %q", i, l)
		}
	}
	// ROLE lines up across header and both rows.
	off := strings.Index(lines[0], "ROLE")
	if strings.Index(lines[1], "primary") != off || strings.Index(lines[2], "monitor") != off {
		t.Errorf("ROLE column is ragged:\n%s", buf.String())
	}
	for i, l := range lines {
		if strings.HasSuffix(l, " ") {
			t.Errorf("line %d has trailing whitespace: %q", i, l)
		}
	}

	// No rows: a header with nothing under it is still a header.
	buf.Reset()
	s.TaggedTable([]string{"A"}, nil)
	if got, want := buf.String(), spaces(7)+"A\n"; got != want {
		t.Errorf("header-only TaggedTable = %q, want %q", got, want)
	}

	// No header at all: rows only, no stray blank line.
	buf.Reset()
	s.TaggedTable(nil, []output.Row{{Level: output.LevelOK, Cells: []string{"only"}}})
	if got, want := buf.String(), "[ ok ] only\n"; got != want {
		t.Errorf("headerless TaggedTable = %q, want %q", got, want)
	}
}

// TestAStepEndsInTheColumnOfATagBracket compares the column of the message after a step and
// after a tag, and the column the two colons end in with the column of the bracket.
func TestAStepEndsInTheColumnOfATagBracket(t *testing.T) {
	s, buf := newSink()
	s.Step("x")
	step := buf.String()
	buf.Reset()
	s.OK("x")
	ok := buf.String()
	if strings.Index(step, "x") != strings.Index(ok, "x") {
		t.Errorf("message columns differ: step %q, ok %q", step, ok)
	}
	if strings.Index(step, "::")+1 != strings.Index(ok, "]") {
		t.Errorf("the step mark does not end in the column of the bracket: step %q, ok %q", step, ok)
	}
}

// TestResultClosesACommand covers the closing line: success, failure, a failure with a line
// break, no subject, and text that looks like a format.
func TestResultClosesACommand(t *testing.T) {
	for _, tc := range []struct {
		name string
		what string
		err  error
		want string
	}{
		{"nil", "deploy podman", nil, "[ ok ] deploy podman\n"},
		{"error", "deploy kubernetes", errors.New("the rollout did not finish"),
			"[fail] deploy kubernetes: the rollout did not finish\n"},
		{"line break", "deploy podman", errors.New("pull failed.\n  log in first"),
			text("[fail] deploy podman: pull failed.", "     > log in first")},
		{"empty what", "", errors.New("boom"), "[fail] boom\n"},
		{"percent", "100%", errors.New("50%d"), "[fail] 100%: 50%d\n"},
	} {
		s, buf := newSink()
		s.Result(tc.what, tc.err)
		if got := buf.String(); got != tc.want {
			t.Errorf("%s: Result = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestOneMessageIsOneWrite counts the writes of each method (rule 1), and the calls per line
// for the function form.
func TestOneMessageIsOneWrite(t *testing.T) {
	header := []string{"A", "B"}
	cells := [][]string{{"1", "2"}, {"3", "4"}}
	for _, tc := range []struct {
		name   string
		call   func(s *output.Sink)
		writes int
	}{
		{"Line", func(s *output.Sink) { s.Line("a\nb") }, 1},
		{"Step", func(s *output.Sink) { s.Step("a\nb") }, 1},
		{"OK", func(s *output.Sink) { s.OK("a\nb") }, 1},
		{"Warn", func(s *output.Sink) { s.Warn("a\nb") }, 1},
		{"Fail", func(s *output.Sink) { s.Fail("a\nb") }, 1},
		{"Info", func(s *output.Sink) { s.Info("a\nb") }, 1},
		{"Skip", func(s *output.Sink) { s.Skip("a\nb") }, 1},
		{"Result", func(s *output.Sink) { s.Result("a", errors.New("b\nc")) }, 1},
		{"Section", func(s *output.Sink) { s.Section("a") }, 1},
		{"KVRow", func(s *output.Sink) { s.KVRow(1, "k", "a\nb") }, 1},
		{"KVRowAt", func(s *output.Sink) { s.KVRowAt(output.LevelOK, 1, "k", "a\nb") }, 1},
		{"KVBlock", func(s *output.Sink) { s.KVBlock([]output.KV{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}) }, 2},
		{"Table", func(s *output.Sink) { s.Table(header, cells) }, 3},
		{"TaggedTable", func(s *output.Sink) {
			s.TaggedTable(header, []output.Row{{Cells: cells[0]}, {Cells: cells[1]}})
		}, 3},
	} {
		var w countingWriter
		tc.call(output.New(&w))
		if w.writes != tc.writes {
			t.Errorf("%s made %d writes, want %d: %q", tc.name, w.writes, tc.writes, w.buf.String())
		}
	}

	var formats, lines []string
	f := output.NewFunc(func(format string, args ...any) {
		formats = append(formats, format)
		lines = append(lines, fmt.Sprintf(format, args...))
	})
	f.Warn("a\nb\nc")
	f.Table(header, cells)
	if want := []string{"[warn] a", "     > b", "     > c", "A  B", "1  2", "3  4"}; strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("function form lines = %q, want %q", lines, want)
	}
	for _, format := range formats {
		if format != "%s" {
			t.Errorf("function form called with format %q, want %%s", format)
		}
	}
}

// TestFurtherLinesOfAMarkedRowFollowTheArrowColumn is rule 2: two, three and four lines, each
// level, Result and a tagged value, further lines that start with spaces, with a tab and that
// are empty.
func TestFurtherLinesOfAMarkedRowFollowTheArrowColumn(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(s *output.Sink)
		want string
	}{
		{"step two", func(s *output.Sink) { s.Step("a\nb") }, text("    :: a", "     > b")},
		{"step three", func(s *output.Sink) { s.Step("a\n  b\n\tc") }, text("    :: a", "     > b", "     > c")},
		{"step four", func(s *output.Sink) { s.Step("a\n\nb\n  c") },
			text("    :: a", "     >", "     > b", "     > c")},
		{"ok", func(s *output.Sink) { s.OK("a\nb") }, text("[ ok ] a", "     > b")},
		{"warn", func(s *output.Sink) { s.Warn("a\nb") }, text("[warn] a", "     > b")},
		{"fail", func(s *output.Sink) { s.Fail("a\nb") }, text("[fail] a", "     > b")},
		{"info", func(s *output.Sink) { s.Info("a\nb") }, text("[info] a", "     > b")},
		{"skip", func(s *output.Sink) { s.Skip("a\nb") }, text("[skip] a", "     > b")},
		{"crlf and trailing breaks", func(s *output.Sink) { s.OK("a\r\nb\r\n\r\n") }, text("[ ok ] a", "     > b")},
		{"blank looking line", func(s *output.Sink) { s.OK("a\n \t \nb") }, text("[ ok ] a", "     >", "     > b")},
		{"first line keeps its spaces", func(s *output.Sink) { s.OK("  a\nb") }, text("[ ok ]   a", "     > b")},
		{"result", func(s *output.Sink) { s.Result("w", errors.New("e1\n  e2")) },
			text("[fail] w: e1", "     > e2")},
		{"tagged value", func(s *output.Sink) { s.KVRowAt(output.LevelWarn, 7, "service", "x\n   y") },
			text("[warn] service : x", "     > "+spaces(10)+"y")},
		{"tagged value with an empty line", func(s *output.Sink) { s.KVRowAt(output.LevelOK, 3, "k", "a\n\nb") },
			text("[ ok ] k   : a", "     >", "     > "+spaces(6)+"b")},
	} {
		s, buf := newSink()
		tc.call(s)
		if got := buf.String(); got != tc.want {
			t.Errorf("%s =\n%q\nwant\n%q", tc.name, got, tc.want)
		}
	}
}

// TestFurtherLinesOfAValueAlignInTheValueColumn is rule 3: a row without a mark indents the
// further lines of its value to the value column, with no arrow.
func TestFurtherLinesOfAValueAlignInTheValueColumn(t *testing.T) {
	s, buf := newSink()
	s.KVRow(3, "k", "a\n  b\n\n\tc")
	want := text("k   : a", spaces(6)+"b", "", spaces(6)+"c")
	if got := buf.String(); got != want {
		t.Errorf("KVRow =\n%q\nwant\n%q", got, want)
	}

	buf.Reset()
	s.KVBlock([]output.KV{{Key: "ab", Value: "1\n2"}, {Key: "c", Value: "3"}})
	want = text("ab : 1", spaces(5)+"2", "c  : 3")
	if got := buf.String(); got != want {
		t.Errorf("KVBlock =\n%q\nwant\n%q", got, want)
	}

	buf.Reset()
	s.KVRowAt(output.LevelNone, 3, "k", "a\nb")
	want = text(spaces(7)+"k   : a", spaces(13)+"b")
	if got := buf.String(); got != want {
		t.Errorf("KVRowAt with LevelNone =\n%q\nwant\n%q", got, want)
	}
}

// TestLineSplitsAtLineBreaksAndKeepsLeadingSpaces is rule 4: a tool's own text keeps its
// leading spaces, a line break starts a new line at the left edge, and control characters are
// still escaped.
func TestLineSplitsAtLineBreaksAndKeepsLeadingSpaces(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"one\n  two\r\nthree\n", text("one", "  two", "three")},
		{"", "\n"},
		{"a\x1bb\n  c", text(`a\x1bb`, "  c")},
	} {
		s, buf := newSink()
		s.Line("%s", tc.in)
		if got := buf.String(); got != tc.want {
			t.Errorf("Line(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestAValueCannotForgeATag passes a value that carries a line break and a tag, and finds one
// line starting with a tag.
func TestAValueCannotForgeATag(t *testing.T) {
	forged := "x\n[ ok ] forged"
	for _, tc := range []struct {
		name string
		call func(s *output.Sink)
		tags int
	}{
		{"info", func(s *output.Sink) { s.Info("got %s", forged) }, 1},
		{"step", func(s *output.Sink) { s.Step("got %s", forged) }, 0},
		{"result", func(s *output.Sink) { s.Result("got", errors.New(forged)) }, 1},
		{"kvrow", func(s *output.Sink) { s.KVRow(1, "k", forged) }, 0},
		{"kvrowat", func(s *output.Sink) { s.KVRowAt(output.LevelNone, 1, "k", forged) }, 0},
	} {
		s, buf := newSink()
		tc.call(s)
		n := 0
		for _, l := range strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n") {
			if strings.HasPrefix(l, "[") {
				n++
			}
		}
		if n != tc.tags {
			t.Errorf("%s printed %d lines starting with a tag, want %d:\n%s", tc.name, n, tc.tags, buf.String())
		}
	}
	s, buf := newSink()
	s.Info("got %s", forged)
	if got, want := buf.String(), text("[info] got x", "     > [ ok ] forged"); got != want {
		t.Errorf("forged value = %q, want %q", got, want)
	}
}

// TestALineBreakInAKeyACellOrATitleIsShownEscaped is rule 5.
func TestALineBreakInAKeyACellOrATitleIsShownEscaped(t *testing.T) {
	s, buf := newSink()
	s.KVRow(1, "a\nb", "v")
	s.Table([]string{"h\r\n1"}, [][]string{{"x\ny"}})
	s.Section("a\nb")
	want := text(
		`a\nb : v`,
		`h\r\n1`,
		`x\ny`,
		`=== a\nb `+strings.Repeat("=", output.SectionWidth-9),
	)
	if got := buf.String(); got != want {
		t.Errorf("escaped line breaks =\n%q\nwant\n%q", got, want)
	}
}

// TestControlCharactersAreShownEscaped is rule 6: each hostile character, in a message, a
// key, a cell, a header cell and a title.
func TestControlCharactersAreShownEscaped(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"escape", "a\x1bb", `a\x1bb`},
		{"lone carriage return", "a\rb", `a\rb`},
		{"tab", "a\tb", `a\tb`},
		{"delete", "a\x7fb", `a\x7fb`},
		{"C1", "a\u009bb", `a\u009bb`},
		{"bidi override", "a\u202eb", `a\u202eb`},
		{"invalid byte", "a\xffb", `a\xffb`},
		{"backslash", "a\\b", `a\b`},
		{"non-ASCII", "caf\u00e9", "caf\u00e9"},
	} {
		s, buf := newSink()
		s.OK("%s", tc.in)
		if got, want := buf.String(), "[ ok ] "+tc.want+"\n"; got != want {
			t.Errorf("%s in a message = %q, want %q", tc.name, got, want)
		}
		buf.Reset()
		s.KVRow(1, tc.in, "v")
		if got, want := buf.String(), tc.want+" : v\n"; got != want {
			t.Errorf("%s in a key = %q, want %q", tc.name, got, want)
		}
		buf.Reset()
		s.Table(nil, [][]string{{tc.in}})
		if got, want := buf.String(), tc.want+"\n"; got != want {
			t.Errorf("%s in a cell = %q, want %q", tc.name, got, want)
		}
		buf.Reset()
		s.Table([]string{tc.in}, nil)
		if got, want := buf.String(), tc.want+"\n"; got != want {
			t.Errorf("%s in a header cell = %q, want %q", tc.name, got, want)
		}
		buf.Reset()
		s.Section(tc.in)
		if got, want := buf.String(), "=== "+tc.want+" "; !strings.HasPrefix(got, want) {
			t.Errorf("%s in a title = %q, want it to start with %q", tc.name, got, want)
		}
	}
}

// TestAPercentSignIsNotAVerb prints a percent sign through the function form: the finished
// line is handed over as an argument of "%s", never as a format.
func TestAPercentSignIsNotAVerb(t *testing.T) {
	var formats, lines []string
	s := output.NewFunc(func(format string, args ...any) {
		formats = append(formats, format)
		lines = append(lines, fmt.Sprintf(format, args...))
	})
	s.Step("%s", "100%")
	s.Result("100%", errors.New("50%d"))
	s.Line("rate %d%%", 5)
	want := []string{"    :: 100%", "[fail] 100%: 50%d", "rate 5%"}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Errorf("lines = %q, want %q", lines, want)
	}
	for _, f := range formats {
		if f != "%s" {
			t.Errorf("called with format %q, want %%s", f)
		}
	}
}

// TestNoLineEndsInASpace is rule 7: an empty message, an empty value, an empty further line,
// trailing spaces in the last cell, an empty last header cell.
func TestNoLineEndsInASpace(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(s *output.Sink)
		want string
	}{
		{"empty ok", func(s *output.Sink) { s.OK("") }, "[ ok ]\n"},
		{"empty step", func(s *output.Sink) { s.Step("") }, "    ::\n"},
		{"trailing spaces", func(s *output.Sink) { s.OK("a  ") }, "[ ok ] a\n"},
		{"empty further line", func(s *output.Sink) { s.Info("a\n\nb") }, text("[info] a", "     >", "     > b")},
		{"value", func(s *output.Sink) { s.KVRow(1, "k", "v  ") }, "k : v\n"},
		{"empty line of a value", func(s *output.Sink) { s.KVRow(1, "k", "a\n\nb") }, text("k : a", "", "    b")},
		{"line", func(s *output.Sink) { s.Line("x  ") }, "x\n"},
		{"last cell", func(s *output.Sink) { s.Table(nil, [][]string{{"x", "y  "}}) }, "x  y\n"},
		{"empty last header cell", func(s *output.Sink) { s.Table([]string{"A", ""}, [][]string{{"1", "2"}}) },
			text("A", "1  2")},
	} {
		s, buf := newSink()
		tc.call(s)
		if got := buf.String(); got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestWidthsCountCharactersNotBytes aligns a column holding a two-byte character (rule 8).
func TestWidthsCountCharactersNotBytes(t *testing.T) {
	s, buf := newSink()
	s.Table([]string{"A", "B"}, [][]string{{"\u00e9\u00e9", "x"}, {"ab", "y"}})
	s.KVBlock([]output.KV{{Key: "\u00e9", Value: "1"}, {Key: "ab", Value: "2"}})
	want := text("A   B", "\u00e9\u00e9  x", "ab  y", "\u00e9  : 1", "ab : 2")
	if got := buf.String(); got != want {
		t.Errorf("two-byte character =\n%q\nwant\n%q", got, want)
	}

	buf.Reset()
	s.Section("caf\u00e9")
	line := strings.TrimSuffix(buf.String(), "\n")
	if n := len([]rune(line)); n != output.SectionWidth {
		t.Errorf("Section = %q, %d characters, want %d", line, n, output.SectionWidth)
	}
}

// TestEmptyValuesAndCellsPrintADashAndRowsAreFilled covers an empty value, an empty cell, a
// short row filled, a long row that widens the table, and an empty header cell that stays.
func TestEmptyValuesAndCellsPrintADashAndRowsAreFilled(t *testing.T) {
	s, buf := newSink()
	s.KVBlock([]output.KV{{Key: "a", Value: ""}})
	s.KVRow(1, "a", "\n")
	s.KVRowAt(output.LevelOK, 1, "a", "")
	s.KVRow(1, "a", " \t ")
	s.Table(nil, [][]string{{"  ", "x"}})
	s.Table([]string{"A", "B", "C"}, [][]string{{"1"}, {"", "2", "3"}})
	s.Table([]string{"A"}, [][]string{{"1", "2", "3"}})
	s.Table([]string{"", "B"}, [][]string{{"x", "y"}})
	s.TaggedTable([]string{"A", "B"}, []output.Row{{Level: output.LevelOK, Cells: []string{"1", ""}}})
	want := text(
		"a : -",
		"a : -",
		"[ ok ] a : -",
		"a : -",
		"-  x",
		"A  B  C",
		"1  -  -",
		"-  2  3",
		"A",
		"1  2  3",
		"   B",
		"x  y",
		spaces(7)+"A  B",
		"[ ok ] 1  -",
	)
	if got := buf.String(); got != want {
		t.Errorf("dashes and fills =\n%q\nwant\n%q", got, want)
	}
}

// TestNoHeaderMeansNoHeaderLine prints both tables with a nil and an empty header.
func TestNoHeaderMeansNoHeaderLine(t *testing.T) {
	s, buf := newSink()
	s.Table(nil, [][]string{{"a", "b"}})
	s.Table([]string{}, [][]string{{"c", "d"}})
	s.TaggedTable(nil, []output.Row{{Level: output.LevelOK, Cells: []string{"e", "f"}}})
	s.TaggedTable([]string{}, []output.Row{{Level: output.LevelWarn, Cells: []string{"g", "h"}}})
	s.Table(nil, nil)
	s.TaggedTable(nil, nil)
	want := text("a  b", "c  d", "[ ok ] e  f", "[warn] g  h")
	if got := buf.String(); got != want {
		t.Errorf("headerless tables =\n%q\nwant\n%q", got, want)
	}
}

// TestAnUntaggedRowIsIndentedByTheWidthOfATag covers LevelNone in KVRowAt and TaggedTable.
func TestAnUntaggedRowIsIndentedByTheWidthOfATag(t *testing.T) {
	s, buf := newSink()
	s.KVRowAt(output.LevelNone, 3, "k", "v")
	s.TaggedTable([]string{"A", "B"}, []output.Row{
		{Level: output.LevelNone, Cells: []string{"x", "y"}},
		{Level: output.LevelOK, Cells: []string{"z", "w"}},
	})
	want := text(spaces(7)+"k   : v", spaces(7)+"A  B", spaces(7)+"x  y", "[ ok ] z  w")
	if got := buf.String(); got != want {
		t.Errorf("untagged rows =\n%q\nwant\n%q", got, want)
	}
}

// TestAnUnknownLevelPrintsAsInfo pins that a level the package does not know is a neutral
// fact, never a pass.
func TestAnUnknownLevelPrintsAsInfo(t *testing.T) {
	s, buf := newSink()
	s.KVRowAt(output.Level(99), 1, "k", "v")
	s.KVRowAt(output.Level(-5), 1, "k", "v")
	s.TaggedTable(nil, []output.Row{{Level: output.Level(99), Cells: []string{"x"}}})
	want := text("[info] k : v", "[info] k : v", "[info] x")
	if got := buf.String(); got != want {
		t.Errorf("unknown level =\n%q\nwant\n%q", got, want)
	}
}

// TestGroupPrintsTheExample pins a report with two groups, byte for byte: the heading, the
// tags in their own column and the rows two columns further in.
func TestGroupPrintsTheExample(t *testing.T) {
	s, buf := newSink()
	s.KVRowAt(output.LevelOK, 21, "health", "UP")
	g := s.Group("connections")
	g.KVRowAt(output.LevelWarn, 6, "solace", "DOWN")
	g = s.Group("workflows")
	g.KVRowAt(output.LevelOK, 1, "0", "running")
	g.KVRowAt(output.LevelFail, 1, "1", "running (binder solace: DOWN)")
	want := text(
		"[ ok ] health                : UP",
		"       connections",
		"[warn]   solace : DOWN",
		"       workflows",
		"[ ok ]   0 : running",
		"[fail]   1 : running (binder solace: DOWN)",
	)
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

// TestGroupsNestTwoColumnsEach: a group of a group moves its heading by the first indent and
// its rows by both, and the outer sink is not moved by either.
func TestGroupsNestTwoColumnsEach(t *testing.T) {
	s, buf := newSink()
	a := s.Group("a")
	b := a.Group("b")
	b.KVRowAt(output.LevelNone, 1, "k", "v")
	a.KVRowAt(output.LevelOK, 1, "k", "v")
	s.KVRowAt(output.LevelOK, 1, "k", "v")
	want := text(
		spaces(7)+"a",
		spaces(9)+"b",
		spaces(7)+spaces(4)+"k : v",
		"[ ok ]   k : v",
		"[ ok ] k : v",
	)
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

// TestTaggedTableInAGroup: the header and every row of a tagged table start two columns
// further in, a LevelNone row too, and the tags stay in their column.
func TestTaggedTableInAGroup(t *testing.T) {
	s, buf := newSink()
	g := s.Group("workflows")
	g.TaggedTable([]string{"ID", "STATE"}, []output.Row{
		{Level: output.LevelOK, Cells: []string{"0", "running"}},
		{Level: output.LevelNone, Cells: []string{"10", "stopped"}},
	})
	want := text(
		spaces(7)+"workflows",
		spaces(9)+"ID  STATE",
		"[ ok ]   0   running",
		spaces(9)+"10  stopped",
	)
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

// TestFurtherLinesOfAValueInAGroup: in a group the ">" of a tagged row stays in its column
// and the value continues in the value column, two columns further in; an untagged row has no
// ">".
func TestFurtherLinesOfAValueInAGroup(t *testing.T) {
	s, buf := newSink()
	g := s.Group("g")
	g.KVRowAt(output.LevelFail, 3, "key", "one\ntwo")
	g.KVRowAt(output.LevelNone, 3, "key", "one\ntwo")
	want := text(
		spaces(7)+"g",
		"[fail]   key : one",
		spaces(5)+"> "+spaces(8)+"two",
		spaces(9)+"key : one",
		spaces(15)+"two",
	)
	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

// TestOtherMethodsAreUnchangedOnAGroupedSink: every method but KVRowAt and TaggedTable prints
// on a grouped sink what it prints on the sink it came from.
func TestOtherMethodsAreUnchangedOnAGroupedSink(t *testing.T) {
	run := func(s *output.Sink) {
		s.Line("line")
		s.Step("step")
		s.OK("ok")
		s.Warn("warn")
		s.Fail("fail")
		s.Info("info")
		s.Skip("skip")
		s.Section("section")
		s.KVRow(3, "k", "v")
		s.KVBlock([]output.KV{{Key: "key", Value: "v"}})
		s.Table([]string{"A", "B"}, [][]string{{"1", "2"}})
		s.Result("what", errors.New("e"))
		_ = s.Summary("what", nil)
	}
	plain, pbuf := newSink()
	run(plain)
	base, gbuf := newSink()
	run(base.Group("g").Group("h"))
	want := text(spaces(7)+"g", spaces(9)+"h") + pbuf.String()
	if gbuf.String() != want {
		t.Errorf("grouped:\n%s\nwant:\n%s", gbuf.String(), want)
	}
}

// TestGroupCounting: the heading is not counted, the rows of a group count into the shared
// tally, Counting after Group keeps the indent, and a sink that discards still counts.
func TestGroupCounting(t *testing.T) {
	var tally output.Tally
	s, buf := newSink()
	c := s.Counting(&tally)
	g := c.Group("g")
	if tally.Failed() {
		t.Error("the heading was counted")
	}
	g.KVRowAt(output.LevelFail, 1, "k", "v")
	if !tally.Failed() {
		t.Error("a row of a group was not counted")
	}
	if err := s.Summary("x", &tally); err == nil {
		t.Error("the shared tally lost the row")
	}
	var t2 output.Tally
	late := s.Group("h").Counting(&t2)
	late.KVRowAt(output.LevelWarn, 1, "k", "v")
	if !strings.HasSuffix(buf.String(), "[warn]   k : v\n") {
		t.Errorf("Counting after Group lost the indent: %q", buf.String())
	}
	var t3 output.Tally
	d := output.New(nil).Counting(&t3).Group("g")
	d.KVRowAt(output.LevelFail, 1, "k", "v")
	var nilSink *output.Sink
	nilSink.Counting(&t3).Group("g").TaggedTable(nil, []output.Row{{Level: output.LevelFail, Cells: []string{"1"}}})
	if got := output.New(nil).Summary("x", &t3); got == nil || !strings.Contains(got.Error(), "2 rows failed") {
		t.Errorf("a discarding sink did not count through Group: %v", got)
	}
}

// TestGroupTitleIsShownEscaped: rule 5 and 6 for a group title; the heading stays one line
// and ends in no space.
func TestGroupTitleIsShownEscaped(t *testing.T) {
	s, buf := newSink()
	s.Group("a\nb\x1b[31m ")
	want := spaces(7) + "a\\nb\\x1b[31m\n"
	if buf.String() != want {
		t.Errorf("got %q, want %q", buf.String(), want)
	}
}

// TestNilSinkGroup: a nil sink and a sink over a nil writer discard a group without panicking.
func TestNilSinkGroup(t *testing.T) {
	var s *output.Sink
	g := s.Group("g")
	g.KVRowAt(output.LevelOK, 1, "k", "v")
	g.Group("h").TaggedTable([]string{"A"}, nil)
	output.New(nil).Group("g").KVRowAt(output.LevelOK, 1, "k", "v")
}
