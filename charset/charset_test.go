package charset_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/charset"
)

// TestIsControl: C0, DEL and C1 are control characters, and the rune either side of each
// range is not. NEL is one, and has its own test.
func TestIsControl(t *testing.T) {
	for r, want := range map[rune]bool{
		0x00: true, 0x09: true, 0x1f: true, 0x7f: true, 0x80: true, 0x9b: true, 0x9f: true,
		0x20: false, 'a': false, 0x7e: false, 0xa0: false, 0x2028: false,
	} {
		if got := charset.IsControl(r); got != want {
			t.Errorf("IsControl(U+%04X) = %v, want %v", r, got, want)
		}
	}
}

// TestIsControlNEL: NEL (U+0085) is a control character here (N13), so a value that
// allows spaces and has no whitespace test after it cannot carry one into an artifact or
// a log line.
func TestIsControlNEL(t *testing.T) {
	if !charset.IsControl(0x85) {
		t.Error("IsControl(U+0085) = false, want true")
	}
	if got := strings.IndexFunc("a\u0085b", charset.IsControl); got != 1 {
		t.Errorf("IndexFunc found NEL at %d, want 1", got)
	}
}

// TestIsInvisible: the Unicode format characters are invisible; ordinary text, a hair
// space (whitespace, not a format character) and NEL are not.
func TestIsInvisible(t *testing.T) {
	for r, want := range map[rune]bool{
		0x200b: true, 0xfeff: true, 0x202e: true, 0xad: true,
		'a': false, 0x200a: false, 0x85: false,
	} {
		if got := charset.IsInvisible(r); got != want {
			t.Errorf("IsInvisible(U+%04X) = %v, want %v", r, got, want)
		}
	}
}

// TestIsSpace: the whole Unicode White_Space property, so the list form of a command
// refuses what the string form would split apart.
func TestIsSpace(t *testing.T) {
	for r, want := range map[rune]bool{
		' ': true, '\t': true, '\n': true, 0xa0: true, 0x2003: true, 0x3000: true, 0x85: true,
		'a': false, '_': false, 0x200b: false,
	} {
		if got := charset.IsSpace(r); got != want {
			t.Errorf("IsSpace(U+%04X) = %v, want %v", r, got, want)
		}
	}
}

// TestUnsafeChars: the set is the shell syntax, quotes and backslash, tilde is not in it
// (its rule is positional), and the path separators are the two slashes.
func TestUnsafeChars(t *testing.T) {
	if want := "\"'`$;|&<>()*?[]{}#!\\"; charset.UnsafeChars != want {
		t.Errorf("UnsafeChars = %q, want %q", charset.UnsafeChars, want)
	}
	if strings.Contains(charset.UnsafeChars, "~") {
		t.Error("UnsafeChars contains '~'; the tilde rule is positional")
	}
	if charset.PathSeparators != `/\` {
		t.Errorf("PathSeparators = %q", charset.PathSeparators)
	}
}

// TestCheckValue: what a bare value may and may not be, with the offset or code point
// the message gives. An embedded '~', a leading '-' and a literal U+FFFD are fine.
func TestCheckValue(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "UTC", ""},
		{"leading dash", "-Xmx512m", ""},
		{"embedded tilde", "C:/Users/RUNNER~1/x", ""},
		{"non-ASCII text", "caf\u00e9", ""},
		{"a literal U+FFFD is text", "a\ufffdb", ""},
		{"empty", "", "tool.value is empty"},
		{"control", "a\x1bb", "control character (0x1b) at offset 1"},
		{"C1 control", "a\u009bb", "control character (0x9b) at offset 1"},
		{"NEL", "a\u0085b", "control character (0x85) at offset 1"},
		{"space", "a b", "whitespace at offset 1"},
		{"no-break space", "a\u00a0b", "whitespace at offset 1"},
		{"invisible", "a\u200bb", "invisible formatting character (U+200B) at offset 1"},
		{"invalid UTF-8", "a\xffb", "not valid UTF-8 (bad byte at offset 1)"},
		{"leading tilde", "~/x", "starts with '~'"},
		{"bare tilde", "~", "starts with '~'"},
	}
	for _, c := range charset.UnsafeChars {
		tests = append(tests, struct {
			name string
			in   string
			want string
		}{"unsafe " + string(c), "a" + string(c) + "b", "unsafe set at offset 1"})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := charset.CheckValue("tool.value", tt.in)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("CheckValue(%q) = %v, want nil", tt.in, err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("CheckValue(%q) = %v, want an error containing %q", tt.in, err, tt.want)
			}
		})
	}
}

// TestCheckValueNoEcho: a refusal built around the marker names the field and the rule
// and shows neither the marker nor the whole input, since the value may be a secret
// pasted into the wrong key.
func TestCheckValueNoEcho(t *testing.T) {
	for _, in := range []string{
		"hunter2\x1b", "hunter2 x", "hunter2\u200b", "hunter2\xff", "hunter2;", "hunter2\u0085", "~hunter2",
	} {
		err := charset.CheckValue("tool.value", in)
		if err == nil {
			t.Errorf("CheckValue(%q) accepted a bad value", in)
			continue
		}
		msg := err.Error()
		if strings.Contains(msg, "hunter2") || strings.Contains(msg, in) {
			t.Errorf("CheckValue(%q) = %q, which shows the value", in, msg)
		}
		if !strings.HasPrefix(msg, "tool.value ") {
			t.Errorf("CheckValue(%q) = %q, want the field named first", in, msg)
		}
	}
}
