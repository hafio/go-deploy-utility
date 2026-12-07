package systemd_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/systemd"
)

// TestValidUnit: ordinary, templated and escaped names pass, as does one of 255 bytes; an
// empty, over-long, option-like, control, whitespace and non-breaking-space name is refused
// with a message that names the rule and never the value.
func TestValidUnit(t *testing.T) {
	for _, ok := range []string{"a.service", unit, "user@1000.service", `dev-disk-by\x2duuid.device`,
		strings.Repeat("a", 255)} {
		if err := systemd.ValidUnit(ok); err != nil {
			t.Errorf("ValidUnit(%q) = %v, want nil", ok, err)
		}
	}
	for _, tt := range []struct {
		unit string
		want string
	}{
		{"", "is empty"},
		{strings.Repeat("a", 256), "256 bytes"},
		{"--now", "starts with '-'"},
		{"a\x07b.service", "control character (0x07) at offset 1"},
		{"a b.service", "whitespace at offset 1"},
		{"a\u00a0b.service", "whitespace at offset 1"},
	} {
		err := systemd.ValidUnit(tt.unit)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("ValidUnit(%q) = %v, want an error containing %q", tt.unit, err, tt.want)
			continue
		}
		if tt.unit != "" && strings.Contains(err.Error(), tt.unit) {
			t.Errorf("ValidUnit(%q) = %q, which shows the value", tt.unit, err)
		}
	}
}

// TestValidProperty: ASCII letters and digits pass; an empty name and any other character
// is refused with its offset and never the value.
func TestValidProperty(t *testing.T) {
	for _, ok := range []string{"NRestarts", "Version", "LimitNOFILE", "X509"} {
		if err := systemd.ValidProperty(ok); err != nil {
			t.Errorf("ValidProperty(%q) = %v, want nil", ok, err)
		}
	}
	for _, tt := range []struct {
		prop string
		want string
	}{
		{"", "is empty"},
		{"Id=x", "offset 2"},
		{"a b", "offset 1"},
		{"a-b", "offset 1"},
		{"Id\n", "offset 2"},
		{"Id\u00e9", "offset 2"},
	} {
		err := systemd.ValidProperty(tt.prop)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("ValidProperty(%q) = %v, want an error containing %q", tt.prop, err, tt.want)
			continue
		}
		if tt.prop != "" && strings.Contains(err.Error(), tt.prop) {
			t.Errorf("ValidProperty(%q) = %q, which shows the value", tt.prop, err)
		}
	}
}
