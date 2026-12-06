// Package terminal holds the three things a client and the shared watch loop ask of the
// operator's terminal: whether a file is a character device or a live terminal, how to
// switch a Windows console to escape processing for a session, and how to keep Ctrl-C
// from killing this process while a child owns the terminal. It is internal, so no tool
// imports it, and it keeps no state.
package terminal

import "os"

// IsCharDevice reports whether f is a character device: a terminal, or a device such as
// /dev/null. A nil or closed file is not. It is the test confirm and watch have always
// used, so the null device counts; use IsTerminal when that must not.
func IsCharDevice(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
