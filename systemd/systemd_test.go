package systemd

import (
	"strings"
	"testing"
)

// TestNRestarts carries solmq-conn-util's TestSystemctlNRestarts answers: a count is read
// as it is, spaces and the newline trimmed.
func TestNRestarts(t *testing.T) {
	for out, want := range map[string]int{"7\n": 7, "0\n": 0, " 12 ": 12} {
		if got, err := ParseNRestarts(out); err != nil || got != want {
			t.Errorf("ParseNRestarts(%q) = %d, %v; want %d", out, got, err, want)
		}
	}
}

// TestParseNRestartsRefuses: an unknown unit answers nothing, and anything that is
// not a count is refused rather than read as zero.
func TestParseNRestartsRefuses(t *testing.T) {
	for _, out := range []string{"", "\n", "-1", "x", "7 restarts"} {
		_, err := ParseNRestarts(out)
		if err == nil {
			t.Errorf("ParseNRestarts(%q) must fail", out)
			continue
		}
		if !strings.Contains(err.Error(), "unit name") {
			t.Errorf("ParseNRestarts(%q) err = %v, want it to say what to check", out, err)
		}
	}
}

func TestParseLinger(t *testing.T) {
	for out, want := range map[string]string{
		"Linger=yes\n": "yes",
		"Linger=no\n":  "no",
		" Linger=yes ": "yes",
		"Linger=\n":    "",
		"odd answer":   "odd answer",
	} {
		if got := ParseLinger(out); got != want {
			t.Errorf("ParseLinger(%q) = %q, want %q", out, got, want)
		}
	}
}
