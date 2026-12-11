package goldentest

import (
	"strings"
	"testing"
)

// eleven is eleven distinct lines, so a difference at line 12 has a full context.
const eleven = "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\nl11\n"

// TestDiffEqualTextsReportNothing: equal texts, empty ones included, give "".
func TestDiffEqualTextsReportNothing(t *testing.T) {
	for _, s := range []string{"", "\n", "a", "a\n", "a\n\n", "a\tb \r\n"} {
		if got := Diff(s, s); got != "" {
			t.Errorf("Diff(%q, %q) = %q, want an empty report", s, s, got)
		}
	}
}

// TestDiffReports pins every report shape in full: where the difference falls (zero
// to three context lines), which text ends first, an empty text, the final newline
// alone, characters the quoting makes visible (a character outside ASCII is shown as its
// escape), and a line printed whole.
func TestDiffReports(t *testing.T) {
	long := strings.Repeat("x", 500)
	for _, c := range []struct{ name, got, want, report string }{
		{
			"difference at line 1 has no context", "a\nb\n", "x\nb\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a"` + "\n" +
				`  want:   "x"`,
		},
		{
			"difference at line 2 has one context line", "a\nb\n", "a\nc\n",
			`first difference at line 2:` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "b"` + "\n" +
				`  want:   "c"`,
		},
		{
			"difference at line 3 has two context lines", "a\nb\nc\n", "a\nb\nd\n",
			`first difference at line 3:` + "\n" +
				`       1  "a"` + "\n" +
				`       2  "b"` + "\n" +
				`  got:    "c"` + "\n" +
				`  want:   "d"`,
		},
		{
			"difference at line 12 starts the context at line 9", eleven + "x\n", eleven + "y\n",
			`first difference at line 12:` + "\n" +
				`       9  "l9"` + "\n" +
				`      10  "l10"` + "\n" +
				`      11  "l11"` + "\n" +
				`  got:    "x"` + "\n" +
				`  want:   "y"`,
		},
		{
			"got ends first", "a\nb\n", "a\nb\nc\nd\n",
			`first difference at line 3: got has no line 3` + "\n" +
				`       1  "a"` + "\n" +
				`       2  "b"` + "\n" +
				`  want:   "c"`,
		},
		{
			"want ends first", "a\nb\nc\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "b"`,
		},
		{
			"an empty got against a non-empty want", "", "a\n",
			`first difference at line 1: got has no line 1` + "\n" +
				`  want:   "a"`,
		},
		{
			"an empty want against a non-empty got", "a\n", "",
			`first difference at line 1: want has no line 1` + "\n" +
				`  got:    "a"`,
		},
		{
			"a lone newline is one empty line", "\n", "",
			`first difference at line 1: want has no line 1` + "\n" +
				`  got:    ""`,
		},
		{
			"a real empty second line is a missing line", "a\n\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    ""`,
		},
		{
			"only got ends with a newline", "a\nb\n", "a\nb",
			`the texts differ only in the final newline: got ends with one and want does not`,
		},
		{
			"only want ends with a newline", "a\nb", "a\nb\n",
			`the texts differ only in the final newline: want ends with one and got does not`,
		},
		{
			"a tab is shown by the quoting", "a\tb\n", "a b\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a\tb"` + "\n" +
				`  want:   "a b"`,
		},
		{
			"a trailing space is shown by the quoting", "a \n", "a\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a "` + "\n" +
				`  want:   "a"`,
		},
		{
			"a carriage return is kept and shown", "a\r\nb\r\n", "a\nb\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a\r"` + "\n" +
				`  want:   "a"`,
		},
		{
			"a character outside ASCII is shown as its escape, in the context too",
			"caf\u00e9\nsol\u0430ce\n", "caf\u00e9\nsolace\n",
			`first difference at line 2:` + "\n" +
				`       1  "caf\u00e9"` + "\n" +
				`  got:    "sol\u0430ce"` + "\n" +
				`  want:   "solace"`,
		},
		{
			"got ends first and the want line holds a character outside ASCII",
			"a\n", "a\n\u2013\n",
			`first difference at line 2: got has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  want:   "\u2013"`,
		},
		{
			"want ends first and the got line holds a character outside ASCII",
			"a\n\U0001f600\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "\U0001f600"`,
		},
		{
			"a long line is printed whole", long + "y\n", long + "z\n",
			`first difference at line 1:` + "\n" +
				`  got:    "` + long + `y"` + "\n" +
				`  want:   "` + long + `z"`,
		},
	} {
		got := Diff(c.got, c.want)
		if got != c.report {
			t.Errorf("%s: Diff(%q, %q) =\n%s\nwant\n%s", c.name, c.got, c.want, got, c.report)
		}
		if strings.HasSuffix(got, "\n") {
			t.Errorf("%s: the report ends in a newline: %q", c.name, got)
		}
	}
}
