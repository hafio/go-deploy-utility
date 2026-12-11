package goldentest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// eleven is eleven distinct lines, so a difference at line 12 has a full context.
const eleven = "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\nl11\n"

// TestDiffEqualTextsReportNothing: equal texts, empty ones included, give "".
func TestDiffEqualTextsReportNothing(t *testing.T) {
	for _, s := range []string{"", "\n", "a", "a\n", "a\n\n", "a\tb \r\n"} {
		if got := Diff(s, s); got != "" {
			t.Errorf("Diff(%q, %q) = %q, want an empty report", s, s, got)
		}
	}
}

// TestDiffReports pins every report shape in full: where the difference falls (zero
// to three context lines), which text ends first, an empty text, the final newline
// alone, characters the quoting makes visible (a character outside ASCII is shown as its
// escape), and a line printed whole.
func TestDiffReports(t *testing.T) {
	long := strings.Repeat("x", 500)
	for _, c := range []struct{ name, got, want, report string }{
		{
			"difference at line 1 has no context", "a\nb\n", "x\nb\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a"` + "\n" +
				`  want:   "x"`,
		},
		{
			"difference at line 2 has one context line", "a\nb\n", "a\nc\n",
			`first difference at line 2:` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "b"` + "\n" +
				`  want:   "c"`,
		},
		{
			"difference at line 3 has two context lines", "a\nb\nc\n", "a\nb\nd\n",
			`first difference at line 3:` + "\n" +
				`       1  "a"` + "\n" +
				`       2  "b"` + "\n" +
				`  got:    "c"` + "\n" +
				`  want:   "d"`,
		},
		{
			"difference at line 12 starts the context at line 9", eleven + "x\n", eleven + "y\n",
			`first difference at line 12:` + "\n" +
				`       9  "l9"` + "\n" +
				`      10  "l10"` + "\n" +
				`      11  "l11"` + "\n" +
				`  got:    "x"` + "\n" +
				`  want:   "y"`,
		},
		{
			"got ends first", "a\nb\n", "a\nb\nc\nd\n",
			`first difference at line 3: got has no line 3` + "\n" +
				`       1  "a"` + "\n" +
				`       2  "b"` + "\n" +
				`  want:   "c"`,
		},
		{
			"want ends first", "a\nb\nc\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "b"`,
		},
		{
			"an empty got against a non-empty want", "", "a\n",
			`first difference at line 1: got has no line 1` + "\n" +
				`  want:   "a"`,
		},
		{
			"an empty want against a non-empty got", "a\n", "",
			`first difference at line 1: want has no line 1` + "\n" +
				`  got:    "a"`,
		},
		{
			"a lone newline is one empty line", "\n", "",
			`first difference at line 1: want has no line 1` + "\n" +
				`  got:    ""`,
		},
		{
			"a real empty second line is a missing line", "a\n\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    ""`,
		},
		{
			"only got ends with a newline", "a\nb\n", "a\nb",
			`the texts differ only in the final newline: got ends with one and want does not`,
		},
		{
			"only want ends with a newline", "a\nb", "a\nb\n",
			`the texts differ only in the final newline: want ends with one and got does not`,
		},
		{
			"a tab is shown by the quoting", "a\tb\n", "a b\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a\tb"` + "\n" +
				`  want:   "a b"`,
		},
		{
			"a trailing space is shown by the quoting", "a \n", "a\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a "` + "\n" +
				`  want:   "a"`,
		},
		{
			"a carriage return is kept and shown", "a\r\nb\r\n", "a\nb\n",
			`first difference at line 1:` + "\n" +
				`  got:    "a\r"` + "\n" +
				`  want:   "a"`,
		},
		{
			"a character outside ASCII is shown as its escape, in the context too",
			"caf\u00e9\nsol\u0430ce\n", "caf\u00e9\nsolace\n",
			`first difference at line 2:` + "\n" +
				`       1  "caf\u00e9"` + "\n" +
				`  got:    "sol\u0430ce"` + "\n" +
				`  want:   "solace"`,
		},
		{
			"got ends first and the want line holds a character outside ASCII",
			"a\n", "a\n\u2013\n",
			`first difference at line 2: got has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  want:   "\u2013"`,
		},
		{
			"want ends first and the got line holds a character outside ASCII",
			"a\n\U0001f600\n", "a\n",
			`first difference at line 2: want has no line 2` + "\n" +
				`       1  "a"` + "\n" +
				`  got:    "\U0001f600"`,
		},
		{
			"a long line is printed whole", long + "y\n", long + "z\n",
			`first difference at line 1:` + "\n" +
				`  got:    "` + long + `y"` + "\n" +
				`  want:   "` + long + `z"`,
		},
	} {
		got := Diff(c.got, c.want)
		if got != c.report {
			t.Errorf("%s: Diff(%q, %q) =\n%s\nwant\n%s", c.name, c.got, c.want, got, c.report)
		}
		if strings.HasSuffix(got, "\n") {
			t.Errorf("%s: the report ends in a newline: %q", c.name, got)
		}
	}
}

// write puts content in a new file in a temp directory and returns its path.
func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.golden")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing the golden file: %v", err)
	}
	return path
}

// read returns the file's text.
func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}

// TestFileEqual: a matching file is nil with update off and on, and an update leaves it
// alone (a mode Install would change is still there).
func TestFileEqual(t *testing.T) {
	path := write(t, "a\nb\n")
	if err := File(path, []byte("a\nb\n"), false); err != nil {
		t.Errorf("File = %v, want nil", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := File(path, []byte("a\nb\n"), true); err != nil {
		t.Errorf("File with update = %v, want nil", err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("an equal file was rewritten: %v, %v", fi, err)
	}
}

// TestFileDifferent: with update off the error names the path and carries the Diff report,
// and nothing is written.
func TestFileDifferent(t *testing.T) {
	path := write(t, "a\nb\n")
	err := File(path, []byte("a\nc\n"), false)
	want := path + " does not match what was rendered:\n" + Diff("a\nc\n", "a\nb\n")
	if err == nil || err.Error() != want {
		t.Errorf("File = %v, want %q", err, want)
	}
	if got := read(t, path); got != "a\nb\n" {
		t.Errorf("the file was changed to %q without update", got)
	}
}

// TestFileMissing: a missing file is an error that names the path and answers
// fs.ErrNotExist; with update off nothing is created.
func TestFileMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.golden")
	err := File(path, []byte("x\n"), false)
	if !errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "golden file "+path+": ") {
		t.Errorf("File = %v, want a golden-file error for %s wrapping fs.ErrNotExist", err, path)
	}
	if _, serr := os.Stat(path); !errors.Is(serr, fs.ErrNotExist) {
		t.Errorf("File created the file without update: %v", serr)
	}
}

// TestFileCRLFInCommittedFile: a CRLF in the file reads as LF, so the LF text matches, and a
// CR in got is not folded, so it differs.
func TestFileCRLFInCommittedFile(t *testing.T) {
	path := write(t, "a\r\nb\r\n")
	if err := File(path, []byte("a\nb\n"), false); err != nil {
		t.Errorf("File = %v, want nil for a CRLF file", err)
	}
	if err := File(path, []byte("a\r\nb\r\n"), false); err == nil {
		t.Error("File matched a got that holds CRLF, want a difference: got is never folded")
	}
	if err := File(path, []byte("a\nb\n"), true); err != nil || read(t, path) != "a\r\nb\r\n" {
		t.Errorf("an update rewrote a file that matches after folding: %v, %q", err, read(t, path))
	}
}

// TestFileUpdate: update writes a changed file with got as it is, makes a missing file in a
// missing directory, and refuses a link.
func TestFileUpdate(t *testing.T) {
	t.Run("changed", func(t *testing.T) {
		path := write(t, "old\n")
		if err := File(path, []byte("new\n"), true); err != nil || read(t, path) != "new\n" {
			t.Errorf("File = %v, file %q; want nil and the new text", err, read(t, path))
		}
	})
	t.Run("missing directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "testdata", "sub", "a.golden")
		if err := File(path, []byte("x\r\n"), true); err != nil || read(t, path) != "x\r\n" {
			t.Errorf("File = %v, file %q; want nil and got as given", err, read(t, path))
		}
	})
	t.Run("link", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "real.golden")
		if err := os.WriteFile(target, []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "link.golden")
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("cannot make a symbolic link here: %v", err)
		}
		if err := File(link, []byte("new\n"), true); err == nil || !strings.Contains(err.Error(), "symbolic link") {
			t.Errorf("File = %v, want the link refused", err)
		}
		if got := read(t, target); got != "old\n" {
			t.Errorf("the target was written through the link: %q", got)
		}
	})
}

// TestFileUnreadable: a path that exists and cannot be read as a file (a directory) is the
// read error, with update off and on, and nothing is written over it.
func TestFileUnreadable(t *testing.T) {
	dir := t.TempDir()
	for _, update := range []bool{false, true} {
		err := File(dir, []byte("x\n"), update)
		if err == nil || errors.Is(err, fs.ErrNotExist) || !strings.HasPrefix(err.Error(), "golden file "+dir+": ") {
			t.Errorf("File(update=%v) = %v, want the read error", update, err)
		}
	}
}

// TestCheckASCII: clean text (newlines, an empty text, no final newline) passes; the first
// offending byte is reported with its line, its offset and the whole line, for a high byte,
// a tab, a carriage return and DEL, and a later offence is not reported.
func TestCheckASCII(t *testing.T) {
	for _, ok := range []string{"", "\n", "plain\nlines ~ and !\n\n", "no final newline"} {
		if err := CheckASCII([]byte(ok)); err != nil {
			t.Errorf("CheckASCII(%q) = %v, want nil", ok, err)
		}
	}
	for _, c := range []struct{ name, text, want string }{
		{"high byte", "ok\nab\xe2\x80\x93cd\n", `byte 0xe2 at line 2, offset 2 is not printable ASCII: "ab\u2013cd"`},
		{"tab", "\tx\n", `byte 0x09 at line 1, offset 0 is not printable ASCII: "\tx"`},
		{"carriage return", "a\nb\nc\r\nd\n", `byte 0x0d at line 3, offset 1 is not printable ASCII: "c\r"`},
		{"DEL on the last line", "a\nbc\x7f", `byte 0x7f at line 2, offset 2 is not printable ASCII: "bc\x7f"`},
		{"the first of two", "a\x01\nb\x02\n", `byte 0x01 at line 1, offset 1 is not printable ASCII: "a\x01"`},
	} {
		err := CheckASCII([]byte(c.text))
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: CheckASCII(%q) = %v, want %s", c.name, c.text, err, c.want)
		}
	}
}
