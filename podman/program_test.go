package podman_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
)

// mapResolver resolves from a table, as a link farm would: an unlisted name fails.
func mapResolver(m map[string]string) podman.Resolver {
	return func(p string) (string, error) {
		if r, ok := m[p]; ok {
			return r, nil
		}
		return "", errors.New("no such file: " + p)
	}
}

// TestCheckSameProgram: same file through a link or a bare name, a different file, an
// empty cli meaning podman, and a resolve failure on each side.
func TestCheckSameProgram(t *testing.T) {
	table := map[string]string{
		"podman":                 "/usr/bin/podman",
		"/usr/bin/podman":        "/usr/bin/podman",
		"/usr/local/bin/podman":  "/usr/bin/podman",
		"/opt/podman/bin/podman": "/opt/podman/bin/podman",
		"/usr/bin/wrapper":       "/usr/local/libexec/wrapper.sh",
	}
	for _, c := range []struct {
		name, cli, unit string
		wantErr         []string
	}{
		{"same path", "/usr/bin/podman", "/usr/bin/podman", nil},
		{"link to the same file", "/usr/local/bin/podman", "/usr/bin/podman", nil},
		{"bare name on PATH", "podman", "/usr/bin/podman", nil},
		{"empty cli means podman", "", "/usr/bin/podman", nil},
		{"different files", "/opt/podman/bin/podman", "/usr/bin/podman",
			[]string{"podman.cli runs /opt/podman/bin/podman", "systemd runs /usr/bin/podman for the units",
				"set podman.cli to /usr/bin/podman, or leave it out"}},
		{"unit runs a wrapper", "/usr/bin/podman", "/usr/bin/wrapper",
			[]string{"systemd runs /usr/local/libexec/wrapper.sh"}},
		{"cli cannot be resolved", "/nowhere/podman", "/usr/bin/podman",
			[]string{"podman.cli \"/nowhere/podman\" cannot be resolved", "no such file"}},
		{"unit program cannot be resolved", "podman", "/nowhere/podman",
			[]string{"the program systemd runs for the units", "\"/nowhere/podman\"", "no such file"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := podman.CheckSameProgram(c.cli, c.unit, mapResolver(table))
			if c.wantErr == nil {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("err = nil, want an error")
			}
			for _, w := range c.wantErr {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, want it to hold %q", err, w)
				}
			}
		})
	}
}

// TestCheckSameProgramWrapsCause: the resolver's own error stays in the chain.
func TestCheckSameProgramWrapsCause(t *testing.T) {
	cause := errors.New("boom")
	err := podman.CheckSameProgram("podman", "/x", func(string) (string, error) { return "", cause })
	if !errors.Is(err, cause) {
		t.Errorf("err = %v, want it to wrap the resolver's error", err)
	}
	n := 0
	err = podman.CheckSameProgram("podman", "/x", func(string) (string, error) {
		n++
		if n == 2 {
			return "", cause
		}
		return "/a", nil
	})
	if !errors.Is(err, cause) {
		t.Errorf("unit side: err = %v, want it to wrap the resolver's error", err)
	}
}

// TestOSResolver: a link resolves to its target, a bare name is found on PATH, a missing
// program fails, and a match only in the current directory is refused.
func TestOSResolver(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(dir, "realpodman")
	if err := os.WriteFile(real, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "podman")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	resolve := podman.OSResolver()
	if got, err := resolve(link); err != nil || got != real {
		t.Errorf("resolve(link) = %q, %v, want %q", got, err, real)
	}
	t.Setenv("PATH", dir)
	if got, err := resolve("podman"); err != nil || got != real {
		t.Errorf("resolve(podman on PATH) = %q, %v, want %q", got, err, real)
	}
	if _, err := resolve(filepath.Join(dir, "missing")); err == nil {
		t.Error("resolve(missing): no error")
	}
	t.Chdir(dir)
	t.Setenv("PATH", "")
	if _, err := resolve("podman"); err == nil {
		t.Error("resolve(podman found only in the current directory): no error")
	}
	t.Setenv("PATH", ".")
	_, err = resolve("podman")
	if err == nil || !strings.Contains(err.Error(), "refusing to run") ||
		!strings.Contains(err.Error(), "current directory") {
		t.Errorf("resolve(podman found only in the current directory) = %v, want runner.Resolve's refusal", err)
	}
}
