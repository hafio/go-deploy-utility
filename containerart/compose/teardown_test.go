package compose_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/goldentest"
)

// TestTeardownGolden: the file is the project and one service by name, byte for byte.
func TestTeardownGolden(t *testing.T) {
	got, err := compose.Teardown("ibmmq-primary", "solace-ibmmq-connector")
	if err != nil {
		t.Fatal(err)
	}
	if err := goldentest.File(filepath.Join("testdata", "teardown.golden"), got, false); err != nil {
		t.Error(err)
	}
	if again, _ := compose.Teardown("ibmmq-primary", "solace-ibmmq-connector"); string(again) != string(got) {
		t.Error("a second Teardown gave other bytes")
	}
	if s := string(got); !strings.HasSuffix(s, "\n") || strings.HasSuffix(s, "\n\n") || strings.Contains(s, "\r") {
		t.Error("want LF line ends and exactly one final LF")
	}
}

// TestTeardownRefusals: a bad project, a bad service or both are refused with nothing
// written, each problem is named once and no value is echoed.
func TestTeardownRefusals(t *testing.T) {
	for _, c := range []struct {
		name, project, service string
		want                   []string
	}{
		{"empty project", "", "s1", []string{"compose: project:"}},
		{"upper-case project", "Proj", "s1", []string{"compose: project:"}},
		{"leading dash project", "-proj", "s1", []string{"compose: project:"}},
		{"project with space", "my proj", "s1", []string{"compose: project:"}},
		{"empty service", "p1", "", []string{"compose: service:"}},
		{"upper-case service", "p1", "Svc", []string{"compose: service:"}},
		{"service with underscore", "p1", "my_svc", []string{"compose: service:"}},
		{"service of 64 characters", "p1", strings.Repeat("a", 64), []string{"compose: service:"}},
		{"service with shell text", "p1", "a;rm -rf", []string{"compose: service:"}},
		{"both", "Proj", "Svc", []string{"compose: project:", "compose: service:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := compose.Teardown(c.project, c.service)
			if err == nil {
				t.Fatalf("want an error, got %q", out)
			}
			if out != nil {
				t.Errorf("want nothing written, got %q", out)
			}
			lines := strings.Split(err.Error(), "\n")
			if len(lines) != len(c.want) {
				t.Fatalf("want %d problems, got %q", len(c.want), lines)
			}
			for i, w := range c.want {
				if !strings.HasPrefix(lines[i], w) {
					t.Errorf("problem %d = %q, want prefix %q", i, lines[i], w)
				}
			}
			for _, v := range []string{c.project, c.service} {
				if len(v) > 3 && strings.Contains(err.Error(), v) {
					t.Errorf("the error echoes %q", v)
				}
			}
			var fe *workload.FieldError
			if !errors.As(err, &fe) {
				t.Error("want a *workload.FieldError in the chain")
			}
		})
	}
}
