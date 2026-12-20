package kube

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/build"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// The methods below carry no refusal rule and do not set KeepStderr, so a failure is the
// core's plain failure. kubectl's own stderr and that of the command it runs in the pod
// are one stream: a rule would read the command's words as kubectl's verdict, and one
// runner.Target then behaves alike for a container and for a pod.

// Pod is one pod, or one container of it. Name is a DNS subdomain. Namespace is a DNS
// label, or empty for the context's namespace. Container is a DNS label, or empty for the
// pod's default container. Each is checked when a method runs.
type Pod struct {
	Namespace, Name, Container string
}

// checkPod holds the three fields of p to their rules. A refusal is runner.ErrNotStarted,
// names the field and its rule and never shows the value.
func checkPod(op string, p Pod) error {
	if !workload.ValidDNSSubdomain(p.Name) {
		return notStarted(op, errors.New("the pod name must be a DNS subdomain: lower-case letters, digits, '-' "+
			"and '.', at most 253 characters (the value is not shown)"))
	}
	if err := checkOptionalNamespace(op, p.Namespace); err != nil {
		return err
	}
	if p.Container != "" && !workload.ValidDNSLabel(p.Container) {
		return notStarted(op, errors.New("the container must be a DNS label: 1 to 63 lower-case letters, digits "+
			"and '-', starting and ending with a letter or digit (the value is not shown)"))
	}
	return nil
}

// checkPodExec holds the pod and the command to their rules: argv is refused when it is
// empty or when an argument holds a NUL byte, and for nothing else.
func checkPodExec(op string, p Pod, argv []string) error {
	if err := checkPod(op, p); err != nil {
		return err
	}
	if len(argv) == 0 {
		return notStarted(op, errors.New("no command to run in the pod; name the program"))
	}
	for i, a := range argv {
		if strings.IndexByte(a, 0) >= 0 {
			return notStarted(op, fmt.Errorf("argument %d of the command holds a NUL byte, which no argv can "+
				"carry (the argument is not shown)", i))
		}
	}
	return nil
}

// Exec is `exec <pod> [-n <ns>] [-c <c>] -- <argv...>`, with both streams on the client's
// writers. A failure is the plain failure: kubectl gives an unreachable pod and a command
// that exited 1 the same status, so no ErrNotFound is promised. argv is refused when it is
// empty or when an argument holds a NUL byte, and for nothing else: a script of several
// lines is one argument to `sh -c`. A refusal is runner.ErrNotStarted before anything runs
// and never shows a value.
func (c *Client) Exec(ctx context.Context, p Pod, argv ...string) (runner.Result, error) {
	op := c.op("exec")
	if err := checkPodExec(op, p, argv); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: execArgs(false, false, p.Name, p.Namespace, p.Container, argv)})
}

// ExecOutput is Exec for a command whose stdout the caller wants back. When stdin is
// non-nil it adds -i and feeds the bytes (an empty slice is fed too), of which the Result
// keeps the count and nothing more; nil adds neither. stderr goes to the client's writer.
// The refusals are Exec's. A command that ran and exited non-zero returns the stdout it
// wrote (nil if none) beside the error, so a caller can read what it printed before it
// failed; a refusal or a command that never started returns nil.
func (c *Client) ExecOutput(ctx context.Context, p Pod, stdin []byte, argv ...string) ([]byte, runner.Result, error) {
	op := c.op("exec")
	if err := checkPodExec(op, p, argv); err != nil {
		return nil, notRun(), err
	}
	return c.core.Answer(ctx, op, clientcore.Cmd{
		Args:    execArgs(stdin != nil, false, p.Name, p.Namespace, p.Container, argv),
		Stdin:   stdin,
		AnyExit: true,
	})
}

// Attach is `exec [-i] [-t] <pod> [-n <ns>] [-c <c>] -- <argv...>` as an interactive
// session on the files of o: -i when o.Stdin is set and -t when o.TTY is. It takes no
// context, since the operator's terminal owns the session. A session that ran is a nil
// error whatever its exit code, which is Result.ExitCode. Only a session that never ran
// is an error, of kind runner.ErrNotStarted: a terminal without input, a missing file, or
// a refusal Exec makes.
func (c *Client) Attach(p Pod, o runner.AttachOptions, argv ...string) (runner.Result, error) {
	op := c.op("exec")
	if err := checkPodExec(op, p, argv); err != nil {
		return notRun(), err
	}
	return c.core.Attach(op, clientcore.Cmd{Args: execArgs(o.Stdin, o.TTY, p.Name, p.Namespace, p.Container, argv)}, o)
}

// Upload writes body to dest in the pod: `exec -i <pod> [-n <ns>] [-c <c>] -- sh -c
// <script>` with the body on stdin, and with the parent directory made first when mkdir
// is set. The script quotes dest, so it is one word and a leading '~' is not expanded. An
// empty or nil body still creates the file. dest starts with '/' and holds no control
// character. The body never appears in a Result or an error. A refusal is
// runner.ErrNotStarted before anything runs and never shows a value.
func (c *Client) Upload(ctx context.Context, p Pod, dest string, body []byte, mkdir bool) (runner.Result, error) {
	op := c.op("exec")
	if err := checkPod(op, p); err != nil {
		return notRun(), err
	}
	if !strings.HasPrefix(dest, "/") {
		return refused(op, errors.New("the upload destination must be an absolute path starting with '/' "+
			"(the value is not shown)"))
	}
	if err := checkPodPath(op, "upload destination", dest); err != nil {
		return notRun(), err
	}
	if body == nil {
		body = []byte{}
	}
	argv := []string{"sh", "-c", build.UploadScript(dest, mkdir)}
	return c.core.Act(ctx, op, clientcore.Cmd{
		Args:  execArgs(true, false, p.Name, p.Namespace, p.Container, argv),
		Stdin: body,
	})
}

// CopyTo is `cp [-n <ns>] [-c <c>] <local> <pod>:<dest>`. dest is non-empty with no
// control character. local is non-empty, holds no control character, does not start with
// '-' and holds no colon: kubectl reads the first colon of either argument as the end of a
// pod name and nothing escapes it, so a local path with a colon is refused, with no ./
// remedy (on Windows, give a relative path). A refusal is runner.ErrNotStarted before
// anything runs and shows none of the values.
func (c *Client) CopyTo(ctx context.Context, p Pod, local, dest string) (runner.Result, error) {
	op := c.op("cp")
	if err := checkPodCopy(op, p, local, "copy destination", dest); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: copyArgs(p.Namespace, p.Container, local, p.Name+":"+dest)})
}

// CopyFrom is `cp [-n <ns>] [-c <c>] <pod>:<remote> <local>`, under CopyTo's rules for the
// two paths.
func (c *Client) CopyFrom(ctx context.Context, p Pod, remote, local string) (runner.Result, error) {
	op := c.op("cp")
	if err := checkPodCopy(op, p, local, "copy source", remote); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: copyArgs(p.Namespace, p.Container, p.Name+":"+remote, local)})
}

// checkPodCopy holds the pod, the local path and the path in the pod (what names it) to
// their rules.
func checkPodCopy(op string, p Pod, local, what, remote string) error {
	if err := checkPod(op, p); err != nil {
		return err
	}
	if err := checkPodPath(op, what, remote); err != nil {
		return err
	}
	switch {
	case local == "":
		return notStarted(op, errors.New("the local path is empty; name a file or a directory"))
	case strings.IndexFunc(local, charset.IsControl) >= 0:
		return notStarted(op, errors.New("the local path holds a control character (the value is not shown)"))
	case strings.HasPrefix(local, "-"):
		return notStarted(op, errors.New("the local path starts with '-', which kubectl would read as a flag "+
			"(the value is not shown)"))
	case strings.Contains(local, ":"):
		return notStarted(op, errors.New("the local path holds a colon: kubectl reads the first colon of either "+
			"argument as the end of a pod name and nothing escapes it, so give a path without a colon (on "+
			"Windows, a relative path) (the value is not shown)"))
	}
	return nil
}

// checkPodPath holds a path in the pod to its rules: not empty, no control character.
// what names it in the message, which never shows it.
func checkPodPath(op, what, p string) error {
	switch {
	case p == "":
		return notStarted(op, errors.New("the "+what+" is empty; name a path in the pod"))
	case strings.IndexFunc(p, charset.IsControl) >= 0:
		return notStarted(op, errors.New("the "+what+" holds a control character (the value is not shown)"))
	}
	return nil
}
