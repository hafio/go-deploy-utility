//go:build windows

package terminal

import (
	"os"
	"syscall"
	"testing"
)

// TestEnableVTRestoresTheConsoleMode: on a real console, IsTerminal is true, EnableVT turns
// escape processing on and its restore puts back the mode it found. It skips where the
// process has no console, as on a hosted runner, and puts the console's mode back
// afterwards whatever happens.
func TestEnableVTRestoresTheConsoleMode(t *testing.T) {
	f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("no console to test against: %v", err)
	}
	t.Cleanup(func() { f.Close() })
	h := syscall.Handle(f.Fd())
	var before uint32
	if err := syscall.GetConsoleMode(h, &before); err != nil {
		t.Skipf("CONOUT$ opened but is not a console: %v", err)
	}
	setConsoleMode := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")
	t.Cleanup(func() { setConsoleMode.Call(uintptr(h), uintptr(before)) })

	if !IsTerminal(f) {
		t.Error("IsTerminal(CONOUT$) = false, want true")
	}
	on, restore := EnableVT(f)
	var during uint32
	if err := syscall.GetConsoleMode(h, &during); err != nil {
		t.Fatalf("reading the console mode back: %v", err)
	}
	if want := during&enableVirtualTerminalProcessing != 0; on != want {
		t.Errorf("EnableVT on = %v, but escape processing is now %v (mode 0x%x, was 0x%x)", on, want, during, before)
	}
	restore()
	var after uint32
	if err := syscall.GetConsoleMode(h, &after); err != nil {
		t.Fatalf("reading the console mode back: %v", err)
	}
	if after != before {
		t.Errorf("mode after restore = 0x%x, want 0x%x", after, before)
	}
}
