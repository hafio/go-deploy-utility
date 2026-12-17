// Package output is the one place a tool's printing conventions live. A tool builds one Sink
// over its stderr for progress and one over its stdout for reports, and prints through them.
//
// The look. A result is a bracket tag in lower case, six columns wide; a step is "::" set so
// that it ends in the column of a tag's "]"; a further line of a message starts with ">" in
// that same column. Every message starts in column 8:
//
//	[ ok ] podman 5.2.1, rootless
//	[warn] tls.stores.client: the certificate expires in 20 days
//	[fail] deploy podman: the image could not be pulled.
//	     > log in to the registry:
//	     > podman login registry.example.com
//	[info] image: solace/connector:3.1 (from the env file)
//	[skip] operator: not checked
//	    :: pulling the image
//	     > this can take a few minutes the first time
//
// A row of a report may have no tag (LevelNone): it is indented by the width of one, so the
// text of every row of a report starts in the same column. Group prints the heading of a set
// of rows and returns a Sink whose KVRowAt and TaggedTable rows start two columns further in;
// the tag stays in its column:
//
//	[ ok ] health                : UP
//	       connections
//	[warn]   solace : DOWN
//
// The rules, for every line the package prints:
//
//  1. One message, one write. Line, Step, a leveled line, Result, Section, Group, KVRow and
//     KVRowAt make one write each, further lines included. KVBlock, Table and TaggedTable make one
//     write per row. The package holds no lock: it is safe for several goroutines when the
//     writer is.
//  2. A line break in a message (\n or \r\n), for a row with a mark: the first line follows
//     the mark, and each further line starts with "     > " and continues in the message
//     column, or in the value column for a key and value row. The spaces and tabs a further
//     line starts with are removed. An empty further line is the ">" alone. Line breaks at
//     the end of the message are dropped.
//  3. A row without a mark (KVRow, KVBlock, KVRowAt with LevelNone): the further lines of a
//     value are indented to the value column, with no ">", their own leading spaces and tabs
//     removed.
//  4. Line prints a tool's own text: a line break starts a new line at the left edge and
//     leading spaces are kept. A value from outside the tool belongs in a marked row.
//  5. A line break in a key, a table cell, a section title or a group title is shown as \n
//     (or \r).
//  6. A control character other than a line break (charset.IsControl), an invisible format
//     character (charset.IsInvisible) and a byte that is not valid UTF-8 are shown escaped
//     (\t, \r, \x1b, \x7f, \u0085, \u202e; an invalid byte as \xNN). A backslash in the text
//     is left alone: this is for reading, not for parsing back.
//  7. No line ends in a space.
//  8. Widths count characters, not bytes.
//
// By rules 2 and 3 nothing but the package starts a line of a marked or a key and value row,
// so a value cannot forge a tag.
//
// The summary. A Tally counts the tagged rows a list of checks or a report printed, and a Sink
// made with Counting adds each row it prints to it: OK, Warn, Skip and Fail by their tag, and
// KVRowAt and TaggedTable rows by their level. [info] rows, untagged rows, steps, plain lines,
// section lines, group headings and the closing lines (Result and the summary's own) are not
// counted. A Sink that discards (a nil *Sink, a nil writer, a nil function) still counts, so a
// tool that runs silent still fails on a failed row. The counters are atomic and the package still holds no
// lock. Summary ends the list with a line of dashes headed "summary" and one closing line that
// carries every tally, in one write, and returns a *FailedError when a row failed. That
// closing line already says what failed, so a tool does not print the returned error again:
// Printed tells a tool's main so.
//
//	--- summary ------------------------------------------------
//	[fail] validate: 2 ok, 0 warn, 1 skip, 1 fail
//
// The package prints to the writer a tool hands in. It reads no flag, no config and no
// terminal, holds no variable, never ends the process, and does not wrap, read or reorder the
// output of a command. A tool that wants silence hands in a nil writer.
package output

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/hafio/go-deploy-utility/charset"
)

// The marks. Each tag is six columns and a space, so every message starts in column 8.
const (
	tagOK   = "[ ok ] "
	tagWarn = "[warn] "
	tagFail = "[fail] "
	tagInfo = "[info] "
	tagSkip = "[skip] "
	tagNone = "       "
)

// The mark of a step, the mark of a further line, and the column a message starts in.
const (
	stepMark  = "    :: "
	moreMark  = "     > "
	markWidth = 7
)

// SectionWidth is the total width of a Section header line, borders included.
const SectionWidth = 60

// Sink formats messages and hands each to one emitter. It holds nothing else but its tally and
// the indent of a group (Group), so constructing one is free and a caller never needs to
// cache it.
//
// The emitter is either a writer (New) or a line function (NewFunc). The second form exists
// for a tool whose clients take their progress channel as a `func(string, ...any)`: wrapping
// that func keeps every call site compiling while the formatting stays in this package.
//
// A nil *Sink, a Sink over a nil writer and a Sink over a nil function discard everything. One
// made with Counting still counts what it discards.
type Sink struct {
	emit   func(lines []string)
	tally  *Tally
	indent int // columns a group moves KVRowAt and TaggedTable rows in; the tag never moves
}

// Tally counts the tagged rows a list or a report printed. It is used through a pointer, and
// several sinks may count into one. The counters are atomic, so rows printed from several
// goroutines are each counted once.
type Tally struct {
	ok, warn, skip, fail atomic.Int64
}

// add counts one row of level l. Only the four tagged levels count; every other is ignored.
func (t *Tally) add(l Level) {
	if t == nil {
		return
	}
	switch l {
	case LevelOK:
		t.ok.Add(1)
	case LevelWarn:
		t.warn.Add(1)
	case LevelSkip:
		t.skip.Add(1)
	case LevelFail:
		t.fail.Add(1)
	}
}

// Failed reports whether a row tagged [fail] was counted. A nil Tally reports false.
func (t *Tally) Failed() bool { return t != nil && t.fail.Load() > 0 }

// Counting returns a Sink that prints as s does and counts each tagged row into t. The emitter
// is shared, so both print to the same place, and the indent of a group is kept. A nil t
// returns s unchanged; a nil s returns a Sink that discards and still counts.
func (s *Sink) Counting(t *Tally) *Sink {
	if t == nil {
		return s
	}
	if s == nil {
		return &Sink{tally: t}
	}
	return &Sink{emit: s.emit, tally: t, indent: s.indent}
}

// count adds one row of level l to the sink's tally, if it has one.
func (s *Sink) count(l Level) {
	if s == nil {
		return
	}
	s.tally.add(l)
}

// pad is the indent of a group as spaces; a nil Sink has none.
func (s *Sink) pad() string {
	if s == nil {
		return ""
	}
	return strings.Repeat(" ", s.indent)
}

// Group prints title as the heading of a group of report rows: the width of a tag in spaces,
// the indent s already has, then the title, escaped as a section title is (rule 5). It is one
// write and is not counted. The Sink it returns shares the emitter and the tally of s, and
// its KVRowAt and TaggedTable rows (LevelNone too, and the header) start two columns further
// in, the tag staying in its column. Groups nest, each two columns further. Every other
// method prints as on s. A nil s returns nil, which discards.
func (s *Sink) Group(title string) *Sink {
	if s == nil {
		return nil
	}
	s.put([]string{trim(tagNone + s.pad() + esc(title))})
	return &Sink{emit: s.emit, tally: s.tally, indent: s.indent + 2}
}

// New builds a Sink that writes to w. Each message is one Write of its lines, each ended by
// a newline. A nil w discards.
func New(w io.Writer) *Sink {
	if w == nil {
		return &Sink{}
	}
	return &Sink{emit: func(lines []string) {
		_, _ = w.Write([]byte(strings.Join(lines, "\n") + "\n"))
	}}
}

// NewFunc builds a Sink over a line function. f is called once per printed line, with the
// format "%s" and the finished line, so a percent sign in a message is never read as a verb.
// The line has no trailing newline. A nil f discards.
func NewFunc(f func(format string, args ...any)) *Sink {
	if f == nil {
		return &Sink{}
	}
	return &Sink{emit: func(lines []string) {
		for _, l := range lines {
			f("%s", l)
		}
	}}
}

// put hands one finished message to the emitter.
func (s *Sink) put(lines []string) {
	if s == nil || s.emit == nil {
		return
	}
	s.emit(lines)
}

// Level is the verdict a report row carries. It exists so a reader can tell what the tool
// actually CHECKED from what it merely read out of the env file -- a report where both look
// alike invites trusting a value nobody verified.
//
// The meanings are deliberately conservative, because a tag that cries wolf is worse than no
// tag:
//
//   - LevelInfo -- a neutral fact. Echoed config, or a resource whose state carries no health
//     meaning. NOT a judgement.
//   - LevelOK   -- checked, and in its expected steady state.
//   - LevelWarn -- checked, exists, but not in that state yet or no longer: Pending, a
//     LoadBalancer with no address, replicas short. Worth a look, not necessarily wrong.
//   - LevelFail -- checked, and in a state that needs intervention.
//   - LevelSkip -- not checked, and the report says so rather than implying pass.
//
// LevelSkip sits between LevelWarn and LevelFail, NOT above LevelFail. The worst-of idiom
// ("if row.Level > worst") folds a whole section down to its single worst row, and ranking
// Skip as the highest value would let one row nobody checked outrank a row that was checked
// and found broken -- a real failure hiding behind "not checked" is worse than the reverse.
// Skip still outranks Warn: a row skipped outright withholds more information than one that
// was checked and merely raised a caution.
//
// A value this package does not know prints as LevelInfo. LevelNone is below every other
// level, so it never wins the worst-of fold.
type Level int

// The levels, from the least to the most severe.
const (
	LevelInfo Level = iota
	LevelOK
	LevelWarn
	LevelSkip
	LevelFail
)

// LevelNone is a row with no tag. It is indented by the width of one, so its text starts in
// the column of a tagged row's. It applies to KVRowAt and TaggedTable.
const LevelNone Level = -1

// lead is the mark of a row at level l, a space included.
func lead(l Level) string {
	switch l {
	case LevelNone:
		return tagNone
	case LevelOK:
		return tagOK
	case LevelWarn:
		return tagWarn
	case LevelFail:
		return tagFail
	case LevelSkip:
		return tagSkip
	default:
		return tagInfo
	}
}

// Line prints a tool's own text, with no mark. A line break starts a new line at the left
// edge and leading spaces are kept (rule 4); control characters are still escaped.
func (s *Sink) Line(format string, args ...any) {
	parts := split(fmt.Sprintf(format, args...))
	for i, p := range parts {
		parts[i] = trim(esc(p))
	}
	s.put(parts)
}

// Step announces one phase of work: "    :: <text>".
func (s *Sink) Step(format string, args ...any) {
	s.put(layout(stepMark, moreMark, markWidth, fmt.Sprintf(format, args...)))
}

// OK prints a "[ ok ] <text>" line: checked, and as expected.
func (s *Sink) OK(format string, args ...any) { s.marked(LevelOK, fmt.Sprintf(format, args...)) }

// Warn prints a "[warn] <text>" line: worth a look, not necessarily wrong.
func (s *Sink) Warn(format string, args ...any) { s.marked(LevelWarn, fmt.Sprintf(format, args...)) }

// Fail prints a "[fail] <text>" line: needs intervention.
func (s *Sink) Fail(format string, args ...any) { s.marked(LevelFail, fmt.Sprintf(format, args...)) }

// Info prints an "[info] <text>" line: a neutral fact.
func (s *Sink) Info(format string, args ...any) { s.marked(LevelInfo, fmt.Sprintf(format, args...)) }

// Skip prints a "[skip] <text>" line: work deliberately not done, which is neither a success
// nor a failure and must not be read as either.
func (s *Sink) Skip(format string, args ...any) { s.marked(LevelSkip, fmt.Sprintf(format, args...)) }

// marked counts a row of level l and prints it.
func (s *Sink) marked(l Level, text string) {
	s.count(l)
	s.mark(l, text)
}

// mark prints text behind the mark of level l, further lines behind the further mark. It does
// not count.
func (s *Sink) mark(l Level, text string) {
	s.put(layout(lead(l), moreMark, markWidth, text))
}

// Result is the closing line of a command that changes something. A nil err prints
// "[ ok ] <what>". Otherwise it prints "[fail] <what>: <err>", or "[fail] <err>" when what is
// empty. what and err are data, never a format. The line is not counted.
func (s *Sink) Result(what string, err error) {
	if err == nil {
		s.mark(LevelOK, what)
		return
	}
	msg := err.Error()
	if what != "" {
		msg = what + ": " + msg
	}
	s.mark(LevelFail, msg)
}

// Summary prints the closing two lines of a list of checks or a report, in one write: a line of
// dashes headed "summary", filled to SectionWidth, and one line with every tally of t,
//
//	--- summary ------------------------------------------------
//	[ ok ] validate: 3 ok, 1 warn, 1 skip, 0 fail
//
// The closing line is tagged [fail] when a row failed and [ ok ] otherwise, and carries no
// "<what>: " when what is empty. what is data, never a format. The closing line is not counted.
// A nil t reads as four zeros. It returns nil when no row failed, otherwise a *FailedError;
// a Sink that discards prints nothing and still returns the failure.
func (s *Sink) Summary(what string, t *Tally) error {
	var ok, warn, skip, fail int64
	if t != nil {
		ok, warn, skip, fail = t.ok.Load(), t.warn.Load(), t.skip.Load(), t.fail.Load()
	}
	l := LevelOK
	if fail != 0 {
		l = LevelFail
	}
	text := fmt.Sprintf("%d ok, %d warn, %d skip, %d fail", ok, warn, skip, fail)
	if what != "" {
		text = what + ": " + text
	}
	head := "--- summary "
	head += strings.Repeat("-", SectionWidth-utf8.RuneCountInString(head))
	s.put(append([]string{head}, layout(lead(l), moreMark, markWidth, text)...))
	if fail == 0 {
		return nil
	}
	return &FailedError{What: what, Failed: int(fail)}
}

// FailedError is what Summary returns when a row failed. Its text is for a log: the rows are
// already on the screen.
type FailedError struct {
	What   string
	Failed int
}

// Error reads "<What>: 1 row failed; see the rows marked [fail] above", "N rows failed" for
// more than one, and without "<What>: " when What is empty.
func (e *FailedError) Error() string {
	msg := fmt.Sprintf("%d rows failed; see the rows marked [fail] above", e.Failed)
	if e.Failed == 1 {
		msg = "1 row failed; see the rows marked [fail] above"
	}
	if e.What != "" {
		msg = e.What + ": " + msg
	}
	return msg
}

// Printed reports whether err is already on the screen as a summary's closing line: a
// *FailedError anywhere in its chain. A tool's main prints its own line for any other error.
func Printed(err error) bool {
	var f *FailedError
	return errors.As(err, &f)
}

// Section prints a report header padded to SectionWidth:
//
//	=== connector ==============================================
//
// A title long enough to fill the width is printed whole rather than truncated: a header
// exists to name the block, and a clipped name names nothing.
func (s *Sink) Section(title string) {
	head := "=== " + esc(title) + " "
	if n := SectionWidth - utf8.RuneCountInString(head); n > 0 {
		head += strings.Repeat("=", n)
	}
	s.put([]string{trim(head)})
}

// KV is one row of a key and value block.
type KV struct{ Key, Value string }

// KVBlock prints rows as "<key> : <value>" at the left edge, every key padded to the longest
// key in THIS block. The alignment is computed, never hand-counted, so a longer key cannot
// leave the column ragged. One write per row.
func (s *Sink) KVBlock(rows []KV) {
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(esc(r.Key)))
	}
	for _, r := range rows {
		s.KVRow(width, r.Key, r.Value)
	}
}

// KVRow prints one key and value row at the left edge, the key padded to width. A key longer
// than width is printed whole. It exists for the reports whose rows are produced by SEVERAL
// calls, where no single call site can see every key: such a report names its width once, as
// a constant. An empty value, or one of white space only, prints "-".
func (s *Sink) KVRow(width int, key, value string) {
	s.put(kvRow("", "", width, key, value))
}

// KVRowAt prints a key and value row behind the tag of level l:
//
//	[ ok ] storage class : standard
//
// It is KVRow with the tag column, for the reports where the distinction between "checked"
// and "echoed" is the point. With LevelNone the row has no tag and is indented by the width of
// one. The value column is the tag column plus the key width plus three, and moves in with a
// Group.
func (s *Sink) KVRowAt(l Level, width int, key, value string) {
	more := moreMark
	if l == LevelNone {
		more = ""
	}
	s.count(l)
	s.put(kvRow(lead(l)+s.pad(), more, width, key, value))
}

// kvRow builds a key and value row. head is the text before the key, more the text before
// each further line of the value.
func kvRow(head, more string, width int, key, value string) []string {
	k := esc(key)
	n := utf8.RuneCountInString(k)
	width = max(width, n)
	first := head + k + strings.Repeat(" ", width-n) + " : "
	return layout(first, more, len(head)+width+3, orDash(value))
}

// Row is one TaggedTable row: a verdict plus the cells.
type Row struct {
	Level Level
	Cells []string
}

// Table prints a header line and the rows, each column padded to the widest cell in it, the
// header included. Columns are two spaces apart and the last cell of a line is never padded.
// An empty body cell prints "-", and a row shorter than the widest is filled with "-". The
// column count is the larger of the header length and the longest row. With a nil or empty
// header no header line is printed. One write per line.
func (s *Sink) Table(header []string, rows [][]string) {
	head, body := table(header, rows)
	if len(header) > 0 {
		s.put([]string{trim(head)})
	}
	for _, b := range body {
		s.put([]string{trim(b)})
	}
}

// TaggedTable is Table with a leading verdict column. The header is indented by the width of
// a tag so its titles line up over the cells rather than over the tags; a row with LevelNone
// is indented the same way. One write per line.
func (s *Sink) TaggedTable(header []string, rows []Row) {
	cells := make([][]string, len(rows))
	for i, r := range rows {
		cells[i] = r.Cells
	}
	head, body := table(header, cells)
	if len(header) > 0 {
		s.put([]string{trim(tagNone + s.pad() + head)})
	}
	for i, b := range body {
		s.count(rows[i].Level)
		s.put([]string{trim(lead(rows[i].Level) + s.pad() + b)})
	}
}

// table renders a header and rows as padded lines. The header is not filled; the body rows
// are filled to the column count with "-".
func table(header []string, rows [][]string) (string, []string) {
	h := make([]string, len(header))
	n := len(header)
	for i, c := range header {
		h[i] = esc(c)
	}
	for _, r := range rows {
		n = max(n, len(r))
	}
	widths := make([]int, n)
	note := func(cells []string) {
		for i, c := range cells {
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
	}
	note(h)
	grid := make([][]string, len(rows))
	for i, r := range rows {
		grid[i] = make([]string, n)
		for j := range grid[i] {
			grid[i][j] = "-"
			if j < len(r) {
				grid[i][j] = esc(orDash(r[j]))
			}
		}
		note(grid[i])
	}
	body := make([]string, len(grid))
	for i, g := range grid {
		body[i] = joinCells(g, widths)
	}
	return joinCells(h, widths), body
}

// joinCells joins cells at the given widths, two spaces apart, the last one unpadded.
func joinCells(cells []string, widths []int) string {
	var b strings.Builder
	for i, c := range cells {
		b.WriteString(c)
		if i < len(cells)-1 {
			b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)) + "  ")
		}
	}
	return b.String()
}

// layout renders text as the lines of one message. head leads the first line. Each further
// line is led by more and then padded with spaces to column col, its own leading spaces and
// tabs removed. Every line is escaped, and none ends in a space.
func layout(head, more string, col int, text string) []string {
	parts := split(text)
	out := make([]string, len(parts))
	out[0] = trim(head + esc(parts[0]))
	for i := 1; i < len(parts); i++ {
		p := strings.TrimLeft(parts[i], " \t")
		out[i] = trim(more + strings.Repeat(" ", col-len(more)) + esc(p))
	}
	return out
}

// split breaks text at \n and \r\n and drops the line breaks at its end. It always returns at
// least one line. A lone \r stays in the text for esc to show.
func split(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

// orDash returns "-" for a value or a cell with no text in it: empty, or white space only.
func orDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

// trim removes the spaces at the end of a line (rule 7).
func trim(line string) string { return strings.TrimRight(line, " ") }

// esc shows a control character, an invisible format character and a byte that is not valid
// UTF-8 in escaped form (rule 6). Everything else is copied unchanged.
func esc(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&b, "\\x%02x", s[i])
		case charset.IsControl(r) || charset.IsInvisible(r):
			q := strconv.QuoteRuneToASCII(r)
			b.WriteString(q[1 : len(q)-1])
		default:
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}
