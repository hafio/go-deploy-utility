package podmantest_test

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/podman/podmantest"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestVersionThroughClient: the answer is the one podman.Client.Version returns, the
// default 5.8.2 clears the floor, and a named version comes back as given.
func TestVersionThroughClient(t *testing.T) {
	for _, c := range []struct{ given, want string }{
		{"", "5.8.2"},
		{"4.9.4", "4.9.4"},
		{"5.3.0", "5.3.0"},
	} {
		f := &runnertest.Fake{Script: podmantest.Version(nil, c.given)}
		cl, err := podman.New(f.Setup(io.Discard, io.Discard), podman.Config{})
		if err != nil {
			t.Fatalf("podman.New: %v", err)
		}
		got, err := cl.Version(context.Background())
		if err != nil || got != c.want {
			t.Errorf("Version with %q = %q, %v, want %q", c.given, got, err, c.want)
		}
	}
}

// TestVersionDefaultClearsTheFloor: an empty version is above podman.Floor.
func TestVersionDefaultClearsTheFloor(t *testing.T) {
	f := &runnertest.Fake{Script: podmantest.Version(nil, "")}
	cl, err := podman.New(f.Setup(io.Discard, io.Discard), podman.Config{})
	if err != nil {
		t.Fatalf("podman.New: %v", err)
	}
	got, err := cl.Version(context.Background())
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if err := podman.CheckFloor(got, podman.Floor); err != nil {
		t.Errorf("CheckFloor(%q, %q) = %v, want nil", got, podman.Floor, err)
	}
}

// TestVersionPassesOtherCallsToRest: a call that is no read of the client version goes to
// rest, or gets the zero Reply with a nil rest.
func TestVersionPassesOtherCallsToRest(t *testing.T) {
	rest := func(n int, c runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: c.String(), Code: n} }
	s := podmantest.Version(rest, "")
	for _, argv := range [][]string{
		{"podman", "ps"},
		{"podman", "version"},
		{"podman", "version", "--format", "{{.Server.Version}}"},
		{"podman", "version", "--format"},
		{"podman", "--format", "{{.Client.Version}}", "version"},
		{"version"},
		nil,
	} {
		c := runnertest.Call{Argv: argv}
		if got := s(5, c); got != (runnertest.Reply{Stdout: c.String(), Code: 5}) {
			t.Errorf("%q answered %+v, want rest's answer", argv, got)
		}
	}
	if got := podmantest.Version(nil, "")(0, runnertest.Call{Argv: []string{"podman", "ps"}}); got != (runnertest.Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", got)
	}
}

// TestResolverAnswers: a listed program resolves to its value, one listed with an empty
// value is not found (an error that names the program and wraps exec.ErrNotFound), and any
// other program resolves to itself.
func TestResolverAnswers(t *testing.T) {
	resolve := podmantest.Resolver(map[string]string{
		"podman":    "/usr/bin/podman",
		"/bin/pm":   "/usr/bin/podman",
		"missing":   "",
		"docker-pm": "/opt/podman/bin/podman",
	})
	for program, want := range map[string]string{
		"podman":      "/usr/bin/podman",
		"/bin/pm":     "/usr/bin/podman",
		"docker-pm":   "/opt/podman/bin/podman",
		"/usr/bin/pm": "/usr/bin/pm",
		"unlisted":    "unlisted",
		"":            "",
	} {
		if got, err := resolve(program); err != nil || got != want {
			t.Errorf("resolve(%q) = %q, %v, want %q", program, got, err, want)
		}
	}
	got, err := resolve("missing")
	if err == nil || got != "" || !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "missing") {
		t.Errorf("resolve(missing) = %q, %v, want an error naming it that wraps exec.ErrNotFound", got, err)
	}
}

// TestResolverCopiesLinks: editing the map after the call does not change the resolver.
func TestResolverCopiesLinks(t *testing.T) {
	links := map[string]string{"podman": "/usr/bin/podman"}
	resolve := podmantest.Resolver(links)
	links["podman"] = "/changed"
	if got, _ := resolve("podman"); got != "/usr/bin/podman" {
		t.Errorf("resolve(podman) = %q, want the link as first given", got)
	}
}

// TestResolverThroughCheckSameProgram: the stand-in is a podman.Resolver, and
// podman.CheckSameProgram accepts two names that link to one file, refuses two that do
// not with both paths, and names the side that is not found.
func TestResolverThroughCheckSameProgram(t *testing.T) {
	links := map[string]string{
		"podman":     "/usr/bin/podman",
		"/bin/pm":    "/usr/bin/podman",
		"/opt/other": "/opt/other-real",
		"gone":       "",
	}
	var resolve podman.Resolver = podmantest.Resolver(links)
	if err := podman.CheckSameProgram("", "/bin/pm", resolve); err != nil {
		t.Errorf("two names of one file = %v, want nil", err)
	}
	err := podman.CheckSameProgram("", "/opt/other", resolve)
	if err == nil || !strings.Contains(err.Error(), "/usr/bin/podman") || !strings.Contains(err.Error(), "/opt/other-real") {
		t.Errorf("two files = %v, want an error naming both", err)
	}
	if err := podman.CheckSameProgram("gone", "/bin/pm", resolve); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("an unresolvable cli = %v, want an error that wraps exec.ErrNotFound", err)
	}
	if err := podman.CheckSameProgram("", "gone", resolve); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("an unresolvable unit program = %v, want an error that wraps exec.ErrNotFound", err)
	}
}
