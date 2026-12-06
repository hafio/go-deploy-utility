//go:build !linux && !windows

package terminal

import "os"

// IsTerminal reports whether f is a live terminal. Off Linux and Windows it is a
// character device that is not the null device: a raw ioctl through syscall.Syscall is
// deprecated on darwin, and golang.org/x/sys would be this module's first dependency.
// Only a redirect to another non-terminal character device (/dev/zero) is missed. A nil
// or closed file is not a terminal.
func IsTerminal(f *os.File) bool {
	if !IsCharDevice(f) {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(fi, null)
}
