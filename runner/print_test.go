package runner_test

import (
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
)

// TestDisplayQuoteIsQuote: DisplayQuote is Quote under its final name, so the two agree on
// every command line, and each quotes as the existing table of echo_test.go says.
func TestDisplayQuoteIsQuote(t *testing.T) {
	tests := []struct {
		name string
		prog string
		args []string
		want string
	}{
		{"plain", "kubectl", []string{"apply", "-f", "-"}, "kubectl apply -f -"},
		{"space", "docker", []string{"run", "hello world"}, "docker run 'hello world'"},
		{"shell syntax and a leading tilde", "echo", []string{"$HOME", "~/x"}, "echo '$HOME' '~/x'"},
		{"embedded quote", "echo", []string{"it's"}, `echo 'it'\''s'`},
		{"unprintable", "echo", []string{"a\x1bb"}, `echo "a\x1bb"`},
		{"empty argument", "echo", []string{""}, "echo ''"},
		{"empty name", "", nil, "''"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runner.DisplayQuote(tt.prog, tt.args...)
			if got != tt.want {
				t.Errorf("DisplayQuote = %q, want %q", got, tt.want)
			}
			if q := runner.Quote(tt.prog, tt.args...); q != got {
				t.Errorf("Quote = %q, DisplayQuote = %q; want the same", q, got)
			}
		})
	}
}

// printableRows are the rows both Printable tests share: a row's want is what Printable
// returns; PrintableLines differs only where a newline or tab is in the input.
var printableRows = []struct{ in, want string }{
	{"solace/pubsub:10.10", "solace/pubsub:10.10"},
	{"exited\x1b[2J", "exited[2J"},
	{"a\x00b\x7fc", "abc"},
	{"csi\xc2\x9b31m", "csi31m"},
	{"caf\xc3\xa9", "caf\xc3\xa9"},
	{"evil\u202etxt.exe", "eviltxt.exe"},
	{"zero\u200bwidth", "zerowidth"},
	{"\ufeffbom", "bom"},
	{"next\u0085line", "nextline"},
	{"carriage\rreturn", "carriagereturn"},
	{"", ""},
}

// TestPrintable is inspect's TestPrintable over runner.Printable: the rows of that test,
// plus NEL (a control character here), a carriage return, and a newline, which goes.
func TestPrintable(t *testing.T) {
	for _, tt := range append(printableRows, struct{ in, want string }{"line\nbreak", "linebreak"}) {
		if got := runner.Printable(tt.in); got != tt.want {
			t.Errorf("Printable(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestPrintableLines: the same rule with a newline and a tab kept, so captured text keeps
// its lines; a carriage return and every other control still go.
func TestPrintableLines(t *testing.T) {
	for _, tt := range printableRows {
		if got := runner.PrintableLines(tt.in); got != tt.want {
			t.Errorf("PrintableLines(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
	for _, tt := range []struct{ in, want string }{
		{"first\r\nsecond\n", "first\nsecond\n"},
		{"col1\tcol2", "col1\tcol2"},
		{"red\x1b[31m\x00end", "red[31mend"},
	} {
		if got := runner.PrintableLines(tt.in); got != tt.want {
			t.Errorf("PrintableLines(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
