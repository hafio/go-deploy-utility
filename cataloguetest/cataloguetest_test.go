package cataloguetest

import (
	"errors"
	"fmt"
	"go/scanner"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// src is a test file holding one empty test function per name.
func src(names ...string) string {
	var sb strings.Builder
	sb.WriteString("package x\n\nimport \"testing\"\n")
	for _, n := range names {
		sb.WriteString("\nfunc " + n + "(t *testing.T) {}\n")
	}
	return sb.String()
}

// raw builds a tree from name, body pairs, with no go.mod and no catalogue.
func raw(kv ...string) fstest.MapFS {
	m := fstest.MapFS{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = &fstest.MapFile{Data: []byte(kv[i+1])}
	}
	return m
}

// build is raw plus a go.mod and the catalogue at docs/test.md.
func build(doc string, kv ...string) fstest.MapFS {
	m := raw(kv...)
	m["go.mod"] = &fstest.MapFile{Data: []byte("module example.com/x\n")}
	m["docs/test.md"] = &fstest.MapFile{Data: []byte(doc)}
	return m
}

// head is a catalogue's title, summary sentence and package table; each row is
// the text between the outer bars.
func head(files, tests int, rows ...string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Tests\n\n%d test files, %d test functions.\n\n| Package | Files | Tests |\n| --- | --- | --- |\n", files, tests)
	for _, r := range rows {
		sb.WriteString("| " + r + " |\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

// The small tree: x_test.go holds TestA and TestB, sub/y_test.go holds TestC.
func smallTree(doc string) fstest.MapFS {
	return build(doc, "x_test.go", src("TestA", "TestB"), "sub/y_test.go", src("TestC"))
}

const bodyX = "### x_test.go\n\n| Test | What |\n| --- | --- |\n| `TestA` | a |\n| `TestB` | b |\n\n"
const bodySub = "### sub, y_test.go\n\n| Test | What |\n| --- | --- |\n| `TestC` | c |\n"

func goodDoc() string {
	return head(2, 3, "root | 1 | 2", "sub | 1 | 1", "**Total** | **2** | **3**") + bodyX + bodySub
}

func lineOf(doc, sub string) int {
	for i, ln := range strings.Split(doc, "\n") {
		if strings.Contains(ln, sub) {
			return i + 1
		}
	}
	return 0
}

// wantFindings requires the header and exactly one finding line per want, in
// order; "~" inside a want separates parts that must all appear in that line.
func wantFindings(t *testing.T, err error, wants ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("check passed, want %d findings %q", len(wants), wants)
	}
	lines := strings.Split(err.Error(), "\n")
	if !strings.HasPrefix(lines[0], "cataloguetest: ") || !strings.HasSuffix(lines[0], ":") {
		t.Errorf("first line = %q, want the header", lines[0])
	}
	got := lines[1:]
	if len(got) != len(wants) {
		t.Fatalf("%d findings, want %d:\n%v", len(got), len(wants), err)
	}
	for i, want := range wants {
		for _, part := range strings.Split(want, "~") {
			if !strings.Contains(got[i], part) {
				t.Errorf("finding %d = %q, want it to contain %q", i+1, got[i], part)
			}
		}
	}
}

// wantRefusal requires a single-line error that holds every part.
func wantRefusal(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("check passed, want a refusal with %q", parts)
	}
	if strings.Contains(err.Error(), "\n") {
		t.Errorf("err = %q, want a single-line refusal", err)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("err = %v, want it to contain %q", err, p)
		}
	}
}

func mustPass(t *testing.T, fsys fs.FS, o Options) {
	t.Helper()
	if err := check(fsys, ".", o); err != nil {
		t.Errorf("check: %v", err)
	}
}

// failFS opens every name in fail with an error and passes the rest through.
type failFS struct {
	fs.FS
	fail map[string]bool
}

var errDisk = errors.New("disk on fire")

func (f failFS) Open(name string) (fs.File, error) {
	if f.fail[name] {
		return nil, &fs.PathError{Op: "open", Path: name, Err: errDisk}
	}
	return f.FS.Open(name)
}

// TestMatchingTreeLayoutM: backticked names, Test / What it covers / Source
// columns, "### pkg, file_test.go" headings, several tables for one directory, a
// root row that carries the module name and bold Total numbers all pass.
func TestMatchingTreeLayoutM(t *testing.T) {
	doc := head(3, 5, "root (`mod`) | 1 | 2", "sub | 2 | 3", "**Total** | **3** | **5**") +
		"### root, x_test.go\n\n| Test | What it covers | Source |\n| --- | --- | --- |\n| `TestA` | a | new |\n| `TestB` | b | new |\n\n" +
		"### sub, y_test.go\n\n| Test | What it covers | Source |\n| --- | --- | --- |\n| `TestC` | c | new |\n\n" +
		"| Test | What it covers | Source |\n| --- | --- | --- |\n| `TestD` | d | new |\n\n" +
		"### sub, z_test.go\n\n| Test | What it covers | Source |\n| --- | --- | --- |\n| `TestE` | e | new |\n"
	mustPass(t, build(doc, "x_test.go", src("TestA", "TestB"), "sub/y_test.go", src("TestC", "TestD"), "sub/z_test.go", src("TestE")), Options{})
}

// TestMatchingTreeLayoutB: backticked names under "## internal/x" and "###
// file_test.go" headings, one table per file, a directory that is not the root.
func TestMatchingTreeLayoutB(t *testing.T) {
	doc := head(2, 3, "internal/x | 2 | 3", "**Total** | **2** | **3**") +
		"## internal/x\n\n### a_test.go\n\n| Test | What it covers |\n| --- | --- |\n| `TestOne` | one |\n| `TestTwo` | two |\n\n" +
		"### b_test.go\n\n| Test | What it covers |\n| --- | --- |\n| `TestThree` | three |\n"
	mustPass(t, build(doc, "internal/x/a_test.go", src("TestOne", "TestTwo"), "internal/x/b_test.go", src("TestThree")), Options{})
}

// TestMatchingTreeLayoutA: bare names under Test / Case / Verifies columns, with
// one name repeated down a single table once per case, count as one listing.
func TestMatchingTreeLayoutA(t *testing.T) {
	doc := head(1, 2, "root | 1 | 2", "Total | 1 | 2") +
		"| Test | Case | Verifies |\n| --- | --- | --- |\n| TestMatrix | empty | a |\n| TestMatrix | one | b |\n| TestMatrix | many | c |\n| TestOther | only | d |\n"
	mustPass(t, build(doc, "a_test.go", src("TestMatrix", "TestOther")), Options{})
}

// TestTestWithNoRow: a test function that no table lists is named with its
// directory and told to get a row.
func TestTestWithNoRow(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| `TestB` | b |\n", "", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}), "TestB (root) is not listed in docs/test.md: add its row")
}

// TestRowWithNoTest: a row for a name that no test file defines is reported with
// its line and told to be removed or corrected.
func TestRowWithNoTest(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| `TestB` | b |\n", "| `TestB` | b |\n| `TestGhost` | g |\n", 1)
	n := lineOf(doc, "TestGhost")
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("docs/test.md line %d lists TestGhost, which no test file defines: remove the row or correct the name", n))
}

// TestRenamedTestReportsBothFindings: a renamed test is one row with no test and
// one test with no row, reported together, the row first because it has a line.
func TestRenamedTestReportsBothFindings(t *testing.T) {
	doc := strings.Replace(goodDoc(), "`TestB`", "`TestBee`", 1)
	n := lineOf(doc, "TestBee")
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d lists TestBee, which no test file defines", n),
		"TestB (root) is not listed in docs/test.md")
}

// TestTwinRemovedFromOnePackage: a name defined in two directories passes with
// two tables, and fails once one of the functions is removed.
func TestTwinRemovedFromOnePackage(t *testing.T) {
	body := bodyX + "### sub, y_test.go\n\n| Test | What |\n| --- | --- |\n| `TestA` | a |\n| `TestC` | c |\n"
	both := head(2, 4, "root | 1 | 2", "sub | 1 | 2", "Total | 2 | 4") + body
	mustPass(t, build(both, "x_test.go", src("TestA", "TestB"), "sub/y_test.go", src("TestA", "TestC")), Options{})
	one := head(2, 3, "root | 1 | 2", "sub | 1 | 1", "Total | 2 | 3") + body
	wantFindings(t, check(smallTree(one), ".", Options{}),
		"TestA is defined by 1 test function(s) (root)~listed in 2 table(s)")
}

// TestNameListedInMoreTablesThanFunctions: a second table that lists a name one
// function carries is reported with both lines.
func TestNameListedInMoreTablesThanFunctions(t *testing.T) {
	doc := goodDoc() + "\n### again\n\n| Test | What |\n| --- | --- |\n| `TestA` | again |\n"
	first, second := lineOf(doc, "`TestA` | a |"), lineOf(doc, "again |")
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("TestA is defined by 1 test function(s) (root)~listed in 2 table(s) (lines %d, %d)", first, second))
}

// TestNameListedInFewerTablesThanFunctions: a name that two directories define
// and one table lists is reported with both directories.
func TestNameListedInFewerTablesThanFunctions(t *testing.T) {
	doc := head(2, 2, "root | 1 | 1", "sub | 1 | 1", "Total | 2 | 2") +
		"### x\n\n| Test | What |\n| --- | --- |\n| `TestA` | a |\n"
	wantFindings(t, check(build(doc, "x_test.go", src("TestA"), "sub/y_test.go", src("TestA")), ".", Options{}),
		"TestA is defined by 2 test function(s) (root, sub)~listed in 1 table(s)")
}

// TestTwoNamesInOneCellRefused: a first cell that starts with a name and holds
// more, outside its backticks or inside them, is refused with its line, and the
// name it dropped has no row.
func TestTwoNamesInOneCellRefused(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| `TestB` | b |", "| `TestB` / `TestC` | bc |", 1)
	n := lineOf(doc, "bc |")
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("docs/test.md line %d: the first cell holds %q~one test name alone~give each test its own row", n, "`TestB` / `TestC`"),
		"TestB (root) is not listed in docs/test.md")
	bare := strings.Replace(goodDoc(), "| `TestB` | b |", "| TestB, TestC | bc |", 1)
	wantFindings(t, check(smallTree(bare), ".", Options{}),
		fmt.Sprintf("line %d: the first cell holds %q", lineOf(bare, "bc |"), "TestB, TestC"),
		"TestB (root) is not listed")
	inside := strings.Replace(goodDoc(), "| `TestB` | b |", "| `TestB/case` | bc |", 1)
	wantFindings(t, check(smallTree(inside), ".", Options{}),
		fmt.Sprintf("line %d: the first cell holds %q", lineOf(inside, "bc |"), "`TestB/case`"),
		"TestB (root) is not listed")
}

// TestHeaderCellAndProseAreNotNames: the header cell Test is never read, and a
// first cell that is prose, Tests, a lower-case continuation, an unclosed
// backtick or an indented line is not a test row.
func TestHeaderCellAndProseAreNotNames(t *testing.T) {
	doc := goodDoc() +
		"\n| Tests | x |\n| --- | --- |\n| Some prose | y |\n| `Testing` | z |\n| `TestZ | z |\n| TestlowerCase | 1 |\n|\n\n  | TestQ | x |\n"
	mustPass(t, smallTree(doc), Options{})
}

const oddFile = `package x

import "testing"

type R struct{}

func Test(t *testing.T)                {}
func Test_x(t *testing.T)              {}
func Test1(t *testing.T)               {}
func TestX(t *testing.T)               {}
func TestUnnamed(*testing.T)           {}
func TestBlank(_ *testing.T)           {}
func TestDot(t *T)                     {}
func TestMain(m *testing.M)            {}
func (R) TestMethod(t *testing.T)      {}
func TestTwo(t *testing.T, n int)      {}
func TestResult(t *testing.T) int      { return 0 }
func Testfoo(t *testing.T)             {}
func TestGeneric[P any](t *testing.T)  {}
func TestValue(t testing.T)            {}
func TestNoParam()                     {}
func TestWrongSel(t *testing.B)        {}
func TestTwoNames(a, b *testing.T)     {}
func TestOtherType(t *U)               {}
func TestSlice(t []int)                {}
func TestDoubleStar(t **testing.T)     {}
`

// TestWhatCountsAsATest: Test alone, Test_x, Test1, TestX with a named, unnamed
// or blank parameter and a dot-imported *T are tests; TestMain, a method, two
// parameters, a result, a lower-case continuation, a type parameter and a
// parameter that is not a pointer to T are not.
func TestWhatCountsAsATest(t *testing.T) {
	c, err := scan(raw("a_test.go", oddFile), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for n := range c.funcs {
		names = append(names, n)
	}
	slices.Sort(names)
	want := []string{"Test", "Test1", "TestBlank", "TestDot", "TestUnnamed", "TestX", "Test_x"}
	if !slices.Equal(names, want) {
		t.Errorf("tests = %q, want %q", names, want)
	}
	if c.nFiles != 1 || c.nTests != len(want) || c.files["."] != 1 || c.tests["."] != len(want) {
		t.Errorf("counts = %d files, %d tests, want 1 file, %d tests", c.nFiles, c.nTests, len(want))
	}
}

// TestBuildConstrainedFileIsCounted: a file behind //go:build windows is read
// and counted, so the catalogue does not depend on the host.
func TestBuildConstrainedFileIsCounted(t *testing.T) {
	doc := head(1, 1, "root | 1 | 1", "Total | 1 | 1") + "| Test | What |\n| --- | --- |\n| `TestW` | w |\n"
	mustPass(t, build(doc, "w_test.go", "//go:build windows\n\n"+src("TestW")), Options{})
}

// TestWhatIsNotWalked: testdata, vendor, a dot directory, an underscore
// directory, a nested module and a Skip entry are left out at any depth, and
// other directories and non-test files are read as usual.
func TestWhatIsNotWalked(t *testing.T) {
	fsys := raw(
		"a_test.go", src("TestA"),
		"keep/k_test.go", src("TestK"),
		"keep/plain.go", "package x\n",
		"testdata/t_test.go", src("TestT"),
		"deep/testdata/d_test.go", src("TestD"),
		"vendor/v_test.go", src("TestV"),
		".x/h_test.go", src("TestH"),
		"sub/.hid/q_test.go", src("TestQ"),
		"_x/u_test.go", src("TestU"),
		"nested/go.mod", "module example.com/nested\n",
		"nested/n_test.go", src("TestN"),
		"sk/s_test.go", src("TestS"),
	)
	c, err := scan(fsys, map[string]bool{"sk": true})
	if err != nil {
		t.Fatal(err)
	}
	if c.nFiles != 2 || c.nTests != 2 || c.files["."] != 1 || c.files["keep"] != 1 {
		t.Errorf("walked %d files, %d tests (%v), want a_test.go and keep/k_test.go only", c.nFiles, c.nTests, c.files)
	}
}

// TestSkipEntries: an Options.Skip entry, also one written with a trailing slash
// or a leading ./, keeps its directory out, and one that does not exist is not
// an error.
func TestSkipEntries(t *testing.T) {
	fsys := func() fstest.MapFS {
		m := smallTree(goodDoc())
		m["gen/g_test.go"] = &fstest.MapFile{Data: []byte(src("TestG"))}
		m["gen2/g_test.go"] = &fstest.MapFile{Data: []byte(src("TestG"))}
		return m
	}()
	if err := check(fsys, ".", Options{}); err == nil {
		t.Error("check passed with two unlisted directories that are not skipped")
	}
	mustPass(t, fsys, Options{Skip: []string{"gen/", "./gen2", "does/not/exist"}})
}

// TestRootWithoutGoModRefused: a root with no go.mod is the wrong directory, and
// the error names it.
func TestRootWithoutGoModRefused(t *testing.T) {
	m := raw("x_test.go", src("TestA"), "docs/test.md", goodDoc())
	wantRefusal(t, check(m, "some/root", Options{}), "some/root is not a module root", "go.mod")
	wantRefusal(t, Check(t.TempDir(), Options{}), "is not a module root")
}

// TestMissingCatalogueRefused: a catalogue that does not exist stops the check,
// naming the default path and a custom one.
func TestMissingCatalogueRefused(t *testing.T) {
	m := raw("x_test.go", src("TestA"))
	m["go.mod"] = &fstest.MapFile{Data: []byte("module x\n")}
	wantRefusal(t, check(m, ".", Options{}), "read the catalogue docs/test.md")
	wantRefusal(t, check(m, ".", Options{Doc: "notes/c.md"}), "read the catalogue notes/c.md")
}

// TestInvalidDocPathRefused: a catalogue path that is absolute or climbs out of
// the root is refused before anything is read.
func TestInvalidDocPathRefused(t *testing.T) {
	for _, doc := range []string{"../x", "/abs", "docs/../x", "./x"} {
		wantRefusal(t, check(smallTree(goodDoc()), ".", Options{Doc: doc}), doc, "slash-separated and inside the root")
	}
}

// TestUnparsableTestFileRefused: a test file that does not parse stops the check,
// names the file and keeps the parser's error.
func TestUnparsableTestFileRefused(t *testing.T) {
	err := check(build(goodDoc(), "x_test.go", "package x\nfunc ("), ".", Options{})
	wantRefusal(t, err, "parse x_test.go")
	var list scanner.ErrorList
	if !errors.As(err, &list) {
		t.Errorf("err = %v, want the parser's error list in the chain", err)
	}
}

// TestFailedReadsRefused: a test file or the catalogue that cannot be read stops
// the check, names the path and keeps the cause.
func TestFailedReadsRefused(t *testing.T) {
	base := smallTree(goodDoc())
	err := check(failFS{FS: base, fail: map[string]bool{"x_test.go": true}}, ".", Options{})
	wantRefusal(t, err, "read x_test.go")
	if !errors.Is(err, errDisk) {
		t.Errorf("err = %v, want the cause in the chain", err)
	}
	err = check(failFS{FS: base, fail: map[string]bool{"docs/test.md": true}}, ".", Options{})
	wantRefusal(t, err, "read the catalogue docs/test.md")
	if !errors.Is(err, errDisk) {
		t.Errorf("err = %v, want the cause in the chain", err)
	}
}

// TestWalkErrorRefused: a directory that cannot be listed stops the check,
// naming it and keeping the cause.
func TestWalkErrorRefused(t *testing.T) {
	err := check(failFS{FS: smallTree(goodDoc()), fail: map[string]bool{"sub": true}}, ".", Options{})
	wantRefusal(t, err, "walk sub")
	if !errors.Is(err, errDisk) {
		t.Errorf("err = %v, want the cause in the chain", err)
	}
}

// TestSummarySentenceWrong: a wrong file count or function count is reported at
// its line with both pairs of numbers.
func TestSummarySentenceWrong(t *testing.T) {
	files := strings.Replace(goodDoc(), "2 test files, 3 test functions", "3 test files, 3 test functions", 1)
	wantFindings(t, check(smallTree(files), ".", Options{}),
		"docs/test.md line 3 says 3 test files, 3 test functions~have 2 test files, 3 test functions~correct the sentence")
	funcs := strings.Replace(goodDoc(), "2 test files, 3 test functions", "2 test files, 4 test functions", 1)
	wantFindings(t, check(smallTree(funcs), ".", Options{}),
		"line 3 says 2 test files, 4 test functions~have 2 test files, 3 test functions")
}

// TestSummarySentenceMissing: a catalogue without the sentence is told to add it,
// with the tree's numbers.
func TestSummarySentenceMissing(t *testing.T) {
	doc := strings.Replace(goodDoc(), "2 test files, 3 test functions.\n\n", "", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		"docs/test.md has no summary sentence~\"2 test files, 3 test functions\"")
}

// TestPackageTableMissing: a catalogue whose table is not headed Package, Files,
// Tests is told to add one.
func TestPackageTableMissing(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| Package | Files | Tests |", "| Package | Count |", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		"docs/test.md has no package table~one row per directory~a Total row")
}

// TestPackageRowWrongNumbers: a row whose numbers differ from its directory's is
// reported with both pairs.
func TestPackageRowWrongNumbers(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| root | 1 | 2 |", "| root | 1 | 5 |", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d: root lists 1 files, 5 tests~has 1 files, 2 tests", lineOf(doc, "| root |")))
}

// TestPackageRowMissing: a directory with a test file and no row is reported with
// its two numbers and the row to add.
func TestPackageRowMissing(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| sub | 1 | 1 |\n", "", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		"sub has 1 test files, 1 test functions and no row in the package table of docs/test.md")
}

// TestPackageRowForDirectoryWithoutTests: a row for a directory that holds no
// _test.go file is reported.
func TestPackageRowForDirectoryWithoutTests(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| root | 1 | 2 |\n", "| root | 1 | 2 |\n| gone | 1 | 1 |\n", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d names gone, which has no _test.go file", lineOf(doc, "| gone |")))
}

// TestPackageDirectoryNamedTwice: a directory named by two rows is reported at
// the second, with the line of the first.
func TestPackageDirectoryNamedTwice(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| sub | 1 | 1 |\n", "| sub | 1 | 1 |\n| sub | 1 | 1 |\n", 1)
	first := lineOf(doc, "| sub |")
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d: sub is already named by the row at line %d", first+1, first))
	rootTwice := strings.Replace(goodDoc(), "| root | 1 | 2 |\n", "| root | 1 | 2 |\n| root (`mod`) | 1 | 2 |\n", 1)
	wantFindings(t, check(smallTree(rootTwice), ".", Options{}), "root is already named by the row at line")
}

// TestTotalRowWrongOrMissing: a Total row that differs from the tree is reported
// with both pairs, and a table with no Total row is told to add one.
func TestTotalRowWrongOrMissing(t *testing.T) {
	wrong := strings.Replace(goodDoc(), "**Total** | **2** | **3**", "**Total** | **2** | **4**", 1)
	wantFindings(t, check(smallTree(wrong), ".", Options{}),
		fmt.Sprintf("line %d: the Total row says 2 files, 4 tests~has 2 files, 3 tests", lineOf(wrong, "Total")))
	none := strings.Replace(goodDoc(), "| **Total** | **2** | **3** |\n", "", 1)
	wantFindings(t, check(smallTree(none), ".", Options{}),
		"the package table of docs/test.md has no Total row~2 files and 3 tests")
}

// TestPackageNumberNotANumber: a Files or Tests cell that is not a decimal
// number, or is missing, is reported with its line and the other checks on that
// row are left out.
func TestPackageNumberNotANumber(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| root | 1 | 2 |", "| root | one | 2 |", 1)
	doc = strings.Replace(doc, "| sub | 1 | 1 |", "| sub | 1 | many |", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d: the Files cell %q of root is not a number~decimal digits", lineOf(doc, "| root |"), "one"),
		fmt.Sprintf("line %d: the Tests cell %q of sub is not a number", lineOf(doc, "| sub |"), "many"))
	short := strings.Replace(goodDoc(), "| sub | 1 | 1 |", "| sub | 1 |", 1)
	wantFindings(t, check(smallTree(short), ".", Options{}), fmt.Sprintf("the Tests cell %q of sub is not a number", ""))
}

// TestPackageRowWithoutDirectoryName: a row whose first cell is only bold marks
// or backticks names no directory.
func TestPackageRowWithoutDirectoryName(t *testing.T) {
	doc := strings.Replace(goodDoc(), "| root | 1 | 2 |\n", "| * | 1 | 2 |\n| root | 1 | 2 |\n", 1)
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		fmt.Sprintf("line %d: the first cell names no directory", lineOf(doc, "| * |")))
}

// TestFileWithoutTestFunctionCounts: a _test.go file with no test function is a
// file in its directory's row, and adds nothing to Tests.
func TestFileWithoutTestFunctionCounts(t *testing.T) {
	doc := head(3, 3, "root | 1 | 2", "sub | 2 | 1", "Total | 3 | 3") + bodyX + bodySub
	fsys := build(doc, "x_test.go", src("TestA", "TestB"), "sub/y_test.go", src("TestC"), "sub/helper_test.go", src())
	mustPass(t, fsys, Options{})
	wantFindings(t, check(smallTree(doc), ".", Options{}),
		"line 3 says 3 test files, 3 test functions",
		"sub lists 2 files, 1 tests, but the directory has 1 files, 1 tests",
		"the Total row says 3 files, 3 tests, but the tree has 2 files, 3 tests")
}

// TestCRLFCatalogue: a catalogue with CRLF line ends passes.
func TestCRLFCatalogue(t *testing.T) {
	mustPass(t, smallTree(strings.ReplaceAll(goodDoc(), "\n", "\r\n")), Options{})
}

// TestFindingsComeTogetherInOrder: every finding comes back in one error under
// one header, those with a catalogue line first by line, then the rest by text.
func TestFindingsComeTogetherInOrder(t *testing.T) {
	doc := "# Tests\n\n9 test files, 3 test functions.\n\n| Package | Files | Tests |\n| --- | --- | --- |\n" +
		"| root | 1 | 2 |\n| sub | 1 | 1 |\n| Total | 2 | 4 |\n\n" +
		"| Test | What |\n| --- | --- |\n| TestA | a |\n| TestB | b |\n| TestGhost | g |\n"
	err := check(smallTree(doc), ".", Options{})
	wantFindings(t, err,
		"line 3 says 9 test files, 3 test functions",
		"line 9: the Total row says 2 files, 4 tests",
		"line 15 lists TestGhost",
		"TestC (sub) is not listed in docs/test.md")
	if first, _, _ := strings.Cut(err.Error(), "\n"); first != "cataloguetest: docs/test.md does not match the tests under .:" {
		t.Errorf("header = %q", first)
	}
}

func writeTree(t *testing.T, kv ...string) string {
	t.Helper()
	root := t.TempDir()
	for i := 0; i+1 < len(kv); i += 2 {
		p := filepath.Join(root, filepath.FromSlash(kv[i]))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(kv[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func realDoc() string {
	return head(1, 1, "root | 1 | 1", "Total | 1 | 1") + "| Test | What |\n| --- | --- |\n| TestA | a |\n"
}

// TestCheckOnARealDirectory: Check reads a directory on disk, passes when the
// catalogue matches and names the mismatch when it does not.
func TestCheckOnARealDirectory(t *testing.T) {
	root := writeTree(t, "go.mod", "module x\n", "a_test.go", src("TestA"), "docs/test.md", realDoc())
	if err := Check(root, Options{}); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "b_test.go"), []byte(src("TestB")), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(root, Options{})
	if err == nil || !strings.Contains(err.Error(), "TestB (root) is not listed in docs/test.md") {
		t.Errorf("Check: err = %v, want TestB reported as not listed", err)
	}
}

// TestCustomDocPath: Options.Doc points at another catalogue under the root, and
// the findings name that path.
func TestCustomDocPath(t *testing.T) {
	root := writeTree(t, "go.mod", "module x\n", "a_test.go", src("TestA"), "notes/catalogue.md", realDoc())
	if err := Check(root, Options{Doc: "notes/catalogue.md"}); err != nil {
		t.Fatalf("Check: %v", err)
	}
	bad := strings.Replace(realDoc(), "| TestA | a |\n", "", 1)
	if err := os.WriteFile(filepath.Join(root, "notes", "catalogue.md"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(root, Options{Doc: "notes/catalogue.md"})
	if err == nil || !strings.Contains(err.Error(), "TestA (root) is not listed in notes/catalogue.md") {
		t.Errorf("Check: err = %v, want the custom path named", err)
	}
}

// recorder stands in for *testing.T so Assert's failure path can be observed
// without failing this test.
type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// TestAssertReportsOnce: a matching catalogue reports nothing, and a mismatch is
// reported once with every finding in that one report.
func TestAssertReportsOnce(t *testing.T) {
	root := writeTree(t, "go.mod", "module x\n", "a_test.go", src("TestA"), "docs/test.md", realDoc())
	r := &recorder{TB: t}
	Assert(r, root, Options{})
	if len(r.errs) != 0 {
		t.Errorf("Assert on a matching tree reported %v", r.errs)
	}
	if err := os.WriteFile(filepath.Join(root, "b_test.go"), []byte(src("TestB", "TestC")), 0o644); err != nil {
		t.Fatal(err)
	}
	r = &recorder{TB: t}
	Assert(r, root, Options{})
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], "does not match the tests under") ||
		!strings.Contains(r.errs[0], "TestB (root)") || !strings.Contains(r.errs[0], "TestC (root)") {
		t.Errorf("Assert errs = %q, want one report naming TestB and TestC", r.errs)
	}
}
