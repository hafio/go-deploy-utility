package containercli

import (
	"context"

	"github.com/hafio/go-deploy-utility/runner"
)

// Container returns the container name as a runner.Target, so the code that talks to a
// broker through a target does not care whether it is a container or a pod. Each of its
// seven methods calls the client's own with the name bound, so it returns no error here:
// the name is checked (ValidName) when a method runs, as a refusal of kind
// runner.ErrNotStarted. The target follows the client, so a client from With gives a
// target that writes to the new writers.
func (c *Client) Container(name string) runner.Target { return boundContainer{c: c, name: name} }

// boundContainer is one container of a Client, as a runner.Target.
type boundContainer struct {
	c    *Client
	name string
}

var _ runner.Target = boundContainer{}

func (t boundContainer) Exec(ctx context.Context, argv ...string) (runner.Result, error) {
	return t.c.Exec(ctx, t.name, argv...)
}

func (t boundContainer) ExecOutput(ctx context.Context, stdin []byte, argv ...string) ([]byte, runner.Result, error) {
	return t.c.ExecOutput(ctx, t.name, stdin, argv...)
}

func (t boundContainer) Attach(o runner.AttachOptions, argv ...string) (runner.Result, error) {
	return t.c.Attach(t.name, o, argv...)
}

func (t boundContainer) Upload(ctx context.Context, dest string, body []byte, mkdir bool) (runner.Result, error) {
	return t.c.Upload(ctx, t.name, dest, body, mkdir)
}

func (t boundContainer) CopyTo(ctx context.Context, local, dest string) (runner.Result, error) {
	return t.c.CopyTo(ctx, t.name, local, dest)
}

func (t boundContainer) CopyFrom(ctx context.Context, remote, local string) (runner.Result, error) {
	return t.c.CopyFrom(ctx, t.name, remote, local)
}

func (t boundContainer) Logs(ctx context.Context, o runner.LogOptions) (runner.Result, error) {
	return t.c.Logs(ctx, t.name, o)
}
