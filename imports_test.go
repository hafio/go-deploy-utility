package deployutility

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// packageTableDoc is the guide that holds the package table.
const packageTableDoc = "docs/developer.md"

// packageTableHeader is the header row of the package table.
var packageTableHeader = []string{"Package", "Imports", "Tests also import"}

// TestThePackageTableMatchesTheImports: the table in the section "Packages and
// imports" of docs/developer.md has one row per directory that holds a Go file,
// and each row's Imports and Tests also import cells match what the files import
// from this module. A package with no row, a row for no package and a cell that
// differs from the code all fail, each finding saying what to write. This file
// imports no package of the module, so the table's root row stays true.
func TestThePackageTableMatchesTheImports(t *testing.T) {
	fsys := os.DirFS(".")
	code, err := readModuleImports(fsys)
	if err != nil {
		t.Fatal(err)
	}
	src, err := fs.ReadFile(fsys, packageTableDoc)
	if err != nil {
		t.Fatalf("read %s: %v; the package table lives there", packageTableDoc, err)
	}
	found := comparePackageTable(string(src), code)
	if len(found) == 0 {
		return
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "the package table in %s does not match the imports under the module root:", packageTableDoc)
	for _, f := range found {
		sb.WriteString("\n  " + f.text)
	}
	t.Errorf("%s", sb.String())
}

// pkgImports is what one directory imports from the module, each list sorted and
// without repeats. Tests holds what its _test.go files add: their imports, less
// the non-test imports and the directory's own name.
type pkgImports struct {
	Imports []string
	Tests   []string
}

// finding is one mismatch. line is the line of the guide it points at, or 0.
type finding struct {
	line int
	text string
}

// readModuleImports walks the tree and returns, per directory that holds a .go
// file, the module packages its files import. The directory is named as the
// table names it: root for the module root, else its slash path.
func readModuleImports(fsys fs.FS) (map[string]pkgImports, error) {
	mod, err := modulePath(fsys)
	if err != nil {
		return nil, err
	}
	prod := map[string]map[string]bool{}
	tests := map[string]map[string]bool{}
	fset := token.NewFileSet()
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", p, err)
		}
		if d.IsDir() {
			if p != "." && skipDir(fsys, p, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		file, err := parser.ParseFile(fset, p, src, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		label := dirLabel(path.Dir(p))
		if prod[label] == nil {
			prod[label] = map[string]bool{}
			tests[label] = map[string]bool{}
		}
		into := prod[label]
		if strings.HasSuffix(d.Name(), "_test.go") {
			into = tests[label]
		}
		for _, imp := range file.Imports {
			ipath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return fmt.Errorf("parse %s: import %s is not a quoted path: %w", p, imp.Path.Value, err)
			}
			if name, ok := moduleName(mod, ipath); ok {
				into[name] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]pkgImports, len(prod))
	for label, set := range prod {
		var extra []string
		for name := range tests[label] {
			if !set[name] && name != label {
				extra = append(extra, name)
			}
		}
		out[label] = pkgImports{Imports: sortedKeys(set), Tests: sortedList(extra)}
	}
	return out, nil
}

// modulePath reads the module path from the module line of go.mod.
func modulePath(fsys fs.FS) (string, error) {
	src, err := fs.ReadFile(fsys, "go.mod")
	if err != nil {
		return "", fmt.Errorf("read go.mod: %w; run the test from the module root", err)
	}
	for _, ln := range strings.Split(string(src), "\n") {
		fields := strings.Fields(ln)
		if len(fields) >= 2 && fields[0] == "module" {
			if m, err := strconv.Unquote(fields[1]); err == nil {
				return m, nil
			}
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("go.mod has no module line: add one")
}

// moduleName turns an import path into the table's name for a package of the
// module: root for the module path itself, else the path below it. Any other
// import is not a package of the module.
func moduleName(mod, ipath string) (string, bool) {
	if ipath == mod {
		return "root", true
	}
	return strings.CutPrefix(ipath, mod+"/")
}

// skipDir reports whether the walk leaves a directory out: testdata, vendor, a
// name that starts with "." or "_", and a nested module. The root is never
// passed here.
func skipDir(fsys fs.FS, p, name string) bool {
	if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return true
	}
	_, err := fs.Stat(fsys, path.Join(p, "go.mod"))
	return err == nil
}

func dirLabel(dir string) string {
	if dir == "." {
		return "root"
	}
	return dir
}

func sortedKeys(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	return sortedList(out)
}

func sortedList(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return slices.Compact(out)
}

// cellList writes a list as the table does: the word none, or names in backticks
// separated by a comma and a space.
func cellList(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = "`" + n + "`"
	}
	return strings.Join(parts, ", ")
}

// rowText is a complete table row for a package.
func rowText(name string, c pkgImports) string {
	return fmt.Sprintf("| `%s` | %s | %s |", name, cellList(c.Imports), cellList(c.Tests))
}

// cellsOf splits a table line into trimmed cells, without the outer bars.
func cellsOf(line string) []string {
	s := strings.TrimPrefix(line, "|")
	s = strings.TrimSuffix(strings.TrimRight(s, " \t"), "|")
	cells := strings.Split(s, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// isSeparator reports whether every cell holds only "-", ":" and spaces and at
// least one "-" appears.
func isSeparator(cells []string) bool {
	dash := false
	for _, c := range cells {
		if strings.Trim(c, "-: ") != "" {
			return false
		}
		dash = dash || strings.Contains(c, "-")
	}
	return dash
}

// parseList reads a cell: the word none (an empty list), or one or more names,
// each in backticks, separated by commas. ok is false for any other shape.
func parseList(cell string) (names []string, ok bool) {
	if cell == "none" {
		return nil, true
	}
	for _, part := range strings.Split(cell, ",") {
		part = strings.TrimSpace(part)
		if len(part) < 3 || !strings.HasPrefix(part, "`") || !strings.HasSuffix(part, "`") ||
			strings.Contains(part[1:len(part)-1], "`") {
			return nil, false
		}
		names = append(names, part[1:len(part)-1])
	}
	return names, true
}

// comparePackageTable reads the package table in the guide's text and compares it
// with what the code imports. It returns every difference, sorted by line and
// then by text, findings with no line last. It does not look at the order of the
// rows or at the prose under the table.
func comparePackageTable(doc string, code map[string]pkgImports) []finding {
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	start := -1
	for i := 0; i+1 < len(lines); i++ {
		if strings.HasPrefix(lines[i], "|") && slices.Equal(cellsOf(lines[i]), packageTableHeader) &&
			strings.HasPrefix(lines[i+1], "|") && isSeparator(cellsOf(lines[i+1])) {
			start = i + 2
			break
		}
	}
	if start < 0 {
		return []finding{{text: fmt.Sprintf("%s has no package table: add the section Packages and imports with a table "+
			"headed `| Package | Imports | Tests also import |` and one row per directory that holds a Go file", packageTableDoc)}}
	}
	var out []finding
	named := map[string]int{}
	for i := start; i < len(lines) && strings.HasPrefix(lines[i], "|"); i++ {
		line := i + 1
		cells := cellsOf(lines[i])
		if len(cells) != 3 {
			out = append(out, finding{line, fmt.Sprintf(
				"%s line %d: the row has %d cells, but a row has exactly three: write `| `package` | imports | tests |`, "+
					"each list the word none or names in backticks separated by commas", packageTableDoc, line, len(cells))})
			continue
		}
		names, ok := parseList(cells[0])
		if !ok || len(names) != 1 || cells[0] == "none" {
			out = append(out, finding{line, fmt.Sprintf(
				"%s line %d: the first cell is %q, but it must hold one package name in backticks, such as `runner`",
				packageTableDoc, line, cells[0])})
			continue
		}
		name := names[0]
		if first, dup := named[name]; dup {
			out = append(out, finding{line, fmt.Sprintf(
				"%s line %d: `%s` already has a row at line %d: keep one row per package",
				packageTableDoc, line, name, first)})
			continue
		}
		named[name] = line
		want, found := code[name]
		if !found {
			out = append(out, finding{line, fmt.Sprintf(
				"%s line %d: the table has a row for `%s`, which is no directory with a Go file in the tree: remove the row",
				packageTableDoc, line, name)})
			continue
		}
		out = append(out, compareCell(line, name, "Imports", cells[1], want.Imports)...)
		out = append(out, compareCell(line, name, "Tests also import", cells[2], want.Tests)...)
	}
	for name, c := range code {
		if _, ok := named[name]; !ok {
			out = append(out, finding{0, fmt.Sprintf("`%s` has no row in the package table of %s: add `%s`",
				name, packageTableDoc, rowText(name, c))})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.line == 0) != (b.line == 0) {
			return b.line == 0
		}
		if a.line != b.line {
			return a.line < b.line
		}
		return a.text < b.text
	})
	return out
}

// compareCell checks one list cell of a row against the code's list, as a set,
// and checks that the cell is sorted and repeats no name.
func compareCell(line int, name, column, cell string, want []string) []finding {
	got, ok := parseList(cell)
	if !ok {
		return []finding{{line, fmt.Sprintf(
			"%s line %d: the %s cell of `%s` is %q, but it must be the word none or names in backticks separated by commas: write %s",
			packageTableDoc, line, column, name, cell, cellList(want))}}
	}
	sorted := sortedList(got)
	if !slices.Equal(sorted, want) {
		return []finding{{line, fmt.Sprintf(
			"%s line %d: `%s` column %s says %s, but the code says %s: write %s",
			packageTableDoc, line, name, column, cellList(got), cellList(want), cellList(want))}}
	}
	if !slices.Equal(got, sorted) {
		return []finding{{line, fmt.Sprintf(
			"%s line %d: `%s` column %s is %s, which is not sorted or repeats a name: write %s",
			packageTableDoc, line, name, column, cellList(got), cellList(sorted))}}
	}
	return nil
}
