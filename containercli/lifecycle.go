package containercli

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Start is `<engine> start <name>`. The lifecycle verbs act on the container itself
// rather than through compose, so they work on every compose implementation and need no
// file. A name that fails ValidName is refused before anything runs as
// runner.ErrNotStarted, never shown. A failure is the plain failure with the engine's
// stderr.
func (c *Client) Start(ctx context.Context, name string) (runner.Result, error) {
	return c.lifecycle(ctx, "start", name)
}

// Stop is `<engine> stop <name>`, under Start's rules.
func (c *Client) Stop(ctx context.Context, name string) (runner.Result, error) {
	return c.lifecycle(ctx, "stop", name)
}

// Restart is `<engine> restart <name>`, under Start's rules.
func (c *Client) Restart(ctx context.Context, name string) (runner.Result, error) {
	return c.lifecycle(ctx, "restart", name)
}

func (c *Client) lifecycle(ctx context.Context, verb, name string) (runner.Result, error) {
	op := c.op(verb)
	if err := checkContainerName(op, name); err != nil {
		return notRun(), err
	}
	return c.core.Act(ctx, op, clientcore.Cmd{Args: []string{verb, name}})
}

// Logs is `<engine> logs [-f] [--timestamps] [--tail <n>] [--since <n>s] <name>`,
// streamed to the client's writers. A zero Tail or Since leaves its flag out; Since is
// written in whole seconds, rounded up, so a typed `--since 0s` is the tool's to refuse.
// Refused before anything runs, as runner.ErrNotStarted that never shows the name: a
// name that fails ValidName, and a negative Tail or Since. Previous is
// runner.ErrUnsupported before any run, since neither engine keeps a previous
// container's log (the words are NoPrevious's, with the option named by meaning).
// FromNow writes `--tail 0`, where `--tail <n>` stands, and is refused together with a
// Tail before anything runs (the message names the two options and shows no value).
func (c *Client) Logs(ctx context.Context, name string, o runner.LogOptions) (runner.Result, error) {
	op := c.op("logs")
	if err := checkContainerName(op, name); err != nil {
		return notRun(), err
	}
	switch {
	case o.Previous:
		return notRun(), &runner.Error{Op: op, Kind: runner.ErrUnsupported, Code: -1,
			Err: errors.New("the previous container's log is a kubernetes option: " + c.engine.Title() +
				" keeps no previous container's log, so there is nothing to read; leave it off")}
	case o.Tail < 0:
		return refused(op, errors.New("the tail line count is negative; use 0 for every line, or a count"))
	case o.Since < 0:
		return refused(op, errors.New("the since duration is negative; use 0 for no limit, or a duration"))
	case o.FromNow && o.Tail > 0:
		return refused(op, errors.New("FromNow and Tail are both set; FromNow is --tail 0, so give one of them"))
	}
	var tail, since string
	switch {
	case o.FromNow:
		tail = "0"
	case o.Tail > 0:
		tail = strconv.Itoa(o.Tail)
	}
	if o.Since > 0 {
		secs := o.Since / time.Second
		if o.Since%time.Second != 0 {
			secs++
		}
		since = strconv.FormatInt(int64(secs), 10) + "s"
	}
	return c.core.Stream(ctx, op, clientcore.Cmd{Args: logsArgs(o.Follow, o.Timestamps, tail, since, name)})
}
