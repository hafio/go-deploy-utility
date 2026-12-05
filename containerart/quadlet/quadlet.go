// Package quadlet holds the pieces of a podman quadlet .container unit that
// solmq-conn-util and solace-util write the same way: the escaping of values, the
// Environment= and Secret= lines, and the container's privilege posture.
//
// Unit.Render is the renderer: one description in, one unit out, in one key order.
// The helpers below stay exported until the last adoption step (R3 plan, open 5),
// because both tools still call them; each says Unit.Render replaces it. A line here
// has no newline; Posture is a block and ends in one.
package quadlet

import (
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/posture"
)

// EscapePercent doubles every '%'. systemd expands % specifiers in every
// assignment of a unit, including what quadlet passes on to the service it
// generates, so a literal '%' (the %p of a JVM error-file path, or a
// percent-encoded byte in a probe URL) would otherwise be replaced, or the line
// dropped. It is for a value written unquoted: quotes and backslashes are left
// alone there, because podman splits an unquoted command line itself.
//
// Unit.Render replaces it: the writer doubles '%' in every value it writes.
func EscapePercent(s string) string { return strings.ReplaceAll(s, "%", "%%") }

// Escape prepares s to sit inside a double-quoted value. A backslash and a
// double quote are backslash-escaped, '%' and '$' are doubled, and a control
// character is written as a C escape that podman decodes when it reads the unit:
// \n, \r, or \xNN for the rest. A raw newline would end the line and let the rest
// of the value be read as further keys of the unit. A tab is kept, since a quoted
// value holds it as it is.
//
// Quadlet copies the value into the ExecStart of the service it generates and
// escapes neither '%' nor '$' there, and systemd expands both in a command line:
// a % specifier, and $NAME or ${NAME} from the unit's environment, an unknown name
// becoming empty. Doubled, each reaches the container as written.
//
// NUL is written as \x00, which podman refuses, dropping the whole assignment. A
// tool refuses control characters when the config is loaded, so this is the
// backstop, not the rule.
//
// Unit.Render replaces it: the writer's Quoted escapes the same bytes.
func Escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\':
			b.WriteString(`\\`)
		case c == '"':
			b.WriteString(`\"`)
		case c == '%':
			b.WriteString("%%")
		case c == '$':
			b.WriteString("$$")
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteByte(c)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Environment renders one Environment= line with the whole assignment quoted, so
// a value holding a space stays one assignment instead of several. Both tools
// quote every assignment, whether or not it needs it.
//
// Unit.Render replaces it.
func Environment(key, value string) string {
	return `Environment="` + Escape(key+"="+value) + `"`
}

// Secret renders one Secret= line mounting the podman secret name as a file at
// target, which must be an absolute path: a bare name lands under podman's own
// /run/secrets instead. '%' is doubled in both. A comma in name is not supported,
// since it would start another option.
//
// No mode= is set. Podman's default, 0444 owned by root, is what both tools rely
// on, and it matches what compose gives a secret.
//
// Unit.Render replaces it, and also writes each Config as a Secret= line.
func Secret(name, target string) string {
	return "Secret=" + EscapePercent(name) + ",type=mount,target=" + EscapePercent(target)
}

// Posture is the container's privilege posture, stated rather than inherited:
// no-new-privileges on and every capability dropped, as two lines that belong in
// [Container]. The text lives in internal/posture, one copy for this package, the
// renderers and artifacttest; this is that constant under its exported name, and it
// keeps the same bytes. In [Service], NoNewPrivileges is systemd's own key. It would
// bind the podman process instead of the container, and rootless podman needs its
// setuid helpers. Quadlet has no Privileged= key, since a container is
// unprivileged unless asked, so there is nothing to state for it.
//
// User= and Group= are not part of the block: a tool may leave the image's own
// user in place, so it writes those lines itself.
//
// Unit.Render replaces it.
const Posture = posture.QuadletLines
