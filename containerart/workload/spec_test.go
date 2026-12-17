package workload

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/envref"
)

// TestSpecCheckValid: the fixture passes on each sink, and the result is a true nil.
func TestSpecCheckValid(t *testing.T) {
	for _, sink := range allSinks() {
		if err := validSpec().Check(sink); err != nil {
			t.Errorf("validSpec().Check(%v) = %v, want nil", sink, err)
		}
	}
}

// TestSpecCheckRequired: each required field at its zero value is an error, and so is
// a root file system nobody stated.
func TestSpecCheckRequired(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Spec)
		field  string
	}{
		{"identity", func(s *Spec) { s.Identity = Identity{} }, "identity.tool"},
		{"identity instance", func(s *Spec) { s.Identity.Instance = "" }, "identity.instance"},
		{"name", func(s *Spec) { s.Name = "" }, "name"},
		{"image", func(s *Spec) { s.Image = Image{} }, "image"},
		{"root unset", func(s *Spec) { s.Root = RootUnset }, "root"},
		{"root out of range", func(s *Spec) { s.Root = RootFS(9) }, "root"},
	}
	for _, sink := range allSinks() {
		for _, tc := range tests {
			s := validSpec()
			tc.mutate(&s)
			if got := fieldsOf(s.Check(sink)); !slices.Equal(got, []string{tc.field}) {
				t.Errorf("%s on %v: fields = %v, want [%s]", tc.name, sink, got, tc.field)
			}
		}
	}
	for _, root := range []RootFS{RootReadOnly, RootWritable} {
		s := validSpec()
		s.Root = root
		if err := s.Check(SinkCompose); err != nil {
			t.Errorf("Root %d refused: %v", root, err)
		}
	}
}

// TestSpecCheckField: one row per field and sink, each changing one field of the
// fixture. The row names the one field it expects to be refused, or none.
func TestSpecCheckField(t *testing.T) {
	cmp, qdl, kube := SinkCompose, SinkQuadlet, SinkKubernetes
	nofile := Ulimit{Name: "nofile", Soft: 1024, Hard: 4096}
	probe := func(f func(*Health)) func(*Spec) {
		return func(s *Spec) {
			h := *s.Health
			f(&h)
			s.Health = &h
		}
	}
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Spec)
		want   string
	}{
		{"identity version bad on kubernetes", kube, func(s *Spec) { s.Identity.Version = "1 2 " + marker }, "identity.version"},
		{"identity version bad on compose", cmp, func(s *Spec) { s.Identity.Version = "1 2 " + marker }, ""},
		{"identity version bad on quadlet", qdl, func(s *Spec) { s.Identity.Version = "1 2 " + marker }, ""},
		{"name", cmp, func(s *Spec) { s.Name = "Solace_" + marker }, "name"},
		{"image tag", qdl, func(s *Spec) { s.Image.Tag = "-" + marker }, "image"},
		{"pull policy compose", cmp, func(s *Spec) { s.PullPolicy = "every_1d12h" }, ""},
		{"pull policy quadlet", qdl, func(s *Spec) { s.PullPolicy = "newer" }, ""},
		{"pull policy kubernetes", kube, func(s *Spec) { s.PullPolicy = "IfNotPresent" }, ""},
		{"pull policy wrong case", cmp, func(s *Spec) { s.PullPolicy = "Always" }, "pullPolicy"},
		{"pull policy kubernetes word on quadlet", qdl, func(s *Spec) { s.PullPolicy = "IfNotPresent" }, "pullPolicy"},
		{"pull policy compose word on kubernetes", kube, func(s *Spec) { s.PullPolicy = "always" }, "pullPolicy"},
		{"host name compose", cmp, func(s *Spec) { s.HostName = "solace-primary" }, ""},
		{"host name quadlet", qdl, func(s *Spec) { s.HostName = "solace-primary" }, ""},
		{"host name kubernetes", kube, func(s *Spec) { s.HostName = "solace-primary" }, "hostName"},
		{"host name bad", cmp, func(s *Spec) { s.HostName = "bad_" + marker }, "hostName"},
		{"restart compose", cmp, func(s *Spec) { s.Restart = "unless-stopped" }, ""},
		{"restart quadlet", qdl, func(s *Spec) { s.Restart = "on-failure" }, ""},
		{"restart kubernetes", kube, func(s *Spec) { s.Restart = "OnFailure" }, ""},
		{"restart kubernetes always", kube, func(s *Spec) { s.Restart = "always" }, "restart"},
		{"restart compose word", cmp, func(s *Spec) { s.Restart = "Always" }, "restart"},
		{"time zone", cmp, func(s *Spec) { s.Timezone = "EST5EDT,M3.2.0" }, "timezone"},
		{"time zone empty", cmp, func(s *Spec) { s.Timezone = "" }, ""},
		{"env name", cmp, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "BAD NAME " + marker, Value: "x"}) }, "env[1]"},
		{"env value", cmp, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "GOOD", Value: "a\x00" + marker}) }, `env["GOOD"]`},
		{"env good", kube, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "GOOD", Value: ""}) }, ""},
		{"env name with '-' on compose", cmp, func(s *Spec) {
			s.Env = append(s.Env, EnvVar{Name: "redundancy_group_node_solace-primary_connectvia", Value: "solace-primary"})
		}, ""},
		{"env name with '.' on quadlet", qdl, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "logging.level", Value: "debug"}) }, ""},
		{"env name with '-' and '.' on kubernetes", kube, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "-a.b-", Value: "x"}) }, ""},
		{"env name starting with a digit", qdl, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "1.level", Value: "x"}) }, "env[1]"},
		{"env name starting with ..", kube, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "..level", Value: "x"}) }, "env[1]"},
		{"env name with '='", cmp, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "A=" + marker, Value: "x"}) }, "env[1]"},
		{"port", cmp, func(s *Spec) { s.Ports = append(s.Ports, Port{Host: "0", Container: "0"}) }, "ports[1]"},
		{"port text", qdl, func(s *Spec) { s.Ports = append(s.Ports, Port{Host: marker, Container: "80"}) }, "ports[1]"},
		{"port another host port on compose", cmp, func(s *Spec) { s.Ports = append(s.Ports, Port{Host: "80", Container: "8080"}) }, ""},
		{"port another host port on kubernetes", kube, func(s *Spec) { s.Ports = append(s.Ports, Port{Host: "80", Container: "8080"}) }, "ports[1]"},
		{"port same on kubernetes", kube, func(s *Spec) { s.Ports = append(s.Ports, Port{Host: "9000", Container: "9000", Protocol: "udp"}) }, ""},
		{"port name on kubernetes", kube, func(s *Spec) { s.Ports[0].Name = "management" }, ""},
		{"port name on compose", cmp, func(s *Spec) { s.Ports[0].Name = "management" }, "ports[0].name"},
		{"port name on quadlet", qdl, func(s *Spec) { s.Ports[0].Name = "management" }, "ports[0].name"},
		{"port name bad on kubernetes", kube, func(s *Spec) { s.Ports[0].Name = "Web_" + marker }, "ports[0].name"},
		{"port name of 16 on kubernetes", kube, func(s *Spec) { s.Ports[0].Name = "abcdefghijklmnop" }, "ports[0].name"},
		{"port name on a bad port", kube, func(s *Spec) { s.Ports[0].Host, s.Ports[0].Name = "0", "management" }, "ports[0]"},
		{"network compose", cmp, func(s *Spec) { s.Network = "host" }, ""},
		{"network quadlet", qdl, func(s *Spec) { s.Network = "pasta" }, ""},
		{"network kubernetes", kube, func(s *Spec) { s.Network = "host" }, "network"},
		{"network word", cmp, func(s *Spec) { s.Network = "pasta" }, "network"},
		{"memory compose", cmp, func(s *Spec) { s.Memory = "512m" }, ""},
		{"memory kubernetes", kube, func(s *Spec) { s.Memory = "512Mi" }, ""},
		{"memory bare m on kubernetes", kube, func(s *Spec) { s.Memory = "512m" }, "memory"},
		{"memory Mi on compose", cmp, func(s *Spec) { s.Memory = "512Mi" }, "memory"},
		{"memory empty", kube, func(s *Spec) { s.Memory = "" }, ""},
		{"cpu compose", cmp, func(s *Spec) { s.CPU = "1.5" }, ""},
		{"cpu quadlet", qdl, func(s *Spec) { s.CPU = "0.25" }, ""},
		{"cpu kubernetes", kube, func(s *Spec) { s.CPU = "500m" }, ""},
		{"cpu milli on compose", cmp, func(s *Spec) { s.CPU = "500m" }, "cpu"},
		{"cpu zero on quadlet", qdl, func(s *Spec) { s.CPU = "0.0" }, "cpu"},
		{"cpu leading zero on compose", cmp, func(s *Spec) { s.CPU = "010" }, "cpu"},
		{"cpu bad on kubernetes", kube, func(s *Spec) { s.CPU = "lots " + marker }, "cpu"},
		{"cpu beside a cpu set", qdl, func(s *Spec) { s.CPU, s.CPUSet = "2", "0-3" }, ""},
		{"cpu set compose", cmp, func(s *Spec) { s.CPUSet = "0-3,5" }, ""},
		{"cpu set quadlet", qdl, func(s *Spec) { s.CPUSet = "0-3,5" }, ""},
		{"cpu set kubernetes", kube, func(s *Spec) { s.CPUSet = "0-3" }, "cpuSet"},
		{"cpu set bad", cmp, func(s *Spec) { s.CPUSet = "3-0 " + marker }, "cpuSet"},
		{"shm size compose", cmp, func(s *Spec) { s.ShmSize = "1g" }, ""},
		{"shm size quadlet", qdl, func(s *Spec) { s.ShmSize = "512m" }, ""},
		{"shm size kubernetes", kube, func(s *Spec) { s.ShmSize = "1g" }, "shmSize"},
		{"shm size bad", qdl, func(s *Spec) { s.ShmSize = "1g! " + marker }, "shmSize"},
		{"ulimit compose", cmp, func(s *Spec) { s.Ulimits = []Ulimit{nofile} }, ""},
		{"ulimit quadlet", qdl, func(s *Spec) { s.Ulimits = []Ulimit{nofile} }, ""},
		{"ulimit kubernetes", kube, func(s *Spec) { s.Ulimits = []Ulimit{nofile} }, "ulimits[0]"},
		{"ulimit refused name", cmp, func(s *Spec) { s.Ulimits = []Ulimit{{Name: "rtprio", Soft: 1, Hard: 1}} }, "ulimits[0]"},
		{"ulimit unknown name", cmp, func(s *Spec) { s.Ulimits = []Ulimit{{Name: marker, Soft: 1, Hard: 1}} }, "ulimits[0]"},
		{"extra host compose", cmp, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}}}
		}, ""},
		{"extra host gateway on compose", cmp, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: HostGateway, Hostnames: []string{"host.docker.internal"}}}
		}, ""},
		{"extra host gateway on quadlet", qdl, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: HostGateway, Hostnames: []string{"host.containers.internal"}}}
		}, ""},
		{"extra host gateway on kubernetes", kube, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: HostGateway, Hostnames: []string{"gw"}}} }, "extraHosts[0].ip"},
		{"extra host IPv6 on kubernetes", kube, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: "2001:db8::5", Hostnames: []string{"mq2"}}} }, ""},
		{"extra host bad address", qdl, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: "10.0.0.300 " + marker, Hostnames: []string{"mq1"}}} }, "extraHosts[0].ip"},
		{"extra host no hostname", kube, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5"}} }, "extraHosts[0].hostnames"},
		{"extra host bad hostname", cmp, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.6", Hostnames: []string{"mq2", "MQ_" + marker}}}
		}, "extraHosts[1].hostnames[1]"},
		{"secret compose without a variable", cmp, func(s *Spec) { s.Secrets[0].EnvVar = "" }, "secrets[0].envVar"},
		{"secret kubernetes without a key", kube, func(s *Spec) { s.Secrets[0].Key = "" }, "secrets[0].key"},
		{"secret kubernetes volume", kube, func(s *Spec) { s.Secrets[0].Volume = "A" }, "secrets[0].volume"},
		{"secret quadlet reads neither", qdl, func(s *Spec) { s.Secrets[0].EnvVar, s.Secrets[0].Key, s.Secrets[0].Volume = "", "", "" }, ""},
		{"secret name", cmp, func(s *Spec) { s.Secrets[0].Name = "a b " + marker }, "secrets[0].name"},
		{"secret second target", cmp, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "other", Target: "relative", EnvVar: "OTHER", Key: "k", Volume: "v"})
		}, "secrets[1].target"},
		{"config content", cmp, func(s *Spec) { s.Configs[0].Content = "" }, "configs[0].content"},
		{"config content text", qdl, func(s *Spec) { s.Configs[0].Content = "a\u2028b " + marker }, "configs[0].content"},
		{"config key on kubernetes", kube, func(s *Spec) { s.Configs[0].Key = "a b" }, "configs[0].key"},
		{"config key on compose", cmp, func(s *Spec) { s.Configs[0].Key = "a b" }, ""},
		{"mount compose", cmp, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt/libs", Target: "/app/libs"}} }, ""},
		{"mount quadlet", qdl, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt/libs", Target: "/app/libs"}} }, ""},
		{"mount kubernetes", kube, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt/libs", Target: "/app/libs"}} }, "mounts[0].source"},
		{"mount relative source", cmp, func(s *Spec) { s.Mounts = []Mount{{Source: "libs " + marker, Target: "/app/libs"}} }, "mounts[0].source"},
		{"mount inside a secret", cmp, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt", Target: "/run/secrets"}} }, "mounts[0].target"},
		{"mount under a config", qdl, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt", Target: "/etc/app/app.yml/x"}} }, "mounts[0].target"},
		{"health retries", cmp, probe(func(h *Health) { h.Retries = 0 }), "health.retries"},
		{"health probe shell on quadlet", qdl, probe(func(h *Health) { h.Test = []string{"sh", "-c", "curl x || exit 1"} }), "health.test[2]"},
		{"health probe shell on compose", cmp, probe(func(h *Health) { h.Test = []string{"sh", "-c", "curl x || exit 1"} }), ""},
		{"health start period", kube, probe(func(h *Health) { h.StartPeriod = 1500 * time.Millisecond }), "health.startPeriod"},
		{"health interval", cmp, probe(func(h *Health) { h.Interval = 0 }), "health.interval"},
		{"health nil", cmp, func(s *Spec) { s.Health = nil }, ""},
		{"label variable on compose", cmp, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "example.com/role", Var: "ROLE"}) }, ""},
		{"label variable on quadlet", qdl, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "example.com/role", Var: "ROLE"}) }, "labels[1].var"},
		{"label variable on kubernetes", kube, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "example.com/role", Var: "ROLE"}) }, "labels[1].var"},
		{"label key with a space", cmp, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "a b " + marker, Value: "x"}) }, "labels[1].key"},
		{"label key with two slashes on compose", cmp, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "a/b/c", Value: "x"}) }, ""},
		{"label key with two slashes on quadlet", qdl, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "a/b/c", Value: "x"}) }, ""},
		{"label key with two slashes on kubernetes", kube, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "a/b/c", Value: "x"}) }, "labels[1].key"},
		{"label key reserved", cmp, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "services.solace.com/x", Value: "x"}) }, "labels[1].key"},
		{"label value on kubernetes", kube, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "example.com/a", Value: "a b"}) }, "labels[1].value"},
		{"label value on compose", cmp, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "example.com/a", Value: "a b"}) }, ""},
		{"digest compose", cmp, func(s *Spec) { s.Digest = DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "DEPLOY_SHA"} }, ""},
		{"digest quadlet", qdl, func(s *Spec) { s.Digest = DigestLabel{Key: "solace-util.deploy-sha256"} }, ""},
		{"digest kubernetes", kube, func(s *Spec) { s.Digest = DigestLabel{Key: "solace-util.deploy-sha256"} }, "digest.key"},
		{"digest compose without a variable", cmp, func(s *Spec) { s.Digest = DigestLabel{Key: "solace-util.deploy-sha256"} }, "digest.envVar"},
	}
	for _, tc := range tests {
		s := validSpec()
		tc.mutate(&s)
		err := s.Check(tc.sink)
		var want []string
		if tc.want != "" {
			want = []string{tc.want}
		}
		if got := fieldsOf(err); !slices.Equal(got, want) {
			t.Errorf("%s on %v: fields = %v, want %v (%v)", tc.name, tc.sink, got, want, err)
		}
		if err != nil && strings.Contains(err.Error(), marker) {
			t.Errorf("%s on %v: the error echoed the marker: %q", tc.name, tc.sink, err.Error())
		}
	}
}

// TestSpecCheckDuplicates: environment names, TZ against Timezone, ulimit names,
// label keys, secret and config names, and the compose variable namespace.
func TestSpecCheckDuplicates(t *testing.T) {
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Spec)
		want   []string
	}{
		{"env name twice", SinkCompose, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "JAVA_TOOL_OPTIONS", Value: "x"}) },
			[]string{`env["JAVA_TOOL_OPTIONS"]`}},
		{"env TZ beside timezone", SinkQuadlet, func(s *Spec) { s.Env = append(s.Env, EnvVar{Name: "TZ", Value: "UTC"}) },
			[]string{`env["TZ"]`}},
		{"env TZ without timezone", SinkQuadlet, func(s *Spec) {
			s.Timezone = ""
			s.Env = append(s.Env, EnvVar{Name: "TZ", Value: "UTC"})
		}, nil},
		{"env name with '.' twice", SinkKubernetes, func(s *Spec) {
			s.Env = append(s.Env, EnvVar{Name: "logging.level", Value: "debug"}, EnvVar{Name: "logging.level", Value: "info"})
		}, []string{`env["logging.level"]`}},
		{"port name twice on kubernetes", SinkKubernetes, func(s *Spec) {
			s.Ports = []Port{{Host: "8080", Container: "8080", Name: "web"}, {Host: "9000", Container: "9000"},
				{Host: "9443", Container: "9443", Name: "web"}}
		}, []string{"ports[2].name"}},
		{"port names differ on kubernetes", SinkKubernetes, func(s *Spec) {
			s.Ports = []Port{{Host: "8080", Container: "8080", Name: "web"}, {Host: "9443", Container: "9443", Name: "web-tls"}}
		}, nil},
		{"extra host name twice across entries", SinkCompose, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.6", Hostnames: []string{"mq2", "mq1"}}}
		}, []string{"extraHosts[1].hostnames[1]"}},
		{"extra host name twice in one entry", SinkKubernetes, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1", "mq1"}}}
		}, []string{"extraHosts[0].hostnames[1]"}},
		{"extra host addresses may repeat", SinkQuadlet, func(s *Spec) {
			s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.5", Hostnames: []string{"mq2"}}}
		}, nil},
		{"ulimit name twice", SinkCompose, func(s *Spec) {
			s.Ulimits = []Ulimit{{Name: "nofile", Soft: 1, Hard: 1}, {Name: "core", Soft: 0, Hard: 0}, {Name: "nofile", Soft: 2, Hard: 2}}
		}, []string{"ulimits[2]"}},
		{"ulimit names differ", SinkQuadlet, func(s *Spec) {
			s.Ulimits = []Ulimit{{Name: "nofile", Soft: 1, Hard: 1}, {Name: "memlock", Soft: -1, Hard: -1}}
		}, nil},
		{"label key twice", SinkCompose, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "solace-connector/le-mode", Value: "x"}) },
			[]string{"labels[1].key"}},
		{"label key twice on kubernetes", SinkKubernetes, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "solace-connector/le-mode", Value: "x"}) },
			[]string{"labels[1].key"}},
		{"digest key as a label key", SinkQuadlet, func(s *Spec) { s.Digest = DigestLabel{Key: "solace-connector/le-mode"} },
			[]string{"digest.key"}},
		{"identity key as a label key", SinkCompose, func(s *Spec) { s.Labels = append(s.Labels, Label{Key: "deploy.solace.com/instance", Value: "x"}) },
			[]string{"labels[1].key"}},
		{"secret name twice", SinkCompose, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "mq-password", Target: "/run/secrets/two", EnvVar: "TWO", Key: "k", Volume: "v"})
		}, []string{"secrets[1].name"}},
		{"secret name twice on quadlet", SinkQuadlet, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "mq-password", Target: "/run/secrets/two", Key: "username", Volume: "secrets"})
		}, []string{"secrets[1].name"}},
		{"one Secret, two keys on kubernetes", SinkKubernetes, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "mq-password", Target: "/run/secrets/two", Key: "username", Volume: "secrets"})
		}, nil},
		{"one Secret key twice on kubernetes", SinkKubernetes, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "mq-password", Target: "/run/secrets/two", Key: "password", Volume: "secrets"})
		}, []string{"secrets[1].name"}},
		{"config name twice", SinkKubernetes, func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-config", Target: "/etc/app/two.yml", Content: "x"})
		}, []string{"configs[1].name"}},
		{"secret and config share a name", SinkCompose, func(s *Spec) { s.Configs[0].Name = "mq-password" },
			[]string{"configs[0].name"}},
		{"config name twice on compose", SinkCompose, func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-config", Target: "/etc/app/two.yml", EnvVar: "TWO_CONFIG", Content: "x"})
		}, []string{"configs[1].name"}},
		{"config variable as a secret variable", SinkCompose, func(s *Spec) { s.Configs[0].EnvVar = "MQ_PASSWORD" },
			[]string{"configs[0].envVar"}},
		{"config variable twice", SinkCompose, func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-two", Target: "/etc/app/two.yml", EnvVar: "APP_CONFIG", Content: "x"})
		}, []string{"configs[1].envVar"}},
		{"config variable as the digest variable", SinkCompose, func(s *Spec) {
			s.Digest = DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "APP_CONFIG"}
		}, []string{"digest.envVar"}},
		{"secret and config share a name on kubernetes", SinkKubernetes, func(s *Spec) { s.Configs[0].Name = "mq-password" }, nil},
		{"secret and config share a name on quadlet", SinkQuadlet, func(s *Spec) { s.Configs[0].Name = "mq-password" },
			[]string{"configs[0].name"}},
		{"second config shares the second secret's name on quadlet", SinkQuadlet, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "mq-user", Target: "/run/secrets/mq-user"})
			s.Configs = append(s.Configs, Config{Name: "mq-user", Target: "/etc/app/user.yml", Content: "x"})
		}, []string{"configs[1].name"}},
		{"secret variable twice", SinkCompose, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "other", Target: "/run/secrets/two", EnvVar: "MQ_PASSWORD"})
		}, []string{"secrets[1].envVar"}},
		{"label variable as a secret variable", SinkCompose, func(s *Spec) {
			s.Labels = append(s.Labels, Label{Key: "example.com/role", Var: "MQ_PASSWORD"})
		}, []string{"labels[1].var"}},
		{"digest variable as a secret variable", SinkCompose, func(s *Spec) {
			s.Digest = DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "MQ_PASSWORD"}
		}, []string{"digest.envVar"}},
		{"label variable as the digest variable", SinkCompose, func(s *Spec) {
			s.Digest = DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "DEPLOY_SHA"}
			s.Labels = append(s.Labels, Label{Key: "example.com/role", Var: "DEPLOY_SHA"})
		}, []string{"labels[1].var"}},
		{"secret variables differ", SinkCompose, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "other", Target: "/run/secrets/two", EnvVar: "OTHER"})
		}, nil},
		{"variable namespace is compose only", SinkQuadlet, func(s *Spec) {
			s.Secrets = append(s.Secrets, Secret{Name: "other", Target: "/run/secrets/two", EnvVar: "MQ_PASSWORD"})
		}, nil},
		{"digest variable is ignored without a key", SinkCompose, func(s *Spec) { s.Digest = DigestLabel{EnvVar: "MQ_PASSWORD"} }, nil},
	}
	for _, tc := range tests {
		s := validSpec()
		tc.mutate(&s)
		if got := fieldsOf(s.Check(tc.sink)); !slices.Equal(got, tc.want) {
			t.Errorf("%s on %v: fields = %v, want %v", tc.name, tc.sink, got, tc.want)
		}
	}
}

// TestSpecCheckCollectsEveryProblem: several bad fields give one joined error that
// holds each of them in order, and errors.As reaches a *FieldError.
func TestSpecCheckCollectsEveryProblem(t *testing.T) {
	s := validSpec()
	s.Name = "Bad Name " + marker
	s.Image = Image{}
	s.Root = RootUnset
	s.Timezone = "Not A Zone " + marker
	s.Env = append(s.Env, EnvVar{Name: "1X", Value: "x"})
	err := s.Check(SinkCompose)
	want := []string{"name", "image", "root", "timezone", "env[1]"}
	if got := fieldsOf(err); !slices.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	var f *FieldError
	if !errors.As(err, &f) || f.Field != "name" {
		t.Errorf("errors.As found %v, want the first *FieldError, at name", f)
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != len(want) {
		t.Errorf("Check returned %T, want one errors.Join of %d errors", err, len(want))
	}
	if strings.Contains(err.Error(), marker) {
		t.Errorf("the joined error echoed the marker: %q", err.Error())
	}
}

// TestSpecCheckNoTypedNil: a spec that passes returns a nil error interface, not a
// nil *FieldError or an empty join, on every sink.
func TestSpecCheckNoTypedNil(t *testing.T) {
	for _, sink := range allSinks() {
		var err error = validSpec().Check(sink)
		if err != nil {
			t.Errorf("Check(%v) = %#v, want a nil interface", sink, err)
		}
	}
}

// TestSpecCheckInvalidSink: a zero or unknown sink is one error and checks nothing
// else, even for a description that is wrong everywhere.
func TestSpecCheckInvalidSink(t *testing.T) {
	for _, sink := range []Sink{0, 4, -1} {
		err := Spec{}.Check(sink)
		if got := fieldsOf(err); !slices.Equal(got, []string{"sink"}) {
			t.Errorf("Spec{}.Check(%d) fields = %v, want [sink]", int(sink), got)
		}
	}
}

// TestSpecCheckNeverEchoesFreeText: the marker, put in each free-text field, is in no
// message.
func TestSpecCheckNeverEchoesFreeText(t *testing.T) {
	bad := "x\x00" + marker
	tests := []struct {
		name   string
		sink   Sink
		mutate func(*Spec)
	}{
		{"env value", SinkCompose, func(s *Spec) { s.Env[0].Value = bad }},
		{"env name", SinkQuadlet, func(s *Spec) { s.Env[0].Name = "a b " + marker }},
		{"image repository", SinkKubernetes, func(s *Spec) { s.Image.Repository = "Team/" + marker }},
		{"image registry", SinkCompose, func(s *Spec) { s.Image.Registry = marker + " x" }},
		{"image tag", SinkQuadlet, func(s *Spec) { s.Image.Tag = "-" + marker }},
		{"image digest", SinkCompose, func(s *Spec) { s.Image.Digest = "sha256:" + marker }},
		{"config content", SinkKubernetes, func(s *Spec) { s.Configs[0].Content = "x\r" + marker }},
		{"label value on compose", SinkCompose, func(s *Spec) { s.Labels[0].Value = bad }},
		{"label value on kubernetes", SinkKubernetes, func(s *Spec) { s.Labels[0].Value = "a b " + marker }},
		{"label key", SinkQuadlet, func(s *Spec) { s.Labels[0].Key = "a b " + marker }},
		{"host name", SinkCompose, func(s *Spec) { s.HostName = "bad_" + marker }},
		{"identity", SinkCompose, func(s *Spec) { s.Identity.Tool = "a b " + marker }},
		{"secret name", SinkKubernetes, func(s *Spec) { s.Secrets[0].Name = "A_" + marker }},
		{"secret target", SinkCompose, func(s *Spec) { s.Secrets[0].Target = "run/" + marker }},
		{"mount source", SinkQuadlet, func(s *Spec) { s.Mounts = []Mount{{Source: "rel " + marker, Target: "/app/" + marker}} }},
		{"mount target", SinkCompose, func(s *Spec) { s.Mounts = []Mount{{Source: "/opt", Target: "app:" + marker}} }},
		{"overlapping targets", SinkCompose, func(s *Spec) {
			s.Configs[0].Target = "/run/" + marker
			s.Secrets[0].Target = "/run/" + marker
		}},
		{"health token", SinkQuadlet, func(s *Spec) { s.Health.Test = []string{"curl", "a b " + marker} }},
		{"time zone", SinkCompose, func(s *Spec) { s.Timezone = "x y " + marker }},
		{"memory", SinkCompose, func(s *Spec) { s.Memory = "1.5g " + marker }},
		{"port", SinkQuadlet, func(s *Spec) { s.Ports[0].Host = marker }},
		{"port name", SinkKubernetes, func(s *Spec) { s.Ports[0].Name = "A " + marker }},
		{"cpu", SinkCompose, func(s *Spec) { s.CPU = "1 " + marker }},
		{"extra host address", SinkCompose, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: marker, Hostnames: []string{"a"}}} }},
		{"extra host name", SinkKubernetes, func(s *Spec) { s.ExtraHosts = []ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"A_" + marker}}} }},
	}
	for _, tc := range tests {
		s := validSpec()
		tc.mutate(&s)
		err := s.Check(tc.sink)
		if err == nil {
			t.Errorf("%s: accepted, want a refusal", tc.name)
			continue
		}
		if strings.Contains(err.Error(), marker) {
			t.Errorf("%s: the error echoed the marker: %q", tc.name, err.Error())
		}
	}
}

// TestSpecCheckFieldPaths: each error is named by the lower-camel path of the value
// in the Spec, with an index or a quoted key, while a direct call to a check keeps the
// check's own name.
func TestSpecCheckFieldPaths(t *testing.T) {
	s := validSpec()
	s.Identity.Tool = ""
	s.PullPolicy = "bogus"
	s.Env = []EnvVar{{Name: "NAME", Value: "a\x00"}}
	s.Secrets = append(s.Secrets, Secret{Name: "other", Target: "relative", EnvVar: "OTHER"})
	s.Health.StartPeriod = time.Millisecond
	want := []string{"identity.tool", "pullPolicy", `env["NAME"]`, "secrets[1].target", "health.startPeriod"}
	if got := fieldsOf(s.Check(SinkCompose)); !slices.Equal(got, want) {
		t.Errorf("fields = %v, want %v", got, want)
	}
	if f := ValidPullPolicy(SinkCompose, "bogus"); f == nil || f.Field != "pull-policy" {
		t.Errorf("ValidPullPolicy Field = %v, want its own name pull-policy", f)
	}
	if f := ValidShmSize(SinkKubernetes, "1g"); f == nil || f.Field != "shm-size" {
		t.Errorf("ValidShmSize Field = %v, want its own name shm-size", f)
	}
	if f := (EnvVar{Name: "NAME", Value: "a\x00"}).Check(); f == nil || f.Field != "env" {
		t.Errorf("EnvVar.Check Field = %v, want env", f)
	}
}

// TestValidEnvName: the rule for a variable set inside the container takes letters,
// digits, '_', '-' and '.', not starting with a digit, and refuses "." and a leading
// ".." as Kubernetes does; a refused name gives the new rule's hint and is not shown.
// envref.ValidName, the host-side rule, still refuses '-' and '.'.
func TestValidEnvName(t *testing.T) {
	for _, in := range []string{
		"JAVA_TOOL_OPTIONS", "_x", "a", "logging.level", "redundancy_group_node_solace-primary_connectvia", "-a", ".a",
		"a..b", "a.", "X1", "MY_ENV.NAME",
	} {
		if !ValidEnvName(in) {
			t.Errorf("ValidEnvName(%q) = false, want true", in)
		}
		if f := (EnvVar{Name: in, Value: "v"}).Check(); f != nil {
			t.Errorf("EnvVar{%q}.Check() = %v, want nil", in, f)
		}
	}
	for _, in := range []string{
		"", "1X", "9.a", ".", "..", "..a", "a b", "A=B", "a\x00", "a\nb", "a$b", "a/b", "a:b", "na\u00efve", marker + " x",
	} {
		if ValidEnvName(in) {
			t.Errorf("ValidEnvName(%q) = true, want false", in)
		}
		f := (EnvVar{Name: in, Value: "v"}).Check()
		expectRefusal(t, "EnvVar.Check", in, f, true)
		if f != nil && (f.Field != "env" || !strings.Contains(f.Rule, "'_', '-' or '.'")) {
			t.Errorf("EnvVar{%q}.Check() = %v, want the new rule's hint at env", in, f)
		}
	}
	if envref.ValidName("logging.level") || envref.ValidName("a-b") {
		t.Error("envref.ValidName took '.' or '-'; the host-side rule must stay narrow")
	}
}

// TestSpecCheckKubernetesFiles: the Kubernetes rules of settled point 18 (R5b). A container
// port with a bind address or a range, a ConfigMap key written twice (by key or by
// basename), a basename that is no key, the Secrets of one volume in two directories, two
// volumes in one directory and a secret directory that is a config target are each refused
// at the entry that breaks the rule. Compose and quadlet, which have no such layout, take
// every row.
func TestSpecCheckKubernetesFiles(t *testing.T) {
	second := Secret{Name: "mq-two", Target: "/run/secrets/two", EnvVar: "MQ_TWO", Key: "two", Volume: "secrets"}
	tests := []struct {
		name   string
		mutate func(*Spec)
		want   []string
		other  []string
	}{
		{"port with a bind address", func(s *Spec) { s.Ports = []Port{{IP: "127.0.0.1", Host: "8080", Container: "8080"}} },
			[]string{"ports[0]"}, nil},
		{"port range", func(s *Spec) { s.Ports = []Port{{Host: "8000-8010", Container: "8000-8010"}} }, []string{"ports[0]"}, nil},
		{"config key written twice", func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-two", Target: "/etc/app/other.yml", EnvVar: "APP_TWO", Key: "app.yml", Content: "x"})
		}, []string{"configs[1].key"}, nil},
		{"config basename equals a key", func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-two", Target: "/opt/app.yml", EnvVar: "APP_TWO", Content: "x"})
		}, []string{"configs[1].key"}, nil},
		{"config basename is no key", func(s *Spec) {
			s.Configs = append(s.Configs, Config{Name: "app-two", Target: "/opt/b+c", EnvVar: "APP_TWO", Content: "x"})
		}, []string{"configs[1].key"}, nil},
		{"secrets of one volume in two directories", func(s *Spec) {
			two := second
			two.Target = "/other/two"
			s.Secrets = append(s.Secrets, two)
		}, []string{"secrets[1].target"}, nil},
		{"secrets of one volume in one directory", func(s *Spec) { s.Secrets = append(s.Secrets, second) }, nil, nil},
		{"two volumes in one directory", func(s *Spec) {
			two := second
			two.Volume = "other"
			s.Secrets = append(s.Secrets, two)
		}, []string{"secrets[1].target"}, nil},
		{"secret directory is a config target", func(s *Spec) { s.Configs[0].Target = "/run/secrets" },
			[]string{"secrets[0].target"}, nil},
		{"an earlier bad secret is skipped", func(s *Spec) {
			s.Secrets[0].Key = ""
			two := second
			two.Target = "/other/two"
			s.Secrets = append(s.Secrets, two)
		}, []string{"secrets[0].key"}, nil},
		{"a bad config is skipped", func(s *Spec) { s.Configs[0].Content = "" }, []string{"configs[0].content"},
			[]string{"configs[0].content"}},
	}
	for _, tc := range tests {
		for _, sink := range allSinks() {
			s := validSpec()
			tc.mutate(&s)
			err := s.Check(sink)
			want := tc.other
			if sink == SinkKubernetes {
				want = tc.want
			}
			if got := fieldsOf(err); !slices.Equal(got, want) {
				t.Errorf("%s on %v: fields = %v, want %v", tc.name, sink, got, want)
			}
			if err != nil && strings.Contains(err.Error(), marker) {
				t.Errorf("%s on %v: the error echoed the marker: %q", tc.name, sink, err)
			}
		}
	}

	s := validSpec()
	s.Ports[0].Host = marker
	err := s.Check(SinkKubernetes)
	if got := fieldsOf(err); !slices.Equal(got, []string{"ports[0]"}) || strings.Contains(err.Error(), marker) {
		t.Errorf("a bad port: fields = %v, error = %v; want ports[0] once and no marker", got, err)
	}
}
