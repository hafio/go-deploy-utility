package kube

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// TopRow is one container's row of `top pod --containers`, the strings as kubectl
// printed them (such as "12m" and "34Mi"); nothing is converted.
type TopRow struct {
	Pod, Container, CPU, Memory string
}

// Top reads the CPU and memory of the containers of pods in ns: `top pod -n <ns>
// --containers --no-headers`, one call for the namespace (kubectl's top pod takes one
// pod name or none, so the names are not on the argv). The rows are read from the
// answer, in the order printed: each line is split on white space, a line with fewer than
// four fields is skipped, the first four are the pod, container, CPU and memory, and a
// row of a pod that was not asked for is dropped. A named pod with no row has no sample
// yet.
//
// ns is a DNS label, and there is at least one pod name, each a DNS subdomain; each is
// refused before anything runs with the value never shown. "Metrics API not available" on
// the kept stderr is runner.ErrUnsupported, a refused read is runner.ErrRefused, and any
// other failure is the plain one.
func (c *Client) Top(ctx context.Context, ns string, pods ...string) ([]TopRow, runner.Result, error) {
	op := c.op("top pod")
	if err := checkNamespace(op, ns); err != nil {
		return nil, notRun(), err
	}
	if len(pods) == 0 {
		return nil, notRun(), notStarted(op, errors.New("no pod name; give at least one"))
	}
	for _, p := range pods {
		if err := checkObjectName(op, p); err != nil {
			return nil, notRun(), err
		}
	}
	noMetrics := clientcore.Rule{Kind: runner.ErrUnsupported, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "Metrics API not available")
	}}
	args := []string{"top", "pod", "-n", ns, "--containers", "--no-headers"}
	out, res, err := c.core.Answer(ctx, op, command(args, nil, noMetrics))
	if err != nil {
		return nil, res, err
	}
	var rows []TopRow
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || !slices.Contains(pods, f[0]) {
			continue
		}
		rows = append(rows, TopRow{Pod: f[0], Container: f[1], CPU: f[2], Memory: f[3]})
	}
	return rows, res, nil
}
