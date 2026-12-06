package execguard_test

import (
	"testing"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/execguard"
)

// TestCharsetReexport: every name execguard re-exports for the tools is its charset twin
// over the whole basic plane, except IsControl on NEL, which has its own test.
func TestCharsetReexport(t *testing.T) {
	if execguard.UnsafeChars != charset.UnsafeChars {
		t.Errorf("UnsafeChars = %q, charset has %q", execguard.UnsafeChars, charset.UnsafeChars)
	}
	if execguard.PathSeparators != charset.PathSeparators {
		t.Errorf("PathSeparators = %q, charset has %q", execguard.PathSeparators, charset.PathSeparators)
	}
	for r := rune(0); r <= 0xffff; r++ {
		if got, want := execguard.IsInvisible(r), charset.IsInvisible(r); got != want {
			t.Errorf("IsInvisible(U+%04X) = %v, charset says %v", r, got, want)
		}
		if r == 0x85 {
			continue
		}
		if got, want := execguard.IsControl(r), charset.IsControl(r); got != want {
			t.Errorf("IsControl(U+%04X) = %v, charset says %v", r, got, want)
		}
	}
}

// TestIsControlNELStaysUntilAdoption: execguard.IsControl still leaves NEL to the
// whitespace check, which both tools' own checks rely on; charset.IsControl, the
// definition N13 decided, includes it. The last adoption step makes them one.
func TestIsControlNELStaysUntilAdoption(t *testing.T) {
	if execguard.IsControl(0x85) {
		t.Error("execguard.IsControl(U+0085) = true; a re-export that changed behaviour must wait for adoption")
	}
	if !charset.IsControl(0x85) {
		t.Error("charset.IsControl(U+0085) = false, want true")
	}
}
