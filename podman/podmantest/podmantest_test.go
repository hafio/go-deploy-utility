package podmantest_test

import (
	"context"
	"io"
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
