package kubernetes_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// trow is one refusal of a Template: the change to the smallest valid Deployment's template
// and the text the error must hold.
type trow struct {
	name string
	mut  func(*kubernetes.Template)
	want string
}

// refuseTemplates renders the smallest valid Deployment with each row's change and checks
// the refusal holds the row's text and never the marker.
func refuseTemplates(t *testing.T, rows []trow) {
	t.Helper()
	for _, r := range rows {
		d := okDeployment()
		r.mut(&d.Template)
		err := refuse(t, r.name, deployManifest(d))
		if !strings.Contains(err.Error(), r.want) {
			t.Errorf("%s: want %q in %v", r.name, r.want, err)
		}
	}
}

// credSecrets are two secrets of one volume, for the rows that need a Secret volume.
func credSecrets() []workload.Secret {
	return []workload.Secret{
		{Name: "creds", Target: "/run/creds/user", Key: "USER", Volume: "creds"},
		{Name: "creds", Target: "/run/creds/pass", Key: "PASS", Volume: "creds"},
	}
}

// TestTemplateConfigRefusals: the config Secret and its volume are required with configs and
// refused without, each name is checked, and the volume name is unique.
func TestTemplateConfigRefusals(t *testing.T) {
	cfg := []workload.Config{{Name: "c", Target: "/etc/c.conf", Content: "x"}}
	refuseTemplates(t, []trow{
		{"configs without a ConfigSecret", func(x *kubernetes.Template) { x.Spec.Configs, x.ConfigVolume = cfg, "cfg" }, "configSecret: is empty"},
		{"configs without a volume", func(x *kubernetes.Template) { x.Spec.Configs, x.ConfigSecret = cfg, "cm" }, "configVolume: is empty"},
		{"bad ConfigSecret name", func(x *kubernetes.Template) { x.Spec.Configs, x.ConfigSecret, x.ConfigVolume = cfg, "A_", "cfg" }, "configSecret: must be"},
		{"bad volume name", func(x *kubernetes.Template) { x.Spec.Configs, x.ConfigSecret, x.ConfigVolume = cfg, "cm", "A_" }, "configVolume: must be"},
		{"volume repeats a Secret volume", func(x *kubernetes.Template) {
			x.Spec.Configs, x.ConfigSecret, x.ConfigVolume, x.Spec.Secrets = cfg, "cm", "creds", credSecrets()
		}, "configVolume: is the same volume name"},
		{"ConfigSecret without configs", func(x *kubernetes.Template) { x.ConfigSecret = "cm" }, "configSecret: is set but"},
		{"volume without configs", func(x *kubernetes.Template) { x.ConfigVolume = "cfg" }, "configVolume: is set but"},
	})
}

// TestTemplateVolumeRefusals: a declared volume has a DNS label name, unique among the pod's
// volumes, and a claim that is a DNS subdomain.
func TestTemplateVolumeRefusals(t *testing.T) {
	refuseTemplates(t, []trow{
		{"bad name", func(x *kubernetes.Template) { x.Placement.Volumes = []kubernetes.Volume{{Name: "A_"}} }, "placement.volumes[0].name"},
		{"repeated name", func(x *kubernetes.Template) {
			x.Placement.Volumes = []kubernetes.Volume{{Name: "a"}, {Name: "a"}}
		}, "placement.volumes[1].name: is the same"},
		{"name of a Secret volume", func(x *kubernetes.Template) {
			x.Spec.Secrets = credSecrets()
			x.Placement.Volumes = []kubernetes.Volume{{Name: "creds"}}
		}, "placement.volumes[0].name: is the same"},
		{"bad claim", func(x *kubernetes.Template) {
			x.Placement.Volumes = []kubernetes.Volume{{Name: "a", Claim: "A_"}}
		}, "placement.volumes[0].claim"},
	})
}

// TestTemplateMountRefusals: a mount names a declared volume, a clean absolute path, and a
// path no other mount, Secret directory or config target uses.
func TestTemplateMountRefusals(t *testing.T) {
	vol := []kubernetes.Volume{{Name: "data"}}
	refuseTemplates(t, []trow{
		{"unknown volume", func(x *kubernetes.Template) {
			x.Mounts = []kubernetes.VolumeMount{{Volume: "nope", Path: "/data"}}
		}, "mounts[0].volume"},
		{"relative path", func(x *kubernetes.Template) {
			x.Placement.Volumes = vol
			x.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "data"}}
		}, "mounts[0].path"},
		{"same path twice", func(x *kubernetes.Template) {
			x.Placement.Volumes = vol
			x.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "/data"}, {Volume: "data", Path: "/data"}}
		}, "mounts[1].path: is the same path as mounts[0]"},
		{"a Secret directory", func(x *kubernetes.Template) {
			x.Spec.Secrets = credSecrets()
			x.Placement.Volumes = vol
			x.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "/run/creds"}}
		}, "mounts[0].path: is the same path as the directory of Secret volume"},
		{"a config target", func(x *kubernetes.Template) {
			x.Spec.Configs = []workload.Config{{Name: "c", Target: "/etc/c.conf", Content: "x"}}
			x.ConfigSecret, x.ConfigVolume = "cm", "cfg"
			x.Placement.Volumes = vol
			x.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "/etc/c.conf"}}
		}, "mounts[0].path: is the same path as configs[0].target"},
	})
}

// TestTemplateCPUAndLiveness: the CPU quantity of Spec.CPU and each bound of the liveness
// probe.
func TestTemplateCPUAndLiveness(t *testing.T) {
	probe := func(p kubernetes.TCPProbe) func(*kubernetes.Template) {
		return func(x *kubernetes.Template) { x.Liveness = &p }
	}
	refuseTemplates(t, []trow{
		{"cpu zero", func(x *kubernetes.Template) { x.Spec.CPU = "0" }, "cpu"},
		{"cpu text", func(x *kubernetes.Template) { x.Spec.CPU = "lots" }, "cpu"},
		{"port 0", probe(kubernetes.TCPProbe{Port: 0, PeriodSeconds: 1}), "liveness.port"},
		{"port 65536", probe(kubernetes.TCPProbe{Port: 65536, PeriodSeconds: 1}), "liveness.port"},
		{"negative delay", probe(kubernetes.TCPProbe{Port: 80, InitialDelaySeconds: -1, PeriodSeconds: 1}), "liveness.initialDelaySeconds"},
		{"period 0", probe(kubernetes.TCPProbe{Port: 80}), "liveness.periodSeconds"},
	})

	d := okDeployment()
	d.Template.Spec.CPU = "1.5"
	d.Template.Spec.Memory = "1Gi"
	d.Template.Liveness = &kubernetes.TCPProbe{Port: 80, PeriodSeconds: 5}
	out := text(t, deployManifest(d))
	for _, want := range []string{`cpu: "1.5"`, "tcpSocket:\n            port: 80\n          periodSeconds: 5\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "initialDelaySeconds") {
		t.Errorf("a zero initial delay wrote a line")
	}
}

// trimmedAfter returns, trimmed of their indent, the n lines that follow the first line of
// out that reads key once trimmed, or nil when there is none.
func trimmedAfter(out, key string, n int) []string {
	ls := lines(out)
	for i, l := range ls {
		if strings.TrimSpace(l) != key {
			continue
		}
		var got []string
		for _, x := range ls[i+1 : min(i+1+n, len(ls))] {
			got = append(got, strings.TrimSpace(x))
		}
		return got
	}
	return nil
}

// TestTemplateReadinessDelay: a readiness delay above zero writes initialDelaySeconds right
// after the probe's exec, zero writes no line, and a negative delay or a delay with no
// health check is refused at readinessInitialDelaySeconds with the number shown.
func TestTemplateReadinessDelay(t *testing.T) {
	health := func() *workload.Health {
		return &workload.Health{Test: []string{"/bin/check"}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 3}
	}
	refuseTemplates(t, []trow{
		{"negative delay", func(x *kubernetes.Template) {
			x.Spec.Health, x.ReadinessInitialDelaySeconds = health(), -1
		}, `readinessInitialDelaySeconds "-1": must be 0 or more`},
		{"delay with no health check", func(x *kubernetes.Template) { x.ReadinessInitialDelaySeconds = 15 },
			`readinessInitialDelaySeconds "15": is set with no health check`},
	})

	d := okDeployment()
	d.Template.Spec.Health = health()
	d.Template.ReadinessInitialDelaySeconds = 15
	out := text(t, deployManifest(d))
	want := []string{"exec:", "command:", `- "/bin/check"`, "initialDelaySeconds: 15", "periodSeconds: 10"}
	if got := trimmedAfter(out, "readinessProbe:", len(want)); !slices.Equal(got, want) {
		t.Errorf("readinessProbe lines = %q, want %q", got, want)
	}
	d.Template.ReadinessInitialDelaySeconds = 0
	if out := text(t, deployManifest(d)); strings.Contains(out, "initialDelaySeconds") {
		t.Errorf("a zero readiness delay wrote a line:\n%s", out)
	}
}

// TestTemplateHostAliasesAndPortNames: the extra hosts are the pod's hostAliases, after
// imagePullSecrets and before nodeSelector, an ip and its hostnames per entry; a port name
// is the first line of its port and an unnamed port writes none (hosts_deployment).
// host-gateway, a host name listed twice, a port name that breaks Kubernetes' rule and a
// port name used twice are refused at their field, and nothing is written.
func TestTemplateHostAliasesAndPortNames(t *testing.T) {
	port := func(name string) workload.Port { return workload.Port{Host: "8080", Container: "8080", Name: name} }
	refuseTemplates(t, []trow{
		{"host-gateway", func(x *kubernetes.Template) {
			x.Spec.ExtraHosts = []workload.ExtraHost{{IP: workload.HostGateway, Hostnames: []string{"gw"}}}
		}, `extraHosts[0].ip "host-gateway": has no Kubernetes form`},
		{"host name twice", func(x *kubernetes.Template) {
			x.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}, {IP: "10.0.0.6", Hostnames: []string{"mq1"}}}
		}, `extraHosts[1].hostnames[0] "mq1": is already listed at extraHosts[0].hostnames[0]`},
		{"port name of 16", func(x *kubernetes.Template) { x.Spec.Ports = []workload.Port{port("abcdefghijklmnop")} },
			"ports[0].name: must be a Kubernetes port name"},
		{"port name in upper case", func(x *kubernetes.Template) { x.Spec.Ports = []workload.Port{port("Mgmt")} },
			"ports[0].name: must be a Kubernetes port name"},
		{"port name twice", func(x *kubernetes.Template) {
			x.Spec.Ports = []workload.Port{port("web"), {Host: "8443", Container: "8443", Name: "web"}}
		}, `ports[1].name "web": is the same port name as ports[0].name`},
	})

	out := readGolden(t, "hosts_deployment")
	inOrder(t, "pod spec", out, []string{"automountServiceAccountToken:", "hostAliases:", "securityContext:", "containers:"})
	want := []string{`- ip: "10.0.0.5"`, "hostnames:", `- "mq1.internal"`, `- "mq1"`, `- ip: "2001:db8::10"`, "hostnames:", `- "mq2.internal"`}
	if got := trimmedAfter(out, "hostAliases:", len(want)); !slices.Equal(got, want) {
		t.Errorf("hostAliases lines = %q, want %q", got, want)
	}
	want = []string{`- name: "management"`, "containerPort: 8080", "- containerPort: 55555"}
	if got := trimmedAfter(out, "ports:", len(want)); !slices.Equal(got, want) {
		t.Errorf("ports lines = %q, want %q", got, want)
	}

	d := okDeployment()
	d.Template.Placement.ImagePullSecrets = []string{"pull"}
	d.Template.Placement.NodeSelector = map[string]string{"zone": "a"}
	d.Template.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}}
	inOrder(t, "hostAliases", text(t, deployManifest(d)), []string{"imagePullSecrets:", "hostAliases:", "nodeSelector:"})
}

// TestPlacementRefusals: pull secrets, node selector, tolerations and affinity.
func TestPlacementRefusals(t *testing.T) {
	tol := func(v kubernetes.Toleration) func(*kubernetes.Template) {
		return func(x *kubernetes.Template) { x.Placement.Tolerations = []kubernetes.Toleration{v} }
	}
	refuseTemplates(t, []trow{
		{"bad pull secret", func(x *kubernetes.Template) { x.Placement.ImagePullSecrets = []string{"A_"} }, "imagePullSecrets[0]"},
		{"repeated pull secret", func(x *kubernetes.Template) {
			x.Placement.ImagePullSecrets = []string{"a", "a"}
		}, "imagePullSecrets[1]: is the same Secret as placement.imagePullSecrets[0]"},
		{"bad node selector key", func(x *kubernetes.Template) { x.Placement.NodeSelector = map[string]string{"-": "v"} }, "nodeSelector.key"},
		{"bad node selector value", func(x *kubernetes.Template) { x.Placement.NodeSelector = map[string]string{"k": "a b"} }, "nodeSelector.value"},
		{"empty toleration", tol(kubernetes.Toleration{}), "tolerations[0]: is empty"},
		{"bad operator", tol(kubernetes.Toleration{Key: "k", Operator: "Not"}), "tolerations[0].operator"},
		{"bad effect", tol(kubernetes.Toleration{Key: "k", Effect: "Never"}), "tolerations[0].effect"},
		{"Exists with a value", tol(kubernetes.Toleration{Key: "k", Operator: "Exists", Value: "v"}), "tolerations[0].value: is set"},
		{"control in key", tol(kubernetes.Toleration{Key: "k\x00"}), "tolerations[0].key"},
		{"affinity the writer refuses", func(x *kubernetes.Template) {
			x.Placement.Affinity = writer.Map(writer.KV("podAffinity", writer.Interp("X")))
		}, "placement.affinity"},
	})

	d := okDeployment()
	d.Template.Placement.Tolerations = []kubernetes.Toleration{{Key: "k", Effect: "PreferNoSchedule"}}
	d.Template.Placement.Affinity = writer.EmptyMap()
	out := text(t, deployManifest(d))
	for _, want := range []string{"operator: Equal\n", "effect: PreferNoSchedule\n", "affinity: {}\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "tolerationSeconds") {
		t.Errorf("an unset Seconds wrote a line")
	}
}

// TestPlacementRunAs: the pod's user writes runAsUser and fsGroup, and the zero value none.
func TestPlacementRunAs(t *testing.T) {
	d := okDeployment()
	d.Template.Placement.RunAs = runAs(0, 0)
	out := text(t, deployManifest(d))
	if !strings.Contains(out, "      securityContext:\n        runAsUser: 0\n        fsGroup: 0\n        seccompProfile:\n") {
		t.Errorf("a stated 0:0 is not written:\n%s", out)
	}
}

// TestTolerationSecondsZero: a stated 0 is a value and is written.
func TestTolerationSecondsZero(t *testing.T) {
	zero := int64(0)
	d := okDeployment()
	d.Template.Placement.Tolerations = []kubernetes.Toleration{{Key: "k", Operator: "Exists", Seconds: &zero}}
	if out := text(t, deployManifest(d)); !strings.Contains(out, "tolerationSeconds: 0\n") {
		t.Errorf("tolerationSeconds 0 not written:\n%s", out)
	}
}

// TestInitRefusals: an init container refuses an identity, a bad Spec, each field with no
// init form, a bad command token, a repeated container name and an unknown mount volume;
// a bad Template identity is reported once, not again for each init container.
func TestInitRefusals(t *testing.T) {
	mkInit := func(f func(*kubernetes.Init)) func(*kubernetes.Template) {
		return func(x *kubernetes.Template) {
			in := kubernetes.Init{Spec: initSpec()}
			f(&in)
			x.Init = []kubernetes.Init{in}
		}
	}
	refuseTemplates(t, []trow{
		{"identity", mkInit(func(i *kubernetes.Init) { i.Spec.Identity = connectorIdentity() }), "init[0].identity"},
		{"bad image", mkInit(func(i *kubernetes.Init) { i.Spec.Image.Tag = "" }), "init[0].image"},
		{"ports", mkInit(func(i *kubernetes.Init) { i.Spec.Ports = []workload.Port{{Host: "1", Container: "1"}} }), "init[0].ports"},
		{"health", mkInit(func(i *kubernetes.Init) {
			i.Spec.Health = &workload.Health{Test: []string{"x"}, Interval: 1, Timeout: 1, Retries: 1}
		}), "init[0].health"},
		{"labels", mkInit(func(i *kubernetes.Init) { i.Spec.Labels = []workload.Label{{Key: "k", Value: "v"}} }), "init[0].labels"},
		{"restart", mkInit(func(i *kubernetes.Init) { i.Spec.Restart = "Always" }), "init[0].restart"},
		{"secrets", mkInit(func(i *kubernetes.Init) { i.Spec.Secrets = credSecrets() }), "init[0].secrets"},
		{"configs", mkInit(func(i *kubernetes.Init) {
			i.Spec.Configs = []workload.Config{{Name: "c", Target: "/etc/c", Content: "x"}}
		}), "init[0].configs"},
		{"memory", mkInit(func(i *kubernetes.Init) { i.Spec.Memory = "1Gi" }), "init[0].memory"},
		{"cpu", mkInit(func(i *kubernetes.Init) { i.Spec.CPU = "500m" }), "init[0].cpu: has no form on an init container"},
		{"extra hosts", mkInit(func(i *kubernetes.Init) {
			i.Spec.ExtraHosts = []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1"}}}
		}), "init[0].extraHosts: has no form on an init container"},
		{"command token", mkInit(func(i *kubernetes.Init) { i.Command = []string{"ok", "bad\x00"} }), "init[0].command[1]"},
		{"same name as the container", mkInit(func(i *kubernetes.Init) { i.Spec.Name = "app" }), "init[0].name: is the same container name"},
		{"unknown mount volume", mkInit(func(i *kubernetes.Init) {
			i.Mounts = []kubernetes.VolumeMount{{Volume: "nope", Path: "/x"}}
		}), "init[0].mounts[0].volume"},
	})

	// Two init containers may not share a name; the same path in two containers is fine.
	d := okDeployment()
	d.Template.Placement.Volumes = []kubernetes.Volume{{Name: "w"}}
	a, b := initSpec(), initSpec()
	a.Name, b.Name = "one", "one"
	m := []kubernetes.VolumeMount{{Volume: "w", Path: "/w"}}
	d.Template.Init = []kubernetes.Init{{Spec: a, Mounts: m}, {Spec: b, Mounts: m}}
	err := refuse(t, "two inits, one name", deployManifest(d))
	if !strings.Contains(err.Error(), "init[1].name: is the same container name as init[0].name") {
		t.Errorf("repeated init name: %v", err)
	}
	b.Name = "two"
	d.Template.Init[1].Spec = b
	d.Template.Mounts = m
	text(t, deployManifest(d))

	// A bad Template identity is reported once, not again for each init container.
	d = okDeployment()
	d.Template.Spec.Identity.Tool = ""
	d.Template.Init = []kubernetes.Init{{Spec: initSpec()}}
	err = refuse(t, "bad identity with an init", deployManifest(d))
	if n := strings.Count(err.Error(), "identity.tool"); n != 1 {
		t.Errorf("the Template identity is reported %d times, want once: %v", n, err)
	}
}

// TestExtras: an extra is written last, and an empty key, a denied key, a repeat and a value
// the writer refuses are each refused; a key is echoed only when it is denied.
func TestExtras(t *testing.T) {
	set := func(k string, v writer.Node) kubernetes.Setting { return kubernetes.Setting{Key: k, Value: v} }
	one := writer.Int(1)
	refuseTemplates(t, []trow{
		{"empty pod key", func(x *kubernetes.Template) { x.Extra = []kubernetes.Setting{set("", one)} }, "extra[0]: the key is empty"},
		{"denied pod key", func(x *kubernetes.Template) { x.Extra = []kubernetes.Setting{set("hostNetwork", one)} }, `extra[0] "hostNetwork"`},
		{"denied own pod key", func(x *kubernetes.Template) { x.Extra = []kubernetes.Setting{set("containers", one)} }, `extra[0] "containers"`},
		{"repeated pod key", func(x *kubernetes.Template) {
			x.Extra = []kubernetes.Setting{set("dnsPolicy", one), set("dnsPolicy", one)}
		}, "extra[1]: repeats the key of extra[0]"},
		{"pod value the writer refuses", func(x *kubernetes.Template) {
			x.Extra = []kubernetes.Setting{set("dnsPolicy", writer.Interp("X"))}
		}, "extra[0]"},
		{"bad pod key grammar", func(x *kubernetes.Template) { x.Extra = []kubernetes.Setting{set("a-b", one)} }, "extra[0]"},
		{"empty container key", func(x *kubernetes.Template) { x.ContainerExtra = []kubernetes.Setting{set("", one)} }, "containerExtra[0]: the key is empty"},
		{"denied container key", func(x *kubernetes.Template) { x.ContainerExtra = []kubernetes.Setting{set("lifecycle", one)} }, `containerExtra[0] "lifecycle"`},
		{"repeated container key", func(x *kubernetes.Template) {
			x.ContainerExtra = []kubernetes.Setting{set("stdin", writer.Bool(true)), set("stdin", writer.Bool(true))}
		}, "containerExtra[1]: repeats the key"},
	})

	d := okDeployment()
	d.Template.Extra = []kubernetes.Setting{{Key: "dnsPolicy", Value: writer.Str("Default")}, {Key: "enableServiceLinks", Value: writer.Bool(false)}}
	d.Template.ContainerExtra = []kubernetes.Setting{{Key: "stdin", Value: writer.Bool(true)}}
	out := text(t, deployManifest(d))
	inOrder(t, "extras", out, []string{"        image:", "        stdin: true\n", "      dnsPolicy: \"Default\"\n", "      enableServiceLinks: false\n"})
}

// TestSecretVolumesProjected: secrets of one volume are one projected volume mounted at
// their directory with defaultMode 0400 bare, one source per Secret name.
func TestSecretVolumesProjected(t *testing.T) {
	d := okDeployment()
	d.Template.Spec.Secrets = credSecrets()
	out := text(t, deployManifest(d))
	for _, want := range []string{
		"defaultMode: 0400\n", `mountPath: "/run/creds"`, `path: "user"`, `path: "pass"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "defaultMode: 400") || strings.Count(out, "- secret:") != 1 {
		t.Errorf("the projected volume is wrong:\n%s", out)
	}
}

// TestSecretFailingItsCheckIsLeftOut: a Secret that fails its own check is reported at its own
// field and declares no volume or directory, so a mount at the directory it would have had is
// not refused as well.
func TestSecretFailingItsCheckIsLeftOut(t *testing.T) {
	d := okDeployment()
	d.Template.Spec.Secrets = []workload.Secret{{Name: "creds", Target: "/run/creds/user", Key: "USER", Volume: "A_"}}
	d.Template.Placement.Volumes = []kubernetes.Volume{{Name: "data"}}
	d.Template.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "/run/creds"}}
	err := refuse(t, "bad secret", deployManifest(d))
	if !strings.Contains(err.Error(), "secrets[0].volume") || strings.Contains(err.Error(), "directory of Secret volume") {
		t.Errorf("a Secret that failed its own check is read again: %v", err)
	}
}

// TestInitEnv: an init container carries its own env list, TZ first and each value with '$'
// doubled, before the containers list.
func TestInitEnv(t *testing.T) {
	d := okDeployment()
	in := kubernetes.Init{Spec: initSpec()}
	in.Spec.Timezone = "UTC"
	in.Spec.Env = []workload.EnvVar{{Name: "A", Value: "a$b"}}
	d.Template.Init = []kubernetes.Init{in}
	out := text(t, deployManifest(d))
	inOrder(t, "init env", out, []string{
		"      initContainers:\n", "        env:\n",
		"        - name: \"TZ\"\n", "          value: \"UTC\"\n",
		"        - name: \"A\"\n", "          value: \"a$$b\"\n",
		"      containers:\n",
	})
}
