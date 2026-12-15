package containercli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/internal/build"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Exec is `<engine> exec <name> <argv...>`, with both streams on the client's writers. A
// failure is the plain failure with the engine's stderr. argv is refused when it is empty
// or when an argument holds a NUL byte, and for nothing else: a script of several lines
// is one argument to `sh -c`, so no control-character rule applies. A refusal is
// runner.ErrNotStarted before anything runs and never shows the name or an argument.
func (c *Client) Exec(ctx context.Context, name string, argv ...string) (runner.Result, error) {
	op := c.op("exec")
	if err := checkExec(op, name, argv); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: execArgs(false, false, name, argv)})
}

// ExecOutput is Exec for a command whose stdout the caller wants back. When stdin is
// non-nil it adds -i and feeds the bytes (an empty slice is fed too); nil adds neither.
// stderr goes to the client's writer. The refusals are Exec's. A command that ran and
// exited non-zero returns the stdout it wrote (nil if none) beside the error, so a caller
// can read what it printed before it failed; a refusal or a command that never started
// returns nil.
func (c *Client) ExecOutput(ctx context.Context, name string, stdin []byte, argv ...string) ([]byte, runner.Result, error) {
	op := c.op("exec")
	if err := checkExec(op, name, argv); err != nil {
		return nil, notRun(), err
	}
	return c.core.Answer(ctx, op, clientcore.Cmd{Args: execArgs(stdin != nil, false, name, argv), Stdin: stdin,
		AnyExit: true})
}

// Attach is `<engine> exec [-i] [-t] <name> <argv...>` as an interactive session on the
// files of o: -i when o.Stdin is set and -t when o.TTY is. It takes no context, since the
// operator's terminal owns the session. A session that ran is a nil error whatever its
// exit code, which is Result.ExitCode. Only a session that never ran is an error, of kind
// runner.ErrNotStarted: a terminal without input, a missing file, or a refusal Exec makes.
func (c *Client) Attach(name string, o runner.AttachOptions, argv ...string) (runner.Result, error) {
	op := c.op("exec")
	if err := checkExec(op, name, argv); err != nil {
		return notRun(), err
	}
	return c.core.Attach(op, clientcore.Cmd{Args: execArgs(o.Stdin, o.TTY, name, argv)}, o)
}

// checkExec holds the container name and the command to their rules.
func checkExec(op, name string, argv []string) error {
	if err := checkContainerName(op, name); err != nil {
		return err
	}
	if len(argv) == 0 {
		return notStarted(op, errors.New("no command to run in the container; name the program"))
	}
	for i, a := range argv {
		if strings.IndexByte(a, 0) >= 0 {
			return notStarted(op, fmt.Errorf("argument %d of the command holds a NUL byte, which no argv can "+
				"carry (the argument is not shown)", i))
		}
	}
	return nil
}

// Upload writes body to dest in the container: `<engine> exec -i <name> sh -c <script>`
// with the body on stdin, and with the parent directory made first when mkdir is set. The
// script quotes dest, so it is one word and a leading '~' is not expanded. An empty body
// still creates the file. dest starts with '/' and holds no control character, since
// every destination is built from a fixed absolute directory. The body never appears in a
// Result or an error. A refusal is runner.ErrNotStarted before anything runs and never
// shows the name or the destination.
func (c *Client) Upload(ctx context.Context, name, dest string, body []byte, mkdir bool) (runner.Result, error) {
	op := c.op("exec")
	if err := checkContainerName(op, name); err != nil {
		return notRun(), err
	}
	if !strings.HasPrefix(dest, "/") {
		return refused(op, errors.New("the upload destination must be an absolute path starting with '/' "+
			"(the value is not shown)"))
	}
	if err := checkRemotePath(op, "upload destination", dest); err != nil {
		return notRun(), err
	}
	if body == nil {
		body = []byte{}
	}
	args := execArgs(true, false, name, []string{"sh", "-c", build.UploadScript(dest, mkdir)})
	return c.core.Act(ctx, op, clientcore.Cmd{Args: args, Stdin: body})
}

// CopyTo is `<engine> cp <local> <name>:<dest>`. local is non-empty, holds no control
// character and does not start with '-'; a relative local that holds a colon and does not
// start with '.' is refused, because the engine would read it as <container>:<path>, so
// write ./ in front. dest is non-empty with no control character. A refusal is
// runner.ErrNotStarted before anything runs and shows none of the values.
func (c *Client) CopyTo(ctx context.Context, name, local, dest string) (runner.Result, error) {
	op := c.op("cp")
	if err := checkCopy(op, name, local, "copy destination", dest); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: []string{"cp", local, name + ":" + dest}})
}

// CopyFrom is `<engine> cp <name>:<remote> <local>`, under CopyTo's rules for the two
// paths.
func (c *Client) CopyFrom(ctx context.Context, name, remote, local string) (runner.Result, error) {
	op := c.op("cp")
	if err := checkCopy(op, name, local, "copy source", remote); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: []string{"cp", name + ":" + remote, local}})
}

// checkCopy holds the container name, the local path and the path in the container
// (what names it) to their rules. A local path that starts with '/' is absolute on every
// host, and filepath.IsAbs adds the drive and share paths of Windows.
func checkCopy(op, name, local, what, remote string) error {
	if err := checkContainerName(op, name); err != nil {
		return err
	}
	if err := checkRemotePath(op, what, remote); err != nil {
		return err
	}
	switch {
	case local == "":
		return notStarted(op, errors.New("the local path is empty; name a file or a directory"))
	case strings.IndexFunc(local, charset.IsControl) >= 0:
		return notStarted(op, errors.New("the local path holds a control character (the value is not shown)"))
	case strings.HasPrefix(local, "-"):
		return notStarted(op, errors.New("the local path starts with '-', which the engine would read as a "+
			"flag; write ./ in front (the value is not shown)"))
	case strings.Contains(local, ":") && !strings.HasPrefix(local, ".") && !strings.HasPrefix(local, "/") &&
		!filepath.IsAbs(local):
		return notStarted(op, errors.New("the local path is relative and holds a colon, which the engine would "+
			"read as <container>:<path>; write ./ in front (the value is not shown)"))
	}
	return nil
}

// checkRemotePath holds a path in the container to its rules: not empty, no control
// character. what names it in the message, which never shows it.
func checkRemotePath(op, what, p string) error {
	switch {
	case p == "":
		return notStarted(op, errors.New("the "+what+" is empty; name a path in the container"))
	case strings.IndexFunc(p, charset.IsControl) >= 0:
		return notStarted(op, errors.New("the "+what+" holds a control character (the value is not shown)"))
	}
	return nil
}
