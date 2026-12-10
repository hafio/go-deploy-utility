package atomicfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

// entry is one write entry, or Check, run on a path.
type entry struct {
	name string
	run  func(path string) error
}

// entries lists the three write entries and Check, each reduced to its error.
func entries() []entry {
	return []entry{
		{"Output", func(p string) error {
			return Output(p, []byte("x"))
		}},
		{"Install", func(p string) error {
			return Install(p, []byte("x"), 0o600)
		}},
		{"InstallFrom", func(p string) error {
			return InstallFrom(p, strings.NewReader("x"), 0o600)
		}},
		{"Check", func(p string) error {
			_, err := Check(p)
			return err
		}},
	}
}

// trace records the steps a seam saw, in order, and the temporary file's name.
type trace struct {
	steps []string
	tmp   string
}

func (tr *trace) add(step string) {
	tr.steps = append(tr.steps, step)
}

func (tr *trace) count(step string) int {
	n := 0
	for _, s := range tr.steps {
		if s == step {
			n++
		}
	}
	return n
}

func (tr *trace) joined() string {
	return strings.Join(tr.steps, ",")
}

// tracedFile wraps the real temporary file, records each call and fails the one method
// named in fail, after doing the real work where that leaves no descriptor open.
type tracedFile struct {
	file
	tr   *trace
	fail string
}

func (f *tracedFile) Chmod(mode os.FileMode) error {
	f.tr.add(fmt.Sprintf("chmod %o", uint32(mode)))
	if f.fail == "chmod" {
		return errBoom
	}
	return f.file.Chmod(mode)
}

func (f *tracedFile) Write(p []byte) (int, error) {
	f.tr.add("write")
	if f.fail == "write" {
		n, _ := f.file.Write(p[:len(p)/2])
		return n, errBoom
	}
	return f.file.Write(p)
}

func (f *tracedFile) Sync() error {
	f.tr.add("sync")
	if f.fail == "sync" {
		return errBoom
	}
	return f.file.Sync()
}

func (f *tracedFile) Close() error {
	f.tr.add("close")
	err := f.file.Close()
	if f.fail == "close" {
		return errBoom
	}
	return err
}

// seam returns the real operations with every step recorded, and the step named in fail
// replaced by a failure (lstat, mkdir, create, chmod, write, sync, close or rename).
func seam(fail string) (ops, *trace) {
	tr := &trace{}
	o := osOps()
	lstat, mkdirAll, create, rename, remove := o.lstat, o.mkdirAll, o.create, o.rename, o.remove
	o.lstat = func(name string) (os.FileInfo, error) {
		tr.add("lstat")
		if fail == "lstat" {
			return nil, errBoom
		}
		return lstat(name)
	}
	o.mkdirAll = func(path string, perm os.FileMode) error {
		tr.add("mkdir")
		if fail == "mkdir" {
			return errBoom
		}
		return mkdirAll(path, perm)
	}
	o.create = func(name string, perm os.FileMode) (file, error) {
		tr.add(fmt.Sprintf("create %o", uint32(perm)))
		if fail == "create" {
			return nil, errBoom
		}
		f, err := create(name, perm)
		if err != nil {
			return nil, err
		}
		tr.tmp = name
		return &tracedFile{file: f, tr: tr, fail: fail}, nil
	}
	o.rename = func(oldpath, newpath string) error {
		tr.add("rename")
		if fail == "rename" {
			return errBoom
		}
		return rename(oldpath, newpath)
	}
	o.remove = func(name string) error {
		tr.add("remove")
		return remove(name)
	}
	return o, tr
}

// fakeInfo is an os.FileInfo with only a mode.
type fakeInfo struct {
	mode fs.FileMode
}

func (fakeInfo) Name() string {
	return "fake"
}

func (fakeInfo) Size() int64 {
	return 0
}

func (i fakeInfo) Mode() fs.FileMode {
	return i.mode
}

func (fakeInfo) ModTime() time.Time {
	return time.Time{}
}

func (i fakeInfo) IsDir() bool {
	return i.mode.IsDir()
}

func (fakeInfo) Sys() any {
	return nil
}

// partialReader hands out data, then returns err instead of io.EOF.
type partialReader struct {
	data []byte
	err  error
}

func (p *partialReader) Read(b []byte) (int, error) {
	if len(p.data) == 0 {
		return 0, p.err
	}
	n := copy(b, p.data)
	p.data = p.data[n:]
	return n, nil
}

func readString(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func writeString(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// assertDir fails unless dir holds exactly the named entries, so a leftover temporary
// file shows up as an extra name.
func assertDir(t *testing.T, dir string, want ...string) {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	var got []string
	for _, e := range ents {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("directory holds %v; want %v", got, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s exists or cannot be checked (%v); want it absent", path, err)
	}
}

func assertErrHas(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil; want one holding %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q lacks %q", err, p)
		}
	}
	if !strings.HasPrefix(err.Error(), "atomicfile: ") {
		t.Errorf("error %q does not start with %q", err, "atomicfile: ")
	}
}

// TestOutputWritesNewFile: Output creates the file with exactly the content.
func TestOutputWritesNewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")
	if err := Output(path, []byte("hello")); err != nil {
		t.Fatalf("Output = %v; want nil", err)
	}
	if got := readString(t, path); got != "hello" {
		t.Errorf("content = %q; want %q", got, "hello")
	}
	assertDir(t, dir, "out.txt")
}

// TestOutputReplacesFile: Output over an existing file leaves the new content whole,
// as a new file, with no temporary file beside it.
func TestOutputReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")
	writeString(t, path, "old content that is longer")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Output(path, []byte("new")); err != nil {
		t.Fatalf("Output = %v; want nil", err)
	}
	if got := readString(t, path); got != "new" {
		t.Errorf("content = %q; want %q", got, "new")
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) {
		t.Errorf("the replaced file is the old one; want a new file")
	}
	assertDir(t, dir, "out.txt")
}

// TestOutputMissingDirectory: Output into a missing directory is an error that says to
// create it, and the directory is not created.
func TestOutputMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")
	path := filepath.Join(missing, "out.txt")
	err := Output(path, []byte("x"))
	assertErrHas(t, err, fmt.Sprintf("%q", path), "create the directory first")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error %v does not wrap fs.ErrNotExist", err)
	}
	assertMissing(t, missing)
}

// TestInstallWritesAndCreatesDirectories: Install writes the content and creates the
// directories above the file.
func TestInstallWritesAndCreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "b", "unit.container")
	if err := Install(path, []byte("[Unit]"), 0o644); err != nil {
		t.Fatalf("Install = %v; want nil", err)
	}
	if got := readString(t, path); got != "[Unit]" {
		t.Errorf("content = %q; want %q", got, "[Unit]")
	}
	assertDir(t, filepath.Join(dir, "a", "b"), "unit.container")
}

// TestInstallReplacesFile: Install over an existing file leaves the new content whole
// and no temporary file.
func TestInstallReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unit.container")
	writeString(t, path, "old")
	if err := Install(path, []byte("new content"), 0o600); err != nil {
		t.Fatalf("Install = %v; want nil", err)
	}
	if got := readString(t, path); got != "new content" {
		t.Errorf("content = %q; want %q", got, "new content")
	}
	assertDir(t, dir, "unit.container")
}

// TestInstallFromReadsContent: InstallFrom writes what the reader gives, for a reader
// that is not a byte slice.
func TestInstallFromReadsContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lib.jar")
	if err := InstallFrom(path, strings.NewReader("jar bytes"), 0o644); err != nil {
		t.Fatalf("InstallFrom = %v; want nil", err)
	}
	if got := readString(t, path); got != "jar bytes" {
		t.Errorf("content = %q; want %q", got, "jar bytes")
	}
}

// TestInstallFromReaderErrors: a reader that fails half way, and one that fails at its
// end instead of io.EOF, leave the previous file whole and no temporary file, and the
// reader's own error is found by errors.Is.
func TestInstallFromReaderErrors(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"half way", strings.Repeat("a", 100000)},
		{"at the end", "complete content"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "lib.jar")
			writeString(t, path, "previous")
			err := InstallFrom(path, &partialReader{data: []byte(c.data), err: errBoom}, 0o644)
			assertErrHas(t, err, fmt.Sprintf("%q", path), "write")
			if !errors.Is(err, errBoom) {
				t.Errorf("error %v does not wrap the reader's error", err)
			}
			if got := readString(t, path); got != "previous" {
				t.Errorf("previous file = %q; want it whole", got)
			}
			assertDir(t, dir, "lib.jar")
		})
	}
}

// TestInstallFromNilReader: a nil reader is refused before anything is created, the
// directory included.
func TestInstallFromNilReader(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	path := filepath.Join(sub, "f")
	err := InstallFrom(path, nil, 0o600)
	assertErrHas(t, err, fmt.Sprintf("%q", path), "nil")
	assertMissing(t, sub)
}

// TestEmptyPathRefused: an empty path is refused by every entry and by Check.
func TestEmptyPathRefused(t *testing.T) {
	for _, e := range entries() {
		t.Run(e.name, func(t *testing.T) {
			assertErrHas(t, e.run(""), "the path is empty")
		})
	}
}

// TestDirectoryTargetRefused: a directory as the target is refused by every entry and by
// Check, and stays a directory.
func TestDirectoryTargetRefused(t *testing.T) {
	for _, e := range entries() {
		t.Run(e.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "d")
			if err := os.Mkdir(target, 0o755); err != nil {
				t.Fatal(err)
			}
			assertErrHas(t, e.run(target), fmt.Sprintf("%q", target), "is a directory")
			if fi, err := os.Stat(target); err != nil || !fi.IsDir() {
				t.Errorf("target = %v, %v; want it to stay a directory", fi, err)
			}
			assertDir(t, dir, "d")
		})
	}
}

// TestCheckReportsRegularFileAndNothing: Check says true for a regular file and false,
// with no error, for nothing there.
func TestCheckReportsRegularFileAndNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if exists, err := Check(path); exists || err != nil {
		t.Errorf("Check(missing) = %v, %v; want false, nil", exists, err)
	}
	writeString(t, path, "x")
	if exists, err := Check(path); !exists || err != nil {
		t.Errorf("Check(file) = %v, %v; want true, nil", exists, err)
	}
}

// TestCheckLstatError: an lstat error that is not "does not exist" is returned, wrapped,
// with the path.
func TestCheckLstatError(t *testing.T) {
	o, _ := seam("lstat")
	exists, err := o.check("some/path")
	if exists {
		t.Errorf("exists = true; want false")
	}
	assertErrHas(t, err, `"some/path"`, "inspect")
	if !errors.Is(err, errBoom) {
		t.Errorf("error %v does not wrap the lstat error", err)
	}
}

// TestInstallRefusedModes: each refused mode is an error that shows the mode in octal,
// and nothing is created, the directory included.
func TestInstallRefusedModes(t *testing.T) {
	cases := []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"zero", 0, "owner must be able to read and write"},
		{"read only", 0o400, "owner must be able to read and write"},
		{"write only", 0o200, "owner must be able to read and write"},
		{"setuid", os.ModeSetuid | 0o600, "only the permission bits"},
		{"sticky", os.ModeSticky | 0o600, "only the permission bits"},
		{"dir", os.ModeDir | 0o700, "only the permission bits"},
		{"bit above 0777", 0o1600, "only the permission bits"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			sub := filepath.Join(dir, "sub")
			path := filepath.Join(sub, "f")
			for _, err := range []error{
				Install(path, []byte("x"), c.mode),
				InstallFrom(path, strings.NewReader("x"), c.mode),
			} {
				assertErrHas(t, err, c.want, fmt.Sprintf("%#o", uint32(c.mode)))
			}
			assertMissing(t, sub)
		})
	}
}

// TestTargetRefusalsThroughSeam: a target that lstat reports as a link, a pipe, a device
// or a directory is refused by check, output and install, and no file is created.
func TestTargetRefusalsThroughSeam(t *testing.T) {
	cases := []struct {
		name string
		mode fs.FileMode
		want string
	}{
		{"symbolic link", fs.ModeSymlink | 0o777, "symbolic link"},
		{"named pipe", fs.ModeNamedPipe | 0o600, "not a regular file"},
		{"device", fs.ModeDevice | 0o600, "not a regular file"},
		{"directory", fs.ModeDir | 0o755, "is a directory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			created := false
			o := osOps()
			o.lstat = func(name string) (os.FileInfo, error) {
				return fakeInfo{mode: c.mode}, nil
			}
			o.create = func(name string, perm os.FileMode) (file, error) {
				created = true
				return nil, errBoom
			}
			_, err := o.check("target")
			assertErrHas(t, err, `"target"`, c.want)
			err = o.output("target", strings.NewReader("x"))
			assertErrHas(t, err, `"target"`, c.want)
			err = o.install("target", strings.NewReader("x"), 0o600)
			assertErrHas(t, err, `"target"`, c.want)
			if created {
				t.Errorf("a temporary file was created; want none")
			}
		})
	}
}

// TestSequenceInstall: an install runs lstat, mkdir, create 0600, chmod before the first
// write, then sync, close, rename in that order, in the target's directory under a
// name of the .atomicfile-<16 hex>.tmp pattern, and ends with the mode set.
func TestSequenceInstall(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unit")
	o, tr := seam("")
	if err := o.install(path, strings.NewReader("content"), 0o644); err != nil {
		t.Fatalf("install = %v; want nil", err)
	}
	want := "lstat,mkdir,create 600,chmod 644,write,sync,close,rename"
	if got := tr.joined(); got != want {
		t.Errorf("steps = %s; want %s", got, want)
	}
	if filepath.Dir(tr.tmp) != dir {
		t.Errorf("temporary file in %s; want %s", filepath.Dir(tr.tmp), dir)
	}
	if !regexp.MustCompile(`^\.atomicfile-[0-9a-f]{16}\.tmp$`).MatchString(filepath.Base(tr.tmp)) {
		t.Errorf("temporary name %q does not match the pattern", filepath.Base(tr.tmp))
	}
	assertDir(t, dir, "unit")
}

// TestSequenceOutput: Output creates the temporary file with 0666 and never calls chmod.
func TestSequenceOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	o, tr := seam("")
	if err := o.output(path, strings.NewReader("content")); err != nil {
		t.Fatalf("output = %v; want nil", err)
	}
	want := "lstat,create 666,write,sync,close,rename"
	if got := tr.joined(); got != want {
		t.Errorf("steps = %s; want %s", got, want)
	}
	assertDir(t, dir, "out")
}

// TestCreateRetriesTakenName: a create that reports fs.ErrExist is tried again under
// different digits, and the write then succeeds.
func TestCreateRetriesTakenName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	o := osOps()
	create := o.create
	var names []string
	o.create = func(name string, perm os.FileMode) (file, error) {
		names = append(names, name)
		if len(names) == 1 {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrExist}
		}
		return create(name, perm)
	}
	if err := o.output(path, strings.NewReader("content")); err != nil {
		t.Fatalf("output = %v; want nil", err)
	}
	if len(names) != 2 || names[0] == names[1] {
		t.Errorf("names tried = %v; want two different names", names)
	}
	if got := readString(t, path); got != "content" {
		t.Errorf("content = %q; want %q", got, "content")
	}
	assertDir(t, dir, "out")
}

// TestCreateGivesUpWhenAllNamesTaken: a create that always reports fs.ErrExist is tried
// tmpTries times and then fails with the path and the cause, and the previous file is
// whole.
func TestCreateGivesUpWhenAllNamesTaken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	writeString(t, path, "previous")
	o := osOps()
	calls := 0
	o.create = func(name string, perm os.FileMode) (file, error) {
		calls++
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrExist}
	}
	err := o.output(path, strings.NewReader("content"))
	assertErrHas(t, err, fmt.Sprintf("%q", path), "temporary file", "were taken")
	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("error %v does not wrap fs.ErrExist", err)
	}
	if calls != tmpTries {
		t.Errorf("create called %d times; want %d", calls, tmpTries)
	}
	if got := readString(t, path); got != "previous" {
		t.Errorf("previous file = %q; want it whole", got)
	}
	assertDir(t, dir, "out")
}

// TestRandomFailure: a failing random source is an error that names the path and wraps
// the cause, and creates nothing.
func TestRandomFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	o := osOps()
	o.random = func(b []byte) (int, error) {
		return 0, errBoom
	}
	err := o.output(path, strings.NewReader("content"))
	assertErrHas(t, err, fmt.Sprintf("%q", path), "random")
	if !errors.Is(err, errBoom) {
		t.Errorf("error %v does not wrap the random source's error", err)
	}
	assertDir(t, dir)
}

// TestFailingSteps: each failing step returns an error that names the step and the path
// and wraps the cause, leaves the previous file whole, closes the temporary file once
// and removes it once it exists.
func TestFailingSteps(t *testing.T) {
	cases := []struct {
		fail    string
		want    string
		onlyIn  bool
		created bool
	}{
		{"lstat", "inspect", false, false},
		{"mkdir", "create the directory", true, false},
		{"create", "temporary file", false, false},
		{"chmod", "set the mode", true, true},
		{"write", "write", false, true},
		{"sync", "sync", false, true},
		{"close", "close", false, true},
		{"rename", "rename", false, true},
	}
	for _, c := range cases {
		for _, install := range []bool{false, true} {
			if c.onlyIn && !install {
				continue
			}
			t.Run(fmt.Sprintf("%s/install=%v", c.fail, install), func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "target")
				writeString(t, path, "previous")
				o, tr := seam(c.fail)
				var err error
				if install {
					err = o.install(path, strings.NewReader("new content"), 0o600)
				} else {
					err = o.output(path, strings.NewReader("new content"))
				}
				assertErrHas(t, err, fmt.Sprintf("%q", path), c.want)
				if !errors.Is(err, errBoom) {
					t.Errorf("error %v does not wrap the step's error", err)
				}
				if strings.Contains(err.Error(), "new content") {
					t.Errorf("error %q carries content", err)
				}
				if got := readString(t, path); got != "previous" {
					t.Errorf("previous file = %q; want it whole", got)
				}
				assertDir(t, dir, "target")
				wantRemove, wantClose := 0, 0
				if c.created {
					wantRemove, wantClose = 1, 1
				}
				if got := tr.count("remove"); got != wantRemove {
					t.Errorf("remove called %d times; want %d", got, wantRemove)
				}
				if got := tr.count("close"); got != wantClose {
					t.Errorf("close called %d times; want %d", got, wantClose)
				}
			})
		}
	}
}

// TestWindowsHint: a rename error carries the hint about another program only when the
// seam says windows.
func TestWindowsHint(t *testing.T) {
	cases := []struct {
		goos string
		want bool
	}{
		{"windows", true},
		{"linux", false},
	}
	for _, c := range cases {
		t.Run(c.goos, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "target")
			o, _ := seam("rename")
			o.goos = c.goos
			err := o.output(path, strings.NewReader("x"))
			assertErrHas(t, err, "rename")
			if got := strings.Contains(err.Error(), "open in another program"); got != c.want {
				t.Errorf("hint present = %v for %s; want %v (error %q)", got, c.goos, c.want, err)
			}
			assertDir(t, dir)
		})
	}
}

// TestConcurrentWritesLeaveOneWholeContent: two goroutines writing one path at once end
// with one of the two contents, whole, and no temporary file.
func TestConcurrentWritesLeaveOneWholeContent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a rename over a file another writer has just opened can fail on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	contents := []string{strings.Repeat("first ", 5000), strings.Repeat("second ", 5000)}
	var wg sync.WaitGroup
	for _, c := range contents {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				if err := Output(path, []byte(c)); err != nil {
					t.Errorf("Output = %v; want nil", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if got := readString(t, path); got != contents[0] && got != contents[1] {
		t.Errorf("content is neither of the two writes (length %d)", len(got))
	}
	assertDir(t, dir, "out")
}
