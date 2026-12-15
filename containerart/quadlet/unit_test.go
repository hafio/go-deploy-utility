package quadlet_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/goldentest"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// render renders u and fails the test on a refusal. It returns the file.
func render(t *testing.T, u quadlet.Unit) quadlet.File {
	t.Helper()
	f, err := u.Render()
	if err != nil {
		t.Fatalf("Render refused: %v", err)
	}
	return f
}

// text renders u and returns the unit text.
func text(t *testing.T, u quadlet.Unit) string {
	t.Helper()
	return string(render(t, u).Content)
}

// refuse renders u and fails the test unless Render refused it with the zero File and
// with no marker in the message. It returns the error. name labels the row.
func refuse(t *testing.T, name string, u quadlet.Unit) error {
	t.Helper()
	f, err := u.Render()
	if err == nil {
		t.Fatalf("%s: rendered, want a refusal:\n%s", name, f.Content)
	}
	if f.Name != "" || f.Service != "" || f.Content != nil || f.Digest != "" {
		t.Errorf("%s: a refusal returned %+v, want the zero File", name, f)
	}
	if strings.Contains(err.Error(), marker) {
		t.Errorf("%s: the error echoed the marker: %q", name, err)
	}
	return err
}

// allFields is fixtureAFull with every optional field of the unit set, so each of the 19
// positions of the [Container] key order is written.
func allFields() quadlet.Unit {
	u := fixtureAFull()
	u.Spec.PullPolicy = "newer"
	u.Spec.HostName = "connector.example.net"
	u.Spec.Memory = "1g"
	u.Spec.CPU = "1.5"
	u.Spec.CPUSet = "0-1"
	u.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}}}
	u.Spec.ShmSize = "256m"
	u.Spec.Ulimits = []workload.Ulimit{{Name: "nofile", Soft: 1024, Hard: 4096}}
	u.Extra = []quadlet.Setting{{Key: "Tmpfs", Value: "/run"}}
	return u
}

// sectionKeys returns the keys of one section in the order written.
func sectionKeys(out, section string) []string {
	var keys []string
	in := false
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "[") {
			in = l == "["+section+"]"
			continue
		}
		if in && l != "" {
			k, _, _ := strings.Cut(l, "=")
			keys = append(keys, k)
		}
	}
	return keys
}

// rep returns key n times.
func rep(key string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = key
	}
	return out
}

// errLines returns the messages of a joined error, one per line.
func errLines(err error) []string { return strings.Split(err.Error(), "\n") }

// TestRenderGolden: each of the seven fixtures renders to its file byte for byte, twice
// to the same bytes, the text ends in exactly one LF, and the file and service names are
// the container name with .container and .service.
func TestRenderGolden(t *testing.T) {
	for _, g := range goldens() {
		f := render(t, g.unit)
		got := string(f.Content)
		if err := goldentest.File(filepath.Join("testdata", g.name+".golden"), f.Content, false); err != nil {
			t.Error(err)
		}
		if again := render(t, g.unit); string(again.Content) != got || again.Digest != f.Digest {
			t.Errorf("%s: a second Render gave other bytes", g.name)
		}
		if !strings.HasSuffix(got, "\n") || strings.HasSuffix(got, "\n\n") || strings.Contains(got, "\r") {
			t.Errorf("%s: want LF line ends and exactly one final LF", g.name)
		}
		if f.Name != g.unit.Spec.Name+".container" || f.Service != g.unit.Spec.Name+".service" {
			t.Errorf("%s: Name = %q and Service = %q, want %s.container and %s.service", g.name, f.Name, f.Service,
				g.unit.Spec.Name, g.unit.Spec.Name)
		}
	}
}

// TestRenderArtifactChecks: every rendered golden states the posture lines exactly once
// in [Container], mounts its secrets at absolute targets, carries only keys the release
// table knows at its floor, no widening spelling and no host network, apart from b_host,
// which carries the one Network=host line.
func TestRenderArtifactChecks(t *testing.T) {
	for _, g := range goldens() {
		got := text(t, g.unit)
		if err := artifacttest.CheckQuadletPosture(got); err != nil {
			t.Errorf("%s: CheckQuadletPosture: %v", g.name, err)
		}
		if err := artifacttest.CheckSecretTargets(got); err != nil {
			t.Errorf("%s: CheckSecretTargets: %v", g.name, err)
		}
		if err := artifacttest.CheckQuadletKeys(got, g.floor); err != nil {
			t.Errorf("%s: CheckQuadletKeys at %s: %v", g.name, g.floor, err)
		}
		if err := artifacttest.CheckAbsent(got, artifacttest.Widening()); err != nil {
			t.Errorf("%s: Widening: %v", g.name, err)
		}
		if n := strings.Count(got, "\n"+posture.QuadletLines); n != 1 {
			t.Errorf("%s: posture.QuadletLines written %d times, want 1", g.name, n)
		}
		if !slices.Contains(sectionKeys(got, "Container"), "NoNewPrivileges") {
			t.Errorf("%s: the posture is not in [Container]", g.name)
		}
		hosts := artifacttest.HostNetwork()
		if g.name == "b_host" {
			if n := strings.Count(got, "\nNetwork=host\n"); n != 1 {
				t.Errorf("%s: want the one Network=host line, got %d", g.name, n)
			}
			hosts = slices.Delete(hosts, 1, 2)
		}
		if err := artifacttest.CheckAbsent(got, hosts); err != nil {
			t.Errorf("%s: HostNetwork: %v", g.name, err)
		}
	}
}

// TestRenderLineOrder: with every field set, the [Container] keys come in their 19
// positions, the 18 of the R4 plan and AddHost after the three PodmanArgs, [Unit] holds
// Description, Wants and After, [Service] has Restart first and then the Limit* lines,
// [Install] is last, and the sections come in order.
func TestRenderLineOrder(t *testing.T) {
	out := text(t, allFields())
	want := slices.Concat(
		[]string{"Image", "Pull", "ContainerName", "HostName"},
		rep("Label", 8),
		[]string{"User", "Group", "NoNewPrivileges", "DropCapability", "ReadOnly", "Network"},
		rep("PublishPort", 2), rep("PodmanArgs", 3), rep("AddHost", 2),
		[]string{"ShmSize", "Ulimit"},
		rep("Environment", 2), rep("Secret", 5),
		[]string{"Volume", "HealthCmd", "HealthInterval", "HealthTimeout", "HealthRetries", "HealthStartPeriod", "Tmpfs"},
	)
	if got := sectionKeys(out, "Container"); !slices.Equal(got, want) {
		t.Errorf("[Container] keys = %v, want %v", got, want)
	}
	if got, want := sectionKeys(out, "Unit"), []string{"Description", "Wants", "After"}; !slices.Equal(got, want) {
		t.Errorf("[Unit] keys = %v, want %v", got, want)
	}
	if got, want := sectionKeys(out, "Service"), []string{"Restart", "LimitNOFILE"}; !slices.Equal(got, want) {
		t.Errorf("[Service] keys = %v, want %v", got, want)
	}
	if got, want := sectionKeys(out, "Install"), []string{"WantedBy"}; !slices.Equal(got, want) {
		t.Errorf("[Install] keys = %v, want %v", got, want)
	}
	var sections []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "[") {
			sections = append(sections, l)
		}
	}
	if want := []string{"[Unit]", "[Container]", "[Service]", "[Install]"}; !slices.Equal(sections, want) {
		t.Errorf("sections = %v, want %v", sections, want)
	}
	if !strings.HasSuffix(out, "[Install]\nWantedBy=default.target\n") {
		t.Errorf("[Install] is not last:\n%s", out)
	}

	// The labels: five of identity, the tool's, then the digest.
	var labels []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "Label=") {
			labels = append(labels, l)
		}
	}
	if len(labels) != 8 || !strings.HasPrefix(labels[7], `Label="solace-connector/deploy-sha256=`) ||
		!strings.HasPrefix(labels[5], `Label="solace-connector/le-mode=`) {
		t.Errorf("labels = %q, want identity, tool labels, digest last", labels)
	}
}

// TestRenderZeroValuesWriteNothing: each optional field at its zero value, one at a time,
// removes exactly its keys; an empty Restart still writes Restart=always and an empty
// Network still writes Network=private.
func TestRenderZeroValuesWriteNothing(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*quadlet.Unit)
		gone   []string
	}{
		{"PullPolicy", func(u *quadlet.Unit) { u.Spec.PullPolicy = "" }, []string{"Pull="}},
		{"HostName", func(u *quadlet.Unit) { u.Spec.HostName = "" }, []string{"HostName="}},
		{"RunAs", func(u *quadlet.Unit) { u.Spec.RunAs = workload.RunAs{} }, []string{"User=", "Group="}},
		{"Root", func(u *quadlet.Unit) { u.Spec.Root = workload.RootWritable }, []string{"ReadOnly="}},
		{"Memory", func(u *quadlet.Unit) { u.Spec.Memory = "" }, []string{"PodmanArgs=--memory"}},
		{"CPU", func(u *quadlet.Unit) { u.Spec.CPU = "" }, []string{"PodmanArgs=--cpus="}},
		{"CPUSet", func(u *quadlet.Unit) { u.Spec.CPUSet = "" }, []string{"PodmanArgs=--cpuset"}},
		{"ExtraHosts", func(u *quadlet.Unit) { u.Spec.ExtraHosts = nil }, []string{"AddHost="}},
		{"ShmSize", func(u *quadlet.Unit) { u.Spec.ShmSize = "" }, []string{"ShmSize="}},
		{"Ulimits", func(u *quadlet.Unit) { u.Spec.Ulimits = nil }, []string{"Ulimit=", "LimitNOFILE="}},
		{"Extra", func(u *quadlet.Unit) { u.Extra = nil }, []string{"Tmpfs="}},
		{"Ports", func(u *quadlet.Unit) { u.Spec.Ports = nil }, []string{"PublishPort="}},
		{"Env and Timezone", func(u *quadlet.Unit) { u.Spec.Env, u.Spec.Timezone = nil, "" }, []string{"Environment="}},
		{"Secrets and Configs", func(u *quadlet.Unit) { u.Spec.Secrets, u.Spec.Configs = nil, nil }, []string{"Secret="}},
		{"Mounts", func(u *quadlet.Unit) { u.Spec.Mounts = nil }, []string{"Volume="}},
		{"Health", func(u *quadlet.Unit) { u.Spec.Health = nil }, []string{"HealthCmd=", "HealthInterval=", "HealthStartPeriod="}},
		{"StartPeriod", func(u *quadlet.Unit) { u.Spec.Health.StartPeriod = 0 }, []string{"HealthStartPeriod="}},
		{"Timezone", func(u *quadlet.Unit) { u.Spec.Timezone = "" }, []string{`Environment="TZ=`}},
		{"Digest", func(u *quadlet.Unit) { u.Spec.Digest = workload.DigestLabel{} }, []string{`Label="solace-connector/deploy-sha256=`}},
		{"Labels", func(u *quadlet.Unit) { u.Spec.Labels = nil }, []string{`Label="solace-connector/le-mode=`, `Label="solace-connector/role=`}},
		{"Network none", func(u *quadlet.Unit) { u.Spec.Network = "none" }, []string{"PublishPort="}},
	} {
		u := allFields()
		c.change(&u)
		out := text(t, u)
		for _, k := range c.gone {
			if strings.Contains(out, "\n"+k) {
				t.Errorf("%s: %s is written for a zero value:\n%s", c.name, k, out)
			}
		}
	}

	u := allFields()
	u.Spec.Restart, u.Spec.Network = "", ""
	out := text(t, u)
	for _, want := range []string{"\nRestart=always\n", "\nNetwork=private\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("an empty value does not write %q:\n%s", want, out)
		}
	}
}

// TestRenderNetwork: an empty network writes private; each of the six words is written as
// it is; host and none drop the ports without an error; private, bridge, pasta and
// slirp4netns keep them.
func TestRenderNetwork(t *testing.T) {
	for _, c := range []struct {
		network, written string
		ports            bool
	}{
		{"", "private", true},
		{"private", "private", true},
		{"bridge", "bridge", true},
		{"pasta", "pasta", true},
		{"slirp4netns", "slirp4netns", true},
		{"host", "host", false},
		{"none", "none", false},
	} {
		u := fixtureLeanRootful()
		u.Spec.Network = c.network
		out := text(t, u)
		if !strings.Contains(out, "\nNetwork="+c.written+"\n") {
			t.Errorf("Network %q: want Network=%s in\n%s", c.network, c.written, out)
		}
		if got := strings.Contains(out, "\nPublishPort="); got != c.ports {
			t.Errorf("Network %q: ports written = %v, want %v", c.network, got, c.ports)
		}
	}
	u := fixtureLeanRootful()
	u.Spec.Network = marker
	refuse(t, "unknown network word", u)
}

// TestRenderPostureAndReadOnly: the two posture lines are posture.QuadletLines, with
// ReadOnly=true straight after them for RootReadOnly; RootWritable writes no ReadOnly;
// RootUnset is refused and the error reaches a *workload.FieldError at root.
func TestRenderPostureAndReadOnly(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Root = workload.RootReadOnly
	if out := text(t, u); !strings.Contains(out, "\n"+posture.QuadletLines+"ReadOnly=true\n") {
		t.Errorf("want the posture lines and then ReadOnly=true in\n%s", out)
	}
	u.Spec.Root = workload.RootWritable
	out := text(t, u)
	if strings.Contains(out, "ReadOnly") || !strings.Contains(out, "\n"+posture.QuadletLines) {
		t.Errorf("a writable root writes the posture and no ReadOnly:\n%s", out)
	}
	u.Spec.Root = workload.RootUnset
	err := refuse(t, "root unset", u)
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "root" {
		t.Errorf("error = %v, want a *workload.FieldError at root", err)
	}
}

// TestRenderResources: the memory cap, the CPU count and the CPU list ride PodmanArgs in
// that order, each alone when only one is set, then ShmSize; no Memory= key is ever
// written. A CPU count that is a Kubernetes quantity is refused and nothing is written.
func TestRenderResources(t *testing.T) {
	for _, c := range []struct {
		memory, cpu, cpuset string
		want                string
	}{
		{"512m", "", "", "PodmanArgs=--memory=512m\nShmSize=64m\n"},
		{"", "1.5", "", "PodmanArgs=--cpus=1.5\nShmSize=64m\n"},
		{"", "", "0-3,5", "PodmanArgs=--cpuset-cpus=0-3,5\nShmSize=64m\n"},
		{"512m", "0.25", "0-3,5", "PodmanArgs=--memory=512m\nPodmanArgs=--cpus=0.25\nPodmanArgs=--cpuset-cpus=0-3,5\nShmSize=64m\n"},
	} {
		u := fixtureLeanRootful()
		u.Spec.Memory, u.Spec.CPU, u.Spec.CPUSet, u.Spec.ShmSize = c.memory, c.cpu, c.cpuset, "64m"
		out := text(t, u)
		if !strings.Contains(out, "\n"+c.want) {
			t.Errorf("Memory %q CPU %q CPUSet %q: want %q in\n%s", c.memory, c.cpu, c.cpuset, c.want, out)
		}
		if strings.Contains(out, "\nMemory=") {
			t.Errorf("Memory= is written:\n%s", out)
		}
	}
	for _, g := range goldens() {
		if strings.Contains(readGolden(t, g.name), "\nMemory=") {
			t.Errorf("%s: a golden holds Memory=", g.name)
		}
	}
	u := fixtureLeanRootful()
	u.Spec.Memory = marker
	refuse(t, "bad memory", u)
	u = fixtureLeanRootful()
	u.Spec.CPUSet = "0-" + marker
	refuse(t, "bad cpu list", u)
	for _, cpu := range []string{"500m", "0", "1 " + marker} {
		u = fixtureLeanRootful()
		u.Spec.CPU = cpu
		if err := refuse(t, "bad cpu count", u); !strings.Contains(err.Error(), `quadlet: unit "solace-lean": cpu: `) {
			t.Errorf("CPU %q: error = %v, want it at cpu", cpu, err)
		}
	}
}

// TestRenderExtraHosts: each host name of each entry is one AddHost=name:ip line, in the
// given order, after the CPU list and before ShmSize; IPv6 is written bare
// and host-gateway as the word; the lines are written under the host network too. A bad
// address, a host name listed twice and a port name are refused, naming the field, and
// nothing is written.
func TestRenderExtraHosts(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.CPUSet, u.Spec.ShmSize = "0-1", "64m"
	u.Spec.ExtraHosts = []workload.ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}},
		{IP: "2001:db8::10", Hostnames: []string{"mq2.internal"}},
		{IP: workload.HostGateway, Hostnames: []string{"host.containers.internal"}},
	}
	want := "\nPodmanArgs=--cpuset-cpus=0-1\nAddHost=mq1.internal:10.0.0.5\nAddHost=mq1:10.0.0.5\n" +
		"AddHost=mq2.internal:2001:db8::10\nAddHost=host.containers.internal:host-gateway\n" +
		"ShmSize=64m\n"
	if out := text(t, u); !strings.Contains(out, want) {
		t.Errorf("want %q in\n%s", want, out)
	}
	u.Spec.Network = "host"
	if out := text(t, u); strings.Count(out, "\nAddHost=") != 4 {
		t.Errorf("the host network dropped the extra hosts:\n%s", out)
	}
	for _, c := range []struct {
		name   string
		change func(*quadlet.Unit)
		field  string
	}{
		{"bad address", func(u *quadlet.Unit) {
			u.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5:" + marker, Hostnames: []string{"mq1"}}}
		}, "extraHosts[0].ip: "},
		{"host name twice", func(u *quadlet.Unit) {
			u.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.6", Hostnames: []string{"mq1"}}}
		}, `extraHosts[1].hostnames[0] "mq1": `},
		{"port name", func(u *quadlet.Unit) { u.Spec.Ports[0].Name = "management" }, "ports[0].name: has no quadlet form"},
	} {
		u := fixtureLeanRootful()
		c.change(&u)
		if err := refuse(t, c.name, u); !strings.Contains(err.Error(), c.field) {
			t.Errorf("%s: error = %v, want it to hold %q", c.name, err, c.field)
		}
	}
}

// TestRenderUlimits: equal soft and hard writes one value, -1 is -1 in Ulimit= and
// infinity in Limit*=, unequal writes soft:hard, a soft number with hard -1 writes 1024:-1
// and 1024:infinity; the 13 accepted names map to an explicit Limit* list; the given order
// is kept; nice, rtprio and rttime are refused.
func TestRenderUlimits(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Ulimits = []workload.Ulimit{
		{Name: "nofile", Soft: 1024, Hard: 1024},
		{Name: "memlock", Soft: -1, Hard: -1},
		{Name: "nproc", Soft: 1024, Hard: 4096},
		{Name: "core", Soft: 1024, Hard: -1},
		{Name: "stack", Soft: 0, Hard: 0},
	}
	out := text(t, u)
	for _, want := range []string{
		"\nUlimit=nofile=1024\nUlimit=memlock=-1\nUlimit=nproc=1024:4096\nUlimit=core=1024:-1\nUlimit=stack=0\n",
		"\nRestart=on-failure\nLimitNOFILE=1024\nLimitMEMLOCK=infinity\nLimitNPROC=1024:4096\nLimitCORE=1024:infinity\nLimitSTACK=0\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}

	names := []string{"as", "core", "cpu", "data", "fsize", "locks", "memlock", "msgqueue", "nofile", "nproc", "rss",
		"sigpending", "stack"}
	limits := []string{"LimitAS", "LimitCORE", "LimitCPU", "LimitDATA", "LimitFSIZE", "LimitLOCKS", "LimitMEMLOCK",
		"LimitMSGQUEUE", "LimitNOFILE", "LimitNPROC", "LimitRSS", "LimitSIGPENDING", "LimitSTACK"}
	refused := []string{"nice", "rtprio", "rttime"}
	for _, n := range workload.UlimitNames() {
		if !slices.Contains(names, n) && !slices.Contains(refused, n) {
			t.Errorf("the limit %s is accepted by workload but not in this test's list", n)
		}
	}
	u.Spec.Ulimits = nil
	for _, n := range names {
		u.Spec.Ulimits = append(u.Spec.Ulimits, workload.Ulimit{Name: n, Soft: 1, Hard: 1})
	}
	if got, want := sectionKeys(text(t, u), "Service"), slices.Concat([]string{"Restart"}, limits); !slices.Equal(got, want) {
		t.Errorf("[Service] keys = %v, want %v", got, want)
	}

	u.Spec.Ulimits = []workload.Ulimit{{Name: "stack", Soft: 1, Hard: 1}, {Name: "core", Soft: 2, Hard: 2}}
	out = text(t, u)
	if !strings.Contains(out, "\nUlimit=stack=1\nUlimit=core=2\n") || !strings.Contains(out, "\nLimitSTACK=1\nLimitCORE=2\n") {
		t.Errorf("the given order is not kept:\n%s", out)
	}

	for _, n := range refused {
		u.Spec.Ulimits = []workload.Ulimit{{Name: n, Soft: 1, Hard: 1}}
		err := refuse(t, n, u)
		var fe *workload.FieldError
		if !errors.As(err, &fe) || fe.Field != "ulimits[0]" || fe.Value != n {
			t.Errorf("%s: error = %v, want a *workload.FieldError at ulimits[0] naming it", n, err)
		}
	}
}

// TestRenderMountOptions: the options join with a comma after one colon: ro unless
// Writable, then the relabel letter, and a writable mount with no relabel has no suffix;
// '%' in the source is doubled.
func TestRenderMountOptions(t *testing.T) {
	for _, c := range []struct {
		writable bool
		relabel  workload.Relabel
		want     string
	}{
		{false, workload.RelabelNone, "/srv/data:/data:ro"},
		{false, workload.RelabelPrivate, "/srv/data:/data:ro,Z"},
		{false, workload.RelabelShared, "/srv/data:/data:ro,z"},
		{true, workload.RelabelPrivate, "/srv/data:/data:Z"},
		{true, workload.RelabelShared, "/srv/data:/data:z"},
		{true, workload.RelabelNone, "/srv/data:/data"},
	} {
		u := fixtureLeanRootful()
		u.Spec.Mounts = []workload.Mount{{Source: "/srv/data", Target: "/data", Writable: c.writable, Relabel: c.relabel}}
		if out := text(t, u); !strings.Contains(out, "\nVolume="+c.want+"\n") {
			t.Errorf("Writable %v Relabel %d: want Volume=%s in\n%s", c.writable, c.relabel, c.want, out)
		}
	}
	u := fixtureLeanRootful()
	u.Spec.Mounts = []workload.Mount{{Source: "/srv/100%/data", Target: "/data"}}
	if out := text(t, u); !strings.Contains(out, "\nVolume=/srv/100%%/data:/data:ro\n") {
		t.Errorf("'%%' in the source is not doubled:\n%s", out)
	}
}

// TestRenderSecretsAndConfigs: secrets then configs in the given order, '%' doubled in the
// target, no mode=, the Config content is in neither the unit nor any error, and a Secret
// and a Config of one name, or a target the line cannot carry, are refused.
func TestRenderSecretsAndConfigs(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Secrets = []workload.Secret{
		{Name: "s-one", Target: "/run/%t/one"},
		{Name: "s-two", Target: "/run/two"},
	}
	u.Spec.Configs = []workload.Config{
		{Name: "c-one", Target: "/etc/one.yml", Content: marker + " body\n"},
		{Name: "c-two", Target: "/etc/two.yml", Content: "x\n"},
	}
	out := text(t, u)
	want := "\nSecret=s-one,type=mount,target=/run/%%t/one\nSecret=s-two,type=mount,target=/run/two\n" +
		"Secret=c-one,type=mount,target=/etc/one.yml\nSecret=c-two,type=mount,target=/etc/two.yml\n"
	if !strings.Contains(out, want) {
		t.Errorf("want %q in\n%s", want, out)
	}
	if strings.Contains(out, "mode=") || strings.Contains(out, marker) {
		t.Errorf("the unit carries a mode or the config content:\n%s", out)
	}

	u.Spec.Configs[0].Content = "a\r" + marker
	refuse(t, "config content with a CR", u)

	u.Spec.Configs[0].Content = "x\n"
	u.Spec.Configs[0].Name = "s-two"
	err := refuse(t, "secret and config share a name", u)
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "configs[0].name" || !strings.Contains(fe.Rule, "secrets[1]") {
		t.Errorf("error = %v, want a *workload.FieldError at configs[0].name naming secrets[1]", err)
	}

	u = fixtureLeanRootful()
	u.Spec.Secrets = []workload.Secret{{Name: "s-one", Target: "/run/a,mode=0777" + marker}}
	err = refuse(t, "secret target with a comma", u)
	if !errors.As(err, &fe) || fe.Field != "secrets[0].target" {
		t.Errorf("error = %v, want a *workload.FieldError at secrets[0].target", err)
	}
}

// TestRenderRefusesANameThatStartsWithAnUnderscore: compose takes a secret or config name that
// starts with '_', but a podman secret name must start with a letter or digit, so a unit with
// such a name is refused and nothing is rendered.
func TestRenderRefusesANameThatStartsWithAnUnderscore(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Secrets = []workload.Secret{{Name: "_GEN_SOLACE_PASSWORD", Target: "/run/secrets/password"}}
	err := refuse(t, "secret", u)
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "secrets[0].name" {
		t.Errorf("error = %v, want a *workload.FieldError at secrets[0].name", err)
	}
	u = fixtureLeanRootful()
	u.Spec.Configs = []workload.Config{{Name: "_GEN_SOLACE_CONFIG", Target: "/etc/app.yml", Content: "a: b\n"}}
	err = refuse(t, "config", u)
	if !errors.As(err, &fe) || fe.Field != "configs[0].name" {
		t.Errorf("error = %v, want a *workload.FieldError at configs[0].name", err)
	}
}

// TestRenderHealth: the argv is joined by one space, the times are <n>s, the start period
// is written only above 0, '%' is doubled in HealthCmd, and a token with whitespace or a
// shell character is refused through Spec.Check and not echoed.
func TestRenderHealth(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Health = &workload.Health{
		Test:        []string{"curl", "-fsS", "http://localhost:8080/a%20b"},
		Interval:    90 * time.Second,
		Timeout:     5 * time.Second,
		Retries:     4,
		StartPeriod: 30 * time.Second,
	}
	out := text(t, u)
	want := "\nHealthCmd=curl -fsS http://localhost:8080/a%%20b\nHealthInterval=90s\nHealthTimeout=5s\nHealthRetries=4\n" +
		"HealthStartPeriod=30s\n"
	if !strings.Contains(out, want) {
		t.Errorf("want %q in\n%s", want, out)
	}

	for _, tok := range []string{"sh -c " + marker, "a;" + marker, "$" + marker, "a" + marker + "\\"} {
		u.Spec.Health.Test = []string{"curl", tok}
		err := refuse(t, "token "+tok, u)
		var fe *workload.FieldError
		if !errors.As(err, &fe) || fe.Field != "health.test[1]" {
			t.Errorf("token %q: error = %v, want a *workload.FieldError at health.test[1]", tok, err)
		}
	}
}

// TestRenderEnvironmentAndLabels: TZ comes first, each assignment is quoted whole with the
// backslash, quote, percent sign and dollar sign escaped, the five identity labels come
// before the tool's and the digest, three labels are written when Solution and DevelopedBy
// are empty, and Label.Var is refused on quadlet.
func TestRenderEnvironmentAndLabels(t *testing.T) {
	out := text(t, fixtureAFull())
	if !strings.Contains(out, "\nEnvironment=\"TZ=Asia/Singapore\"\nEnvironment=\"JAVA_TOOL_OPTIONS=") {
		t.Errorf("TZ is not the first environment line:\n%s", out)
	}
	edges := text(t, fixtureEdges())
	for _, want := range []string{
		`Environment="QUOTED=say \"hi\" \\ done"`,
		`Environment="PERCENT=100%% sure"`,
		`Environment="DOLLAR=$$HOME and $${PATH}"`,
		`Environment="EMPTY="`,
		`Label="example.com/rate=100%% of $$HOME"`,
	} {
		if !strings.Contains(edges, "\n"+want+"\n") {
			t.Errorf("want %s in\n%s", want, edges)
		}
	}

	lean := text(t, fixtureLeanRootful())
	if n := strings.Count(lean, "\nLabel="); n != 3 {
		t.Errorf("a unit with no Solution and no DevelopedBy writes %d labels, want 3:\n%s", n, lean)
	}

	u := fixtureLeanRootful()
	u.Spec.Labels = []workload.Label{{Key: "example.com/role", Var: "ROLE"}}
	err := refuse(t, "Label.Var", u)
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "labels[0].var" {
		t.Errorf("error = %v, want a *workload.FieldError at labels[0].var", err)
	}
}

// TestRenderHeaderAndSections: the header names Identity.Tool, has no version and no
// blank line before [Unit]; Rootful false and true choose the target; [Service] is
// written with no limits.
func TestRenderHeaderAndSections(t *testing.T) {
	out := text(t, fixtureAFull())
	if !strings.HasPrefix(out, "# Generated by solmq-conn-util. Do not edit: a deploy overwrites this file.\n[Unit]\n") {
		t.Errorf("the header is not the first line, with [Unit] straight after it:\n%s", out)
	}
	if strings.Contains(out, "1.2.3") {
		t.Errorf("the identity version is written:\n%s", out)
	}
	for _, rootful := range []bool{false, true} {
		u := fixtureLeanRootful()
		u.Rootful = rootful
		want := "\n[Install]\nWantedBy=default.target\n"
		if rootful {
			want = "\n[Install]\nWantedBy=multi-user.target\n"
		}
		if out := text(t, u); !strings.HasSuffix(out, want) {
			t.Errorf("Rootful %v: want the unit to end with %q:\n%s", rootful, want, out)
		}
	}
	if got := sectionKeys(text(t, fixtureLeanRootful()), "Service"); !slices.Equal(got, []string{"Restart"}) {
		t.Errorf("[Service] keys = %v, want Restart alone", got)
	}
}

// TestRenderDescription: an empty description, a line break and another control character
// are a *workload.FieldError at description; '$' and a trailing backslash are a
// *writer.Error; '%' is doubled; the text is never echoed.
func TestRenderDescription(t *testing.T) {
	for _, d := range []string{"", "a\n" + marker, "a\r" + marker, "a\x01" + marker, "a\x00" + marker} {
		u := fixtureLeanRootful()
		u.Description = d
		err := refuse(t, "description", u)
		var fe *workload.FieldError
		if !errors.As(err, &fe) || fe.Field != "description" {
			t.Errorf("description %q: error = %v, want a *workload.FieldError at description", d, err)
		}
	}
	for _, d := range []string{"a$b " + marker, "${" + marker + "}", "ends in a backslash " + marker + `\`} {
		u := fixtureLeanRootful()
		u.Description = d
		err := refuse(t, "description", u)
		var we *writer.Error
		if !errors.As(err, &we) || we.Path != "Unit.Description" {
			t.Errorf("description %q: error = %v, want a *writer.Error at Unit.Description", d, err)
		}
	}
	u := fixtureLeanRootful()
	u.Description = "100% sure"
	if out := text(t, u); !strings.Contains(out, "\nDescription=100%% sure\n") {
		t.Errorf("'%%' in the description is not doubled:\n%s", out)
	}
}

// TestRenderCollectsEveryProblem: a bad image, a bad description, a denied extra and an
// extra the writer refuses all come back in one joined error, one line each, with the zero
// File, and errors.As reaches a *workload.FieldError and a *writer.Error.
func TestRenderCollectsEveryProblem(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Image = workload.Image{Repository: "UPPER" + marker, Tag: "1"}
	u.Description = "$" + marker
	u.Extra = []quadlet.Setting{
		{Key: "PodmanArgs", Value: "--privileged"},
		{Key: "Tmpfs", Value: "a b " + marker},
	}
	err := refuse(t, "everything bad", u)
	lines := errLines(err)
	if len(lines) != 4 {
		t.Errorf("got %d problems, want 4 (image, description, denied extra, writer):\n%v", len(lines), err)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, `quadlet: unit "solace-lean": `) {
			t.Errorf("problem without the unit prefix: %q", l)
		}
	}
	var fe *workload.FieldError
	var we *writer.Error
	if !errors.As(err, &fe) {
		t.Errorf("errors.As found no *workload.FieldError in %v", err)
	}
	if !errors.As(err, &we) {
		t.Errorf("errors.As found no *writer.Error in %v", err)
	}
}

// TestRenderErrorPrefix: a problem reads quadlet: unit "NAME": ... when the name passed
// CheckName, and quadlet: unit: ... when it is bad, the name not shown.
func TestRenderErrorPrefix(t *testing.T) {
	u := fixtureLeanRootful()
	u.Spec.Image = workload.Image{Repository: "UPPER", Tag: "1"}
	err := refuse(t, "bad image", u)
	if got := err.Error(); !strings.HasPrefix(got, `quadlet: unit "solace-lean": image: `) {
		t.Errorf("message = %q, want the unit prefix and the field", got)
	}
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "image" {
		t.Errorf("error = %v, want a *workload.FieldError at image", err)
	}

	u = fixtureLeanRootful()
	u.Spec.Name = "Bad_" + marker
	err = refuse(t, "bad name", u)
	if got := err.Error(); !strings.HasPrefix(got, "quadlet: unit: name: must be a DNS label") || strings.Contains(got, "Bad_") {
		t.Errorf("message = %q, want quadlet: unit: and no name", got)
	}
}

// TestRenderRefusesNeverEchoesFreeText: a marker placed in an environment value, a config
// text, a label value, an image part, a pull policy, a health token, an extra's value and
// key, and the description, is refused and appears in no message.
func TestRenderRefusesNeverEchoesFreeText(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*quadlet.Unit)
	}{
		{"env value", func(u *quadlet.Unit) {
			u.Spec.Env = []workload.EnvVar{{Name: "K", Value: marker + "\x01"}}
		}},
		{"config content", func(u *quadlet.Unit) {
			u.Spec.Configs = []workload.Config{{Name: "c", Target: "/etc/c", Content: "a\r" + marker}}
		}},
		{"label value", func(u *quadlet.Unit) {
			u.Spec.Labels = []workload.Label{{Key: "k", Value: marker + "\x00"}}
		}},
		{"image part", func(u *quadlet.Unit) { u.Spec.Image.Repository = marker + "/BAD" }},
		{"pull policy", func(u *quadlet.Unit) { u.Spec.PullPolicy = marker }},
		{"health token", func(u *quadlet.Unit) { u.Spec.Health.Test = []string{"curl", marker + ";"} }},
		{"description", func(u *quadlet.Unit) { u.Description = "$" + marker }},
		{"extra value", func(u *quadlet.Unit) {
			u.Extra = []quadlet.Setting{{Key: "Tmpfs", Value: marker + " x"}}
		}},
		{"extra key", func(u *quadlet.Unit) {
			u.Extra = []quadlet.Setting{{Key: marker + " x", Value: "v"}}
		}},
	} {
		u := fixtureLeanRootful()
		c.change(&u)
		refuse(t, c.name, u)
	}
}

// TestFileMode: the installed unit is readable by its owner only.
func TestFileMode(t *testing.T) {
	var mode os.FileMode = quadlet.FileMode
	if mode != 0o600 {
		t.Errorf("FileMode = %o, want 600", mode)
	}
}
