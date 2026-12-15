package envblock

import (
	"strings"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containercli"
)

// KeyRootful is the key rootless.Decide names when it refuses a rootful podman deployment.
const KeyRootful = "podman.rootful"

// DockerEnv is the shared blocks of the docker platform, handed in by a tool. Health is nil
// when the tool has no healthCheck key. The optional keys CPU and ExtraHosts are empty where the
// tool has no such key; CPU is passed as a pointer to the value of docker.resources.cpu, and an
// empty one counts as not stated.
type DockerEnv struct {
	Image      Image
	Timezone   string
	ExtraHosts []ExtraHost
	Docker     Docker
	Network    Network
	Resources  Resources
	Health     *HealthCheck

	// CPU is docker.resources.cpu, a CPU count such as 1.5 when stated. It may be stated beside
	// Resources.CPUSet.
	CPU *string
}

// PodmanEnv is the shared blocks of the podman platform, handed in by a tool. Health is nil
// when the tool has no healthCheck key. CPU and ExtraHosts are as DockerEnv has them.
type PodmanEnv struct {
	Image      Image
	Timezone   string
	ExtraHosts []ExtraHost
	Podman     Podman
	Network    Network
	Resources  Resources
	Health     *HealthCheck

	// CPU is podman.resources.cpu, a CPU count such as 1.5 when stated. It may be stated beside
	// Resources.CPUSet.
	CPU *string
}

// Check returns every problem of the docker keys, in the order of Tree. Each client key is
// held to containercli.Config.Check and only the first refusal of the three is reported; the
// project name is required and a compose project name; the rest follow the rules of workload
// for compose. A tool fills its defaults before it calls Check and runs its own rules after.
func (e DockerEnv) Check() []Problem {
	_, ps := e.build()
	return ps
}

// Spec returns the workload.Spec of the docker keys: Name, Image, PullPolicy, RunAs, Restart,
// Root, Timezone, ExtraHosts, Ports, Network, Memory, CPU (when stated), CPUSet and, when the set
// has an enabled HealthCheck, Health. Everything else is the tool's. A set with any problem has
// no Spec: the error is the first problem of Check.
func (e DockerEnv) Spec() (workload.Spec, error) {
	spec, ps := e.build()
	return specOrError(spec, ps)
}

// Client returns the containercli.Config the three client keys write. Rootless and Env stay
// the tool's.
func (e DockerEnv) Client() containercli.Config {
	return containercli.Config{Engine: containercli.Docker, CLI: e.Docker.CLI, Compose: e.Docker.Compose,
		Context: e.Docker.Context}
}

// build reads the docker keys once into the Spec and every problem found.
func (e DockerEnv) build() (workload.Spec, []Problem) {
	var pre probs
	if err := e.Client().Check(); err != nil {
		pre.config(dockerKey, err)
	}
	const project = "docker.projectName"
	if pre.required(project, e.Docker.ProjectName) && !compose.ValidProject(e.Docker.ProjectName) {
		pre.rule(project, "is not a compose project name: use lower-case letters, digits, '_' and '-', "+
			"starting with a letter or digit (the value is not shown)")
	}
	d := e.Docker
	return engineBuild(workload.SinkCompose, e.Image, e.Timezone, pre.list, engineIn{
		prefix: "docker", name: d.Name, restart: d.Restart, pull: d.ImagePullPolicy, runAs: d.RunAs,
		root: d.ReadOnlyRoot, network: e.Network, resources: e.Resources, cpu: e.CPU, health: e.Health,
		extraHosts: e.ExtraHosts,
	})
}

// dockerKey maps the field a clientcore.ConfigError of containercli.Config.Check names to its key.
func dockerKey(field string) string {
	switch field {
	case "CLI":
		return "docker.cli"
	case "Compose":
		return "docker.compose"
	}
	return "docker.context"
}

// Check returns every problem of the podman keys, in the order of Tree, by the rules of
// workload for quadlet. The one client key is podman.cli, held to containercli.Config.Check;
// rootful is a plain bool the tool passes to rootless.Decide under KeyRootful.
func (e PodmanEnv) Check() []Problem {
	_, ps := e.build()
	return ps
}

// Spec returns the workload.Spec of the podman keys, as DockerEnv.Spec does for docker.
func (e PodmanEnv) Spec() (workload.Spec, error) {
	spec, ps := e.build()
	return specOrError(spec, ps)
}

// Client returns the containercli.Config the podman.cli key writes, as a Podman engine config.
// Rootless and Env stay the tool's; a tool builds podman.Config with the same CLI.
func (e PodmanEnv) Client() containercli.Config {
	return containercli.Config{Engine: containercli.Podman, CLI: e.Podman.CLI}
}

// build reads the podman keys once into the Spec and every problem found.
func (e PodmanEnv) build() (workload.Spec, []Problem) {
	var pre probs
	if err := e.Client().Check(); err != nil {
		pre.config(func(string) string { return "podman.cli" }, err)
	}
	p := e.Podman
	return engineBuild(workload.SinkQuadlet, e.Image, e.Timezone, pre.list, engineIn{
		prefix: "podman", name: p.Name, restart: p.Restart, pull: p.ImagePullPolicy, runAs: p.RunAs,
		root: p.ReadOnlyRoot, network: e.Network, resources: e.Resources, cpu: e.CPU, health: e.Health,
		extraHosts: e.ExtraHosts,
	})
}

// specOrError returns the Spec, or the first problem and an empty Spec.
func specOrError(spec workload.Spec, ps []Problem) (workload.Spec, error) {
	if len(ps) > 0 {
		return workload.Spec{}, ps[0]
	}
	return spec, nil
}

// engineIn is what docker and podman share below their own client and project keys.
type engineIn struct {
	prefix                     string
	name, restart, pull, runAs string
	root                       *bool
	network                    Network
	resources                  Resources
	cpu                        *string
	health                     *HealthCheck
	extraHosts                 []ExtraHost
}

// engineBuild reads the keys docker and podman share, once, into a Spec and the problems found,
// in the order of Tree: the image, the time zone, the extra hosts, pre (the keys only one
// platform has, which come first in its node), then the node's own keys, the network, the
// resources and the health check.
func engineBuild(sink workload.Sink, img Image, tz string, pre []Problem, in engineIn) (workload.Spec, []Problem) {
	var ps probs
	image, ips := img.build("image")
	ps.list = append(ps.list, ips...)
	ps.when("timezone", tz, workload.ValidTimezone)
	hosts := ps.extraHosts(sink, in.extraHosts)
	ps.list = append(ps.list, pre...)

	p := in.prefix
	if ps.required(p+".name", in.name) {
		ps.add(p+".name", workload.CheckName(in.name))
	}
	ps.add(p+".restart", workload.ValidRestart(sink, in.restart))
	ps.add(p+".imagePullPolicy", workload.ValidPullPolicy(sink, in.pull))
	runAs, f := parseRunAs(in.runAs)
	ps.add(p+".runAs", f)
	root := workload.RootUnset
	if in.root == nil {
		ps.rule(p+".readOnlyRoot", "is not stated: write true or false; a tool that has a default fills it "+
			"in before this check")
	} else {
		root = rootFS(*in.root)
	}

	ps.add(p+".network.mode", workload.ValidNetwork(sink, in.network.Mode))
	if m := in.network.Mode; len(in.network.Ports) > 0 && (m == "host" || m == "none") {
		ps.rule(p+".network.ports", "is set while %s.network.mode is %s, a network that publishes no port: remove "+
			"network.ports or choose another network.mode", p, m)
	}
	var ports []workload.Port
	for i, s := range in.network.Ports {
		port, f := workload.ParsePort(s)
		ps.add(index(p+".network.ports", i), f)
		ports = append(ports, port)
	}
	ps.when(p+".resources.memory", in.resources.Memory, func(s string) *workload.FieldError {
		return workload.ValidMemory(sink, s)
	})
	cpu := ""
	if in.cpu != nil {
		cpu = *in.cpu
		ps.when(p+".resources.cpu", cpu, func(s string) *workload.FieldError { return workload.ValidCPU(sink, s) })
	}
	ps.when(p+".resources.cpuset", in.resources.CPUSet, workload.ValidCPUSet)

	var health *workload.Health
	if in.health != nil {
		var hp []Problem
		health, hp = in.health.build(p+".healthCheck", sink)
		ps.list = append(ps.list, hp...)
	}
	return workload.Spec{
		Name: in.name, Image: image, PullPolicy: in.pull, RunAs: runAs, Restart: in.restart, Root: root,
		Timezone: tz, ExtraHosts: hosts, Ports: ports, Network: in.network.Mode, Memory: in.resources.Memory,
		CPU: cpu, CPUSet: in.resources.CPUSet, Health: health,
	}, ps.list
}

// parseRunAs reads a runAs key: the empty string and the word default state no user.
func parseRunAs(s string) (workload.RunAs, *workload.FieldError) {
	if s == "default" {
		s = ""
	}
	return workload.ParseRunAs(s)
}

// rootFS maps readOnlyRoot to the Spec's word for it.
func rootFS(readOnly bool) workload.RootFS {
	if readOnly {
		return workload.RootReadOnly
	}
	return workload.RootWritable
}

// build reads the healthCheck node once. It returns the probe when the node is enabled and
// the problems found. A stated time is held to workload.ParseSeconds even when the node is
// not enabled; an enabled node needs cmd, interval and timeout, and the probe it builds must
// pass workload.Health.Check for the sink, which also holds the retries to 1 or more.
func (h HealthCheck) build(key string, sink workload.Sink) (*workload.Health, []Problem) {
	var ps probs
	if h.Enabled && len(h.Cmd) == 0 {
		ps.rule(key+".cmd", "is empty while enabled is true: write the probe as a list of arguments, "+
			"one per entry")
	}
	var secs [3]int64
	for i, t := range [3]struct {
		name, text string
		required   bool
	}{
		{"interval", h.Interval, h.Enabled}, {"timeout", h.Timeout, h.Enabled}, {"startPeriod", h.StartPeriod, false},
	} {
		if t.text == "" {
			if t.required {
				ps.rule(key+"."+t.name, "is empty while enabled is true: write a time such as 30s")
			}
			continue
		}
		n, f := workload.ParseSeconds(t.text)
		ps.add(key+"."+t.name, f)
		secs[i] = n
	}
	if !h.Enabled {
		return nil, ps.list
	}
	health := workload.Health{
		Test: h.Cmd, Interval: time.Duration(secs[0]) * time.Second, Timeout: time.Duration(secs[1]) * time.Second,
		StartPeriod: time.Duration(secs[2]) * time.Second, Retries: h.Retries,
	}
	if len(ps.list) == 0 {
		if f := health.Check(sink); f != nil {
			ps.add(healthKey(key, f.Field), f)
		}
	}
	return &health, ps.list
}

// healthKey maps a field workload.Health.Check names (health.test[1], health.start-period) to
// its key under the healthCheck node.
func healthKey(node, field string) string {
	_, member, _ := strings.Cut(field, ".")
	switch {
	case strings.HasPrefix(member, "test"):
		member = "cmd" + strings.TrimPrefix(member, "test")
	case member == "start-period":
		member = "startPeriod"
	}
	return node + "." + member
}
