package envblock

import (
	"slices"

	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// keyExtraHosts is the top-level key of the host entries.
const keyExtraHosts = "extraHosts"

// The values a probe holds the other half of an entry to: workload.ExtraHost.Check reports the
// first problem of an entry only, so each part is checked in an entry whose other part is known
// to pass, and the problem is renamed to the key of the part.
const (
	probeIP   = "10.0.0.1"
	probeName = "h"
)

// extraHosts holds the entries of the extraHosts list to the rules of workload.ExtraHost for
// the sink, every problem of every entry, and returns the entries as the Spec's list. The
// address, the missing names and each name are checked one at a time through
// workload.ExtraHost.Check, so the grammar stays in workload; the one rule of this function is
// the one Spec.Check holds across the list, that a host name is listed once, reported at the
// later entry. On Kubernetes an entry whose ip is workload.HostGateway has no form: its ip is
// not reported and the entry is left out of the result, while its names are still checked and
// still count for the once-only rule. KubernetesEnv.Unwritten returns those entries as problems,
// for a tool's validate to report as errors; here they go without a word. The result is nil
// when no entry is kept.
func (p *probs) extraHosts(sink workload.Sink, in []ExtraHost) []workload.ExtraHost {
	var out []workload.ExtraHost
	seen := map[string]string{}
	for i, h := range in {
		at := index(keyExtraHosts, i)
		gateway := sink == workload.SinkKubernetes && h.IP == workload.HostGateway
		if !gateway {
			p.add(at+".ip", workload.ExtraHost{IP: h.IP, Hostnames: []string{probeName}}.Check(sink))
		}
		if len(h.Hostnames) == 0 {
			p.add(at+".hostnames", workload.ExtraHost{IP: probeIP}.Check(sink))
		}
		for j, n := range h.Hostnames {
			nameAt := index(at+".hostnames", j)
			if f := (workload.ExtraHost{IP: probeIP, Hostnames: []string{n}}).Check(sink); f != nil {
				p.add(nameAt, f)
				continue
			}
			if first, dup := seen[n]; dup {
				p.value(nameAt, n, "is already listed at "+first+": a name resolves to one address, so list it "+
					"under one entry")
				continue
			}
			seen[n] = nameAt
		}
		if !gateway {
			out = append(out, workload.ExtraHost{IP: h.IP, Hostnames: slices.Clone(h.Hostnames)})
		}
	}
	return out
}
