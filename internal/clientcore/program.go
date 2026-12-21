package clientcore

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hafio/go-deploy-utility/charset"
)

// CheckProgram holds a client's CLI to the one rule every client shares: empty (the
// client's standard program), or a single program, run directly and never through a shell.
// The program is a bare name, resolved on PATH (no path separator, no ':', and charset.
// CheckValue's token rules), or an absolute POSIX path. A drive-letter path
// (`C:\tools\docker`) and a UNC path (`\\host\share\docker`) are refused. Neither form
// starts with '-', and neither names a privilege-escalation wrapper (Escalator), whose
// base name is compared with any .exe removed and without regard to case.
//
// An absolute path may hold a space and a parenthesis, since a directory name may hold
// them and nothing here splits it; it holds no other shell character,
// no backslash, no control or invisible character and no other whitespace. The error is a
// *ConfigError that names the rule and never the value.
func CheckProgram(cli string) error {
	if cli == "" {
		return nil
	}
	bad := func(rule string) error {
		return &ConfigError{Field: "CLI", Rule: rule + " (the value is not shown)"}
	}
	if strings.HasPrefix(cli, "-") {
		return bad("starts with '-', which would be read as a flag")
	}
	if isDriveOrUNC(cli) {
		return bad("is a drive-letter or UNC path, which is not supported; give an absolute path that " +
			"starts with '/', or a bare program name")
	}
	if IsAbsProgram(cli) {
		if rule := checkProgramPath(cli); rule != "" {
			return bad(rule)
		}
	} else {
		if strings.ContainsAny(cli, charset.PathSeparators) {
			return bad("is a relative path; give a bare program name, or an absolute path")
		}
		if strings.Contains(cli, ":") {
			return bad("holds a ':', which a bare program name may not; give a bare " +
				"program name, or an absolute path")
		}
		if charset.CheckValue("CLI", cli) != nil {
			return bad("is not one word: no whitespace, control, invisible or shell character, and " +
				"no leading '~'")
		}
	}
	if Escalator(cli) != "" {
		return bad("is a privilege-escalation wrapper, which is never run in front of a tool's commands; " +
			"run the tool itself under it instead")
	}
	return nil
}

// IsAbsProgram reports whether p is an absolute path: a leading '/'.
func IsAbsProgram(p string) bool { return strings.HasPrefix(p, "/") }

// isDriveOrUNC reports whether p is a drive-letter path (a letter, a colon and a
// separator) or a UNC path (two backslashes).
func isDriveOrUNC(p string) bool {
	if strings.HasPrefix(p, `\\`) {
		return true
	}
	return len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') &&
		(p[0] >= 'a' && p[0] <= 'z' || p[0] >= 'A' && p[0] <= 'Z')
}

// checkProgramPath is the grammar of an absolute program path, as the rule a refusal
// states or "" when it passes: UTF-8, no control or invisible character, no whitespace
// but ' ', no backslash, and none of charset.UnsafeChars except '(' and ')'.
func checkProgramPath(p string) string {
	switch {
	case !utf8.ValidString(p):
		return "is not valid UTF-8"
	case strings.IndexFunc(p, charset.IsControl) >= 0:
		return "holds a control character"
	case strings.IndexFunc(p, charset.IsInvisible) >= 0:
		return "holds an invisible formatting character"
	case strings.IndexFunc(p, func(r rune) bool { return r != ' ' && unicode.IsSpace(r) }) >= 0:
		return "holds whitespace other than a space"
	case strings.Contains(p, `\`):
		return "holds a backslash; write the path with forward slashes"
	case strings.IndexAny(p, strings.NewReplacer("(", "", ")", "").Replace(charset.UnsafeChars)) >= 0:
		return "holds a shell character"
	}
	return ""
}

// ProgramName is the name a message calls a program by: the last element of a path, split
// at '/', with one .exe suffix removed in any case.
func ProgramName(cli string) string {
	if i := strings.LastIndexByte(cli, '/'); i >= 0 {
		cli = cli[i+1:]
	}
	if len(cli) > 4 && strings.EqualFold(cli[len(cli)-4:], ".exe") {
		cli = cli[:len(cli)-4]
	}
	return cli
}

// Escalator reports the privilege-escalation wrapper cli names, lower-cased, or "" for
// any other program. It is the list of wrappers the clients refuse; the name is compared as ProgramName gives it, without regard to case.
func Escalator(cli string) string {
	switch name := strings.ToLower(ProgramName(cli)); name {
	case "sudo", "sudoedit", "doas", "su", "pkexec", "run0", "runuser", "sg",
		"systemd-run", "machinectl", "setpriv", "capsh", "unshare", "nsenter", "chroot",
		"gosu", "su-exec", "setuidgid", "s6-setuidgid", "chpst",
		"runas", "gsudo":
		return name
	}
	return ""
}

// Notice is the sentence for a program that is not the standard one, "" for the standard
// (an empty cli, or the standard name itself): "running <cli> in place of <standard>".
func Notice(cli, standard string) string {
	if cli == "" || cli == standard {
		return ""
	}
	return "running " + cli + " in place of " + standard
}
