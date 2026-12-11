// Package tilde expands a leading '~' in a path key, a value that names a file or a
// directory on the machine running the tool. It has one function, Expand, and that is
// the only expansion a tool performs on a config value: not $VAR or ${VAR}, not a '~'
// anywhere but the start, not a '~' in a command word, a name or any other value. A
// secret is never expanded; a reference key names its variable (envref).
//
// The rule: "" and a path that does not start with '~' come back as they are, and the
// home directory is not asked for. A '~' alone, or one followed by '/' or '\', becomes the
// home directory plus the rest, joined as text, with every backslash of the result turned
// into '/' (no path/filepath, so the answer is the same on every machine). A '~' followed
// by anything else is the ~user form, another account's home, and is refused. A home that
// cannot be resolved, is empty or holds whitespace is refused too. No message shows the
// path: it may be a secret pasted into the wrong key.
//
// The order a tool follows is expand, then charset.CheckHostPath (which refuses a '~'
// that is left), then rebase a relative path. A relative path rebased first would hide
// its '~' behind the base directory.
//
// The package reads no environment: the tool hands in os.UserHomeDir, or a test fake.
package tilde

import (
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
)

// Expand returns p with a leading '~' replaced by the home directory that home
// returns. field names the value in every error; the path itself is never shown.
//
// home is called only when p starts with '~', so a config with no '~' loads where the
// home directory cannot be resolved. An error from home is wrapped with %w. A relative
// home is not refused, and a home of "/" gives "//certs". Whitespace in the part of p
// after the '~' is not tested: the tool's path check refuses it in words that fit.
func Expand(field, p string, home func() (string, error)) (string, error) {
	if p == "" || p[0] != '~' {
		return p, nil
	}
	rest := p[1:]
	if rest != "" && !strings.ContainsRune(charset.PathSeparators, rune(rest[0])) {
		return "", fmt.Errorf("%s starts with '~' followed by something other than a path separator; "+
			"that is the ~user form, another account's home directory, which is not supported -- "+
			"write the path out in full", field)
	}
	h, err := home()
	if err != nil {
		return "", fmt.Errorf("%s starts with '~', and the home directory of the user running this tool "+
			"cannot be resolved: %w -- set HOME, or write the path out in full", field, err)
	}
	if strings.TrimSpace(h) == "" {
		return "", fmt.Errorf("%s starts with '~', and the home directory of the user running this tool "+
			"is empty -- set HOME, or write the path out in full", field)
	}
	if strings.IndexFunc(h, charset.IsSpace) >= 0 {
		return "", fmt.Errorf("%s starts with '~', and the home directory %q contains whitespace, "+
			"which a mount line cannot carry -- write the path out in full", field, h)
	}
	return strings.ReplaceAll(h+rest, `\`, "/"), nil
}
