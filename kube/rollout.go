package kube

import (
	"context"
	"errors"
	"time"

	"github.com/hafio/go-deploy-utility/runner"
)

// DefaultRolloutTimeout is how long RolloutStatus waits when given no timeout. The
// string constant RolloutTimeout stays for the builders until adoption.
const DefaultRolloutTimeout = 300 * time.Second

// checkTarget holds the kind, the object name and the optional namespace of a scale or
// a rollout to their rules, as a refusal that shows no value.
func checkTarget(op, kind, name, ns string) error {
	if err := checkKind(op, kind); err != nil {
		return err
	}
	if err := checkObjectName(op, name); err != nil {
		return err
	}
	return checkOptionalNamespace(op, ns)
}

// Scale sets the replica count of kind/name: `scale <kind>/<name> [-n <ns>]
// --replicas=<n>`. kind passes ValidKind, name is a DNS subdomain, ns a DNS label or
// empty for the context's namespace, and replicas is not negative; each is refused
// before anything runs.
func (c *Client) Scale(ctx context.Context, kind, name, ns string, replicas int) (runner.Result, error) {
	op := c.op("scale")
	if err := checkTarget(op, kind, name, ns); err != nil {
		return notRun(), err
	}
	if replicas < 0 {
		return refused(op, errors.New("the replica count is negative; give zero or more"))
	}
	return c.core.Act(ctx, op, command(scaleArgs(kind, name, ns, replicas), nil))
}

// RolloutRestart restarts the pods of kind/name in a rolling fashion: `rollout restart
// <kind>/<name> [-n <ns>]`, the arguments held as in Scale.
func (c *Client) RolloutRestart(ctx context.Context, kind, name, ns string) (runner.Result, error) {
	op := c.op("rollout restart")
	if err := checkTarget(op, kind, name, ns); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, command(rolloutRestartArgs(kind, name, ns), nil))
}

// RolloutStatus waits until kind/name has rolled out, or the timeout passes: `rollout
// status <kind>/<name> [-n <ns>] --timeout=<n>s`, the arguments held as in Scale. A
// zero timeout is DefaultRolloutTimeout, a negative one is refused, and it is written
// in whole seconds, rounded up.
//
// A wait the identity may not make is runner.ErrRefused, which a tool turns into a
// warning, since the change it waits on is already applied; a wait that ran out, by
// kubectl's own line or by the context, is runner.ErrTimedOut and a real result.
func (c *Client) RolloutStatus(ctx context.Context, kind, name, ns string, timeout time.Duration) (runner.Result, error) {
	op := c.op("rollout status")
	if err := checkTarget(op, kind, name, ns); err != nil {
		return notRun(), err
	}
	t, err := wholeSeconds(timeout, DefaultRolloutTimeout)
	if err != nil {
		return refused(op, err)
	}
	k := command(rolloutStatusArgs(kind, name, ns, t), nil, timedOutRule())
	k.Bounded = true
	return c.core.Act(ctx, op, k)
}
