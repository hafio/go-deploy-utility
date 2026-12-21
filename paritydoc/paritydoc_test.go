package paritydoc

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/goldentest"
	"github.com/hafio/go-deploy-utility/notice"
)

// noticeBlock renders a tool's notice the way its docs/parity.md carries it.
func noticeBlock(t *testing.T, name string) string {
	t.Helper()
	n, err := notice.New(name, "tool")
	if err != nil {
		t.Fatal(err)
	}
	return n.Markdown()
}

func connectorBlock(t *testing.T) string {
	return noticeBlock(t, "solmq-conn-util")
}

func brokerBlock(t *testing.T) string {
	return noticeBlock(t, "solace-util")
}

// page is a valid docs/parity.md for the connector tool.
func page(t *testing.T) string {
	t.Helper()
	return compose(connectorBlock(t))
}

// compose builds a whole docs/parity.md from a notice block: the title, the notice, the body.
func compose(noticeBlock string) string {
	return title + "\n\n" + strings.TrimSuffix(noticeBlock, "\n") + "\n\n" + body
}

// TestBodyShape guards the embedded file against an editor adding a BOM, CRLF
// endings, a tab, non-ASCII text or a trailing blank line, any of which would
// break every tool's parity check at once.
func TestBodyShape(t *testing.T) {
	b := []byte(body)
	if len(b) == 0 {
		t.Fatal("the body is empty")
	}
	if err := goldentest.CheckASCII(b); err != nil {
		t.Fatalf("body must be plain ASCII with LF endings: %v", err)
	}
	s := string(b)
	if !strings.HasSuffix(s, "\n") || strings.HasSuffix(s, "\n\n") {
		t.Errorf("body must end with exactly one newline")
	}
	lines := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	if lines[0] == "" || strings.HasPrefix(lines[0], "#") || strings.HasPrefix(lines[0], ">") {
		t.Errorf("body line 1 = %q, want the intro paragraph", lines[0])
	}
}

// TestCheckAcceptsEitherToolsNotice: the tool-specific notice sits outside the
// compared region, so both tools' pages pass with their own wording.
func TestCheckAcceptsEitherToolsNotice(t *testing.T) {
	for name, block := range map[string]string{"solmq-conn-util": connectorBlock(t), "solace-util": brokerBlock(t)} {
		if err := Check([]byte(compose(block))); err != nil {
			t.Errorf("%s: Check: %v", name, err)
		}
	}
	// A longer notice is still a notice: its wording belongs to noticetest.
	longer := title + "\n\n" + strings.TrimSuffix(connectorBlock(t), "\n") + "\n> one more quoted line\n\n" + body
	if err := Check([]byte(longer)); err != nil {
		t.Errorf("longer notice: %v", err)
	}
}

// TestCheckCRLF: a checkout that converts line ends to CRLF passes.
func TestCheckCRLF(t *testing.T) {
	if err := Check([]byte(strings.ReplaceAll(page(t), "\n", "\r\n"))); err != nil {
		t.Errorf("CRLF page: %v", err)
	}
}

// TestCheckTitle: the H1 is shared too, so a changed or padded title fails with
// both versions shown.
func TestCheckTitle(t *testing.T) {
	for _, bad := range []string{"# Platform parity", title + " "} {
		doc := strings.Replace(page(t), title, bad, 1)
		err := Check([]byte(doc))
		if err == nil || !strings.Contains(err.Error(), "line 1 is the title") || !strings.Contains(err.Error(), title) {
			t.Errorf("title %q: err = %v, want got and want titles", bad, err)
		}
	}
}

// TestCheckBoundaryStructure: each way the frame around the body can break is
// reported with what to fix.
func TestCheckBoundaryStructure(t *testing.T) {
	block := strings.TrimSuffix(connectorBlock(t), "\n")
	for _, tc := range []struct {
		name, doc, want string
	}{
		{"title only", title, "line 2 must be blank"},
		{"no blank line 2", title + "\nprose\n" + block + "\n\n" + body, "line 2 must be blank"},
		{"line 3 is not the alert", title + "\n\n> [!NOTE]\n> x\n\n" + body, "line 3 must open"},
		{"no notice at all", title + "\n\n" + body, "line 3 must open"},
		{"notice runs to the end", title + "\n\n" + block, "line 7 must be blank"},
		{"no blank line after the notice", title + "\n\n" + block + "\n" + body, "line 7 must be blank"},
		{"two blank lines after the notice", title + "\n\n" + block + "\n\n\n" + body, "more than one blank line"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Check([]byte(tc.doc))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

// TestCheckReportsFirstDifference: a body mismatch names the doc line and the
// body line, shows both texts, and says to change the shared copy instead.
func TestCheckReportsFirstDifference(t *testing.T) {
	good := page(t)
	lines := strings.Split(strings.TrimSuffix(good, "\n"), "\n")
	// Doc lines 1-7 are title, blank, the 4-line notice and a blank; body line N
	// is doc line N+7.
	edit := func(docLine int, text string) string {
		c := append([]string(nil), lines...)
		c[docLine-1] = text
		return strings.Join(c, "\n") + "\n"
	}
	// last is the doc's last line and the body's; derived, so a body edit moves
	// them without touching this test.
	last, bodyLast := len(lines), len(lines)-7
	for _, tc := range []struct {
		name string
		doc  string
		want []string
	}{
		{"a changed line", edit(41, "changed by hand"),
			[]string{"doc line 41", "body line 34", "changed by hand", "Change paritydoc/body.md"}},
		{"the last line changed", edit(last, "changed last line"),
			[]string{fmt.Sprintf("doc line %d", last), fmt.Sprintf("body line %d", bodyLast), "changed last line"}},
		{"the last line deleted", strings.Join(lines[:len(lines)-1], "\n") + "\n",
			[]string{fmt.Sprintf("ends after body line %d", bodyLast-1),
				fmt.Sprintf("next expected line %d", bodyLast)}},
		{"a line appended", good + "extra\n",
			[]string{fmt.Sprintf("extra line %d", last+1), "extra"}},
		{"a blank line appended", good + "\n",
			[]string{fmt.Sprintf("extra line %d", last+1)}},
		{"the final newline dropped", strings.TrimSuffix(good, "\n"),
			[]string{"missing its final newline"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Check([]byte(tc.doc))
			if err == nil {
				t.Fatal("a page with a changed body passed")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %v, want it to contain %q", err, w)
				}
			}
		})
	}
	// A long line is clipped in the message only.
	long := strings.Repeat("y", 200)
	err := Check([]byte(edit(41, long)))
	if err == nil || strings.Contains(err.Error(), long) || !strings.Contains(err.Error(), "...") {
		t.Errorf("long line: err = %v, want the line clipped with ...", err)
	}
}

// TestCheckEmptyAndNil: no input panics; each is reported.
func TestCheckEmptyAndNil(t *testing.T) {
	if err := Check(nil); err == nil || !strings.Contains(err.Error(), "a copy of paritydoc/body.md below the notice") {
		t.Errorf("Check(nil) = %v, want it to say to copy paritydoc/body.md below the notice", err)
	}
	err := Check([]byte(title + "\n\n> [!NOTE]\n> x\n\n" + body))
	if err == nil || !strings.HasSuffix(err.Error(), "copy paritydoc/body.md below the notice instead") {
		t.Errorf("a notice that is not the alert = %v, want it to say to copy paritydoc/body.md below the notice instead", err)
	}
	for name, doc := range map[string][]byte{"nil": nil, "empty": {}, "only a newline": []byte("\n")} {
		if err := Check(doc); err == nil {
			t.Errorf("%s: Check accepted it", name)
		}
	}
}
