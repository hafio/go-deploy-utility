// Package charset holds the character rules every other package of the module
// shares: which runes are control characters, which are invisible, which are
// whitespace, which ASCII characters no command token or host path may carry, and
// CheckValue, the check for a plain value that is written bare, and CheckHostPath, the
// gate for a host path that lands in a mount line.
//
// It imports nothing of the module, so the command guard (execguard), the runner,
// the renderers and the clients can all use it without depending on one another.
// execguard re-exports each name under its old spelling until the last adoption
// step, so no tool changes yet.
package charset

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// UnsafeChars are the characters no command token may carry. Under argv exec none
// of them is an injection -- exec never involves a shell, so ';' is an ordinary
// filename character -- but a token holding one is inert only as long as it stays
// in an argv. The same tokens reach log lines, echoed output pasted into tickets,
// and rendered compose and quadlet artifacts, so they are refused at the boundary
// instead of being escaped correctly by every consumer forever.
//
// Backslash is included, which means a Windows path cannot appear in any token.
// That is not a loss for argv[0], which may not be a path at all, and a flag value
// takes forward slashes: kubectl, docker and podman all accept
// `C:/Users/you/.kube/config`. The error message says so.
//
// Tilde is deliberately not included, and the reason is positional. A leading
// tilde is refused by its own rule, because nothing downstream expands one: exec
// involves no shell, so `--kubeconfig ~/kc` would hand the CLI a directory
// literally named `~`. An embedded tilde has to be allowed, because a real
// Windows home directory is routinely an 8.3 short name (`C:/Users/RUNNER~1/...`),
// which is also what a tool's own leading-tilde expansion produces there.
//
// A tool's host-path gate may derive its own set from this one, so the charset
// keeps a single definition.
const UnsafeChars = "\"'`$;|&<>()*?[]{}#!\\"

// PathSeparators are the characters that make a token a path rather than a bare
// name. Both are rejected on every platform: an env file that ships alongside a
// `./kubectl` must not be able to point at it, and a Windows-only check would let
// the same file do exactly that when carried to Linux.
const PathSeparators = `/\`

// IsControl reports the control characters no token may carry: C0, DEL and C1,
// which includes NEL (U+0085). C1 matters beyond tidiness: U+009B is a CSI to a
// terminal that honours C1, so a token carrying one can rewrite the log line it is
// printed in, and NEL ends a line for a YAML reader.
func IsControl(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}

// IsInvisible reports the Unicode format characters (category Cf): zero-width
// spaces and joiners, bidirectional overrides, the soft hyphen and their
// relatives. They split nothing under argv exec; what makes them unacceptable is
// that they are invisible. A token that renders identically to a legitimate one,
// in a review, a log line or a transcript pasted into a ticket, defeats the
// reading this package asks an operator to do. Nothing legitimate needs one.
func IsInvisible(r rune) bool { return unicode.Is(unicode.Cf, r) }

// IsSpace reports the whitespace a single argument may not contain, over the
// whole Unicode White_Space property. A command written as one string is split
// with strings.Fields, which is Unicode-aware, so an ASCII-only test would accept
// through the list form exactly what the string form splits apart.
func IsSpace(r rune) bool { return unicode.IsSpace(r) }

// CheckValue checks a plain value that is written bare into a command, a log line
// or an artifact: a time zone, a java option, a name. It must be valid UTF-8, must
// not be empty, and may carry no control, whitespace or invisible character and
// none of UnsafeChars. A leading '~' is refused, since nothing downstream expands
// it; an embedded '~' and a leading '-' pass. field names the value in the message.
//
// The error names the field, the rule and the offset or code point, never the
// value, which may be a secret pasted into the wrong key.
func CheckValue(field, v string) error {
	if v == "" {
		return fmt.Errorf("%s is empty; give it a value", field)
	}
	for i, r := range v {
		if r == utf8.RuneError {
			if _, n := utf8.DecodeRuneInString(v[i:]); n == 1 {
				return fmt.Errorf("%s is not valid UTF-8 (bad byte at offset %d); a value must be text, so "+
					"save its source as UTF-8", field, i)
			}
		}
	}
	if j := strings.IndexFunc(v, IsControl); j >= 0 {
		c, _ := utf8.DecodeRuneInString(v[j:])
		return fmt.Errorf("%s contains a control character (0x%02x) at offset %d", field, c, j)
	}
	if j := strings.IndexFunc(v, IsSpace); j >= 0 {
		return fmt.Errorf("%s contains whitespace at offset %d; a bare value is one word", field, j)
	}
	if j := strings.IndexFunc(v, IsInvisible); j >= 0 {
		c, _ := utf8.DecodeRuneInString(v[j:])
		return fmt.Errorf("%s contains an invisible formatting character (U+%04X) at offset %d; it cannot "+
			"be seen in a review or a log line", field, c, j)
	}
	if j := strings.IndexAny(v, UnsafeChars); j >= 0 {
		return fmt.Errorf("%s contains a character from the unsafe set at offset %d; remove it, or write the "+
			"value so that it needs none", field, j)
	}
	if strings.HasPrefix(v, "~") {
		return fmt.Errorf("%s starts with '~', which nothing downstream expands; write the path out in full", field)
	}
	return nil
}

// CheckHostPath is the one gate for a host path that lands in a mount source (a
// compose volume, a quadlet Volume= line, a file the tool opens). It runs after the
// tool has expanded a leading '~' and before a relative path is rebased. The path must
// be valid UTF-8 and hold no control, invisible or whitespace character, none of
// UnsafeChars except the backslash (a Windows path is a path), and no leading '~': one
// that survives the expansion would name a directory literally called '~'. An embedded
// '~' is an 8.3 short name and passes, and so does a colon: the renderer decides what a
// colon does to its line.
//
// An empty path passes: whether a field may be empty is the mandatory-field check's
// question. field names the value in the message; the message never shows the path.
func CheckHostPath(field, p string) error {
	if p == "" {
		return nil
	}
	if !utf8.ValidString(p) {
		return fmt.Errorf("%s is not valid UTF-8; re-save its source as UTF-8", field)
	}
	if j := strings.IndexFunc(p, IsControl); j >= 0 {
		c, _ := utf8.DecodeRuneInString(p[j:])
		return fmt.Errorf("%s contains a control character (0x%02x) at offset %d", field, c, j)
	}
	if j := strings.IndexFunc(p, IsInvisible); j >= 0 {
		c, _ := utf8.DecodeRuneInString(p[j:])
		return fmt.Errorf("%s contains an invisible formatting character (U+%04X) at offset %d; it cannot "+
			"be seen in a review or a log line", field, c, j)
	}
	if j := strings.IndexFunc(p, IsSpace); j >= 0 {
		return fmt.Errorf("%s contains whitespace at offset %d; a mount line is written as "+
			"source:target:options on one line, so a path with a space cannot be delimited", field, j)
	}
	if j := strings.IndexAny(p, strings.ReplaceAll(UnsafeChars, `\`, "")); j >= 0 {
		return fmt.Errorf("%s contains a character from the unsafe set at offset %d; it is written verbatim "+
			"into a compose file or quadlet unit, where it changes how the line is read", field, j)
	}
	if strings.HasPrefix(p, "~") {
		return fmt.Errorf("%s starts with '~', which nothing after this check expands; write the path out "+
			"in full, or expand the tilde before checking", field)
	}
	return nil
}
