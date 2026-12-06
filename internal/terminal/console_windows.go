//go:build windows

package terminal

import (
	"os"
	"syscall"
)

const enableVirtualTerminalProcessing = 0x0004

// IsTerminal reports whether f is a Windows console: GetConsoleMode succeeds on its
// handle. The null device (NUL), a pipe and a file are not, and neither is a nil or
// closed file.
func IsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(f.Fd()), &mode) == nil
}

// EnableVT asks f's console to interpret escape sequences, which a Windows console
// (conhost, which PowerShell 5.1 runs in) does only once a program turns it on, and
// reports whether it now does. A handle that is not a console, or a console too old for
// it, reports false. The restore puts back the mode that was found; it does nothing when
// nothing was changed (the mode was already on, or f is no console), and calling it more
// than once is harmless. It uses syscall's lazy DLL loading rather than
// golang.org/x/sys/windows, to keep this module on the standard library for one call.
func EnableVT(f *os.File) (on bool, restore func()) {
	nothing := func() {}
	if f == nil {
		return false, nothing
	}
	h := syscall.Handle(f.Fd())
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return false, nothing
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true, nothing
	}
	setConsoleMode := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
	if r, _, _ := setConsoleMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing)); r == 0 {
		return false, nothing
	}
	return true, func() { setConsoleMode.Call(uintptr(h), uintptr(mode)) }
}
