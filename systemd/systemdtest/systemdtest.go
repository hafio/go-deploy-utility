// Package systemdtest holds the scripts a systemd test needs for the commands the systemd
// client sends on its own. UnitProgram answers the read of a unit's ExecStart program, so a
// tool's tests need not write the `systemctl show` text twice.
//
// The script reads the command by whole tokens and ignores the flags the client puts in
// front of it (`--user`). The package imports runner/runnertest and the standard library
// only. It does not answer any other call: those go to the script the caller passes as
// rest.
package systemdtest

import (
	"slices"

	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// defaultProgram is the program UnitProgram answers for an empty program.
const defaultProgram = "/usr/bin/podman"

// UnitProgram answers a systemctl call, `systemctl [--user] show <unit> -p ExecStart`, with the ExecStart
// line systemd prints for a unit whose one command runs program, which
// systemd.ExecStartPath reads back as program; an empty program means /usr/bin/podman.
// Every other call goes to rest, and with a nil rest gets the zero Reply: a show of any other
// property, and the same words run by another program than systemctl, which is what
// systemd.Client runs.
func UnitProgram(rest runnertest.Script, program string) runnertest.Script {
	if program == "" {
		program = defaultProgram
	}
	reply := runnertest.Reply{Stdout: "ExecStart={ path=" + program + " ; argv[]=" + program +
		" run --rm ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] ; pid=0 ;" +
		" code=(null) ; status=0/0 }\n"}
	return func(n int, c runnertest.Call) runnertest.Reply {
		if isExecStartRead(c.Argv) {
			return reply
		}
		if rest == nil {
			return runnertest.Reply{}
		}
		return rest(n, c)
	}
}

// isExecStartRead reports whether argv is systemctl's and ends in `show <unit> -p
// ExecStart`, the flags of the client in front of it being ignored.
func isExecStartRead(argv []string) bool {
	if len(argv) == 0 || argv[0] != "systemctl" {
		return false
	}
	for i := 0; i+4 <= len(argv); i++ {
		if argv[i] == "show" && slices.Equal(argv[i+2:], []string{"-p", "ExecStart"}) {
			return true
		}
	}
	return false
}
