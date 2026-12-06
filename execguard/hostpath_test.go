package execguard_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/execguard"
)

// TestCheckHostPath: a relative path, an absolute one, a Windows drive root and a
// backslash path pass, and so do an embedded tilde (8.3 names), a colon and an empty path;
// each refusal gives the rule and an offset or code point.
func TestCheckHostPath(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"relative", "certs/tls.crt", ""},
		{"absolute", "/srv/solace_data-1.2", ""},
		{"drive root", "C:/", ""},
		{"drive path with an 8.3 name", "C:/Users/RUNNER~1/data", ""},
		{"backslash path", `C:\certs\tls.crt`, ""},
		{"leading tilde", "~/solace", "starts with '~'"},
		{"bare tilde", "~", "starts with '~'"},
		{"control", "/srv/a\x00b", "control character (0x00) at offset 6"},
		{"C1 control", "/srv/a\u009bb", "control character (0x9b) at offset 6"},
		{"NEL", "/srv/a\u0085b", "control character (0x85) at offset 6"},
		{"invisible", "/srv/a\u200bb", "invisible formatting character (U+200B) at offset 6"},
		{"space", "/srv/a b", "whitespace at offset 6"},
		{"no-break space", "/srv/a\u00a0b", "whitespace at offset 6"},
		{"invalid UTF-8", "/srv/a\xffb", "not valid UTF-8"},
	}
	for _, c := range strings.ReplaceAll(charset.UnsafeChars, `\`, "") {
		tests = append(tests, struct {
			name string
			in   string
			want string
		}{"unsafe " + string(c), "/srv/a" + string(c) + "b", "unsafe set at offset 6"})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := execguard.CheckHostPath("tool.dir", tt.in)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("CheckHostPath(%q) = %v, want nil", tt.in, err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("CheckHostPath(%q) = %v, want an error containing %q", tt.in, err, tt.want)
			}
		})
	}
}

// TestCheckHostPathNoEcho: a refusal built around the marker names the field and shows
// neither the marker nor the whole path.
func TestCheckHostPathNoEcho(t *testing.T) {
	for _, in := range []string{
		"~/hunter2", "/srv/hunter2\x00", "/srv/hunter2\u200b", "/srv/hunter2 data", "/srv/hunter2$",
		"/srv/hunter2\xff", "/srv/hunter2\u0085",
	} {
		err := execguard.CheckHostPath("tool.dir", in)
		if err == nil {
			t.Errorf("CheckHostPath(%q) accepted a bad path", in)
			continue
		}
		msg := err.Error()
		if strings.Contains(msg, "hunter2") || strings.Contains(msg, in) {
			t.Errorf("CheckHostPath(%q) = %q, which shows the path", in, msg)
		}
		if !strings.HasPrefix(msg, "tool.dir ") {
			t.Errorf("CheckHostPath(%q) = %q, want the field named first", in, msg)
		}
	}
}
