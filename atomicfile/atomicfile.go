// Package atomicfile is the module's one file-writing helper. Every `generate` output
// and every file a tool installs on the host goes through it, so a write that fails or
// is interrupted leaves the previous file in place and never a half-written one.
//
// The sequence is the same for every entry: refuse what cannot be written (an empty
// path, a bad mode, a target that is not a regular file); for an install, create the
// missing directories; create a temporary file beside the target; for an install, set
// the mode on it before the first byte; copy the content; sync; close; rename over the
// target. Any failure closes and removes the temporary file and returns an error that
// names the step and the path. The target itself is never opened for writing.
//
// Two mode rules. Output creates the temporary file with 0666 and leaves the mode to
// the umask, like a shell redirect, for every output, secrets included; no chmod
// follows. Install and InstallFrom create it with 0600 and set the exact mode on the
// open file, whatever the umask is. A mode is refused unless it holds only permission
// bits (no setuid, setgid, sticky or type bit) and gives the owner read and write.
// Output creates no directory: a missing one is an error. Install creates the missing
// directories with 0755, less the umask.
//
// What is refused: an empty path, and a target that exists and is a symbolic link (a
// dangling one too), a directory, or anything else that is not a regular file. Only the
// last element of the path is checked; a directory on the way may be a link. A link
// planted after the check is replaced by the rename, never written through, and the
// temporary file is created with O_EXCL, so a file or link planted under its name is
// never opened.
//
// What a rename costs. The new file belongs to whoever ran the tool; the old file's
// owner, mode, hard links and extended attributes do not carry over. Replacing a file
// needs write permission on its directory, not on the file.
//
// Windows: the rename is tried once. When it fails, the error says the file may be open
// in another program and to close it and run again; the previous file stays whole. The
// permission bits only say whether the file is read-only there; both entries leave it
// writable.
//
// The directory is not synced. After a power loss the directory may still name the old
// file, which is whole; it never names half a file.
//
// The package raises no privilege: no chown, no sudo, no mode wider than asked. No
// error carries content.
//
// The "overwrite?" question stays in the tool: call Check, ask, then write.
package atomicfile

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

const (
	// tmpPrefix and tmpSuffix frame the 16 hex digits of a temporary name. The leading
	// dot and the .tmp ending keep it out of the directory readers the tools write for.
	tmpPrefix = ".atomicfile-"
	tmpSuffix = ".tmp"

	// tmpTries is how many names are tried before a taken name is given up on.
	tmpTries = 10

	// outputPerm lets the kernel apply the umask; installPerm is narrowed by Chmod to
	// the exact mode; dirMode is for the directories an install creates.
	outputPerm  os.FileMode = 0o666
	installPerm os.FileMode = 0o600
	dirMode     os.FileMode = 0o755
)

// file is the open temporary file; *os.File satisfies it.
type file interface {
	io.Writer
	Chmod(mode os.FileMode) error
	Sync() error
	Close() error
}

// ops holds the operations the write sequence uses. osOps fills them with the real
// ones; a test fills one step with a failing stand-in. Every field is required.
type ops struct {
	// lstat is os.Lstat; it does not follow a link.
	lstat func(name string) (os.FileInfo, error)

	// mkdirAll is os.MkdirAll.
	mkdirAll func(path string, perm os.FileMode) error

	// create opens a new file with O_WRONLY|O_CREATE|O_EXCL.
	create func(name string, perm os.FileMode) (file, error)

	// rename is os.Rename.
	rename func(oldpath, newpath string) error

	// remove is os.Remove.
	remove func(name string) error

	// random is crypto/rand.Read.
	random func(b []byte) (int, error)

	// goos is runtime.GOOS.
	goos string
}

// osOps is the real set of operations.
func osOps() ops {
	return ops{
		lstat:    os.Lstat,
		mkdirAll: os.MkdirAll,
		create: func(name string, perm os.FileMode) (file, error) {
			f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
			if err != nil {
				return nil, err
			}
			return f, nil
		},
		rename: os.Rename,
		remove: os.Remove,
		random: rand.Read,
		goos:   runtime.GOOS,
	}
}

// Output writes content to path for a `generate` output: the mode is 0666 less the
// umask, and an existing file is replaced by a new one. A missing directory is an
// error and nothing is created.
func Output(path string, content []byte) error {
	return osOps().output(path, bytes.NewReader(content))
}

// Install writes content to path with exactly mode, creating missing directories with
// 0755. mode must hold only permission bits and give the owner read and write.
func Install(path string, content []byte, mode os.FileMode) error {
	return osOps().install(path, bytes.NewReader(content), mode)
}

// InstallFrom is Install for content that is read. A read error, at any point, stops the
// write, leaves the previous file whole and is wrapped in the returned error, so
// errors.Is finds it. A nil reader is refused.
func InstallFrom(path string, r io.Reader, mode os.FileMode) error {
	return osOps().install(path, r, mode)
}

// Check runs the refusals a write would make on the target, and reports whether a
// regular file is there. Nothing there is (false, nil).
func Check(path string) (exists bool, err error) {
	return osOps().check(path)
}

// output is Output on these operations.
func (o ops) output(path string, r io.Reader) error {
	return o.write(path, r, false, 0)
}

// install is Install and InstallFrom on these operations.
func (o ops) install(path string, r io.Reader, mode os.FileMode) error {
	if path == "" {
		return errEmptyPath()
	}
	if err := checkMode(mode); err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("atomicfile: nothing to read for %q: the reader is nil", path)
	}
	return o.write(path, r, true, mode)
}

// errEmptyPath is the refusal of an empty path.
func errEmptyPath() error {
	return errors.New("atomicfile: the path is empty; name the file to write")
}

// checkMode refuses a mode an install may not use.
func checkMode(mode os.FileMode) error {
	if mode&^0o777 != 0 {
		return fmt.Errorf("atomicfile: mode %#o is refused: only the permission bits may be set "+
			"(no setuid, setgid, sticky or type bit); use a mode such as 0600 or 0644", uint32(mode))
	}
	if mode&0o600 != 0o600 {
		return fmt.Errorf("atomicfile: mode %#o is refused: the owner must be able to read and write "+
			"the file (0600 at least); use a mode such as 0600 or 0644", uint32(mode))
	}
	return nil
}

// check is Check on these operations.
func (o ops) check(path string) (bool, error) {
	if path == "" {
		return false, errEmptyPath()
	}
	fi, err := o.lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("atomicfile: cannot inspect %q: %w", path, err)
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return false, fmt.Errorf("atomicfile: %q is a symbolic link and is not written through; "+
			"name the real file", path)
	case fi.IsDir():
		return false, fmt.Errorf("atomicfile: %q is a directory; name a file in it", path)
	case !fi.Mode().IsRegular():
		return false, fmt.Errorf("atomicfile: %q exists and is not a regular file; "+
			"name an ordinary file", path)
	}
	return true, nil
}

// write is the one sequence. mode is read only when install is true.
func (o ops) write(path string, r io.Reader, install bool, mode os.FileMode) error {
	if _, err := o.check(path); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	perm := outputPerm
	if install {
		perm = installPerm
		if err := o.mkdirAll(dir, dirMode); err != nil {
			return fmt.Errorf("atomicfile: cannot create the directory %q for %q: %w", dir, path, err)
		}
	}
	f, tmp, err := o.createTemp(dir, perm)
	if err != nil {
		if !install && errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("atomicfile: the directory %q for %q does not exist; "+
				"create the directory first: %w", dir, path, err)
		}
		return fmt.Errorf("atomicfile: cannot create a temporary file in %q for %q: %w", dir, path, err)
	}

	closed := false
	fail := func(step, hint string, err error) error {
		if !closed {
			_ = f.Close()
		}
		_ = o.remove(tmp)
		return fmt.Errorf("atomicfile: cannot %s %q: %w%s", step, path, err, hint)
	}
	if install {
		if err := f.Chmod(mode); err != nil {
			return fail("set the mode of the temporary file for", "", err)
		}
	}
	if _, err := io.Copy(f, r); err != nil {
		return fail("write the temporary file for", "", err)
	}
	if err := f.Sync(); err != nil {
		return fail("sync the temporary file for", "", err)
	}
	closed = true
	if err := f.Close(); err != nil {
		return fail("close the temporary file for", "", err)
	}
	if err := o.rename(tmp, path); err != nil {
		hint := ""
		if o.goos == "windows" {
			hint = "; the file may be open in another program: close it and run again"
		}
		return fail("rename the temporary file over", hint, err)
	}
	return nil
}

// createTemp creates the temporary file in dir under a name of 16 random hex digits. A
// name that is taken is tried again with new digits, up to tmpTries times.
func (o ops) createTemp(dir string, perm os.FileMode) (file, string, error) {
	var taken error
	for i := 0; i < tmpTries; i++ {
		var b [8]byte
		if _, err := o.random(b[:]); err != nil {
			return nil, "", fmt.Errorf("cannot read random bytes for a temporary name: %w", err)
		}
		name := filepath.Join(dir, fmt.Sprintf("%s%x%s", tmpPrefix, b, tmpSuffix))
		f, err := o.create(name, perm)
		if err == nil {
			return f, name, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, "", err
		}
		taken = err
	}
	return nil, "", fmt.Errorf("%d temporary names in a row were taken: %w", tmpTries, taken)
}
