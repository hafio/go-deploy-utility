package terminal

import (
	"os"
	"syscall"
	"unsafe"
)

// IsTerminal reports whether f is a live terminal: on Linux, whether the TCGETS ioctl
// succeeds on it, which a terminal or a pty answers and the null device, a pipe, a
// regular file and /dev/zero do not. A nil or closed file is not. It is what decides
// that a stderr redirect (2>/dev/null) is still captured.
func IsTerminal(f *os.File) bool {
	rc, err := f.SyscallConn() // refuses a nil file
	if err != nil {
		return false
	}
	var errno syscall.Errno
	if err := rc.Control(func(fd uintptr) { // refuses a closed file
		var t syscall.Termios
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TCGETS, uintptr(unsafe.Pointer(&t)))
	}); err != nil {
		return false
	}
	return errno == 0
}
