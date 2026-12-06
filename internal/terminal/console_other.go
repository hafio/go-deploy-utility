//go:build !windows

package terminal

import "os"

// EnableVT reports whether f's terminal interprets escape sequences, which every
// terminal outside Windows does, so it is always true, and the restore does nothing.
func EnableVT(*os.File) (on bool, restore func()) { return true, func() {} }
