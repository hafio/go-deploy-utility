package deployutility

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/cataloguetest"
	"github.com/hafio/go-deploy-utility/envblock"
	"github.com/hafio/go-deploy-utility/internal/posture"
	"github.com/hafio/go-deploy-utility/notice"
	"github.com/hafio/go-deploy-utility/notice/noticetest"
)

// TestEveryDocCarriesTheSupportNotice: README.md and every doc under docs/ open
// with this module's support notice, directly under the title. The glob does not
// descend, so docs/handoff/ (planning history) is not held to it.
func TestEveryDocCarriesTheSupportNotice(t *testing.T) {
	n, err := notice.New("go-deploy-utility", "module", "the Solace products that the tools built on it deploy")
	if err != nil {
		t.Fatal(err)
	}
	noticetest.AssertDocs(t, n, ".", noticetest.Options{Strict: true})
}

// TestTheCatalogueMatchesTheTests: docs/test.md lists every test function in
// the module by name, and its file and function counts match the tree, so a
// renamed, added or removed test fails until the catalogue follows.
func TestTheCatalogueMatchesTheTests(t *testing.T) {
	cataloguetest.Assert(t, ".", cataloguetest.Options{})
}

// denyListPageDoc is the page that holds the deny lists.
const denyListPageDoc = "docs/deny-lists.md"

// denyListHeader is the header row of every table on the page.
var denyListHeader = []string{"Key", "Why it is refused"}

// denyList is one list of internal/posture as the page shows it: the section title,
// the release the code says it was checked against, its keys in the code's order and
// the lookup that gives the reason of a key.
type denyList struct {
	title   string
	checked string
	keys    []string
	reason  func(key string) (string, bool)
}

// denyLists returns the four lists in the order the page has them.
func denyLists() []denyList {
	return []denyList{
		{"Compose service extras", posture.ComposeCheckedAgainst, posture.ComposeExtraKeys(), posture.ComposeExtra},
		{"Quadlet container extras", posture.QuadletCheckedAgainst, posture.QuadletExtraKeys(), posture.QuadletExtra},
		{"Kubernetes pod extras", posture.KubernetesCheckedAgainst, posture.KubernetesPodExtraKeys(),
			posture.KubernetesPodExtra},
		{"Kubernetes container extras", posture.KubernetesCheckedAgainst, posture.KubernetesContainerExtraKeys(),
			posture.KubernetesContainerExtra},
	}
}

// TestTheDenyListPageMatchesTheLists: docs/deny-lists.md has one section per deny
// list of internal/posture, each with a "Checked against" line that carries the
// code's release and a table with one row per key, in the code's order, giving the
// reason the code returns. A missing, extra, repeated or reordered key, a differing
// reason and a wrong release all fail, each finding naming the section and the row.
func TestTheDenyListPageMatchesTheLists(t *testing.T) {
	src, err := fs.ReadFile(os.DirFS("."), denyListPageDoc)
	if err != nil {
		t.Fatalf("read %s: %v; the deny lists are documented there", denyListPageDoc, err)
	}
	found := compareDenyListPage(string(src), denyLists())
	if len(found) == 0 {
		return
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s does not match internal/posture:", denyListPageDoc)
	for _, f := range found {
		sb.WriteString("\n  " + f.text)
	}
	t.Errorf("%s", sb.String())
}

// TestTheDenyListComparisonFindsWhatIsWrong feeds compareDenyListPage a page built
// from the lists and then spoiled one way at a time, so every finding branch is
// exercised and the good page is shown to pass.
func TestTheDenyListComparisonFindsWhatIsWrong(t *testing.T) {
	lists := []denyList{{
		title: "Fruit", checked: "Orchard 2", keys: []string{"apple", "pear"},
		reason: func(k string) (string, bool) { return "is " + k + " fruit", true },
	}}
	good := "# Page\n\n## Fruit\n\nChecked against Orchard 2.\n\n| Key | Why it is refused |\n| --- | --- |\n" +
		"| `apple` | is apple fruit |\n| `pear` | is pear fruit |\n\nmore text\n"
	for _, tc := range []struct {
		name string
		page string
		want string // a substring of one finding; empty means no finding
	}{
		{"good", good, ""},
		{"no section", strings.Replace(good, "## Fruit", "## Veg", 1), `no section "## Fruit"`},
		{"wrong release", strings.Replace(good, "Orchard 2.", "Orchard 1.", 1), `"Checked against Orchard 2."`},
		{"no release line", strings.Replace(good, "Checked against Orchard 2.", "Checked.", 1), `"Checked against Orchard 2."`},
		{"no table", strings.Replace(good, "| Key | Why it is refused |", "| Name | Why |", 1), "no table headed"},
		{"missing key", strings.Replace(good, "| `pear` | is pear fruit |\n", "", 1), "`pear` is missing"},
		{"extra key", strings.Replace(good, "\nmore text", "| `plum` | is plum fruit |\n\nmore text", 1),
			"`plum` is not in the code"},
		{"repeated key", strings.Replace(good, "\nmore text", "| `pear` | is pear fruit |\n\nmore text", 1),
			"`pear` is repeated"},
		{"wrong reason", strings.Replace(good, "is pear fruit", "is a pear", 1), "`pear` says"},
		{"wrong order", strings.Replace(strings.Replace(strings.Replace(good, "`apple`", "`X`", 1), "`pear`", "`apple`", 1),
			"`X`", "`pear`", 1), "the order differs"},
		{"short row", strings.Replace(good, "| `pear` | is pear fruit |", "| `pear` |", 1), "has 1 cells"},
		{"key not in backticks", strings.Replace(good, "`pear`", "pear", 1), "not one key in backticks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			found := compareDenyListPage(tc.page, lists)
			if tc.want == "" {
				if len(found) != 0 {
					t.Fatalf("good page: want no finding, got %v", found)
				}
				return
			}
			for _, f := range found {
				if strings.Contains(f.text, tc.want) {
					return
				}
			}
			t.Errorf("want a finding containing %q, got %v", tc.want, found)
		})
	}
}

// compareDenyListPage reads the page's text and compares each list's section with the
// code. It returns every difference, in the order of the lists and then of the rows.
func compareDenyListPage(doc string, lists []denyList) []finding {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var out []finding
	add := func(line int, format string, args ...any) {
		out = append(out, finding{line, fmt.Sprintf("%s: ", denyListPageDoc) + fmt.Sprintf(format, args...)})
	}
	for _, l := range lists {
		start := slices.Index(lines, "## "+l.title)
		if start < 0 {
			add(0, "no section %q: add it, with a line \"Checked against %s.\" and a table headed "+
				"`| Key | Why it is refused |`", "## "+l.title, l.checked)
			continue
		}
		end := len(lines)
		for i := start + 1; i < len(lines); i++ {
			if strings.HasPrefix(lines[i], "## ") {
				end = i
				break
			}
		}
		sect := lines[start:end]
		want := "Checked against " + l.checked + "."
		if !slices.Contains(sect, want) {
			add(start+1, "section %q must carry the line %q (the release the code says the list was checked against)",
				l.title, want)
		}
		tbl := -1
		for i := 0; i+1 < len(sect); i++ {
			if strings.HasPrefix(sect[i], "|") && slices.Equal(cellsOf(sect[i]), denyListHeader) &&
				strings.HasPrefix(sect[i+1], "|") && isSeparator(cellsOf(sect[i+1])) {
				tbl = i + 2
				break
			}
		}
		if tbl < 0 {
			add(start+1, "section %q has no table headed `| Key | Why it is refused |`: add one row per denied key", l.title)
			continue
		}
		var got []string
		reasons := map[string]string{}
		for i := tbl; i < len(sect) && strings.HasPrefix(sect[i], "|"); i++ {
			line := start + i + 1
			cells := cellsOf(sect[i])
			if len(cells) != 2 {
				add(line, "section %q: the row has %d cells, but a row has exactly two: write `| `key` | reason |`",
					l.title, len(cells))
				continue
			}
			names, ok := parseList(cells[0])
			if !ok || len(names) != 1 || cells[0] == "none" {
				add(line, "section %q: the first cell is %q, not one key in backticks", l.title, cells[0])
				continue
			}
			key := names[0]
			if _, dup := reasons[key]; dup {
				add(line, "section %q: `%s` is repeated: keep one row per key", l.title, key)
				continue
			}
			got = append(got, key)
			reasons[key] = cells[1]
		}
		inCode := map[string]bool{}
		for _, k := range l.keys {
			inCode[k] = true
			r, denied := l.reason(k)
			if !denied {
				add(0, "section %q: the code does not deny `%s`, which its own key list names: fix the test table", l.title, k)
				continue
			}
			g, there := reasons[k]
			switch {
			case !there:
				add(start+1, "section %q: `%s` is missing: add `| `%s` | %s |`", l.title, k, k, r)
			case g != r:
				add(start+1, "section %q: `%s` says %q, but the code says %q: write %q", l.title, k, g, r, r)
			}
		}
		var order, wantOrder []string
		for _, k := range got {
			if !inCode[k] {
				add(start+1, "section %q: `%s` is not in the code's list: remove the row", l.title, k)
				continue
			}
			order = append(order, k)
		}
		for _, k := range l.keys {
			if _, there := reasons[k]; there {
				wantOrder = append(wantOrder, k)
			}
		}
		for i := range order {
			if order[i] != wantOrder[i] {
				add(start+1, "section %q: the order differs from the code's: row %d is `%s`, the code has `%s` there",
					l.title, i+1, order[i], wantOrder[i])
				break
			}
		}
	}
	return out
}

// envKeysPageDoc is the page that holds the shared env keys.
const envKeysPageDoc = "docs/env-keys.md"

// envKeysHeader is the header row of every table on the page.
var envKeysHeader = []string{"Key", "Type", "Common or optional", "Rule"}

// envWord is the word the page's third column has for a key.
func envWord(k envblock.Key) string {
	if k.Optional {
		return "optional"
	}
	return "common"
}

// TestTheEnvKeysPageMatchesTheTree: docs/env-keys.md has a row for every key of envblock.Tree,
// once, whose Type cell is the key's kind and whose Common or optional cell is the word for it,
// and a row for no key the tree lacks. The Rule column is prose and is not compared.
func TestTheEnvKeysPageMatchesTheTree(t *testing.T) {
	src, err := fs.ReadFile(os.DirFS("."), envKeysPageDoc)
	if err != nil {
		t.Fatalf("read %s: %v; the shared env keys are documented there", envKeysPageDoc, err)
	}
	found := compareEnvKeysPage(string(src), envblock.Tree())
	if len(found) == 0 {
		return
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s does not match envblock.Tree:", envKeysPageDoc)
	for _, f := range found {
		sb.WriteString("\n  " + f.text)
	}
	t.Errorf("%s", sb.String())
}

// TestTheEnvKeysComparisonFindsWhatIsWrong feeds compareEnvKeysPage a page built from a small
// tree and then spoiled one way at a time, so every finding branch is exercised and the good
// page is shown to pass.
func TestTheEnvKeysComparisonFindsWhatIsWrong(t *testing.T) {
	tree := []envblock.Key{
		{Path: "a.b", Kind: envblock.KindString},
		{Path: "a.c", Kind: envblock.KindInt, Optional: true},
	}
	good := "# Page\n\n## Section\n\n| Key | Type | Common or optional | Rule |\n| --- | --- | --- | --- |\n" +
		"| `a.b` | string | common | text |\n| `a.c` | int | optional | text |\n\nmore text\n"
	for _, tc := range []struct {
		name string
		page string
		want string // a substring of one finding; empty means no finding
	}{
		{"good", good, ""},
		{"no table", strings.Replace(good, "| Key | Type |", "| Name | Type |", 1), "no table headed"},
		{"missing key", strings.Replace(good, "| `a.c` | int | optional | text |\n", "", 1), "`a.c` is missing"},
		{"extra key", strings.Replace(good, "\nmore text", "| `a.z` | int | common | text |\n\nmore text", 1),
			"`a.z` is not in envblock.Tree"},
		{"repeated key", strings.Replace(good, "\nmore text", "| `a.b` | string | common | text |\n\nmore text", 1),
			"`a.b` is repeated"},
		{"wrong type", strings.Replace(good, "| `a.c` | int |", "| `a.c` | string |", 1), "`a.c` says type \"string\""},
		{"wrong word", strings.Replace(good, "| optional |", "| common |", 1), "`a.c` says \"common\""},
		{"short row", strings.Replace(good, "| `a.c` | int | optional | text |", "| `a.c` | int |", 1), "has 2 cells"},
		{"key not in backticks", strings.Replace(good, "`a.c`", "a.c", 1), "not one key in backticks"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			found := compareEnvKeysPage(tc.page, tree)
			if tc.want == "" {
				if len(found) != 0 {
					t.Fatalf("good page: want no finding, got %v", found)
				}
				return
			}
			for _, f := range found {
				if strings.Contains(f.text, tc.want) {
					return
				}
			}
			t.Errorf("want a finding containing %q, got %v", tc.want, found)
		})
	}
}

// compareEnvKeysPage reads every table headed with envKeysHeader in the page and compares its
// rows with the tree. It returns every difference: the findings of the rows in the order of the
// page, then a missing or wrong key in the order of the tree, then the extra keys sorted.
func compareEnvKeysPage(doc string, tree []envblock.Key) []finding {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	var out []finding
	add := func(line int, format string, args ...any) {
		out = append(out, finding{line, fmt.Sprintf("%s: ", envKeysPageDoc) + fmt.Sprintf(format, args...)})
	}
	type row struct {
		line       int
		kind, word string
	}
	rows := map[string]row{}
	tables := 0
	for i := 0; i+1 < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "|") || !slices.Equal(cellsOf(lines[i]), envKeysHeader) ||
			!strings.HasPrefix(lines[i+1], "|") || !isSeparator(cellsOf(lines[i+1])) {
			continue
		}
		tables++
		for j := i + 2; j < len(lines) && strings.HasPrefix(lines[j], "|"); j++ {
			cells := cellsOf(lines[j])
			if len(cells) != len(envKeysHeader) {
				add(j+1, "the row has %d cells, but a row has exactly four: write `| `key` | type | common or optional | rule |`",
					len(cells))
				continue
			}
			names, ok := parseList(cells[0])
			if !ok || len(names) != 1 || cells[0] == "none" {
				add(j+1, "the first cell is %q, not one key in backticks", cells[0])
				continue
			}
			if _, dup := rows[names[0]]; dup {
				add(j+1, "`%s` is repeated: keep one row per key", names[0])
				continue
			}
			rows[names[0]] = row{j + 1, cells[1], cells[2]}
		}
	}
	if tables == 0 {
		add(0, "no table headed `| Key | Type | Common or optional | Rule |`: add one row per key of envblock.Tree")
	}
	inTree := map[string]bool{}
	for _, k := range tree {
		inTree[k.Path] = true
		r, there := rows[k.Path]
		if !there {
			add(0, "`%s` is missing: add `| `%s` | %s | %s | rule |`", k.Path, k.Path, k.Kind, envWord(k))
			continue
		}
		if r.kind != k.Kind.String() {
			add(r.line, "`%s` says type %q, but the tree says %q: write %q", k.Path, r.kind, k.Kind.String(), k.Kind.String())
		}
		if r.word != envWord(k) {
			add(r.line, "`%s` says %q in the Common or optional column, but the tree says %q: write %q", k.Path, r.word,
				envWord(k), envWord(k))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(rows)) {
		if !inTree[key] {
			add(rows[key].line, "`%s` is not in envblock.Tree: remove the row", key)
		}
	}
	return out
}
