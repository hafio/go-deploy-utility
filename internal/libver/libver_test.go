package libver

import "testing"

// TestUnstampedIsDevel: a build that stamps nothing reads go-deploy-devel.
func TestUnstampedIsDevel(t *testing.T) {
	if got, want := Annotation(), "go-deploy-devel"; got != want {
		t.Errorf("Annotation() = %q, want %q", got, want)
	}
}

// TestStampedValue: a stamped version is appended to the fixed text.
func TestStampedValue(t *testing.T) {
	if got, want := annotation("v1.4.0"), "go-deploy-v1.4.0"; got != want {
		t.Errorf("annotation(v1.4.0) = %q, want %q", got, want)
	}
}
