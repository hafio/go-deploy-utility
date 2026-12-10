package kube

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Logs is `logs <pod> [-n <ns>] [-c <c>] [-p] [-f] [--timestamps] [--tail <n>] [--since
// <n>s]`, streamed to the client's writers, with no refusal rule. The pod is written bare,
// not as pod/<name>. Previous is -p. A zero Tail or Since leaves its flag out; Since is
// written in whole seconds, rounded up; FromNow is `--tail 0`. Refused before anything
// runs, as runner.ErrNotStarted that never shows a value: a Pod outside its rules, a
// negative Tail or Since, and FromNow together with a Tail.
func (c *Client) Logs(ctx context.Context, p Pod, o runner.LogOptions) (runner.Result, error) {
	op := c.op("logs")
	if err := checkPod(op, p); err != nil {
		return notRun(), err
	}
	tail, since, err := logFlags(o)
	if err != nil {
		return refused(op, err)
	}
	args := logsArgs(p.Name, p.Namespace, p.Container, o.Previous, o.Follow, o.Timestamps, tail, since)
	return c.core.Stream(ctx, op, clientcore.Cmd{Args: args})
}

// WorkloadLogs is `logs <kind>/<name> -n <ns>` with the flags and rules of Logs, streamed
// to the client's writers. kubectl prints one pod's log, and names the pod on stderr when
// the workload has several; it takes no container here, so the pod's default one is read.
// kind is exactly one of the lower-case words deployment, statefulset, daemonset,
// replicaset and job, the kinds kubectl resolves to a pod; any other, a cronjob included,
// is refused. name is a DNS subdomain and ns a DNS label, both required.
func (c *Client) WorkloadLogs(ctx context.Context, kind, name, ns string, o runner.LogOptions) (runner.Result, error) {
	op := c.op("logs")
	switch kind {
	case "deployment", "statefulset", "daemonset", "replicaset", "job":
	default:
		return refused(op, errors.New("the kind must be one of deployment, statefulset, daemonset, replicaset "+
			"or job, in lower case (the value is not shown)"))
	}
	if err := checkObjectName(op, name); err != nil {
		return notRun(), err
	}
	if err := checkNamespace(op, ns); err != nil {
		return notRun(), err
	}
	tail, since, err := logFlags(o)
	if err != nil {
		return refused(op, err)
	}
	args := logsArgs(kind+"/"+name, ns, "", o.Previous, o.Follow, o.Timestamps, tail, since)
	return c.core.Stream(ctx, op, clientcore.Cmd{Args: args})
}

// logFlags is the --tail and --since values of o, "" for a flag left out, or the plain
// error that refuses o: a negative Tail or Since, or FromNow with a Tail.
func logFlags(o runner.LogOptions) (tail, since string, err error) {
	switch {
	case o.Tail < 0:
		return "", "", errors.New("the tail line count is negative; use 0 for every line, or a count")
	case o.Since < 0:
		return "", "", errors.New("the since duration is negative; use 0 for no limit, or a duration")
	case o.FromNow && o.Tail > 0:
		return "", "", errors.New("FromNow and Tail are both set; FromNow is --tail 0, so give one of them")
	}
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
	return tail, since, nil
}
