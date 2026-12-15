package envblock

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containercli"
)

// engineRows are the refusals docker and podman share. {p} stands for the platform key.
func engineRows() []struct {
	name   string
	mutate func(*eng)
	key    string
	text   string
	hidden string
} {
	return []struct {
		name   string
		mutate func(*eng)
		key    string
		text   string
		hidden string
	}{
		{"image registry", func(e *eng) { e.Image.Registry = "bad host" }, "image.registry", "the registry must be", "bad host"},
		{"image tag", func(e *eng) { e.Image.Tag = "" }, "image.tag", "needs a tag or a sha256 digest", ""},
		{"image credentials", func(e *eng) { e.Image.User, e.Image.UserEnv = "u", "V" }, "image.user", "are both set", ""},
		{"timezone", func(e *eng) { e.Timezone = "Mars Base" }, "timezone", "must be an IANA time zone name", "Mars"},
		{"name empty", func(e *eng) { e.Name = "" }, "{p}.name", "is empty", ""},
		{"name", func(e *eng) { e.Name = "Bad_Name" }, "{p}.name", "must be a DNS label", "Bad_Name"},
		{"restart", func(e *eng) { e.Restart = "sometimes" }, "{p}.restart", "restart word (the value is not shown)", "sometimes"},
		{"pull policy", func(e *eng) { e.Pull = "sometimes" }, "{p}.imagePullPolicy", "pull policy (the value is not shown)",
			"sometimes"},
		{"runAs name", func(e *eng) { e.RunAs = "rootuser" }, "{p}.runAs", "must be numeric uid:gid", "rootuser"},
		{"runAs bare uid", func(e *eng) { e.RunAs = "1000" }, "{p}.runAs", "must be numeric uid:gid", ""},
		{"runAs range", func(e *eng) { e.RunAs = "1:2147483648" }, "{p}.runAs", `"2147483648": is above 2147483647`, ""},
		{"readOnlyRoot unset", func(e *eng) { e.Root = nil }, "{p}.readOnlyRoot", "is not stated: write true or false", ""},
		{"network mode", func(e *eng) { e.Network.Mode = "weird" }, "{p}.network.mode", "network word (the value is not shown)",
			"weird"},
		{"port", func(e *eng) { e.Network.Ports = []string{"8080:8080", "xyz"} }, "{p}.network.ports[1]",
			"a port is a decimal number", "xyz"},
		{"port range", func(e *eng) { e.Network.Ports = []string{"70000:80"} }, "{p}.network.ports[0]",
			`"70000": is outside 1 to 65535`, ""},
		{"ports with host", func(e *eng) { e.Network.Mode = "host" }, "{p}.network.ports",
			"is set while {p}.network.mode is host, a network that publishes no port: remove network.ports " +
				"or choose another network.mode", ""},
		{"ports with none", func(e *eng) { e.Network.Mode = "none" }, "{p}.network.ports",
			"is set while {p}.network.mode is none, a network that publishes no port: remove network.ports " +
				"or choose another network.mode", ""},
		{"memory", func(e *eng) { e.Resources.Memory = "lots" }, "{p}.resources.memory",
			"must be a number with an optional unit", "lots"},
		{"memory without a unit", func(e *eng) { e.Resources.Memory = "6898" }, "{p}.resources.memory",
			"has no unit: write b, k, m or g", ""},
		{"cpu zero", func(e *eng) { e.CPU = ptr("0") }, "{p}.resources.cpu", "is zero", ""},
		{"cpu grammar", func(e *eng) { e.CPU = ptr("lots") }, "{p}.resources.cpu", "must be a number of CPUs", "lots"},
		{"cpu leading zero", func(e *eng) { e.CPU = ptr("010") }, "{p}.resources.cpu", "must be a number of CPUs", ""},
		{"cpu kubernetes quantity", func(e *eng) { e.CPU = ptr("500m") }, "{p}.resources.cpu", "must be a number of CPUs", ""},
		{"cpuset", func(e *eng) { e.Resources.CPUSet = "x" }, "{p}.resources.cpuset", "must be a list of CPU numbers", ""},
		{"extra host ip", func(e *eng) { e.Hosts[0].IP = "nope" }, "extraHosts[0].ip", "is not an IPv4 or IPv6 address", "nope"},
		{"extra host ip empty", func(e *eng) { e.Hosts[1].IP = "" }, "extraHosts[1].ip", "is empty", ""},
		{"extra host ip zone", func(e *eng) { e.Hosts[0].IP = "fe80::1%eth0" }, "extraHosts[0].ip", "carries a zone", "fe80"},
		{"extra host no names", func(e *eng) { e.Hosts[1].Hostnames = nil }, "extraHosts[1].hostnames", "is empty", ""},
		{"extra host name", func(e *eng) { e.Hosts[0].Hostnames[1] = "Bad_Name" }, "extraHosts[0].hostnames[1]",
			"must be a DNS-1123 host name", "Bad_Name"},
		{"extra host name repeated in an entry", func(e *eng) { e.Hosts[0].Hostnames[1] = "mq1.internal" },
			"extraHosts[0].hostnames[1]", `"mq1.internal": is already listed at extraHosts[0].hostnames[0]`, ""},
		{"extra host name repeated in a later entry", func(e *eng) { e.Hosts[1].Hostnames[0] = "mq2.internal" },
			"extraHosts[1].hostnames[0]", `"mq2.internal": is already listed at extraHosts[0].hostnames[1]`, ""},
		{"health interval unparsed while disabled", func(e *eng) {
			e.Health.Enabled, e.Health.Interval = false, "soon"
		}, "{p}.healthCheck.interval", "is not a duration", "soon"},
		{"health start period fraction while disabled", func(e *eng) {
			e.Health.Enabled, e.Health.StartPeriod = false, "1.5s"
		}, "{p}.healthCheck.startPeriod", "must be a whole number of seconds", ""},
		{"health no cmd", func(e *eng) { e.Health.Cmd = nil }, "{p}.healthCheck.cmd", "is empty while enabled is true", ""},
		{"health no interval", func(e *eng) { e.Health.Interval = "" }, "{p}.healthCheck.interval",
			"is empty while enabled is true", ""},
		{"health no timeout", func(e *eng) { e.Health.Timeout = "" }, "{p}.healthCheck.timeout",
			"is empty while enabled is true", ""},
		{"health empty token", func(e *eng) { e.Health.Cmd = []string{"ok", ""} }, "{p}.healthCheck.cmd[1]",
			"is empty: every token", ""},
		{"health control character", func(e *eng) { e.Health.Cmd = []string{"a\x01b"} }, "{p}.healthCheck.cmd[0]",
			"holds invalid UTF-8, a control character", ""},
		{"health zero interval", func(e *eng) { e.Health.Interval = "0s" }, "{p}.healthCheck.interval",
			"must be above 0 seconds", ""},
		{"health negative timeout", func(e *eng) { e.Health.Timeout = "-5s" }, "{p}.healthCheck.timeout",
			"must be above 0 seconds", ""},
		{"health negative start period", func(e *eng) { e.Health.StartPeriod = "-1s" }, "{p}.healthCheck.startPeriod",
			"must be 0 seconds or more", ""},
		{"health no retries", func(e *eng) { e.Health.Retries = 0 }, "{p}.healthCheck.retries",
			`"0": must be 1 or more`, ""},
	}
}

// TestDockerAndPodmanCheck: a good set has no problem on either platform, each row of the table
// gives exactly one problem on the key it names with the platform's word, and Spec returns that
// problem as its error.
func TestDockerAndPodmanCheck(t *testing.T) {
	for _, plat := range []string{"docker", "podman"} {
		check := func(e eng) ([]Problem, error) {
			if plat == "docker" {
				_, err := e.docker().Spec()
				return e.docker().Check(), err
			}
			_, err := e.podman().Spec()
			return e.podman().Check(), err
		}
		if ps, err := check(goodEng()); len(ps) != 0 || err != nil {
			t.Errorf("%s: a good set gave %v, %v", plat, ps, err)
		}
		for _, tc := range engineRows() {
			t.Run(plat+"/"+tc.name, func(t *testing.T) {
				e := goodEng()
				tc.mutate(&e)
				ps, err := check(e)
				key := strings.ReplaceAll(tc.key, "{p}", plat)
				wantOne(t, ps, key, strings.ReplaceAll(tc.text, "{p}", plat), tc.hidden)
				if len(ps) == 1 && (err == nil || err.Error() != ps[0].Error()) {
					t.Errorf("Spec error = %v, want the problem %v", err, ps[0])
				}
			})
		}
	}
}

// TestEngineWordsFollowTheSink: compose and quadlet take different words, so the same value is
// refused on one platform and not the other, and each message names its own sink.
func TestEngineWordsFollowTheSink(t *testing.T) {
	e := goodEng()
	e.Restart, e.Network.Mode = "unless-stopped", "bridge"
	if ps := e.docker().Check(); len(ps) != 0 {
		t.Errorf("docker: %v", ps)
	}
	wantOne(t, e.podman().Check(), "podman.restart", "is not a quadlet restart word", "unless-stopped")
	e = goodEng()
	e.Network.Mode = "pasta"
	wantOne(t, e.docker().Check(), "docker.network.mode", "is not a compose network word", "pasta")
	if ps := e.podman().Check(); len(ps) != 0 {
		t.Errorf("podman: %v", ps)
	}
	e = goodEng()
	e.Health.Cmd = []string{"has space"}
	if ps := e.docker().Check(); len(ps) != 0 {
		t.Errorf("docker: %v", ps)
	}
	wantOne(t, e.podman().Check(), "podman.healthCheck.cmd[0]", "holds whitespace or a shell character", "has space")
}

// TestPortsAreRefusedOnlyWithHostOrNone: host and none publish no port, so a stated port list is
// refused there on both platforms; an empty list is fine under them, and every other mode keeps its
// ports. The refusal names both keys and the mode, and the ports themselves are not shown.
func TestPortsAreRefusedOnlyWithHostOrNone(t *testing.T) {
	for _, mode := range []string{"host", "none"} {
		e := goodEng()
		e.Network = Network{Mode: mode, Ports: []string{"8080:8080"}}
		wantOne(t, e.docker().Check(), "docker.network.ports", "docker.network.mode is "+mode, "8080")
		wantOne(t, e.podman().Check(), "podman.network.ports", "podman.network.mode is "+mode, "8080")
		if _, err := e.docker().Spec(); err == nil {
			t.Errorf("%s: Spec of a refused set returned no error", mode)
		}
		e.Network.Ports = nil
		if ps := e.docker().Check(); len(ps) != 0 {
			t.Errorf("docker %s without ports: %v", mode, ps)
		}
		if ps := e.podman().Check(); len(ps) != 0 {
			t.Errorf("podman %s without ports: %v", mode, ps)
		}
	}
	for _, mode := range []string{"", "bridge"} {
		e := goodEng()
		e.Network.Mode = mode
		if ps := e.docker().Check(); len(ps) != 0 {
			t.Errorf("docker mode %q with ports: %v", mode, ps)
		}
	}
	e := goodEng()
	e.Network = Network{Mode: "pasta", Ports: []string{"8080:8080"}}
	if ps := e.podman().Check(); len(ps) != 0 {
		t.Errorf("podman pasta with ports: %v", ps)
	}
}

// TestRunAsDefaultStatesNothing: the empty string and the word default state no user, any other
// good value is stated.
func TestRunAsDefaultStatesNothing(t *testing.T) {
	for runAs, want := range map[string]string{"": "", "default": "", "0:0": "0:0", "1000:2000": "1000:2000"} {
		e := goodEng()
		e.RunAs = runAs
		for name, build := range map[string]func() (workload.Spec, error){"docker": e.docker().Spec, "podman": e.podman().Spec} {
			spec, err := build()
			if err != nil || spec.RunAs.String() != want || spec.RunAs.Stated() != (want != "") {
				t.Errorf("%s runAs %q: RunAs = %q (stated %v), %v; want %q", name, runAs, spec.RunAs, spec.RunAs.Stated(), err, want)
			}
		}
	}
}

// TestDockerCheckClientAndProject: each client key is refused with the rule of containercli, only
// the first refusal of the three is reported, and the project name is required and a compose
// project name that allows '_'.
func TestDockerCheckClientAndProject(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Docker)
		key    string
		text   string
		hidden string
	}{
		{"cli", func(d *Docker) { d.CLI = "sudo" }, "docker.cli", "is a privilege-escalation wrapper", ""},
		{"cli relative", func(d *Docker) { d.CLI = "bin/docker" }, "docker.cli", "is a relative path", "bin/docker"},
		{"compose", func(d *Docker) { d.Compose = "swarm" }, "docker.compose", "must be empty, plugin or standalone", ""},
		{"context flag", func(d *Docker) { d.Context = "-secretctx" }, "docker.context", "starts with '-'", "secretctx"},
		{"context control", func(d *Docker) { d.Context = "a\x01b" }, "docker.context", "contains a control character", ""},
		{"standalone context", func(d *Docker) { d.Compose = "standalone" }, "docker.context",
			"cannot be used with standalone compose", ""},
		{"first refusal only", func(d *Docker) { d.CLI, d.Compose, d.Context = "-x", "y", "-z" }, "docker.cli", "starts with '-'", ""},
		{"project empty", func(d *Docker) { d.ProjectName = "" }, "docker.projectName", "is empty", ""},
		{"project upper case", func(d *Docker) { d.ProjectName = "AppStack" }, "docker.projectName",
			"is not a compose project name", "AppStack"},
		{"project leading dash", func(d *Docker) { d.ProjectName = "-app" }, "docker.projectName", "is not a compose project name", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := goodDocker()
			tc.mutate(&e.Docker)
			wantOne(t, e.Check(), tc.key, tc.text, tc.hidden)
		})
	}
	for _, project := range []string{"app", "app_stack", "a-b_c9"} {
		e := goodDocker()
		e.Docker.ProjectName = project
		if ps := e.Check(); len(ps) != 0 {
			t.Errorf("project %q: %v", project, ps)
		}
	}
	e := goodDocker()
	e.Docker.CLI, e.Docker.Compose, e.Docker.Context = "", "", ""
	if ps := e.Check(); len(ps) != 0 {
		t.Errorf("empty client keys: %v", ps)
	}
}

// TestDockerClient: the three client keys are written as given, as a Docker engine config.
func TestDockerClient(t *testing.T) {
	want := containercli.Config{Engine: containercli.Docker, CLI: "docker", Compose: "plugin", Context: "remote"}
	if got := goodDocker().Client(); got.Engine != want.Engine || got.CLI != want.CLI || got.Compose != want.Compose ||
		got.Context != want.Context || got.Rootless || got.Env != nil {
		t.Errorf("Client() = %+v, want %+v", got, want)
	}
}

// TestPodmanClient: podman.cli is written as given, as a Podman engine config, and is held to
// the client's program rule under its own key.
func TestPodmanClient(t *testing.T) {
	if got := goodPodman().Client(); got.Engine != containercli.Podman || got.CLI != "podman" ||
		got.Compose != "" || got.Context != "" || got.Rootless || got.Env != nil {
		t.Errorf("Client() = %+v, want a Podman config with CLI podman", got)
	}
	for _, tc := range []struct{ cli, text, hidden string }{
		{"sudo", "is a privilege-escalation wrapper", ""},
		{"-podman", "starts with '-'", "-podman"},
		{"bin/podman", "is a relative path", "bin/podman"},
	} {
		e := goodPodman()
		e.Podman.CLI = tc.cli
		wantOne(t, e.Check(), "podman.cli", tc.text, tc.hidden)
	}
	for _, cli := range []string{"", "podman", "/opt/podman/bin/podman"} {
		e := goodPodman()
		e.Podman.CLI = cli
		if ps := e.Check(); len(ps) != 0 {
			t.Errorf("podman.cli %q: %v", cli, ps)
		}
	}
}

// TestDockerSpec: every field the plan lists, from a good set; the health check only when it is
// enabled; a digest in the tag; a false readOnlyRoot.
func TestDockerSpec(t *testing.T) {
	spec, err := goodDocker().Spec()
	if err != nil {
		t.Fatal(err)
	}
	if spec.Name != "app" || spec.Image != (workload.Image{Registry: "ghcr.io", Repository: "team/app", Tag: "1.0.0"}) ||
		spec.PullPolicy != "missing" || spec.RunAs.String() != "1000:1000" || spec.Restart != "always" ||
		spec.Root != workload.RootReadOnly || spec.Timezone != "Europe/Paris" || spec.Network != "bridge" ||
		spec.Memory != "512m" || spec.CPU != "1.5" || spec.CPUSet != "0-1" || !reflect.DeepEqual(spec.ExtraHosts, specHosts()) {
		t.Errorf("Spec = %+v", spec)
	}
	if len(spec.Ports) != 2 || spec.Ports[0].String() != "8080:8080" || spec.Ports[1].String() != "127.0.0.1:9090:9090/tcp" {
		t.Errorf("Ports = %v", spec.Ports)
	}
	h := spec.Health
	if h == nil || len(h.Test) != 2 || h.Interval != 30*time.Second || h.Timeout != 5*time.Second ||
		h.StartPeriod != 10*time.Second || h.Retries != 3 {
		t.Errorf("Health = %+v", h)
	}

	e := goodEng()
	e.Health.Enabled = false
	e.Root = ptr(false)
	e.Image.Tag = digest
	for name, build := range map[string]func() (workload.Spec, error){"docker": e.docker().Spec, "podman": e.podman().Spec} {
		spec, err := build()
		if err != nil || spec.Health != nil || spec.Root != workload.RootWritable || spec.Image.Digest != digest {
			t.Errorf("%s: Spec = %+v, %v", name, spec, err)
		}
	}
	e.Health = nil
	if spec, err := e.docker().Spec(); err != nil || spec.Health != nil {
		t.Errorf("no health key: %+v, %v", spec, err)
	}
}

// TestCPUAndExtraHostsAreOptional: a nil or empty cpu states none, cpu and cpuset may both be
// stated, no extra hosts gives no list, and the Spec's list is a copy of the tool's.
func TestCPUAndExtraHostsAreOptional(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*eng)
		cpu    string
		hosts  int
	}{
		{"nil cpu", func(e *eng) { e.CPU = nil }, "", 2},
		{"empty cpu", func(e *eng) { e.CPU = ptr("") }, "", 2},
		{"fraction", func(e *eng) { e.CPU = ptr("0.25") }, "0.25", 2},
		{"no hosts", func(e *eng) { e.Hosts = nil }, "1.5", 0},
		{"empty list", func(e *eng) { e.Hosts = []ExtraHost{} }, "1.5", 0},
	} {
		e := goodEng()
		tc.mutate(&e)
		for name, build := range map[string]func() (workload.Spec, error){"docker": e.docker().Spec, "podman": e.podman().Spec} {
			spec, err := build()
			if err != nil || spec.CPU != tc.cpu || len(spec.ExtraHosts) != tc.hosts || spec.CPUSet != "0-1" {
				t.Errorf("%s %s: CPU = %q, %d hosts, CPUSet %q, %v", name, tc.name, spec.CPU, len(spec.ExtraHosts),
					spec.CPUSet, err)
			}
		}
	}
	e := goodEng()
	spec, err := e.docker().Spec()
	e.Hosts[0].Hostnames[0] = "changed.internal"
	if err != nil || spec.ExtraHosts[0].Hostnames[0] != "mq1.internal" {
		t.Errorf("the Spec's host names follow the tool's list: %v, %v", spec.ExtraHosts, err)
	}
}

// TestSpecOfABadSetIsTheFirstProblem: a set with problems has no Spec, and the error is the
// first problem of Check as a Problem.
func TestSpecOfABadSetIsTheFirstProblem(t *testing.T) {
	e := goodEng()
	e.Name, e.Restart = "", "sometimes"
	spec, err := e.docker().Spec()
	var p Problem
	if !errors.As(err, &p) || p.Key != "docker.name" || spec.Name != "" || spec.Image != (workload.Image{}) {
		t.Errorf("Spec = %+v, %v", spec, err)
	}
	_, err = e.podman().Spec()
	if !errors.As(err, &p) || p.Key != "podman.name" {
		t.Errorf("podman Spec error = %v", err)
	}
}

// TestEngineCheckOrder: with every key wrong, the problems come in the order of Tree.
func TestEngineCheckOrder(t *testing.T) {
	bad := func(e *eng) {
		e.Image = Image{ImageRef: ImageRef{Registry: "bad host"}, User: "u", UserEnv: "V", PassEnv: "$X"}
		e.Timezone, e.Name, e.Restart, e.Pull, e.RunAs, e.Root = "Mars Base", "", "no way", "no way", "root", nil
		e.Network = Network{Mode: "weird", Ports: []string{"xyz", "70000:1"}}
		e.Resources, e.CPU = Resources{Memory: "lots", CPUSet: "x"}, ptr("0")
		e.Health = &HealthCheck{Enabled: true, StartPeriod: "soon"}
		e.Hosts = []ExtraHost{{IP: "x"}, {IP: "10.0.0.5", Hostnames: []string{"mq.internal", "Bad", "mq.internal"}}}
	}
	e := goodEng()
	bad(&e)
	d := e.docker()
	d.Docker.CLI, d.Docker.ProjectName = "sudo", ""
	want := []string{
		"image.registry", "image.user", "image.passEnv", "timezone", "extraHosts[0].ip", "extraHosts[0].hostnames",
		"extraHosts[1].hostnames[1]", "extraHosts[1].hostnames[2]", "docker.cli", "docker.projectName", "docker.name",
		"docker.restart", "docker.imagePullPolicy", "docker.runAs", "docker.readOnlyRoot", "docker.network.mode",
		"docker.network.ports[0]", "docker.network.ports[1]", "docker.resources.memory", "docker.resources.cpu",
		"docker.resources.cpuset",
		"docker.healthCheck.cmd", "docker.healthCheck.interval", "docker.healthCheck.timeout",
		"docker.healthCheck.startPeriod",
	}
	got := d.Check()
	if strings.Join(keysOf(got), " ") != strings.Join(want, " ") {
		t.Errorf("docker keys =\n%v\nwant\n%v", keysOf(got), want)
	}
	wantTreeOrder(t, got)
	got = e.podman().Check()
	for i := range want {
		want[i] = strings.Replace(want[i], "docker.", "podman.", 1)
	}
	want = append(want[:8], want[10:]...)
	if strings.Join(keysOf(got), " ") != strings.Join(want, " ") {
		t.Errorf("podman keys =\n%v\nwant\n%v", keysOf(got), want)
	}
	wantTreeOrder(t, got)
}
