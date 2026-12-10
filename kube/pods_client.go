package kube

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/runner"
)

// Pods lists the pod names of the workload kind/name in ns: `get pods -n <ns> -o name`,
// one call, and the names PodsOf keeps, sorted. No label and no owner reference is read,
// so a workload is found by the naming convention alone; PodsOf says what a name cannot
// tell.
//
// kind is one of deployment, statefulset, daemonset, replicaset, job and cronjob, name a
// DNS subdomain and ns a DNS label, all required; each is refused before anything runs,
// with the value never shown. Each non-blank line of the answer must be pod/<name> with
// a name that is a DNS subdomain; any other line is runner.ErrUnanswered. No pod that fits
// is an empty list and a nil error: a name cannot tell a workload with no pod from one that
// does not exist. A refused read is runner.ErrRefused.
func (c *Client) Pods(ctx context.Context, kind, name, ns string) ([]string, runner.Result, error) {
	op := c.op("get pods")
	if _, err := PodsOf(kind, name, nil); err != nil {
		return nil, notRun(), notStarted(op, err)
	}
	if err := checkNamespace(op, ns); err != nil {
		return nil, notRun(), err
	}
	out, res, err := c.core.Answer(ctx, op, command(getArgs(GetOptions{Namespace: ns, Output: "name"}, "pods"), nil))
	if err != nil {
		return nil, res, err
	}
	var pods []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		pod, ok := strings.CutPrefix(line, "pod/")
		if !ok || !workload.ValidDNSSubdomain(pod) {
			return nil, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
				Err: errors.New("a line of the answer is not pod/<name> (the line is not shown)")}
		}
		pods = append(pods, pod)
	}
	kept, _ := PodsOf(kind, name, pods) // kind and name passed above
	return kept, res, nil
}
