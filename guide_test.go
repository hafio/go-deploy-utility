package deployutility

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// guideDoc is the page that sends a new tool's author through the example.
const guideDoc = "docs/user-guide.md"

var (
	// guideCodeSpan finds a backticked span on one line.
	guideCodeSpan = regexp.MustCompile("`([^`\n]+)`")
	// guideLink finds a Markdown link target.
	guideLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

// guidePaths returns the repository paths a page names: a backticked word that holds a slash
// and no space or other mark of a flag, a URL or a pattern, read from the repository root, and
// a link target that is not a URL, read from the page's own directory. A trailing slash and a
// "#anchor" are dropped.
func guidePaths(page, doc string) []string {
	var out []string
	for _, m := range guideCodeSpan.FindAllStringSubmatch(doc, -1) {
		s := m[1]
		if !strings.Contains(s, "/") || strings.ContainsAny(s, " <>*=:{}$\\") || strings.HasPrefix(s, "-") {
			continue
		}
		out = append(out, path.Clean(s))
	}
	dir := path.Dir(page)
	for _, m := range guideLink.FindAllStringSubmatch(doc, -1) {
		s, _, _ := strings.Cut(m[1], "#")
		if s == "" || strings.Contains(s, "://") || strings.HasPrefix(s, "mailto:") {
			continue
		}
		out = append(out, path.Join(dir, s))
	}
	return out
}

// TestTheGuideNamesOnlyPathsThatExist: every file or directory docs/user-guide.md names, in
// backticks or as a link, is in the tree, so a renamed or removed file fails until the page
// follows.
func TestTheGuideNamesOnlyPathsThatExist(t *testing.T) {
	b, err := os.ReadFile(filepath.FromSlash(guideDoc))
	if err != nil {
		t.Fatalf("reading %s: %v", guideDoc, err)
	}
	paths := guidePaths(guideDoc, string(b))
	if len(paths) == 0 {
		t.Fatalf("%s names no path at all: the check reads nothing", guideDoc)
	}
	for _, p := range paths {
		if _, err := os.Stat(filepath.FromSlash(p)); err != nil {
			t.Errorf("%s names %q, which is not in the tree: fix the page or restore the path", guideDoc, p)
		}
	}
}

// TestTheGuidePathReaderFindsWhatItShould: the reader takes a path and a link, and leaves a
// flag, a URL, a pattern, a word with no slash and an anchor alone.
func TestTheGuidePathReaderFindsWhatItShould(t *testing.T) {
	doc := "See `a/b.go`, `dir/`, `-X pkg/v`, `x/y=1`, `plain`, `a b/c`, [t](test.md#top), " +
		"[u](https://example.com/x) and [d](../d/e.md)."
	got := strings.Join(guidePaths("docs/g.md", doc), " ")
	if want := "a/b.go dir docs/test.md d/e.md"; got != want {
		t.Errorf("paths = %q, want %q", got, want)
	}
}
