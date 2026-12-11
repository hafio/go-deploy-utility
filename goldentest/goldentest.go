// Package goldentest tells a golden-file test where two texts first part. Both tools
// report a mismatch through Diff, inside their own message, which names the stale file
// and says how to regenerate it; the package reads no file, owns no update flag and
// imports no testing, so each tool's test keeps its own flag and its own golden files.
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
	"fmt"
	"strings"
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
