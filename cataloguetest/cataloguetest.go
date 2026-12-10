// Package cataloguetest checks a repository's test catalogue (docs/test.md by
// default) against the test functions that exist, so a renamed or removed test
// fails the gate until the catalogue follows.
//
// Check is pure and returns one error; Assert wraps it for a test. Nothing here
// owns a flag. Check reads the tree through an fs.FS, so every path in a message
// is slash-separated and relative to the root.
//
// # What counts as a test
//
// A test is what the go tool takes as one: a top-level function with no
// receiver and no type parameter, named Test alone or Test followed by a rune
// that is not a lower-case letter, with exactly one parameter of type *T or
// *<package>.T and no result. TestMain takes *testing.M and is not a test. Every
// file whose name ends in _test.go is read with go/parser whatever its build
// constraint, and counts as a test file even when it holds no test.
//
// # What is not walked
//
// The root must hold a go.mod. The walk skips a directory named testdata or
// vendor, a directory whose name starts with "." or "_", a directory below the
// root that holds its own go.mod (a nested module), and every directory named in
// Options.Skip. A Skip entry that does not exist is not an error.
//
// # The layout a catalogue must keep
//
// A table is a run of consecutive lines that start with "|"; the row directly
// above a separator row is its header and is never read as a test.
//
//   - The first cell of a test row holds one test name alone, with or without
//     one pair of backticks. A first cell that starts with a test name and holds
//     more is refused with its line; any other first cell is not a test row.
//   - For each name, the number of test functions that carry it equals the
//     number of tables that list it (a name repeated down one table counts once
//     for that table).
//   - The summary sentence "<F> test files, <N> test functions" appears once or
//     more; the first match holds the numbers of the tree.
//   - The first table headed Package, Files, Tests has one row per directory that
//     holds a _test.go file, and a Total row. A row's first cell names the
//     directory by its slash path relative to the root, or by the word root for
//     the root itself; only the first word counts, so "root (`mod`)" is fine.
//     Bold marks and backticks are ignored, and a carriage return at the end of
//     a line is dropped.
//
// # Findings and their order
//
// Check collects every finding and returns them in one error: a first line
// "cataloguetest: <doc> does not match the tests under <root>:" and then one
// finding per line, indented by two spaces. A finding that points at a
// catalogue line comes first, sorted by that line and then by text; findings
// with no line follow, sorted by text. The errors that stop the check at once (a
// root without go.mod, an invalid catalogue path, an unreadable or unparsable
// test file, an unreadable catalogue, a failed walk) are returned alone.
package cataloguetest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// defaultDoc is the catalogue an empty Options.Doc names.
const defaultDoc = "docs/test.md"

// summaryRE finds the sentence that states the totals.
var summaryRE = regexp.MustCompile(`(\d+) test files, (\d+) test functions`)

// Options selects the catalogue and the directories that are not walked.
type Options struct {
	// Doc is the catalogue, slash-separated and relative to the root. Empty means
	// docs/test.md.
	Doc string

	// Skip lists directories that are not walked, slash-separated and relative to
	// the root.
	Skip []string
}

// Check verifies the catalogue under root against its test functions and
// returns every finding in one error.
func Check(root string, o Options) error {
	return check(os.DirFS(root), root, o)
}

// Assert fails the test once when the catalogue does not match the tests.
func Assert(t testing.TB, root string, o Options) {
	t.Helper()
	if err := Check(root, o); err != nil {
		t.Errorf("%v", err)
	}
}

// finding is one mismatch. line is the catalogue line it points at, or 0.
type finding struct {
	line int
	text string
}

// census is what the walk found: test files and test functions per directory,
// and the directory of every function by name.
type census struct {
	files  map[string]int
	tests  map[string]int
	funcs  map[string][]string
	nFiles int
	nTests int
}

// check is Check over any file system; root only names the tree in messages.
func check(fsys fs.FS, root string, o Options) error {
	doc := o.Doc
	if doc == "" {
		doc = defaultDoc
	}
	if !fs.ValidPath(doc) {
		return fmt.Errorf("cataloguetest: the catalogue path %q must be slash-separated and inside the root %s "+
			"(no leading slash, no \".\" or \"..\" element); set Options.Doc relative to the root", doc, root)
	}
	if _, err := fs.Stat(fsys, "go.mod"); err != nil {
		return fmt.Errorf("cataloguetest: %s is not a module root: it has no go.mod (%w); "+
			"pass the directory that holds go.mod", root, err)
	}
	skip := make(map[string]bool, len(o.Skip))
	for _, s := range o.Skip {
		skip[path.Clean(s)] = true
	}
	c, err := scan(fsys, skip)
	if err != nil {
		return err
	}
	src, err := fs.ReadFile(fsys, doc)
	if err != nil {
		return fmt.Errorf("cataloguetest: read the catalogue %s: %w; create it or set Options.Doc", doc, err)
	}
	lines, tables := parseCatalogue(string(src))
	listed, found := listings(tables, doc)
	found = append(found, nameFindings(c, listed, doc)...)
	found = append(found, sentenceFindings(lines, c, doc, root)...)
	found = append(found, packageFindings(tables, c, doc)...)
	if len(found) == 0 {
		return nil
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if (a.line == 0) != (b.line == 0) {
			return b.line == 0
		}
		if a.line != b.line {
			return a.line < b.line
		}
		return a.text < b.text
	})
	var sb strings.Builder
	fmt.Fprintf(&sb, "cataloguetest: %s does not match the tests under %s:", doc, root)
	for _, f := range found {
		sb.WriteString("\n  " + f.text)
	}
	return fmt.Errorf("%s", sb.String())
}

// scan walks the tree and parses every _test.go file.
func scan(fsys fs.FS, skip map[string]bool) (census, error) {
	c := census{files: map[string]int{}, tests: map[string]int{}, funcs: map[string][]string{}}
	fset := token.NewFileSet()
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("cataloguetest: walk %s: %w", p, err)
		}
		if d.IsDir() {
			if p != "." && skipDir(fsys, p, d.Name(), skip) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("cataloguetest: read %s: %w", p, err)
		}
		file, err := parser.ParseFile(fset, p, src, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("cataloguetest: parse %s: %w", p, err)
		}
		dir := path.Dir(p)
		c.files[dir]++
		c.nFiles++
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && isTest(fd) {
				c.tests[dir]++
				c.nTests++
				c.funcs[fd.Name.Name] = append(c.funcs[fd.Name.Name], dir)
			}
		}
		return nil
	})
	if err != nil {
		return census{}, err
	}
	for _, dirs := range c.funcs {
		sort.Strings(dirs)
	}
	return c, nil
}

// skipDir reports whether the walk leaves a directory out. The root is never
// passed here.
func skipDir(fsys fs.FS, p, name string, skip map[string]bool) bool {
	if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") ||
		strings.HasPrefix(name, "_") || skip[p] {
		return true
	}
	_, err := fs.Stat(fsys, path.Join(p, "go.mod"))
	return err == nil
}

// isTestName applies the name rule: Test alone, or Test and then a rune that is
// not a lower-case letter.
func isTestName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Test")
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return !unicode.IsLower(r)
}

// isTest reports whether the go tool would run fd as a test.
func isTest(fd *ast.FuncDecl) bool {
	if fd.Recv != nil || fd.Type.TypeParams != nil || !isTestName(fd.Name.Name) {
		return false
	}
	if fd.Type.Results.NumFields() > 0 {
		return false
	}
	params := fd.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	star, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch x := star.X.(type) {
	case *ast.Ident:
		return x.Name == "T"
	case *ast.SelectorExpr:
		return x.Sel.Name == "T"
	}
	return false
}

// row is one table row with its 1-based catalogue line.
type row struct {
	line  int
	cells []string
}

// table holds the header cells and the body rows of one table.
type table struct {
	header []string
	rows   []row
}

// parseCatalogue splits the text into lines (a trailing carriage return is
// dropped) and reads the tables.
func parseCatalogue(text string) ([]string, []table) {
	lines := strings.Split(text, "\n")
	var tables []table
	var run []row
	flush := func() {
		if len(run) > 0 {
			tables = append(tables, buildTable(run))
			run = nil
		}
	}
	for i, ln := range lines {
		ln = strings.TrimSuffix(ln, "\r")
		lines[i] = ln
		if strings.HasPrefix(ln, "|") {
			run = append(run, row{line: i + 1, cells: cellsOf(ln)})
		} else {
			flush()
		}
	}
	flush()
	return lines, tables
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

// buildTable marks separator and header rows and keeps the body rows.
func buildTable(run []row) table {
	var t table
	sep := make([]bool, len(run))
	for i, r := range run {
		sep[i] = isSeparator(r.cells)
	}
	hdr := make([]bool, len(run))
	for i := 1; i < len(run); i++ {
		if sep[i] {
			hdr[i-1] = true
			if t.header == nil && !sep[i-1] {
				t.header = run[i-1].cells
			}
		}
	}
	for i, r := range run {
		if !sep[i] && !hdr[i] {
			t.rows = append(t.rows, r)
		}
	}
	return t
}

// firstName splits a first cell into the token that may be a test name and what
// follows it. The token is the leading run of letters, digits and "_", inside one
// pair of backticks when the cell opens with one; whatever else the backticks hold
// is part of what follows. An unclosed backtick yields no token.
func firstName(cell string) (token, rest string) {
	if strings.HasPrefix(cell, "`") {
		i := strings.IndexByte(cell[1:], '`')
		if i < 0 {
			return "", ""
		}
		inner := cell[1 : 1+i]
		n := wordLen(inner)
		return inner[:n], inner[n:] + cell[2+i:]
	}
	n := wordLen(cell)
	return cell[:n], cell[n:]
}

// wordLen is the length in bytes of the leading run of letters, digits and "_".
func wordLen(s string) int {
	for i, r := range s {
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return i
		}
	}
	return len(s)
}

// listings reads the test rows of every table: the line of the first row that
// lists each name, per table, and a finding for each first cell that holds more
// than a name.
func listings(tables []table, doc string) (map[string][]int, []finding) {
	listed := map[string][]int{}
	var out []finding
	for _, tb := range tables {
		seen := map[string]bool{}
		for _, r := range tb.rows {
			token, rest := firstName(r.cells[0])
			if !isTestName(token) {
				continue
			}
			if strings.TrimSpace(rest) != "" {
				out = append(out, finding{line: r.line, text: fmt.Sprintf(
					"%s line %d: the first cell holds %q, but it must hold one test name alone: give each test its own row",
					doc, r.line, r.cells[0])})
				continue
			}
			if !seen[token] {
				seen[token] = true
				listed[token] = append(listed[token], r.line)
			}
		}
	}
	return listed, out
}

// nameFindings applies the name rule: functions that carry a name equal the
// tables that list it. A directory is shown as the package table names it, so
// the root is "root".
func nameFindings(c census, listed map[string][]int, doc string) []finding {
	names := map[string]bool{}
	for n := range c.funcs {
		names[n] = true
	}
	for n := range listed {
		names[n] = true
	}
	var out []finding
	for name := range names {
		lines := listed[name]
		dirs := make([]string, len(c.funcs[name]))
		for i, d := range c.funcs[name] {
			dirs[i] = dirLabel(d)
		}
		switch {
		case len(lines) == 0:
			out = append(out, finding{text: fmt.Sprintf("%s (%s) is not listed in %s: add its row",
				name, strings.Join(dirs, ", "), doc)})
		case len(dirs) == 0:
			for _, ln := range lines {
				out = append(out, finding{line: ln, text: fmt.Sprintf(
					"%s line %d lists %s, which no test file defines: remove the row or correct the name", doc, ln, name)})
			}
		case len(dirs) != len(lines):
			out = append(out, finding{line: lines[0], text: fmt.Sprintf(
				"%s is defined by %d test function(s) (%s) but listed in %d table(s) (lines %s) of %s: "+
					"list it once in a table per function, and remove the rows of a test that no longer exists",
				name, len(dirs), strings.Join(dirs, ", "), len(lines), joinInts(lines), doc)})
		}
	}
	return out
}

func joinInts(ns []int) string {
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

// sentenceFindings checks the first "<F> test files, <N> test functions".
func sentenceFindings(lines []string, c census, doc, root string) []finding {
	for i, ln := range lines {
		m := summaryRE.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		f, _ := strconv.Atoi(m[1])
		n, _ := strconv.Atoi(m[2])
		if f == c.nFiles && n == c.nTests {
			return nil
		}
		return []finding{{line: i + 1, text: fmt.Sprintf(
			"%s line %d says %d test files, %d test functions, but the tests under %s have %d test files, %d test functions: "+
				"correct the sentence", doc, i+1, f, n, root, c.nFiles, c.nTests)}}
	}
	return []finding{{text: fmt.Sprintf(
		"%s has no summary sentence: add \"%d test files, %d test functions\" (the tree's numbers)",
		doc, c.nFiles, c.nTests)}}
}

var cleanCell = strings.NewReplacer("*", "", "`", "")

// number reads a decimal count from a cell, ignoring bold marks.
func number(cell string) (int, bool) {
	n, err := strconv.ParseUint(strings.TrimSpace(strings.ReplaceAll(cell, "*", "")), 10, 31)
	return int(n), err == nil
}

func cellAt(cells []string, i int) string {
	if i < len(cells) {
		return cells[i]
	}
	return ""
}

func dirLabel(dir string) string {
	if dir == "." {
		return "root"
	}
	return dir
}

// packageFindings checks the first Package, Files, Tests table against the
// tree: one row per directory with a _test.go file, and a Total row.
func packageFindings(tables []table, c census, doc string) []finding {
	var pt *table
	for i := range tables {
		if slices.Equal(tables[i].header, []string{"Package", "Files", "Tests"}) {
			pt = &tables[i]
			break
		}
	}
	if pt == nil {
		return []finding{{text: fmt.Sprintf("%s has no package table: add a table headed Package, Files, Tests "+
			"with one row per directory that holds a _test.go file and a Total row", doc)}}
	}
	var out []finding
	named := map[string]int{}
	hasTotal := false
	for _, r := range pt.rows {
		fields := strings.Fields(cleanCell.Replace(r.cells[0]))
		if len(fields) == 0 {
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d: the first cell names no directory: write a directory, the word root, or Total", doc, r.line)})
			continue
		}
		word := fields[0]
		label := word
		ok := true
		files, okF := number(cellAt(r.cells, 1))
		if !okF {
			ok = false
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d: the Files cell %q of %s is not a number: write the count in decimal digits",
				doc, r.line, cellAt(r.cells, 1), label)})
		}
		tests, okT := number(cellAt(r.cells, 2))
		if !okT {
			ok = false
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d: the Tests cell %q of %s is not a number: write the count in decimal digits",
				doc, r.line, cellAt(r.cells, 2), label)})
		}
		if word == "Total" {
			hasTotal = true
			if ok && (files != c.nFiles || tests != c.nTests) {
				out = append(out, finding{line: r.line, text: fmt.Sprintf(
					"%s line %d: the Total row says %d files, %d tests, but the tree has %d files, %d tests: correct the Total row",
					doc, r.line, files, tests, c.nFiles, c.nTests)})
			}
			continue
		}
		dir := "."
		if word != "root" {
			dir = path.Clean(word)
		}
		if first, dup := named[dir]; dup {
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d: %s is already named by the row at line %d: keep one row per directory",
				doc, r.line, dirLabel(dir), first)})
			continue
		}
		named[dir] = r.line
		switch {
		case c.files[dir] == 0:
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d names %s, which has no _test.go file: remove the row or correct the directory",
				doc, r.line, dirLabel(dir))})
		case ok && (files != c.files[dir] || tests != c.tests[dir]):
			out = append(out, finding{line: r.line, text: fmt.Sprintf(
				"%s line %d: %s lists %d files, %d tests, but the directory has %d files, %d tests: correct the row",
				doc, r.line, dirLabel(dir), files, tests, c.files[dir], c.tests[dir])})
		}
	}
	for dir, n := range c.files {
		if _, ok := named[dir]; !ok {
			out = append(out, finding{text: fmt.Sprintf(
				"%s has %d test files, %d test functions and no row in the package table of %s: add `| %s | %d | %d |`",
				dirLabel(dir), n, c.tests[dir], doc, dirLabel(dir), n, c.tests[dir])})
		}
	}
	if !hasTotal {
		out = append(out, finding{text: fmt.Sprintf(
			"the package table of %s has no Total row: add one with %d files and %d tests", doc, c.nFiles, c.nTests)})
	}
	return out
}
