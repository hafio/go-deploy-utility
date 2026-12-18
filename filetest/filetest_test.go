package filetest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/filetest"
)

// stopped is what a recording TB panics with from Fatalf, in place of ending the goroutine.
type stopped struct{}

// recorder stands in for a test so a failure can be read: Errorf and Fatalf keep their
// message, and Fatalf stops the helper as the real one does.
type recorder struct {
	testing.TB
	dir  string
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) TempDir() string { return r.dir }

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
	panic(stopped{})
}

// run calls fn and reports whether it was stopped by Fatalf.
func (r *recorder) run(fn func()) (fatal bool) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(stopped); !ok {
				panic(v)
			}
			fatal = true
		}
	}()
	fn()
	return false
}

// TestWrite: the file is made in dir, holds the body, is 0600 and the path is returned; a
// second write replaces it.
func TestWrite(t *testing.T) {
	dir := t.TempDir()
	path := filetest.Write(t, dir, "a.env", "KEY=1\n")
	if path != filepath.Join(dir, "a.env") {
		t.Errorf("Write returned %q, want %q", path, filepath.Join(dir, "a.env"))
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "KEY=1\n" {
		t.Errorf("file holds %q, %v, want KEY=1", b, err)
	}
	filetest.AssertMode(t, path, 0o600)
	filetest.Write(t, dir, "a.env", "KEY=2\n")
	if b, _ := os.ReadFile(path); string(b) != "KEY=2\n" {
		t.Errorf("second Write left %q, want it replaced", b)
	}
}

// TestWriteFileModeAndFailure: the mode asked for is the one set (no umask bit it would
// clear), a body may be empty, and a path whose directory is missing fails the test at once
// with the path in the message.
func TestWriteFileModeAndFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x")
	filetest.WriteFile(t, path, "", 0o640)
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Errorf("Stat = %v, %v, want an empty file", info, err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o640&^umaskBits(t) {
			t.Errorf("mode = %#o, want 0640 under the umask", info.Mode().Perm())
		}
	}
	r := &recorder{TB: t}
	missing := filepath.Join(dir, "no", "such", "file")
	if !r.run(func() { filetest.WriteFile(r, missing, "x", 0o600) }) {
		t.Fatal("WriteFile into a missing directory did not fail the test")
	}
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], missing) {
		t.Errorf("failure = %q, want one message naming %s", r.errs, missing)
	}
}

// umaskBits is the umask as a file made with 0666 shows it.
func umaskBits(t *testing.T) os.FileMode { return 0o666 &^ filetest.UmaskMode(t) }

// TestAssertMode: a matching mode passes; a different one fails once and shows both; a path
// that is not there fails the test at once. On Windows nothing is checked.
func TestAssertMode(t *testing.T) {
	path := filetest.Write(t, t.TempDir(), "f", "x")
	r := &recorder{TB: t}
	filetest.AssertMode(r, path, 0o600)
	if runtime.GOOS == "windows" {
		filetest.AssertMode(r, path, 0o644)
		filetest.AssertMode(r, filepath.Join(t.TempDir(), "none"), 0o600)
		if len(r.errs) != 0 {
			t.Errorf("a Windows check failed: %q", r.errs)
		}
		return
	}
	if len(r.errs) != 0 {
		t.Fatalf("a matching mode failed: %q", r.errs)
	}
	filetest.AssertMode(r, path, 0o644)
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], "0600") || !strings.Contains(r.errs[0], "0644") {
		t.Errorf("a different mode reported %q, want one failure showing both modes", r.errs)
	}
	r = &recorder{TB: t}
	if !r.run(func() { filetest.AssertMode(r, filepath.Join(t.TempDir(), "none"), 0o600) }) {
		t.Error("AssertMode on a missing file did not fail the test")
	}
}

// TestUmaskMode: the mode is that of a 0666 file made here, it holds no bit 0666 lacks, and
// a second call gives the same answer, so the umask was not changed.
func TestUmaskMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "own")
	if err := os.WriteFile(path, nil, 0o666); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat: %v", err)
	}
	got := filetest.UmaskMode(t)
	if got != info.Mode().Perm() {
		t.Errorf("UmaskMode = %#o, want %#o, the mode of a 0666 file made here", got, info.Mode().Perm())
	}
	if got&^0o666 != 0 {
		t.Errorf("UmaskMode = %#o, holds a bit a 0666 file cannot have", got)
	}
	if again := filetest.UmaskMode(t); again != got {
		t.Errorf("a second UmaskMode = %#o, want %#o", again, got)
	}
}

// TestUmaskModeFailure: a directory that cannot be written fails the test at once.
func TestUmaskModeFailure(t *testing.T) {
	r := &recorder{TB: t, dir: filepath.Join(t.TempDir(), "gone")}
	if !r.run(func() { filetest.UmaskMode(r) }) {
		t.Fatal("UmaskMode in a missing directory did not fail the test")
	}
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], "umask probe") {
		t.Errorf("failure = %q, want one message about the probe", r.errs)
	}
}
