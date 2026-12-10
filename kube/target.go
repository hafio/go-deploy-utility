package kube

import (
	"context"

	"github.com/hafio/go-deploy-utility/runner"
)

// Pod returns p as a runner.Target, so the code that talks to a broker through a target
// does not care whether it is a container or a pod. Each of its seven methods calls the
// client's own with p bound, so it returns no error here: p is checked when a method runs,
// as a refusal of kind runner.ErrNotStarted. The target follows the client, so a client
// from With gives a target that writes to the new writers.
func (c *Client) Pod(p Pod) runner.Target { return boundPod{c: c, p: p} }

// boundPod is one Pod of a Client, as a runner.Target.
type boundPod struct {
	c *Client
	p Pod
}

var _ runner.Target = boundPod{}

func (t boundPod) Exec(ctx context.Context, argv ...string) (runner.Result, error) {
	return t.c.Exec(ctx, t.p, argv...)
}

func (t boundPod) ExecOutput(ctx context.Context, stdin []byte, argv ...string) ([]byte, runner.Result, error) {
	return t.c.ExecOutput(ctx, t.p, stdin, argv...)
}

func (t boundPod) Attach(o runner.AttachOptions, argv ...string) (runner.Result, error) {
	return t.c.Attach(t.p, o, argv...)
}

func (t boundPod) Upload(ctx context.Context, dest string, body []byte, mkdir bool) (runner.Result, error) {
	return t.c.Upload(ctx, t.p, dest, body, mkdir)
}

func (t boundPod) CopyTo(ctx context.Context, local, dest string) (runner.Result, error) {
	return t.c.CopyTo(ctx, t.p, local, dest)
}

func (t boundPod) CopyFrom(ctx context.Context, remote, local string) (runner.Result, error) {
	return t.c.CopyFrom(ctx, t.p, remote, local)
}

func (t boundPod) Logs(ctx context.Context, o runner.LogOptions) (runner.Result, error) {
	return t.c.Logs(ctx, t.p, o)
}
