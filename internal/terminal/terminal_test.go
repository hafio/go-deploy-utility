package terminal

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// notTerminals opens the files that are no terminal on any platform: a regular file, both
// ends of a pipe, the null device and a closed file. They are closed with the test.
func notTerminals(t *testing.T) map[string]*os.File {
	t.Helper()
	regular, err := os.Create(filepath.Join(t.TempDir(), "stream"))
	if err != nil {
		t.Fatalf("creating a file: %v", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("creating a pipe: %v", err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", os.DevNull, err)
	}
	closed, err := os.Create(filepath.Join(t.TempDir(), "closed"))
	if err != nil {
		t.Fatalf("creating a file: %v", err)
	}
	_ = closed.Close()
	for _, f := range []*os.File{regular, r, w, null} {
		t.Cleanup(func() { _ = f.Close() })
	}
	return map[string]*os.File{
		"regular file": regular, "pipe read end": r, "pipe write end": w, "null device": null,
		"closed file": closed, "nil file": nil,
	}
}

// TestIsCharDevice: a regular file, a pipe, a closed file and a nil file are not character
// devices; the null device is, which is why the core needs IsTerminal for stderr.
func TestIsCharDevice(t *testing.T) {
	for name, f := range notTerminals(t) {
		if runtime.GOOS == "windows" && name == "null device" {
			continue // NUL's mode is reported differently on Windows
		}
		want := name == "null device"
		if got := IsCharDevice(f); got != want {
			t.Errorf("IsCharDevice(%s) = %v, want %v", name, got, want)
		}
	}
}

// TestIsTerminalFile: a regular file, both ends of a pipe, the null device, a closed file
// and a nil file are not terminals on any platform. A real console is checked by the smoke
// rows; the Linux file adds /dev/zero and a pty.
func TestIsTerminalFile(t *testing.T) {
	for name, f := range notTerminals(t) {
		if IsTerminal(f) {
			t.Errorf("IsTerminal(%s) = true, want false", name)
		}
	}
}

// TestEnableVTReturnsRestore: off Windows escape processing is always on and the restore
// does nothing, however often it is called; on Windows a file that is no console is not
// turned on and its restore is just as harmless.
func TestEnableVTReturnsRestore(t *testing.T) {
	want := runtime.GOOS != "windows"
	for name, f := range notTerminals(t) {
		on, restore := EnableVT(f)
		if on != want {
			t.Errorf("EnableVT(%s) on = %v, want %v", name, on, want)
		}
		if restore == nil {
			t.Fatalf("EnableVT(%s) returned a nil restore", name)
		}
		restore()
		restore()
	}
}

// recorder is the pair of os/signal calls a test hands catchInterrupt.
type recorder struct {
	notified chan<- os.Signal
	signals  []os.Signal
	stopped  []chan<- os.Signal
}

func (r *recorder) notify(c chan<- os.Signal, sig ...os.Signal) {
	r.notified, r.signals = c, sig
}

func (r *recorder) stop(c chan<- os.Signal) { r.stopped = append(r.stopped, c) }

// TestCatchInterruptRestores: notify gets os.Interrupt alone on a buffered channel, which
// nothing reads so a signal is dropped; nothing is stopped until the restore runs, the
// restore stops that same channel, and a second call stops it again, which os/signal
// allows.
func TestCatchInterruptRestores(t *testing.T) {
	var r recorder
	restore := catchInterrupt(r.notify, r.stop)
	if len(r.signals) != 1 || r.signals[0] != os.Interrupt {
		t.Errorf("notify got %v, want os.Interrupt alone", r.signals)
	}
	if r.notified == nil || cap(r.notified) != 1 {
		t.Errorf("notify got a channel with capacity %d, want a buffered channel of 1", cap(r.notified))
	}
	if len(r.stopped) != 0 {
		t.Fatalf("stop was called before the restore: %d times", len(r.stopped))
	}
	restore()
	if len(r.stopped) != 1 || r.stopped[0] != r.notified {
		t.Errorf("restore stopped %v, want the channel notify got", r.stopped)
	}
	restore()
	if len(r.stopped) != 2 || r.stopped[1] != r.notified {
		t.Errorf("a second restore stopped %v, want the same channel again", r.stopped)
	}
}

// TestCatchInterruptReturnsRestore: the real catcher installs on os/signal and its restore
// removes it, twice over. No signal is sent: the first smoke row is the real check.
func TestCatchInterruptReturnsRestore(t *testing.T) {
	restore := CatchInterrupt()
	if restore == nil {
		t.Fatal("CatchInterrupt returned a nil restore")
	}
	restore()
	restore()
}
