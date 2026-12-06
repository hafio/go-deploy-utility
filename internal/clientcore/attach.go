package clientcore

import (
	"errors"

	"github.com/hafio/go-deploy-utility/runner"
)

// Attach runs k as an interactive session on the files of o and returns the child's exit
// code in the Result. A session that ran is a success whatever its code, so a shell that
// ends with `exit 5` is a nil error and ExitCode 5: what a non-zero session means, and
// which exit code the tool returns, is the tool's call. Only a session that never ran is
// an error, a *runner.Error of kind runner.ErrNotStarted with Code -1: a terminal asked
// for without input, a missing file, a Cmd.Stdin (a session reads the terminal), a
// malformed command, or the runner refusing to start the program.
//
// Everything is checked before anything is touched, so a refused session changes neither
// the console nor the signal sink. Otherwise, for the life of the session, it switches
// o.Out's console to escape processing when o.TTY is set (nothing the tool draws is
// involved without a terminal), catches Ctrl-C so the tool does not die before the child
// that owns the terminal, hands o.In, o.Out and o.Err to Runner.Attach as they are, and
// puts both back when it returns, on the error path too. Under runner.Echo, also behind
// a wrapper that names it, nothing runs, so neither is touched. Attach takes no context:
// the operator's terminal owns the session and nothing here interrupts it.
func (c Core) Attach(op string, k Cmd, o runner.AttachOptions) (runner.Result, error) {
	cmd, res := c.command(k)
	if o.TTY && !o.Stdin {
		return res, notStarted(op, errors.New("a terminal session needs input; set AttachOptions.Stdin together with TTY"))
	}
	if err := runner.CheckAttach(cmd, o.In, o.Out, o.Err); err != nil {
		return res, notStarted(op, err)
	}
	res.EnvKeys = envKeys(cmd.Env)

	if !echoes(c.run) {
		if o.TTY {
			_, restore := c.sm.enableVT(o.Out)
			defer restore()
		}
		// The catcher goes in second, so the deferred restores run in the opposite order.
		defer c.sm.catchInterrupt()()
	}

	start := c.sm.now()
	code, err := c.run.Attach(cmd, o.In, o.Out, o.Err)
	res.Duration = c.sm.now().Sub(start)
	if err != nil {
		return res, notStarted(op, err)
	}
	res.ExitCode = code
	return res, nil
}
