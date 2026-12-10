//go:build unix

package atomicfile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// None of the tests in this file calls t.Parallel: each sets the process umask, which
// every other test in the process would see.

// setUmask sets the process umask for the test and restores it when the test ends.
func setUmask(t *testing.T, mask int) {
	t.Helper()
	old := syscall.Umask(mask)
	t.Cleanup(func() {
		syscall.Umask(old)
	})
}

// symlinkOrSkip makes a link, or skips the test where the system refuses.
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
}

func assertPerm(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if got := fi.Mode().Perm(); got != want {
		t.Errorf("mode of %s = %#o; want %#o", path, uint32(got), uint32(want))
	}
}

// TestOutputModeFollowsUmask: Output's file is 0666 less the umask, with no chmod, for
// umask 022, 077 and 002.
func TestOutputModeFollowsUmask(t *testing.T) {
	cases := []struct {
		umask int
		want  os.FileMode
	}{
		{0o022, 0o644},
		{0o077, 0o600},
		{0o002, 0o664},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("umask %#o", c.umask), func(t *testing.T) {
			setUmask(t, c.umask)
			path := filepath.Join(t.TempDir(), "out")
			if err := Output(path, []byte("x")); err != nil {
				t.Fatalf("Output = %v; want nil", err)
			}
			assertPerm(t, path, c.want)
		})
	}
}

// TestInstallModeIsExact: Install's file has exactly the mode asked, under a umask that
// would narrow it (077) and one that would not (0).
func TestInstallModeIsExact(t *testing.T) {
	cases := []struct {
		umask int
		mode  os.FileMode
	}{
		{0o077, 0o644},
		{0o077, 0o600},
		{0, 0o600},
		{0, 0o644},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("umask %#o mode %#o", c.umask, uint32(c.mode)), func(t *testing.T) {
			setUmask(t, c.umask)
			path := filepath.Join(t.TempDir(), "unit")
			if err := Install(path, []byte("x"), c.mode); err != nil {
				t.Fatalf("Install = %v; want nil", err)
			}
			assertPerm(t, path, c.mode)
		})
	}
}

// TestInstallNarrowsExistingFile: an existing 0644 file becomes 0600 after Install, as a
// new file.
func TestInstallNarrowsExistingFile(t *testing.T) {
	setUmask(t, 0o022)
	path := filepath.Join(t.TempDir(), "unit")
	writeString(t, path, "old")
	assertPerm(t, path, 0o644)
	if err := Install(path, []byte("new"), 0o600); err != nil {
		t.Fatalf("Install = %v; want nil", err)
	}
	assertPerm(t, path, 0o600)
	if got := readString(t, path); got != "new" {
		t.Errorf("content = %q; want %q", got, "new")
	}
}

// TestInstallCreatesDirectoriesWith0755: the directories Install creates are 0755 under
// umask 022.
func TestInstallCreatesDirectoriesWith0755(t *testing.T) {
	setUmask(t, 0o022)
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "b", "unit")
	if err := Install(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("Install = %v; want nil", err)
	}
	assertPerm(t, filepath.Join(dir, "a"), 0o755)
	assertPerm(t, filepath.Join(dir, "a", "b"), 0o755)
}

// TestSymbolicLinkTargetRefused: a link as the target is refused by every entry and by
// Check, and its destination is untouched.
func TestSymbolicLinkTargetRefused(t *testing.T) {
	for _, e := range entries() {
		t.Run(e.name, func(t *testing.T) {
			dir := t.TempDir()
			victim := filepath.Join(dir, "victim")
			link := filepath.Join(dir, "link")
			writeString(t, victim, "victim content")
			symlinkOrSkip(t, victim, link)
			assertErrHas(t, e.run(link), fmt.Sprintf("%q", link), "symbolic link", "name the real file")
			if got := readString(t, victim); got != "victim content" {
				t.Errorf("destination = %q; want it untouched", got)
			}
			if fi, err := os.Lstat(link); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
				t.Errorf("link = %v, %v; want it to stay a link", fi, err)
			}
			assertDir(t, dir, "link", "victim")
		})
	}
}

// TestDanglingSymbolicLinkRefused: a link to nothing is refused by every entry and by
// Check, and the destination is not created.
func TestDanglingSymbolicLinkRefused(t *testing.T) {
	for _, e := range entries() {
		t.Run(e.name, func(t *testing.T) {
			dir := t.TempDir()
			gone := filepath.Join(dir, "gone")
			link := filepath.Join(dir, "link")
			symlinkOrSkip(t, gone, link)
			assertErrHas(t, e.run(link), fmt.Sprintf("%q", link), "symbolic link")
			assertMissing(t, gone)
			assertDir(t, dir, "link")
		})
	}
}

// TestFIFOTargetRefused: a named pipe as the target is refused by every entry and by
// Check, rather than opened.
func TestFIFOTargetRefused(t *testing.T) {
	for _, e := range entries() {
		t.Run(e.name, func(t *testing.T) {
			dir := t.TempDir()
			fifo := filepath.Join(dir, "fifo")
			if err := syscall.Mkfifo(fifo, 0o600); err != nil {
				t.Skipf("cannot create a named pipe here: %v", err)
			}
			assertErrHas(t, e.run(fifo), fmt.Sprintf("%q", fifo), "not a regular file")
			assertDir(t, dir, "fifo")
		})
	}
}

// TestLinkPlantedBeforeRenameIsReplaced: a link at the target that the check did not see
// (lstat reports nothing there) is replaced by the rename, and its destination is
// untouched, for both the output and the install form.
func TestLinkPlantedBeforeRenameIsReplaced(t *testing.T) {
	forms := []struct {
		name string
		run  func(o ops, path string) error
	}{
		{"output", func(o ops, path string) error {
			return o.output(path, strings.NewReader("new"))
		}},
		{"install", func(o ops, path string) error {
			return o.install(path, strings.NewReader("new"), 0o600)
		}},
	}
	for _, f := range forms {
		t.Run(f.name, func(t *testing.T) {
			dir := t.TempDir()
			victim := filepath.Join(dir, "victim")
			path := filepath.Join(dir, "target")
			writeString(t, victim, "victim content")
			symlinkOrSkip(t, victim, path)
			o := osOps()
			o.lstat = func(name string) (os.FileInfo, error) {
				return nil, &fs.PathError{Op: "lstat", Path: name, Err: fs.ErrNotExist}
			}
			if err := f.run(o, path); err != nil {
				t.Fatalf("write = %v; want nil", err)
			}
			if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
				t.Errorf("target = %v, %v; want a regular file where the link was", fi, err)
			}
			if got := readString(t, path); got != "new" {
				t.Errorf("target content = %q; want %q", got, "new")
			}
			if got := readString(t, victim); got != "victim content" {
				t.Errorf("destination = %q; want it untouched", got)
			}
			assertDir(t, dir, "target", "victim")
		})
	}
}

// TestTakenTemporaryNameIsNotFollowed: a symbolic link already at the first temporary
// name is not opened (O_EXCL): the create fails with fs.ErrExist, another name is used,
// and the link's destination is untouched.
func TestTakenTemporaryNameIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	planted := filepath.Join(dir, ".atomicfile-0102030405060708.tmp")
	path := filepath.Join(dir, "target")
	writeString(t, victim, "victim content")
	symlinkOrSkip(t, victim, planted)

	digits := [][]byte{
		{1, 2, 3, 4, 5, 6, 7, 8},
		{9, 10, 11, 12, 13, 14, 15, 16},
	}
	calls := 0
	o := osOps()
	o.random = func(b []byte) (int, error) {
		copy(b, digits[calls])
		calls++
		return len(b), nil
	}
	if err := o.output(path, strings.NewReader("new")); err != nil {
		t.Fatalf("output = %v; want nil", err)
	}
	if calls != 2 {
		t.Errorf("random called %d times; want 2 (the planted name, then a free one)", calls)
	}
	if got := readString(t, victim); got != "victim content" {
		t.Errorf("destination = %q; want it untouched", got)
	}
	if fi, err := os.Lstat(planted); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("planted link = %v, %v; want it left alone", fi, err)
	}
	if got := readString(t, path); got != "new" {
		t.Errorf("target content = %q; want %q", got, "new")
	}
	assertDir(t, dir, ".atomicfile-0102030405060708.tmp", "target", "victim")
}
