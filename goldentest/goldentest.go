// Package goldentest tells a golden-file test where two texts first part, and checks a
// rendered text against its committed file. Diff reads no file: both tools may report a
// mismatch through it, inside their own message. File reads the committed file and, when
// told to, writes it. CheckASCII holds a text to printable ASCII.
//
// The package owns no update flag: whether File may rewrite a file is the caller's switch,
// passed as a parameter, so each tool's test keeps its own flag, its own golden files and
// its own hint on how to regenerate them. It imports atomicfile (File writes through it)
// and no testing.
//
// A text is a list of lines: an empty text has none, and otherwise one final newline
// ends the last line and adds no empty one. Every line is shown with %+q, so a tab, a
// trailing space or a carriage return can be seen and a character outside ASCII is shown
// as its escape (two lines that differ only by a look-alike letter do not print alike),
// and no line is clipped. The report never ends in a newline.
//
// With N the number of the first line (counted from 1) where the texts differ, the
// report has one of three shapes:
//
//	first difference at line 12:
//	       9  "    image: broker"
//	      10  "    ports:"
//	      11  "      - 8080:8080"
//	  got:    "      - 55555:55555"
//	  want:   "      - 55554:55555"
//
// up to three numbered lines before N, then the two lines; or, when one text has no
// line N, the header "first difference at line N: got has no line N" (or "want has
// no line N"), the same context and the one line that exists; or, when the lines are
// the same and only the final newline differs, one sentence that says which text ends
// with a newline.
package goldentest

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/hafio/go-deploy-utility/atomicfile"
)

// contextLines is how many equal lines are shown before the first difference.
const contextLines = 3

// Diff returns "" when got and want are equal, and otherwise a report of the first
// line where they part, in the shapes the package doc describes.
func Diff(got, want string) string {
	if got == want {
		return ""
	}
	g, w := lines(got), lines(want)
	i := 0
	for i < len(g) && i < len(w) && g[i] == w[i] {
		i++
	}
	if i == len(g) && i == len(w) {
		if strings.HasSuffix(got, "\n") {
			return "the texts differ only in the final newline: got ends with one and want does not"
		}
		return "the texts differ only in the final newline: want ends with one and got does not"
	}
	var b strings.Builder
	n := i + 1
	switch {
	case i == len(g):
		fmt.Fprintf(&b, "first difference at line %d: got has no line %d\n", n, n)
	case i == len(w):
		fmt.Fprintf(&b, "first difference at line %d: want has no line %d\n", n, n)
	default:
		fmt.Fprintf(&b, "first difference at line %d:\n", n)
	}
	for k := max(0, i-contextLines); k < i; k++ {
		fmt.Fprintf(&b, "%8d  %+q\n", k+1, g[k])
	}
	switch {
	case i == len(g):
		fmt.Fprintf(&b, "  want:   %+q", w[i])
	case i == len(w):
		fmt.Fprintf(&b, "  got:    %+q", g[i])
	default:
		fmt.Fprintf(&b, "  got:    %+q\n  want:   %+q", g[i], w[i])
	}
	return b.String()
}

// lines splits s on "\n" after dropping one final "\n"; an empty s has no lines.
func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// File compares got with the committed file at path and returns nil when they match.
//
// With update false, a file that cannot be read is an error that names the path and wraps
// the cause (errors.Is(err, fs.ErrNotExist) holds for a missing file), and a difference
// is an error that names the path and carries the report of Diff. With update true, a
// missing or different file is replaced by got through atomicfile.Install with mode 0644
// (missing directories are made, a link is refused) and its error is returned as it is; a
// file that already matches is not touched; a read error other than a missing file is
// returned as above.
//
// A CRLF in the committed file reads as LF, so a checkout that converted the line ends
// still matches; got is compared and written as it is. The update switch is the caller's
// own and the package registers no flag; the caller adds the hint on how to regenerate.
func File(path string, got []byte, update bool) error {
	data, err := os.ReadFile(path)
	if err != nil && !(update && errors.Is(err, fs.ErrNotExist)) {
		return fmt.Errorf("golden file %s: %w", path, err)
	}
	want := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	if err == nil && want == string(got) {
		return nil
	}
	if update {
		return atomicfile.Install(path, got, 0o644)
	}
	return fmt.Errorf("%s does not match what was rendered:\n%s", path, Diff(string(got), want))
}

// CheckASCII returns nil when every byte of text is printable ASCII (0x20 to 0x7e) or a
// newline. Otherwise the error is for the first byte that is not: its value, its line
// (counted from 1), its offset inside that line (counted from 0) and the whole line shown
// with %+q. A tab, a carriage return and DEL are refused.
func CheckASCII(text []byte) error {
	line, start := 1, 0
	for i, c := range text {
		switch {
		case c == '\n':
			line, start = line+1, i+1
		case c < 0x20 || c > 0x7e:
			end := bytes.IndexByte(text[start:], '\n')
			if end < 0 {
				end = len(text) - start
			}
			return fmt.Errorf("byte 0x%02x at line %d, offset %d is not printable ASCII: %+q",
				c, line, i-start, string(text[start:start+end]))
		}
	}
	return nil
}
