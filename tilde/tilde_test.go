package tilde_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/tilde"
)

// TestExpandTilde covers Expand directly: a home-directory seam so no case depends on the
// environment the test happens to run in.
func TestExpandTilde(t *testing.T) {
	home := func() (string, error) { return "/home/op", nil }

	accept := []struct{ in, want string }{
		{"", ""},
		{"certs/tls.crt", "certs/tls.crt"}, // no leading tilde: untouched
		{"~", "/home/op"},                  // bare tilde
		{"~/certs/tls.crt", "/home/op/certs/tls.crt"},
		// The backslash form, normalised to forward slashes, with the same answer on both
		// operating systems: the env file is authored on one OS and run on the other.
		{`~\certs\tls.crt`, "/home/op/certs/tls.crt"},
		// An embedded tilde -- an 8.3 short name -- is not a LEADING one and must
		// survive completely untouched, backslashes included.
		{`C:\Users\RUNNER~1\AppData\Local\Temp`, `C:\Users\RUNNER~1\AppData\Local\Temp`},
	}
	for _, tc := range accept {
		got, err := tilde.Expand("tls.cert", tc.in, home)
		if err != nil {
			t.Errorf("Expand(%q) = %v, want accepted", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Expand(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	t.Run("another user's home is refused, not guessed at", func(t *testing.T) {
		_, err := tilde.Expand("tls.cert", "~bob/certs", home)
		if err == nil {
			t.Fatal("~bob/certs must be refused: this tool has no notion of another account's home")
		}
		if !strings.Contains(err.Error(), "another account's home") {
			t.Errorf("error %q must say why, not just that it failed", err)
		}
	})

	t.Run("an unresolvable home directory is an error", func(t *testing.T) {
		broken := func() (string, error) { return "", fmt.Errorf("no HOME set") }
		if _, err := tilde.Expand("tls.cert", "~/certs", broken); err == nil {
			t.Error("an unresolvable home directory must fail rather than silently keep the literal ~")
		}
	})

	t.Run("a home directory containing whitespace is refused", func(t *testing.T) {
		// The real-world case: a Windows home like C:\Users\John Smith.
		spaced := func() (string, error) { return `C:\Users\John Smith`, nil }
		_, err := tilde.Expand("tls.cert", "~/certs", spaced)
		if err == nil {
			t.Fatal("an expanded value containing whitespace must be refused")
		}
		if !strings.Contains(err.Error(), "whitespace") {
			t.Errorf("error %q must say why", err)
		}
	})
}

// TestExpandDoesNotAskForTheHomeWithoutALeadingTilde: the home function is not called for
// an empty path, a plain one, an absolute one or an embedded tilde.
func TestExpandDoesNotAskForTheHomeWithoutALeadingTilde(t *testing.T) {
	home := func() (string, error) {
		t.Error("the home directory was asked for, but the path has no leading tilde")
		return "/home/op", nil
	}
	for _, in := range []string{"", "certs/tls.crt", "/abs/x", `C:\Users\RUNNER~1\x`} {
		got, err := tilde.Expand("tls.cert", in, home)
		if err != nil || got != in {
			t.Errorf("Expand(%q) = %q, %v, want the path unchanged and no error", in, got, err)
		}
	}
}

// TestExpandBlankHome: an empty home and an all-whitespace home are refused, in words that
// say the home is empty.
func TestExpandBlankHome(t *testing.T) {
	for _, h := range []string{"", "  \t"} {
		home := func() (string, error) { return h, nil }
		_, err := tilde.Expand("tls.cert", "~/certs", home)
		if err == nil {
			t.Errorf("home %q: want an error", h)
			continue
		}
		if !strings.Contains(err.Error(), "is empty") {
			t.Errorf("home %q: error %q must say the home directory is empty", h, err)
		}
	}
}

// TestExpandKeepsTheHomeErrorInTheChain: errors.Is finds the home function's error, and
// the message names the field.
func TestExpandKeepsTheHomeErrorInTheChain(t *testing.T) {
	sentinel := errors.New("no HOME set")
	home := func() (string, error) { return "", sentinel }
	_, err := tilde.Expand("tls.cert", "~/certs", home)
	if !errors.Is(err, sentinel) {
		t.Fatalf("error %v must wrap the home function's error", err)
	}
	if !strings.Contains(err.Error(), "tls.cert") {
		t.Errorf("error %q must name the field", err)
	}
}

// TestExpandErrorsNameTheFieldAndNeverTheValue: each of the four refusals starts with the
// field and holds no part of the path; the whitespace error holds the home directory.
func TestExpandErrorsNameTheFieldAndNeverTheValue(t *testing.T) {
	const marker = "hunter2"
	ok := func() (string, error) { return "/home/op", nil }
	tests := []struct {
		name string
		in   string
		home func() (string, error)
		want string // a substring beyond the field; "" for none
	}{
		{"another account", "~" + marker + "/x", ok, ""},
		{"unresolvable", "~/" + marker, func() (string, error) { return "", errors.New("no HOME set") }, ""},
		{"empty", "~/" + marker, func() (string, error) { return " ", nil }, ""},
		{"whitespace", "~/" + marker, func() (string, error) { return "/home/John Smith", nil }, "/home/John Smith"},
	}
	for _, tc := range tests {
		_, err := tilde.Expand("tls.cert", tc.in, tc.home)
		if err == nil {
			t.Errorf("%s: want an error", tc.name)
			continue
		}
		if !strings.HasPrefix(err.Error(), "tls.cert") {
			t.Errorf("%s: error %q must start with the field", tc.name, err)
		}
		if strings.Contains(err.Error(), marker) {
			t.Errorf("%s: error %q must not show the path", tc.name, err)
		}
		if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q must show %q", tc.name, err, tc.want)
		}
	}
}

// TestExpandNormalisesTheBackslashesOfTheHome: a Windows home gives forward slashes, for a
// bare tilde and for the backslash form.
func TestExpandNormalisesTheBackslashesOfTheHome(t *testing.T) {
	home := func() (string, error) { return `C:\Users\op`, nil }
	for _, tc := range []struct{ in, want string }{
		{"~", "C:/Users/op"},
		{`~\certs\tls.crt`, "C:/Users/op/certs/tls.crt"},
	} {
		got, err := tilde.Expand("tls.cert", tc.in, home)
		if err != nil || got != tc.want {
			t.Errorf("Expand(%q) = %q, %v, want %q", tc.in, got, err, tc.want)
		}
	}
}

// TestExpandLeavesWhitespaceAfterTheTildeToTheCaller: a space the operator typed is kept,
// with no error; the tool's path check refuses it.
func TestExpandLeavesWhitespaceAfterTheTildeToTheCaller(t *testing.T) {
	home := func() (string, error) { return "/home/op", nil }
	got, err := tilde.Expand("tls.cert", "~/my certs", home)
	if err != nil || got != "/home/op/my certs" {
		t.Errorf("Expand = %q, %v, want %q and no error", got, err, "/home/op/my certs")
	}
}

// TestExpandedPathPassesTheHostPathCheck: CheckHostPath refuses the path as written, and
// passes the expanded one (the order a tool follows: expand, then check).
func TestExpandedPathPassesTheHostPathCheck(t *testing.T) {
	home := func() (string, error) { return "/home/op", nil }
	if err := charset.CheckHostPath("tls.cert", "~/certs/tls.crt"); err == nil {
		t.Error("CheckHostPath must refuse a leading tilde")
	}
	got, err := tilde.Expand("tls.cert", "~/certs/tls.crt", home)
	if err != nil {
		t.Fatalf("Expand: %v", err)
	}
	if err := charset.CheckHostPath("tls.cert", got); err != nil {
		t.Errorf("CheckHostPath(%q) = %v, want nil", got, err)
	}
}
