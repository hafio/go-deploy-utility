package systemdtest_test

import (
	"context"
	"io"
	"testing"

	"github.com/hafio/go-deploy-utility/runner/runnertest"
	"github.com/hafio/go-deploy-utility/systemd"
	"github.com/hafio/go-deploy-utility/systemd/systemdtest"
)

// client builds a systemd.Client over a Fake that runs the script.
func client(t *testing.T, cfg systemd.Config, s runnertest.Script) *systemd.Client {
	t.Helper()
	f := &runnertest.Fake{Script: s}
	c, err := systemd.New(f.Setup(io.Discard, io.Discard), cfg)
	if err != nil {
		t.Fatalf("systemd.New: %v", err)
	}
	return c
}

// TestUnitProgramThroughClient: the answer is the one systemd.Client.UnitProgram reads back
// as the program, for the default, a named program and one with a space, on the user
// manager, the configured one and the system one.
func TestUnitProgramThroughClient(t *testing.T) {
	for _, c := range []struct {
		name    string
		program string
		want    string
	}{
		{"the default", "", "/usr/bin/podman"},
		{"a named program", "/opt/podman/bin/podman", "/opt/podman/bin/podman"},
		{"a program with a space", "/opt/my tools/podman", "/opt/my tools/podman"},
	} {
		for _, cfg := range []systemd.Config{{}, {User: true}} {
			cl := client(t, cfg, systemdtest.UnitProgram(nil, c.program))
			for _, o := range []systemd.ShowOptions{{}, {System: true}} {
				got, _, err := cl.UnitProgram(context.Background(), "solace.service", o)
				if err != nil || got != c.want {
					t.Errorf("%s, %+v, %+v: UnitProgram = %q, %v, want %q", c.name, cfg, o, got, err, c.want)
				}
			}
		}
	}
}

// TestUnitProgramPassesOtherCallsToRest: a call that is no read of ExecStart alone goes to
// rest, or gets the zero Reply with a nil rest: another property, two properties, no unit,
// another verb, another program with the same words.
func TestUnitProgramPassesOtherCallsToRest(t *testing.T) {
	rest := func(n int, c runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: c.String(), Code: n} }
	s := systemdtest.UnitProgram(rest, "")
	for _, argv := range [][]string{
		{"systemctl", "--user", "show", "a.service", "-p", "LoadState"},
		{"systemctl", "show", "a.service", "-p", "LoadState", "-p", "ExecStart"},
		{"systemctl", "show", "a.service", "-p", "ExecStart", "-p", "LoadState"},
		{"systemctl", "show", "-p", "ExecStart"},
		{"systemctl", "show", "a.service"},
		{"systemctl", "--user", "restart", "a.service"},
		{"loginctl", "show-user", "me"},
		{"loginctl", "show", "a.service", "-p", "ExecStart"},
		{"/usr/bin/systemctl", "show", "a.service", "-p", "ExecStart"},
		{"show"},
		nil,
	} {
		c := runnertest.Call{Argv: argv}
		if got := s(6, c); got != (runnertest.Reply{Stdout: c.String(), Code: 6}) {
			t.Errorf("%q answered %+v, want rest's answer", argv, got)
		}
	}
	if got := systemdtest.UnitProgram(nil, "")(0, runnertest.Call{Argv: []string{"systemctl", "stop"}}); got != (runnertest.Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", got)
	}
}
