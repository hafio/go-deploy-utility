package notice

import (
	"runtime"
	"strings"
	"testing"
)

// The three committed notices, copied byte for byte from each repo's README.md
// (lines 3-6). If the template or the wrap rule changes, these fail first.
var committed = []struct {
	name, kind string
	lines      []string
}{
	{
		name: "solmq-conn-util", kind: "tool",
		lines: []string{
			"> [!IMPORTANT]",
			"> **Supported by Solace Professional Services only.** `solmq-conn-util` was",
			"> created by Solace Professional Services, who support it. For help with this",
			"> tool, contact your Solace Professional Services representative.",
		},
	},
	{
		name: "solace-util", kind: "tool",
		lines: []string{
			"> [!IMPORTANT]",
			"> **Supported by Solace Professional Services only.** `solace-util` was created",
			"> by Solace Professional Services, who support it. For help with this tool,",
			"> contact your Solace Professional Services representative.",
		},
	},
	{
		name: "go-deploy-utility", kind: "module",
		lines: []string{
			"> [!IMPORTANT]",
			"> **Supported by Solace Professional Services only.** `go-deploy-utility` was",
			"> created by Solace Professional Services, who support it. For help with this",
			"> module, contact your Solace Professional Services representative.",
		},
	},
}

func mustNew(t *testing.T, name, kind string) Notice {
	t.Helper()
	n, err := New(name, kind)
	if err != nil {
		t.Fatalf("New(%q, %q): %v", name, kind, err)
	}
	return n
}

// TestNoticeMatchesCommittedBlocks is the reason the renderer exists: one rule
// must reproduce every committed copy exactly, or adopting it would reflow docs.
func TestNoticeMatchesCommittedBlocks(t *testing.T) {
	for _, c := range committed {
		t.Run(c.name, func(t *testing.T) {
			n := mustNew(t, c.name, c.kind)
			got := n.Lines()
			if strings.Join(got, "\n") != strings.Join(c.lines, "\n") {
				t.Errorf("Lines() for %s:\n got:\n%s\nwant:\n%s", c.name, strings.Join(got, "\n"), strings.Join(c.lines, "\n"))
			}
			if want := strings.Join(c.lines, "\n") + "\n"; n.Markdown() != want {
				t.Errorf("Markdown() for %s = %q, want %q", c.name, n.Markdown(), want)
			}
		})
	}
}

// TestNoticeLineWidth: every line fits width, the alert tag leads, every other
// line is quoted, and a word longer than a line gets its own line instead of
// being dropped or looping.
func TestNoticeLineWidth(t *testing.T) {
	for _, c := range committed {
		n := mustNew(t, c.name, c.kind)
		lines := n.Lines()
		if lines[0] != "> [!IMPORTANT]" {
			t.Errorf("%s: first line = %q, want the alert tag", c.name, lines[0])
		}
		for i, ln := range lines {
			if len(ln) > width {
				t.Errorf("%s: line %d is %d bytes, over %d: %q", c.name, i+1, len(ln), width, ln)
			}
			if !strings.HasPrefix(ln, "> ") {
				t.Errorf("%s: line %d is not quoted: %q", c.name, i+1, ln)
			}
		}
	}
	long := strings.Repeat("x", width+5)
	got := wrap("a "+long+" b", "> ")
	want := []string{"> a", "> " + long, "> b"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("wrap with an over-long word = %q, want %q", got, want)
	}
	if got := wrap("", "> "); got != nil {
		t.Errorf("wrap of nothing = %q, want nil", got)
	}
}

// TestNewRejectsBadInput: every rejected value comes back named, with the field,
// and New never returns a usable notice alongside an error.
func TestNewRejectsBadInput(t *testing.T) {
	const okName, okKind = "solace-util", "tool"
	for _, tc := range []struct {
		name, kind   string
		field, value string
	}{
		{"", okKind, "name", `""`},
		{"solace util", okKind, "name", `"solace util"`},
		{"Solace-util", okKind, "name", `"Solace-util"`},
		{"-solace", okKind, "name", `"-solace"`},
		{"solace`util", okKind, "name", "\"solace`util\""},
		{okName, "", "kind", `""`},
		{okName, "two words", "kind", `"two words"`},
		{okName, "Tool", "kind", `"Tool"`},
	} {
		n, err := New(tc.name, tc.kind)
		if err == nil {
			t.Errorf("New(%q, %q) accepted bad input", tc.name, tc.kind)
			continue
		}
		if n != (Notice{}) {
			t.Errorf("New(%q, %q) returned a notice alongside its error", tc.name, tc.kind)
		}
		msg := err.Error()
		if !strings.Contains(msg, tc.field) || !strings.Contains(msg, tc.value) {
			t.Errorf("New(%q, %q) error = %q, want it to name the %s and %s", tc.name, tc.kind, msg, tc.field, tc.value)
		}
	}
}

// TestRenderedFormsAreASCII: the notice reaches terminals, logs and PowerShell
// 5.1, so every rendered form is printable ASCII, with newlines only where the
// Markdown form joins its lines.
func TestRenderedFormsAreASCII(t *testing.T) {
	check := func(what, s string, allowNewline bool) {
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c == '\n' && allowNewline {
				continue
			}
			if c < 0x20 || c > 0x7e {
				t.Errorf("%s has byte 0x%02x at %d: %q", what, c, i, s)
			}
		}
	}
	for _, c := range committed {
		n := mustNew(t, c.name, c.kind)
		for _, ln := range n.Lines() {
			check(c.name+" Lines", ln, false)
		}
		check(c.name+" Markdown", n.Markdown(), true)
		check(c.name+" Plain", n.Plain(), false)
	}
	check("Support", Support, false)
}

// TestPlainStripsMarkup pins the words-only form solmq-conn-util compares its
// generator page against.
func TestPlainStripsMarkup(t *testing.T) {
	c := committed[0]
	n := mustNew(t, c.name, c.kind)
	want := "Supported by Solace Professional Services only. solmq-conn-util was created by Solace " +
		"Professional Services, who support it. For help with this tool, contact your Solace " +
		"Professional Services representative."
	if got := n.Plain(); got != want {
		t.Errorf("Plain() =\n%q\nwant\n%q", got, want)
	}
}

// TestSupportIsTheNoticeHeadline pins the support line, and shows the notice opens with it in bold.
func TestSupportIsTheNoticeHeadline(t *testing.T) {
	if want := "Supported by Solace Professional Services only"; Support != want {
		t.Errorf("Support = %q, want %q", Support, want)
	}
	n := mustNew(t, "solace-util", "tool")
	if got := n.Lines()[1]; !strings.HasPrefix(got, "> **"+Support+".** ") {
		t.Errorf("first text line = %q, want it to open with the bold Support line and a period", got)
	}
}

// TestLinesReturnsFreshSlice: a caller that edits the returned slices cannot
// change what the next caller gets.
func TestLinesReturnsFreshSlice(t *testing.T) {
	c := committed[1]
	n := mustNew(t, c.name, c.kind)
	n.Lines()[1] = "hijacked"
	if got := n.Lines()[1]; got != c.lines[1] {
		t.Errorf("Lines()[1] after mutating an earlier result = %q, want %q", got, c.lines[1])
	}
}

// TestZeroNoticeRendersNothing: a Notice built without New must not render an
// empty-named notice; it renders nothing, which a doc gate then reports.
func TestZeroNoticeRendersNothing(t *testing.T) {
	var n Notice
	if got := n.Lines(); got != nil {
		t.Errorf("zero Notice Lines() = %q, want nil", got)
	}
	if got := n.Markdown(); got != "" {
		t.Errorf("zero Notice Markdown() = %q, want empty", got)
	}
	if got := n.Plain(); got != "" {
		t.Errorf("zero Notice Plain() = %q, want empty", got)
	}
}

// TestVersionBlockIsTheVersionLines: the first line is name, version, the Go version and
// os/arch, then an empty line, then Support, and a caller that edits the result cannot change
// the next.
func TestVersionBlockIsTheVersionLines(t *testing.T) {
	got := VersionBlock("solace-util", "v1.2.3")
	first := "solace-util v1.2.3 " + runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH
	if len(got) != 3 || got[0] != first || got[1] != "" {
		t.Fatalf("VersionBlock() = %q, want %q, an empty line and Support", got, first)
	}
	if got[2] != Support {
		t.Errorf("VersionBlock()[2] = %q, want Support %q", got[2], Support)
	}
	got[0], got[2] = "hijacked", "hijacked"
	if again := VersionBlock("solace-util", "v1.2.3"); again[0] != first || again[2] != Support {
		t.Errorf("VersionBlock shares its slice between calls: %q", again)
	}
}

// TestMustReturnsWhatNewReturnsAndPanicsOnABadName.
func TestMustReturnsWhatNewReturnsAndPanicsOnABadName(t *testing.T) {
	c := committed[0]
	want := mustNew(t, c.name, c.kind)
	if got := Must(c.name, c.kind); got != want {
		t.Errorf("Must = %+v, want New's %+v", got, want)
	}
	_, newErr := New("Bad Name", c.kind)
	var msg any
	func() {
		defer func() { msg = recover() }()
		Must("Bad Name", c.kind)
	}()
	if s, _ := msg.(string); newErr == nil || s != "notice.Must: "+newErr.Error() {
		t.Errorf("Must(bad name) panicked with %v, want %q", msg, "notice.Must: "+newErr.Error())
	}
}
