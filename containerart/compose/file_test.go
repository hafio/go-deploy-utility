package compose_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/goldentest"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// render renders f and fails the test on a refusal.
func render(t *testing.T, f compose.File) string {
	t.Helper()
	out, err := f.Render()
	if err != nil {
		t.Fatalf("Render refused: %v", err)
	}
	return string(out)
}

// refuse renders f and fails the test unless Render refused it with nothing partial and
// with no marker in the message. It returns the error. name labels the row.
func refuse(t *testing.T, name string, f compose.File) error {
	t.Helper()
	out, err := f.Render()
	if err == nil {
		t.Fatalf("%s: rendered, want a refusal:\n%s", name, out)
	}
	if len(out) != 0 {
		t.Errorf("%s: a refusal returned %d bytes, want nothing partial", name, len(out))
	}
	if strings.Contains(err.Error(), marker) {
		t.Errorf("%s: the error echoed the marker: %q", name, err)
	}
	return err
}

// allFields is fixtureAFull with every optional field of the service set, so each
// position of the key order is written.
func allFields() compose.File {
	f := fixtureAFull()
	f.Service.PullPolicy = "every_1d"
	f.Service.HostName = "connector.example.net"
	f.Service.Memory = "1g"
	f.Service.CPU = "1.5"
	f.Service.CPUSet = "0-1"
	f.Service.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}}}
	f.Service.ShmSize = "256m"
	f.Service.Ulimits = []workload.Ulimit{{Name: "nofile", Soft: 1024, Hard: 4096}}
	return f
}

// serviceKeys returns the keys of the one service in the order written: the lines at
// indent 4 of the services block.
func serviceKeys(out string) []string {
	_, rest, _ := strings.Cut(out, "\nservices:\n")
	var keys []string
	for _, l := range strings.Split(rest, "\n") {
		if l != "" && l[0] != ' ' {
			break
		}
		if len(l) > 4 && strings.HasPrefix(l, "    ") && l[4] != ' ' && l[4] != '-' {
			k, _, _ := strings.Cut(l[4:], ":")
			keys = append(keys, k)
		}
	}
	return keys
}

// topKeys returns the keys of the document in the order written: the lines with no
// indent.
func topKeys(out string) []string {
	var keys []string
	for _, l := range strings.Split(out, "\n") {
		if l != "" && l[0] != ' ' {
			k, _, _ := strings.Cut(l, ":")
			keys = append(keys, k)
		}
	}
	return keys
}

// errLines returns the messages of a joined error, one per line.
func errLines(err error) []string { return strings.Split(err.Error(), "\n") }

// TestRenderGolden: each of the seven fixtures renders to its file byte for byte, twice
// to the same bytes, and the text ends in exactly one LF.
func TestRenderGolden(t *testing.T) {
	for _, g := range goldens() {
		got := render(t, g.file)
		if err := goldentest.File(filepath.Join("testdata", g.name+".golden"), []byte(got), false); err != nil {
			t.Error(err)
		}
		if again := render(t, g.file); again != got {
			t.Errorf("%s: a second Render gave other bytes", g.name)
		}
		if !strings.HasSuffix(got, "\n") || strings.HasSuffix(got, "\n\n") || strings.Contains(got, "\r") {
			t.Errorf("%s: want LF line ends and exactly one final LF", g.name)
		}
	}
}

// TestRenderArtifactChecks: every rendered golden states the posture block exactly once
// at service indent, reads as an absolute secret target, carries no widening spelling and
// no host network, apart from b_host, which carries the one network_mode: host line.
func TestRenderArtifactChecks(t *testing.T) {
	for _, g := range goldens() {
		got := render(t, g.file)
		if err := artifacttest.CheckComposePosture(got); err != nil {
			t.Errorf("%s: CheckComposePosture: %v", g.name, err)
		}
		if err := artifacttest.CheckSecretTargets(got); err != nil {
			t.Errorf("%s: CheckSecretTargets: %v", g.name, err)
		}
		if err := artifacttest.CheckAbsent(got, artifacttest.Widening()); err != nil {
			t.Errorf("%s: Widening: %v", g.name, err)
		}
		if n := strings.Count(got, "\n"+posture.ComposeLines); n != 1 {
			t.Errorf("%s: posture.ComposeLines written %d times at service indent, want 1", g.name, n)
		}
		hosts := artifacttest.HostNetwork()
		if g.name == "b_host" {
			if n := strings.Count(got, "\n    network_mode: host\n"); n != 1 {
				t.Errorf("%s: want the one network_mode: host line, got %d", g.name, n)
			}
			hosts = hosts[1:]
		}
		if err := artifacttest.CheckAbsent(got, hosts); err != nil {
			t.Errorf("%s: HostNetwork: %v", g.name, err)
		}
	}
}

// TestRenderConfigsAreSecrets: a config is a compose secret read from its variable, after the
// Spec's secrets, at the top level and in the service. No golden holds a configs key at
// either level, and the text of a config is in no document.
func TestRenderConfigsAreSecrets(t *testing.T) {
	for _, g := range goldens() {
		out := render(t, g.file)
		for _, key := range []string{"\nconfigs:", "    configs:", "content:"} {
			if strings.Contains("\n"+out, key) {
				t.Errorf("%s: the document holds %q:\n%s", g.name, key, out)
			}
		}
		for _, c := range g.file.Service.Configs {
			if strings.Contains(out, strings.TrimSpace(c.Content)) {
				t.Errorf("%s: the text of config %s is in the document", g.name, c.Name)
			}
			for _, want := range []string{
				"  " + strconv.Quote(c.Name) + ":\n    environment: " + strconv.Quote(c.EnvVar) + "\n",
				"    - source: " + strconv.Quote(c.Name) + "\n      target: " + strconv.Quote(c.Target) + "\n",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("%s: want %q in\n%s", g.name, want, out)
				}
			}
		}
	}
	f := fixtureAFull()
	out := render(t, f)
	first := strings.Index(out, strconv.Quote(f.Service.Secrets[1].Name)+":")
	next := strings.Index(out, strconv.Quote(f.Service.Configs[0].Name)+":\n    environment")
	if first < 0 || next < first {
		t.Errorf("the configs are not written after the secrets:\n%s", out)
	}
}

// TestRenderKeyOrder: with every field set, the service keys come in the order of the
// draft 5.3 table with cpus after mem_limit and extra_hosts after ports (the posture block
// is three keys, the extras three more), and the document keys in the order name,
// services, networks, secrets.
func TestRenderKeyOrder(t *testing.T) {
	out := render(t, allFields())
	want := []string{
		"image", "pull_policy", "container_name", "hostname", "user", "restart",
		"privileged", "cap_drop", "security_opt", "read_only", "mem_limit", "cpus", "cpuset", "shm_size", "ulimits",
		"entrypoint", "command", "tmpfs", "networks", "ports", "extra_hosts", "environment", "secrets",
		"volumes", "healthcheck", "labels",
	}
	if got := serviceKeys(out); !slices.Equal(got, want) {
		t.Errorf("service keys = %v, want %v", got, want)
	}
	if got, want := topKeys(out), []string{"name", "services", "networks", "secrets"}; !slices.Equal(got, want) {
		t.Errorf("document keys = %v, want %v", got, want)
	}
}

// TestRenderZeroValuesWriteNothing: each optional field at its zero value, one at a time,
// leaves its key out of the service, and a digest, a start period or a network left out
// writes no line of its own.
func TestRenderZeroValuesWriteNothing(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*compose.File)
		gone   []string
	}{
		{"PullPolicy", func(f *compose.File) { f.Service.PullPolicy = "" }, []string{"pull_policy"}},
		{"HostName", func(f *compose.File) { f.Service.HostName = "" }, []string{"hostname"}},
		{"RunAs", func(f *compose.File) { f.Service.RunAs = workload.RunAs{} }, []string{"user"}},
		{"Root", func(f *compose.File) { f.Service.Root = workload.RootWritable }, []string{"read_only"}},
		{"Memory", func(f *compose.File) { f.Service.Memory = "" }, []string{"mem_limit"}},
		{"CPU", func(f *compose.File) { f.Service.CPU = "" }, []string{"cpus"}},
		{"CPUSet", func(f *compose.File) { f.Service.CPUSet = "" }, []string{"cpuset"}},
		{"ExtraHosts", func(f *compose.File) { f.Service.ExtraHosts = nil }, []string{"extra_hosts"}},
		{"ShmSize", func(f *compose.File) { f.Service.ShmSize = "" }, []string{"shm_size"}},
		{"Ulimits", func(f *compose.File) { f.Service.Ulimits = nil }, []string{"ulimits"}},
		{"Extra", func(f *compose.File) { f.Extra = nil }, []string{"entrypoint", "command", "tmpfs"}},
		{"Ports", func(f *compose.File) { f.Service.Ports = nil }, []string{"ports"}},
		{"Env and Timezone", func(f *compose.File) { f.Service.Env, f.Service.Timezone = nil, "" }, []string{"environment"}},
		{"Secrets and Configs", func(f *compose.File) { f.Service.Secrets, f.Service.Configs = nil, nil }, []string{"secrets"}},
		{"Mounts", func(f *compose.File) { f.Service.Mounts = nil }, []string{"volumes"}},
		{"Health", func(f *compose.File) { f.Service.Health = nil }, []string{"healthcheck"}},
		{"Network", func(f *compose.File) { f.Service.Network = "none" }, []string{"networks", "ports"}},
	} {
		f := allFields()
		c.change(&f)
		out := render(t, f)
		keys := serviceKeys(out)
		for _, k := range c.gone {
			if slices.Contains(keys, k) {
				t.Errorf("%s: the key %s is written for a zero value: %v", c.name, k, keys)
			}
		}
	}

	// Pieces that are not a key of their own.
	f := allFields()
	f.Service.Timezone = ""
	f.Service.Digest = workload.DigestLabel{}
	f.Service.Health.StartPeriod = 0
	f.Service.Secrets, f.Service.Configs = nil, nil
	out := render(t, f)
	for _, gone := range []string{`"TZ"`, "deploy-sha256", "start_period", "\nsecrets:"} {
		if strings.Contains(out, gone) {
			t.Errorf("%s written for a zero value:\n%s", gone, out)
		}
	}
	if !strings.Contains(out, "\nnetworks:\n") {
		t.Errorf("an empty Network writes the project network block:\n%s", out)
	}
}

// TestRenderPortsLeftOutUnderHostAndNone: host and none drop the ports without an error
// and write network_mode; bridge keeps them and writes network_mode; the empty network
// keeps them and writes networks: and the project network.
func TestRenderPortsLeftOutUnderHostAndNone(t *testing.T) {
	for _, c := range []struct {
		network string
		ports   bool
		line    string
	}{
		{"host", false, "    network_mode: host\n"},
		{"none", false, "    network_mode: none\n"},
		{"bridge", true, "    network_mode: bridge\n"},
		{"", true, "    networks:\n    - default\n"},
	} {
		f := fixtureBridgeLean()
		f.Service.Network = c.network
		out := render(t, f)
		if got := slices.Contains(serviceKeys(out), "ports"); got != c.ports {
			t.Errorf("Network %q: ports written = %v, want %v", c.network, got, c.ports)
		}
		if !strings.Contains(out, c.line) {
			t.Errorf("Network %q: want %q in\n%s", c.network, c.line, out)
		}
		if got := strings.Contains(out, "\nnetworks:\n  default:\n    driver: bridge\n"); got != (c.network == "") {
			t.Errorf("Network %q: project network block written = %v", c.network, got)
		}
	}
}

// TestRenderMountOptions: the options join with a comma after one colon: ro unless
// Writable, then the relabel letter, and a writable mount with no relabel has no suffix.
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
		f := fixtureBridgeLean()
		f.Service.Mounts = []workload.Mount{{Source: "/srv/data", Target: "/data", Writable: c.writable, Relabel: c.relabel}}
		if out, want := render(t, f), "    volumes:\n    - \""+c.want+"\"\n"; !strings.Contains(out, want) {
			t.Errorf("Writable %v Relabel %d: want %q in\n%s", c.writable, c.relabel, want, out)
		}
	}
}

// TestRenderUlimits: equal soft and hard writes the integer, -1 unlimited included;
// unequal writes the map, in the order given; a soft limit above its hard limit is a
// *workload.FieldError at the entry.
func TestRenderUlimits(t *testing.T) {
	f := fixtureBridgeLean()
	f.Service.Ulimits = []workload.Ulimit{
		{Name: "nofile", Soft: 1024, Hard: 1024},
		{Name: "memlock", Soft: -1, Hard: -1},
		{Name: "nproc", Soft: 1024, Hard: 4096},
		{Name: "core", Soft: 0, Hard: -1},
	}
	want := "    ulimits:\n      nofile: 1024\n      memlock: -1\n      nproc:\n        soft: 1024\n        hard: 4096\n" +
		"      core:\n        soft: 0\n        hard: -1\n"
	if out := render(t, f); !strings.Contains(out, want) {
		t.Errorf("ulimits block missing, want\n%s\nin\n%s", want, out)
	}

	f.Service.Ulimits = []workload.Ulimit{{Name: "nofile", Soft: 4096, Hard: 1024}}
	err := refuse(t, "soft above hard", f)
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "ulimits[0]" || fe.Value != "nofile" {
		t.Errorf("error = %v, want a *workload.FieldError at ulimits[0] naming nofile", err)
	}
}

// TestRenderCPUAndExtraHosts: the CPU count is a bare number right after mem_limit, and
// each host name of each extra host is one "name:ip" item, IPv6 bare and host-gateway as
// the word, after the ports and kept under the host network, which drops the ports
// (hosts_cpu). A CPU count that is a Kubernetes quantity or has a leading zero, a bad
// address, a host name listed twice and a port name are refused, naming the field, and
// nothing is written.
func TestRenderCPUAndExtraHosts(t *testing.T) {
	f := fixtureBridgeLean()
	f.Service.Memory, f.Service.CPU, f.Service.CPUSet = "1g", "0.5", "0-1"
	f.Service.ExtraHosts = []workload.ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}},
		{IP: "2001:db8::10", Hostnames: []string{"mq2.internal"}},
		{IP: workload.HostGateway, Hostnames: []string{"host.docker.internal"}},
	}
	out := render(t, f)
	for _, want := range []string{
		"    mem_limit: \"1g\"\n    cpus: 0.5\n    cpuset: \"0-1\"\n",
		"    ports:\n    - \"8080:8080\"\n    extra_hosts:\n    - \"mq1.internal:10.0.0.5\"\n    - \"mq1:10.0.0.5\"\n" +
			"    - \"mq2.internal:2001:db8::10\"\n    - \"host.docker.internal:host-gateway\"\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want\n%s\nin\n%s", want, out)
		}
	}
	f.Service.Network = "host"
	if keys := serviceKeys(render(t, f)); !slices.Contains(keys, "extra_hosts") || slices.Contains(keys, "ports") {
		t.Errorf("host network: service keys = %v, want extra_hosts kept and ports left out", keys)
	}

	for _, c := range []struct {
		name   string
		change func(*compose.File)
		want   string
	}{
		{"cpu quantity", func(f *compose.File) { f.Service.CPU = "500m" }, "cpu: must be a number of CPUs"},
		{"cpu leading zero", func(f *compose.File) { f.Service.CPU = "010" }, "cpu: must be a number of CPUs"},
		{"cpu with text", func(f *compose.File) { f.Service.CPU = "1 " + marker }, "cpu: must be a number of CPUs"},
		{"bad address", func(f *compose.File) {
			f.Service.ExtraHosts = []workload.ExtraHost{{IP: marker, Hostnames: []string{"mq1"}}}
		}, "extraHosts[0].ip: is not an IPv4 or IPv6 address"},
		{"host name twice", func(f *compose.File) {
			f.Service.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.6", Hostnames: []string{"mq1"}}}
		}, `extraHosts[1].hostnames[0] "mq1": is already listed at extraHosts[0].hostnames[0]`},
		{"port name", func(f *compose.File) { f.Service.Ports[0].Name = "management" }, "ports[0].name: has no compose form"},
	} {
		f := fixtureBridgeLean()
		c.change(&f)
		if err := refuse(t, c.name, f); !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want it to hold %q", c.name, err, c.want)
		}
	}
}

// TestRenderRestartWords: the empty word writes "always"; every word is quoted, "no"
// and on-failure:3 included; a word outside the list is refused and not echoed.
func TestRenderRestartWords(t *testing.T) {
	for in, want := range map[string]string{
		"":               `"always"`,
		"always":         `"always"`,
		"no":             `"no"`,
		"unless-stopped": `"unless-stopped"`,
		"on-failure":     `"on-failure"`,
		"on-failure:3":   `"on-failure:3"`,
	} {
		f := fixtureBridgeLean()
		f.Service.Restart = in
		if out := render(t, f); !strings.Contains(out, "\n    restart: "+want+"\n") {
			t.Errorf("Restart %q: want restart: %s in\n%s", in, want, out)
		}
	}
	for _, bad := range []string{marker, "on-failure:0", "Always", "on-failure:" + marker} {
		f := fixtureBridgeLean()
		f.Service.Restart = bad
		refuse(t, "restart "+bad, f)
	}
}

// TestRenderLabels: the five identity labels come first, then the tool's labels in
// order, a Var label as "${VAR:-}" with a single $, and the digest last, which closes
// the service; keys are quoted, a numeric key included, and a $ in a value is doubled.
func TestRenderLabels(t *testing.T) {
	out := render(t, fixtureAFull())
	_, rest, _ := strings.Cut(out, "\n    labels:\n")
	block, _, _ := strings.Cut(rest, "\nnetworks:\n")
	want := []string{
		`      "app.kubernetes.io/managed-by": "solmq-conn-util"`,
		`      "services.solace.com/product": "solmq-conn-util"`,
		`      "services.solace.com/solution": "messaging"`,
		`      "services.solace.com/developed-by": "professional-services"`,
		`      "deploy.solace.com/instance": "primary"`,
		`      "solace-connector/le-mode": "standalone"`,
		`      "solace-connector/role": "active"`,
		`      "solace-connector/stores-digest": "${STORES_DIGEST:-}"`,
		`      "solace-connector/deploy-sha256": "${DEPLOY_DIGEST:-}"`,
	}
	if got := strings.Split(block, "\n"); !slices.Equal(got, want) {
		t.Errorf("labels = %q, want %q", got, want)
	}
	if keys := serviceKeys(out); keys[len(keys)-1] != "labels" {
		t.Errorf("the labels do not close the service: %v", keys)
	}
	if n := strings.Count(out, `: "${`); n != 2 {
		t.Errorf("single-dollar interpolations = %d, want the two M writes", n)
	}

	edges := render(t, fixtureEdges())
	for _, line := range []string{`      "123": "num$$ber"`, `      "solace-connector/le-mode": "a$$b"`} {
		if !strings.Contains(edges, line+"\n") {
			t.Errorf("want %s in\n%s", line, edges)
		}
	}
}

// TestRenderCollectsEveryProblem: a bad project, a bad image, a bad environment name, a
// denied extra and an extra the writer refuses all come back in one joined error, one
// line each, with nothing partial, and errors.As reaches a *workload.FieldError and a
// *writer.Error.
func TestRenderCollectsEveryProblem(t *testing.T) {
	f := fixtureBridgeLean()
	f.Project = "Bad Project " + marker
	f.Service.Image = workload.Image{Repository: "UPPER" + marker, Tag: "1"}
	f.Service.Env = []workload.EnvVar{{Name: "BAD NAME", Value: "v"}}
	f.Extra = []compose.Setting{
		{Key: "cap_add", Value: writer.Str("x")},
		{Key: "x-empty", Value: writer.Map()},
	}
	err := refuse(t, "everything bad", f)
	lines := errLines(err)
	if len(lines) != 5 {
		t.Errorf("got %d problems, want 5 (project, image, env, denied extra, writer):\n%v", len(lines), err)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "compose: ") {
			t.Errorf("problem without the compose prefix: %q", l)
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

// TestRenderErrorPrefix: a problem reads compose: service "NAME": ... when the name
// passed CheckName, compose: service: ... when the name is bad (and the name is not
// shown), and compose: project: ... for the project.
func TestRenderErrorPrefix(t *testing.T) {
	f := fixtureBridgeLean()
	f.Service.Image = workload.Image{Repository: "UPPER", Tag: "1"}
	err := refuse(t, "bad image", f)
	if got := err.Error(); !strings.HasPrefix(got, `compose: service "solace-lean": image: `) {
		t.Errorf("message = %q, want the service prefix and the field", got)
	}
	var fe *workload.FieldError
	if !errors.As(err, &fe) || fe.Field != "image" {
		t.Errorf("error = %v, want a *workload.FieldError at image", err)
	}

	f = fixtureBridgeLean()
	f.Service.Name = "Bad_" + marker
	err = refuse(t, "bad name", f)
	if got := err.Error(); !strings.HasPrefix(got, "compose: service: name: must be a DNS label") || strings.Contains(got, "Bad_") {
		t.Errorf("message = %q, want compose: service: and no name", got)
	}

	f = fixtureBridgeLean()
	f.Project = "Bad"
	if got := refuse(t, "bad project", f).Error(); !strings.HasPrefix(got, "compose: project: not a compose project name") {
		t.Errorf("message = %q, want the project prefix", got)
	}
}

// TestRenderRefusesNeverEchoesFreeText: a marker placed in an environment value, a config
// text, a label value, an image part, a pull policy, an extra's text and an extra's key,
// and in the project, is refused and appears in no message.
func TestRenderRefusesNeverEchoesFreeText(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*compose.File)
	}{
		{"env value", func(f *compose.File) {
			f.Service.Env = []workload.EnvVar{{Name: "K", Value: marker + "\x01"}}
		}},
		{"config content", func(f *compose.File) {
			f.Service.Configs = []workload.Config{{Name: "c", Target: "/etc/c", EnvVar: "C_CONFIG", Content: "a\r" + marker}}
		}},
		{"label value", func(f *compose.File) {
			f.Service.Labels = []workload.Label{{Key: "k", Value: marker + "\x00"}}
		}},
		{"image part", func(f *compose.File) { f.Service.Image.Repository = marker + "/BAD" }},
		{"pull policy", func(f *compose.File) { f.Service.PullPolicy = marker }},
		{"project", func(f *compose.File) { f.Project = marker + "/x" }},
		{"extra text", func(f *compose.File) {
			f.Extra = []compose.Setting{{Key: "x-a", Value: writer.Str(marker + "\xff")}}
		}},
		{"extra key", func(f *compose.File) {
			f.Extra = []compose.Setting{{Key: marker + " x", Value: writer.Str("v")}}
		}},
	} {
		f := fixtureBridgeLean()
		c.change(&f)
		refuse(t, c.name, f)
	}
}

// TestRenderNamesFollowTheComposeSpec: a secret or config name may start with '_', '.' or '-' on
// compose, as the spec's key pattern for top-level secrets and configs allows, and is written as
// a quoted key; a name of 254 characters or with a space, a slash or a colon is refused, with
// nothing rendered and the name not echoed.
func TestRenderNamesFollowTheComposeSpec(t *testing.T) {
	f := fixtureBridgeLean()
	f.Service.Secrets = []workload.Secret{
		{Name: "_GEN_SOLACE_PASSWORD", Target: "/run/secrets/password", EnvVar: "SOLACE_PASSWORD"},
		{Name: ".dot", Target: "/run/secrets/dot", EnvVar: "DOT_PASSWORD"},
		{Name: "-dash", Target: "/run/secrets/dash", EnvVar: "DASH_PASSWORD"},
	}
	f.Service.Configs = []workload.Config{{Name: "_GEN_SOLACE_CONFIG", Target: "/etc/app.yml", EnvVar: "SOLACE_CONFIG", Content: "a: b\n"}}
	out := render(t, f)
	for _, want := range []string{
		`  "_GEN_SOLACE_PASSWORD":` + "\n", `  ".dot":` + "\n", `  "-dash":` + "\n", `  "_GEN_SOLACE_CONFIG":` + "\n",
		`    - source: "_GEN_SOLACE_PASSWORD"` + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}
	if err := artifacttest.CheckSecretTargets(out); err != nil {
		t.Errorf("CheckSecretTargets: %v", err)
	}
	for _, c := range []struct{ name, bad string }{
		{"254 characters", "_" + strings.Repeat("a", 253)},
		{"space", "_a b" + marker},
		{"slash", "_a/" + marker},
		{"colon", "_a:" + marker},
		{"empty", ""},
	} {
		s := fixtureBridgeLean()
		s.Service.Secrets = []workload.Secret{{Name: c.bad, Target: "/run/secrets/x", EnvVar: "X_PASSWORD"}}
		refuse(t, "secret "+c.name, s)
		s = fixtureBridgeLean()
		s.Service.Configs = []workload.Config{{Name: c.bad, Target: "/etc/x", EnvVar: "X_CONFIG", Content: "x\n"}}
		refuse(t, "config "+c.name, s)
	}
}

// TestValidProject: lower-case letters and digits, with '_' and '-' after the first
// character; empty, a leading '-' or '_', upper case, a dot, a space, a slash, a line
// break and non-ASCII are not.
func TestValidProject(t *testing.T) {
	for _, s := range []string{"a", "0", "abc", "a-b_c", "9lives", "a_", "a-", "ibmmq-primary"} {
		if !compose.ValidProject(s) {
			t.Errorf("ValidProject(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "-a", "_a", "A", "aB", "a.b", "a b", "a/b", "a$", "a\n", "caf\u00e9", "\u00e9"} {
		if compose.ValidProject(s) {
			t.Errorf("ValidProject(%q) = true, want false", s)
		}
	}
}

// TestRenderProjectErrorNotEchoed: an empty project and one that holds the marker are
// each one *workload.FieldError at project, and the message does not show the value.
func TestRenderProjectErrorNotEchoed(t *testing.T) {
	for _, p := range []string{"", marker + " Project", "-" + marker} {
		f := fixtureBridgeLean()
		f.Project = p
		err := refuse(t, "project "+p, f)
		var fe *workload.FieldError
		if !errors.As(err, &fe) || fe.Field != "project" || fe.Value != "" {
			t.Errorf("project %q: error = %v, want a *workload.FieldError at project with no value", p, err)
		}
		if got := errLines(err); len(got) != 1 || !strings.HasSuffix(got[0], "the value is not shown") {
			t.Errorf("project %q: message = %v, want one line saying the value is not shown", p, got)
		}
	}
}
