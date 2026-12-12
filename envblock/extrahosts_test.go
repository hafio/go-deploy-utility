package envblock

import (
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// TestExtraHostsReportEveryProblem: unlike workload.ExtraHost.Check, which stops at the first
// problem of an entry, every set reports each wrong address, each entry with no names, each
// refused name and each repeated name, on the key of the entry in the file, in the order of the
// entries; Spec then returns the first of them and no list.
func TestExtraHostsReportEveryProblem(t *testing.T) {
	hosts := func() []ExtraHost {
		return []ExtraHost{
			{IP: "nope"},
			{IP: "10.0.0.5", Hostnames: []string{"Bad", "a.internal", "a.internal"}},
			{IP: "", Hostnames: []string{"a.internal", "-x"}},
		}
	}
	want := []string{
		"extraHosts[0].ip", "extraHosts[0].hostnames", "extraHosts[1].hostnames[0]", "extraHosts[1].hostnames[2]",
		"extraHosts[2].ip", "extraHosts[2].hostnames[0]", "extraHosts[2].hostnames[1]",
	}
	for name, run := range map[string]func() ([]Problem, workload.Spec, error){
		"docker": func() ([]Problem, workload.Spec, error) {
			e := goodDocker()
			e.ExtraHosts = hosts()
			spec, err := e.Spec()
			return e.Check(), spec, err
		},
		"podman": func() ([]Problem, workload.Spec, error) {
			e := goodPodman()
			e.ExtraHosts = hosts()
			spec, err := e.Spec()
			return e.Check(), spec, err
		},
		"kubernetes": func() ([]Problem, workload.Spec, error) {
			e := goodKube()
			e.ExtraHosts = hosts()
			spec, err := e.Spec()
			return e.Check(), spec, err
		},
	} {
		ps, spec, err := run()
		if got := keysOf(ps); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: keys =\n%v\nwant\n%v", name, got, want)
			continue
		}
		wantTreeOrder(t, ps)
		for _, p := range ps {
			if !strings.HasPrefix(p.Error(), p.Key+" ") && !strings.HasPrefix(p.Error(), p.Key+":") {
				t.Errorf("%s: text %q does not start with its key %q", name, p.Error(), p.Key)
			}
		}
		if got := ps[3].Error(); !strings.Contains(got, `"a.internal": is already listed at extraHosts[1].hostnames[1]`) {
			t.Errorf("%s: the repeated name is reported as %q", name, got)
		}
		if got := ps[5].Error(); !strings.Contains(got, `"a.internal": is already listed at extraHosts[1].hostnames[1]`) {
			t.Errorf("%s: a name repeated across entries is reported as %q", name, got)
		}
		var first Problem
		if !errors.As(err, &first) || first.Key != want[0] || spec.ExtraHosts != nil || spec.Name != "" {
			t.Errorf("%s: Spec = %+v, %v; want no Spec and the problem on %s", name, spec, err, want[0])
		}
	}
}

// TestExtraHostsHostGatewayFollowsTheSink: the word host-gateway is an address on docker and
// podman and is kept in the Spec; a docker address that merely looks like it is not.
func TestExtraHostsHostGatewayFollowsTheSink(t *testing.T) {
	for name, build := range map[string]func() (workload.Spec, error){
		"docker": goodDocker().Spec, "podman": goodPodman().Spec,
	} {
		spec, err := build()
		if err != nil || len(spec.ExtraHosts) != 2 || spec.ExtraHosts[1].IP != workload.HostGateway {
			t.Errorf("%s: ExtraHosts = %+v, %v; want the gateway entry kept", name, spec.ExtraHosts, err)
		}
	}
	e := goodDocker()
	e.ExtraHosts = []ExtraHost{{IP: "host-gateway2", Hostnames: []string{"a.internal"}}}
	wantOne(t, e.Check(), "extraHosts[0].ip", "is not an IPv4 or IPv6 address", "host-gateway2")
}
