// Package filetest writes the files a test needs and checks their mode. Write makes a file
// in a directory the test owns and returns its path, WriteFile writes a file at a path with
// a mode, AssertMode fails a test whose file has another permission, and UmaskMode reads
// the mode a new file takes under the process's umask.
//
// Every helper fails the test at once (t.Fatalf) when a file cannot be written or read. The
// files are plain test data: nothing here is atomic, and none of it is for production code.
// The package imports the standard library only.
package filetest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Write writes body to dir/name with mode 0600 and returns the path. dir exists already,
// as t.TempDir's does.
func Write(t testing.TB, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	WriteFile(t, path, body, 0o600)
	return path
}

// WriteFile writes body to path with mode, replacing a file that is there. The mode is the
// one asked for before the umask, as os.WriteFile has it, so a test that needs an exact mode
// on a file that existed follows with os.Chmod or reads it with AssertMode.
func WriteFile(t testing.TB, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatalf("filetest: writing %s: %v", path, err)
	}
}

// AssertMode fails t when the permission bits of path are not want. It skips the check on
// Windows, whose files carry no Unix mode. A file that cannot be read fails the test.
func AssertMode(t testing.TB, path string, want os.FileMode) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("filetest: reading the mode of %s: %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s has mode %#o, want %#o", path, got, want)
	}
}

// UmaskMode returns the permission a new file made with mode 0666 takes under the process's
// umask, read from a file created in a directory of t's own, so a test can state the mode
// of a file the code under test creates without a hard-coded 0644. The umask itself is
// never changed. On Windows the answer is whatever the file system reports.
func UmaskMode(t testing.TB) os.FileMode {
	t.Helper()
	path := filepath.Join(t.TempDir(), "umask-probe")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o666)
	if err != nil {
		t.Fatalf("filetest: creating the umask probe: %v", err)
	}
	_ = f.Close()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("filetest: reading the umask probe: %v", err)
	}
	return info.Mode().Perm()
}
