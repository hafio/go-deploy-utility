// Package notice renders the support notice that every doc of the tools and of
// this module carries directly under its title: a GitHub [!IMPORTANT] alert
// saying who supports the software.
//
// The wording is one template, headed by Support. Only two things vary: the name
// (the binary or module) and the kind word ("tool" or "module"). The rendering is
// fixed so that every committed copy can be checked byte for byte (see package
// noticetest).
package notice

import (
	"fmt"
	"runtime"
	"strings"
)

// Support is the support line: the headline of the notice and the line a `version`
// command prints under the version. It has no final period.
const Support = "Supported by Solace Professional Services only"

// width is the maximum length of one rendered line, including the "> " prefix.
const width = 80

// Notice is a validated support notice. Build it with New; the zero value
// renders nothing.
type Notice struct {
	name, kind string
}

// New validates the two variable parts and returns the notice.
//
// name is the binary or module name, such as "solace-util": lower-case letters,
// digits and '-', starting with a letter or digit. kind is one lower-case word,
// such as "tool".
func New(name, kind string) (Notice, error) {
	if err := checkName(name); err != nil {
		return Notice{}, err
	}
	if err := checkKind(kind); err != nil {
		return Notice{}, err
	}
	return Notice{name: name, kind: kind}, nil
}

// Must is New for a notice built from constants: it returns the Notice, or panics with
// New's error, as abbrev.New panics on a bad declaration.
func Must(name, kind string) Notice {
	n, err := New(name, kind)
	if err != nil {
		panic("notice.Must: " + err.Error())
	}
	return n
}

func checkName(name string) error {
	ok := name != ""
	for i := 0; ok && i < len(name); i++ {
		c := name[i]
		ok = (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || (c == '-' && i > 0)
	}
	if !ok {
		return fmt.Errorf("notice: name %q is not a valid tool or module name "+
			"(want lower-case letters, digits and '-', starting with a letter or digit, such as \"solace-util\"); "+
			"pass the binary or module name", name)
	}
	return nil
}

func checkKind(kind string) error {
	ok := kind != ""
	for i := 0; ok && i < len(kind); i++ {
		ok = kind[i] >= 'a' && kind[i] <= 'z'
	}
	if !ok {
		return fmt.Errorf("notice: kind %q is not one lower-case word; pass \"tool\" or \"module\"", kind)
	}
	return nil
}

// text is the notice sentence before wrapping.
func (n Notice) text() string {
	return "**" + Support + ".** `" + n.name + "` was created by Solace Professional Services, " +
		"who support it. For help with this " + n.kind + ", contact your Solace " +
		"Professional Services representative."
}

// wrap fills words greedily into lines of at most width bytes, each starting with
// prefix. A word longer than a line gets a line of its own rather than being split.
func wrap(text, prefix string) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(text) {
		switch {
		case cur == "":
			cur = prefix + w
		case len(cur)+1+len(w) <= width:
			cur += " " + w
		default:
			out = append(out, cur)
			cur = prefix + w
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// Lines is the notice as Markdown, one line per element, with no newlines: the
// "> [!IMPORTANT]" line, then the sentence wrapped at width. Each call returns a
// fresh slice.
func (n Notice) Lines() []string {
	if n == (Notice{}) {
		return nil
	}
	return append([]string{"> [!IMPORTANT]"}, wrap(n.text(), "> ")...)
}

// Markdown is Lines joined by newlines, ending with one. A doc carries it
// directly under its H1 with one blank line either side.
func (n Notice) Markdown() string {
	lines := n.Lines()
	if lines == nil {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// Plain is the notice reduced to its words: no quote markers, no alert tag, no
// bold or code-span markup, single spaces. It is for comparing a copy that is
// not Markdown, such as an HTML page.
func (n Notice) Plain() string {
	if n == (Notice{}) {
		return ""
	}
	return strings.Join(strings.Fields(strings.NewReplacer("**", "", "`", "").Replace(n.text())), " ")
}

// VersionBlock is the lines a `version` command prints: name, version, the Go version
// and "os/arch" on one line joined by single spaces, an empty line, then Support.
// name and version are written as given. Each call returns a fresh slice.
func VersionBlock(name, version string) []string {
	first := strings.Join([]string{name, version, runtime.Version(), runtime.GOOS + "/" + runtime.GOARCH}, " ")
	return []string{first, "", Support}
}
