package deployutility

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

// yamlGoldenDirs are the directories that hold YAML this module writes or a tool
// reads as its own: the compose and Kubernetes goldens and the env sample. The
// quadlet goldens are INI and are not listed.
var yamlGoldenDirs = []string{
	"containerart/compose/testdata",
	"containerart/kubernetes/testdata",
	"envblock/envblocktest/testdata",
}

// yamlGoldenExts are the file extensions of the YAML files in those directories.
var yamlGoldenExts = []string{".golden", ".yaml", ".yml"}

// TestYAMLGoldensKeepTheLayout: every YAML file under yamlGoldenDirs is written
// fully expanded: no flow list and no flow map but {} for an empty map, and a list's
// dashes at the column of the key that holds the list. A flow collection or a dash
// indented past its key fails, naming the file and the line. A directory that holds no
// YAML file fails too, so a moved directory does not pass by being empty.
func TestYAMLGoldensKeepTheLayout(t *testing.T) {
	fsys := os.DirFS(".")
	for _, dir := range yamlGoldenDirs {
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			t.Errorf("read %s: %v; the YAML goldens live there", dir, err)
			continue
		}
		files := 0
		for _, e := range entries {
			if e.IsDir() || !slices.Contains(yamlGoldenExts, path.Ext(e.Name())) {
				continue
			}
			files++
			name := path.Join(dir, e.Name())
			src, err := fs.ReadFile(fsys, name)
			if err != nil {
				t.Errorf("read %s: %v", name, err)
				continue
			}
			for _, f := range yamlLayoutProblems(string(src)) {
				t.Errorf("%s: %s", name, f)
			}
		}
		if files == 0 {
			t.Errorf("%s holds no YAML file (%s); the layout gate has nothing to read there",
				dir, strings.Join(yamlGoldenExts, ", "))
		}
	}
}

// TestTheYAMLLayoutCheckFindsWhatIsWrong: a flow list, a flow map, and a dash past its
// key are each found with their line; {} for an empty map, a bracket or brace inside
// quotes or a plain scalar, and the text of a block scalar, which may hold lines that
// look like list items and flow collections, are not.
func TestTheYAMLLayoutCheckFindsWhatIsWrong(t *testing.T) {
	for _, c := range []struct {
		name string
		src  string
		want []string
	}{
		{"flow list", "a: [b, c]\n", []string{"line 1: a flow list"}},
		{"empty flow list", "a: []\n", []string{"line 1: a flow list"}},
		{"flow list as an item", "a:\n- [b]\n", []string{"line 2: a flow list"}},
		{"flow map", "a: {b: 1}\n", []string{"line 1: a flow map"}},
		{"flow map as an item", "a:\n- {b: 1}\n", []string{"line 2: a flow map"}},
		{"flow list in a list item", "a:\n- b: [c]\n", []string{"line 2: a flow list"}},
		{"dashes past the key", "a:\n  - b\n", []string{"line 2: the list dashes sit at column 2, past the key at column 0"}},
		{"dashes past a key in an item", "a:\n- b:\n    - c\n",
			[]string{"line 3: the list dashes sit at column 4, past the key at column 2"}},
		{"dashes past a quoted key", "\"x/y: z\":\n  - b\n", []string{"line 2: the list dashes sit at column 2"}},
		{"dashes past a top level key in a list", "- a:\n    - b\n", []string{"line 2: the list dashes sit at column 4, past the key at column 2"}},
		{"two findings", "a: [b]\nc:\n  - d\n", []string{"line 1: a flow list", "line 3: the list dashes"}},
		{"flow list after a block scalar", "a: |\n  x\nb: [c]\n", []string{"line 3: a flow list"}},
		{"flow list after a block scalar with an indicator", "a: |2-\n    x\nb: [c]\n", []string{"line 3: a flow list"}},
		{"flow list in a second document", "a: 1\n---\nb: [c]\n", []string{"line 3: a flow list"}},
		{"flow list with CRLF", "a: [b]\r\n", []string{"line 1: a flow list"}},
		{"dashes at the key", "a:\n- b\n- c\n", nil},
		{"dashes at the key with CRLF", "a:\r\n- b\r\n", nil},
		{"list of maps with lists", "a:\n- b: 1\n  c:\n  - d\n  - e: 2\n", nil},
		{"list of maps at the top", "- a:\n  - b\n- c: 1\n", nil},
		{"empty map", "a: {}\n", nil},
		{"empty map as an item", "a:\n- {}\n", nil},
		{"brackets in quotes", "a: \"[b]\"\nc: \"{d}\"\ne:\n- \"[f]\"\n", nil},
		{"brackets in a quoted key", "\"a: [b]\": 1\n\"c\\\" {\": 2\n", nil},
		{"brackets inside a plain scalar", "a: b[0]\nc: x {y}\nd: http://h/[1]\n", nil},
		{"block scalar text", "a: |\n  - x\n  [y]\n  {z}\nb: 1\n", nil},
		{"block scalar in a list item", "a:\n- k: |-\n    - x\n    [y]\n\n    {z}\n  j: 1\n", nil},
		{"block scalar with an indicator", "a: |2\n    - x\nb:\n- c\n", nil},
		{"comments and blank lines between a key and its list", "# - [x]\na:\n\n# note\n- b\n", nil},
		{"documents", "a:\n- b\n---\nc:\n- d\n", nil},
		{"scalar items", "a:\n- b: c\n- d\n", nil},
		{"empty source", "", nil},
	} {
		got := yamlLayoutProblems(c.src)
		if len(got) != len(c.want) {
			t.Errorf("%s: found %q, want %d finding(s) %q", c.name, got, len(c.want), c.want)
			continue
		}
		for i, w := range c.want {
			if !strings.Contains(got[i], w) {
				t.Errorf("%s: finding %d = %q, want it to contain %q", c.name, i, got[i], w)
			}
		}
	}
}

// yamlLayoutProblems reads src line by line and returns one finding per flow list, per
// flow map other than {}, and per list whose first dash sits right of the column of the
// key that holds it. It reads the shapes this module writes (double-quoted or bare keys
// and values, "- " items, block scalars, "---" between documents), not all of YAML.
func yamlLayoutProblems(src string) []string {
	var found []string
	// block is the column of the key that holds the open block scalar, or -1; holder is
	// the column of the key of the line before when that line is a bare "key:", or -1.
	block, holder := -1, -1
	for i, line := range strings.Split(src, "\n") {
		line = strings.TrimSuffix(line, "\r")
		text := strings.TrimLeft(line, " ")
		indent := len(line) - len(text)
		if block >= 0 {
			// A block scalar's text is every following line that is blank or deeper than its key.
			if text == "" || indent > block {
				continue
			}
			block = -1
		}
		if text == "" || text[0] == '#' {
			continue
		}
		if strings.HasPrefix(line, "---") {
			holder = -1
			continue
		}
		if strings.HasPrefix(text, "- ") && holder >= 0 && indent > holder {
			found = append(found, fmt.Sprintf("line %d: the list dashes sit at column %d, past the key at column %d; "+
				"write the dashes at the column of the key", i+1, indent, holder))
		}
		col, rest := indent, text
		for strings.HasPrefix(rest, "- ") {
			col += 2
			rest = strings.TrimLeft(rest[2:], " ")
		}
		keyed, value := splitYAMLKey(rest)
		holder = -1
		switch {
		case keyed && value == "":
			holder = col
		case keyed && yamlBlockHeader(value):
			block = col
		}
		switch {
		case strings.HasPrefix(value, "["):
			found = append(found, fmt.Sprintf("line %d: a flow list is written; write a block list", i+1))
		case strings.HasPrefix(value, "{") && value != "{}":
			found = append(found, fmt.Sprintf("line %d: a flow map is written; only {} for an empty map may be", i+1))
		}
	}
	return found
}

// splitYAMLKey splits the text after a line's dashes into its key and its value. keyed
// is false for a scalar item or a flow collection, whose text comes back as the value. A
// key is bare, up to the first ": " or a final ":", or double-quoted; the colon of a
// quoted key counts only after the closing quote.
func splitYAMLKey(s string) (keyed bool, value string) {
	end := -1
	if strings.HasPrefix(s, "[") || strings.HasPrefix(s, "{") {
		return false, s
	}
	if strings.HasPrefix(s, `"`) {
		for j := 1; j < len(s); j++ {
			if s[j] == '\\' {
				j++
			} else if s[j] == '"' {
				end = j + 1
				break
			}
		}
		if end < 0 || end >= len(s) || s[end] != ':' {
			return false, s
		}
	} else if end = strings.Index(s, ": "); end < 0 {
		if !strings.HasSuffix(s, ":") {
			return false, s
		}
		end = len(s) - 1
	}
	after := s[end+1:]
	if after != "" && after[0] != ' ' {
		return false, s
	}
	return true, strings.TrimSpace(after)
}

// yamlBlockHeader reports whether v opens a block scalar: | or >, then the chomping and
// indentation indicators.
func yamlBlockHeader(v string) bool {
	return (v[0] == '|' || v[0] == '>') && strings.Trim(v[1:], "+-0123456789") == ""
}
