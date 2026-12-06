package terminal

import (
	"os"
	"testing"
)

// TestIsTerminalFileLinux: /dev/zero is a character device and no terminal, and the master
// of a pty opened from /dev/ptmx is one. It skips where either cannot be opened, as in a
// container with no devpts.
func TestIsTerminalFileLinux(t *testing.T) {
	zero, err := os.Open("/dev/zero")
	if err != nil {
		t.Skipf("cannot open /dev/zero: %v", err)
	}
	t.Cleanup(func() { _ = zero.Close() })
	if !IsCharDevice(zero) {
		t.Error("IsCharDevice(/dev/zero) = false, want true")
	}
	if IsTerminal(zero) {
		t.Error("IsTerminal(/dev/zero) = true, want false")
	}

	pty, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("cannot open /dev/ptmx: %v", err)
	}
	t.Cleanup(func() { _ = pty.Close() })
	if !IsTerminal(pty) {
		t.Error("IsTerminal(a pty master) = false, want true")
	}
}
