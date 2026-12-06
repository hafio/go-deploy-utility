package runner

import (
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
)

// DisplayQuote renders a command line for display, one token at a time. Display only:
// nothing that runs ever goes through it. It is Quote under its final name; Quote
// stays, and calls this, until the last adoption step.
func DisplayQuote(name string, args ...string) string {
	var b strings.Builder
	b.WriteString(quoteTok(name))
	for _, a := range args {
		b.WriteByte(' ')
		b.WriteString(quoteTok(a))
	}
	return b.String()
}

// Printable drops every control character and every format character (category Cf)
// from s. Names, statuses, error text and mount paths come from the engine, about a
// container the tool did not necessarily create. A terminal escape inside one would
// be acted on by the terminal that prints it, and a bidi override or a zero-width
// character makes the line read differently from its bytes.
func Printable(s string) string { return keepPrintable(s, "") }

// PrintableLines is Printable for text of several lines: a newline and a tab stay, so
// a captured stderr keeps its shape. A carriage return is dropped with the rest.
func PrintableLines(s string) string { return keepPrintable(s, "\n\t") }

// keepPrintable drops the runes Printable drops, except those named in keep.
func keepPrintable(s, keep string) string {
	return strings.Map(func(r rune) rune {
		if (charset.IsControl(r) || charset.IsInvisible(r)) && !strings.ContainsRune(keep, r) {
			return -1
		}
		return r
	}, s)
}
