package confirm

import (
	"os"

	// Named term because the package's tests declare a helper called terminal.
	term "github.com/hafio/go-deploy-utility/internal/terminal"
)

// IsCharDevice reports whether f is a character device: a terminal, or a device
// such as /dev/null. A nil or closed file is not.
func IsCharDevice(f *os.File) bool { return term.IsCharDevice(f) }

// StdinIsTerminal is the default answer to "is the operator here to answer":
// stdin is a character device.
func StdinIsTerminal() bool { return IsCharDevice(os.Stdin) }
