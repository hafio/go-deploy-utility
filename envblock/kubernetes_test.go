package envblock

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/kube"
)

// TestKubernetesCheck: a good set has no problem, and each row gives exactly one problem on the
// key it names.
func TestKubernetesCheck(t *testing.T) {
	if ps := goodKube().Check(); len(ps) != 0 {
		t.Fatalf("a good set gave %v", ps)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*KubernetesEnv)
		key    string
		text   string
		hidden string
	}{
		{"image", func(e *KubernetesEnv) { e.Image.Name = "Bad" }, "image.name", "the repository must be", ""},
		{"timezone", func(e *KubernetesEnv) { e.Timezone = "Mars Base" }, "timezone", "must be an IANA time zone name", "Mars"},
		{"cli", func(e *KubernetesEnv) { e.Kubernetes.CLI = "kubeadm" }, "kubernetes.cli",
			"must be empty, kubectl or oc; no other program is accepted", "kubeadm"},
		{"contextFile tilde", func(e *KubernetesEnv) { e.Kubernetes.ContextFile = "~/.kube/config" }, "kubernetes.contextFile",
			"starts with '~'", ""},
		{"contextFile space", func(e *KubernetesEnv) { e.Kubernetes.ContextFile = "/my dir/config" }, "kubernetes.contextFile",
			"contains whitespace", "my dir"},
		{"contextFile dash", func(e *KubernetesEnv) { e.Kubernetes.ContextFile = "-secretfile" }, "kubernetes.contextFile",
			"starts with '-', which kubectl would read as a flag", "secretfile"},
		{"context", func(e *KubernetesEnv) { e.Kubernetes.Context = "a b" }, "kubernetes.context", "is not a context name",
			"a b"},
		{"first refusal: cli before the rest", func(e *KubernetesEnv) {
			e.Kubernetes.CLI, e.Kubernetes.ContextFile, e.Kubernetes.Context = "x", "~/c", "-y"
		}, "kubernetes.cli", "must be empty, kubectl or oc", ""},
		{"first refusal: file before context", func(e *KubernetesEnv) {
			e.Kubernetes.ContextFile, e.Kubernetes.Context = "~/c", "-y"
		}, "kubernetes.contextFile", "starts with '~'", ""},
		{"first refusal: dash file before context", func(e *KubernetesEnv) {
			e.Kubernetes.ContextFile, e.Kubernetes.Context = "-c", "-y"
		}, "kubernetes.contextFile", "starts with '-'", ""},
		{"name empty", func(e *KubernetesEnv) { e.Kubernetes.Name = "" }, "kubernetes.name", "is empty", ""},
		{"name", func(e *KubernetesEnv) { e.Kubernetes.Name = "Bad_Name" }, "kubernetes.name", "must be a DNS label", "Bad_Name"},
		{"namespace empty", func(e *KubernetesEnv) { e.Kubernetes.Namespace = "" }, "kubernetes.namespace", "is empty", ""},
		{"namespace", func(e *KubernetesEnv) { e.Kubernetes.Namespace = "Bad_Ns" }, "kubernetes.namespace", "must be a DNS label",
			"Bad_Ns"},
		{"pull policy", func(e *KubernetesEnv) { e.Kubernetes.ImagePullPolicy = "sometimes" }, "kubernetes.imagePullPolicy",
			"is not a Kubernetes pull policy (the value is not shown)", "sometimes"},
		{"replicas zero", func(e *KubernetesEnv) { e.Replicas = ptr(0) }, "kubernetes.replicas", `"0": must be 1 or more`, ""},
		{"replicas negative", func(e *KubernetesEnv) { e.Replicas = ptr(-3) }, "kubernetes.replicas", `"-3": must be 1 or more`, ""},
		{"memory", func(e *KubernetesEnv) { e.Resources.Memory = "512m" }, "kubernetes.resources.memory",
			"is a milli, micro or nano quantity", ""},
		{"cpu", func(e *KubernetesEnv) { e.CPU = ptr("0") }, "kubernetes.resources.cpu", "is zero", ""},
		{"cpu grammar", func(e *KubernetesEnv) { e.CPU = ptr("lots") }, "kubernetes.resources.cpu", "must be a number", "lots"},
		{"extra host ip", func(e *KubernetesEnv) { e.ExtraHosts[0].IP = "nope" }, "extraHosts[0].ip",
			"is not an IPv4 or IPv6 address", "nope"},
		{"extra host ip empty", func(e *KubernetesEnv) { e.ExtraHosts[0].IP = "" }, "extraHosts[0].ip", "is empty", ""},
		{"extra host no names", func(e *KubernetesEnv) { e.ExtraHosts[0].Hostnames = nil }, "extraHosts[0].hostnames",
			"is empty", ""},
		{"extra host name", func(e *KubernetesEnv) { e.ExtraHosts[0].Hostnames[0] = "Bad_Name" },
			"extraHosts[0].hostnames[0]", "must be a DNS-1123 host name", "Bad_Name"},
		{"extra host name repeated", func(e *KubernetesEnv) {
			e.ExtraHosts = append(e.ExtraHosts, ExtraHost{IP: "10.0.0.6", Hostnames: []string{"mq1.internal"}})
		}, "extraHosts[1].hostnames[0]", `"mq1.internal": is already listed at extraHosts[0].hostnames[0]`, ""},
		{"credentials secret", func(e *KubernetesEnv) { e.Secrets.Credentials.Existing = "Bad_Secret" },
			"kubernetes.secrets.credentials.existing", "must be at most 253 letters", "Bad_Secret"},
		{"pull secret", func(e *KubernetesEnv) { e.Secrets.ImagePull.Existing = "-x" }, "kubernetes.secrets.imagePull.existing",
			"must be at most 253 letters", ""},
		{"pull secret and image user", func(e *KubernetesEnv) { e.Image.User = "robot-account" },
			"kubernetes.secrets.imagePull.existing", "names a Secret while image.user, image.userEnv, image.pass or " +
				"image.passEnv also give a registry account: keep one", "robot-account"},
		{"pull secret and image passEnv", func(e *KubernetesEnv) { e.Image.PassEnv = "REGISTRY_PASS" },
			"kubernetes.secrets.imagePull.existing", "remove the name to have the tool build the Secret", "REGISTRY_PASS"},
		{"pod uid", func(e *KubernetesEnv) { e.SecurityContext.RunAsUser = "abc" }, "kubernetes.securityContext.runAsUser",
			"must be a plain decimal number", "abc"},
		{"pod uid leading zero", func(e *KubernetesEnv) { e.SecurityContext.RunAsUser = "01" }, "kubernetes.securityContext.runAsUser",
			"must be a plain decimal number", ""},
		{"pod fsGroup range", func(e *KubernetesEnv) { e.SecurityContext.FSGroup = "2147483648" },
			"kubernetes.securityContext.fsGroup", `"2147483648": is above 2147483647`, ""},
		{"pod fsGroup missing", func(e *KubernetesEnv) { e.SecurityContext.FSGroup = "" }, "kubernetes.securityContext.fsGroup",
			"is not stated while kubernetes.securityContext.runAsUser is: state both or neither (the word default on both " +
				"writes none)", ""},
		{"pod fsGroup default", func(e *KubernetesEnv) { e.SecurityContext.FSGroup = "default" }, "kubernetes.securityContext.fsGroup",
			"is not stated while kubernetes.securityContext.runAsUser is", ""},
		{"pod uid missing", func(e *KubernetesEnv) { e.SecurityContext.RunAsUser = "" }, "kubernetes.securityContext.runAsUser",
			"is not stated while kubernetes.securityContext.fsGroup is: state both or neither", ""},
		{"container gid missing", func(e *KubernetesEnv) { e.ContainerSecurity.RunAsGroup = "" },
			"kubernetes.containerSecurity.runAsGroup",
			"is not stated while kubernetes.containerSecurity.runAsUser is: state both or neither", ""},
		{"container uid missing", func(e *KubernetesEnv) { e.ContainerSecurity.RunAsUser = "default" },
			"kubernetes.containerSecurity.runAsUser",
			"is not stated while kubernetes.containerSecurity.runAsGroup is: state both or neither", ""},
		{"container gid invalid, pair complete", func(e *KubernetesEnv) { e.ContainerSecurity.RunAsGroup = "x" },
			"kubernetes.containerSecurity.runAsGroup", "must be a plain decimal number", ""},
		{"spread", func(e *KubernetesEnv) { e.Placement.Spread = "sideways" }, "kubernetes.placement.spread",
			"is not one of none, preferred or required", "sideways"},
		{"service type", func(e *KubernetesEnv) { e.Service.Type = "ExternalName" }, "kubernetes.service.type",
			`"ExternalName": is refused`, ""},
		{"service type unknown", func(e *KubernetesEnv) { e.Service.Type = "Weird" }, "kubernetes.service.type",
			"is not a Service type M writes (the value is not shown)", "Weird"},
		{"port zero", func(e *KubernetesEnv) { e.Service.Ports[1].Port = 0 }, "kubernetes.service.ports[1].port",
			`"0": is outside 1 to 65535`, ""},
		{"port high", func(e *KubernetesEnv) { e.Service.Ports[0].Port = 65536 }, "kubernetes.service.ports[0].port",
			`"65536": is outside 1 to 65535`, ""},
		{"targetPort negative", func(e *KubernetesEnv) { e.Service.Ports[0].TargetPort = -1 },
			"kubernetes.service.ports[0].targetPort", `"-1": is outside 0 to 65535`, ""},
		{"targetPort high", func(e *KubernetesEnv) { e.Service.Ports[1].TargetPort = 70000 },
			"kubernetes.service.ports[1].targetPort", `"70000": is outside 0 to 65535`, ""},
		{"protocol", func(e *KubernetesEnv) { e.Service.Ports[0].Protocol = "SCTP" }, "kubernetes.service.ports[0].protocol",
			"must be empty, TCP or UDP (the value is not shown)", "SCTP"},
		{"name required with several", func(e *KubernetesEnv) { e.Service.Ports[1].Name = "" }, "kubernetes.service.ports[1].name",
			"is empty: name every port when a Service has several", ""},
		{"name label", func(e *KubernetesEnv) { e.Service.Ports[1].Name = "Bad_Name" }, "kubernetes.service.ports[1].name",
			"must be a DNS label", "Bad_Name"},
		{"name repeated", func(e *KubernetesEnv) { e.Service.Ports[1].Name = "http" }, "kubernetes.service.ports[1].name",
			"is repeated", "http"},
		{"port and protocol repeated", func(e *KubernetesEnv) { e.Service.Ports[1].Port, e.Service.Ports[1].Protocol = 80, "TCP" },
			"kubernetes.service.ports[1].port", "repeats the port and protocol of kubernetes.service.ports[0]", ""},
		{"port repeated, one protocol empty", func(e *KubernetesEnv) { e.Service.Ports[1].Port = 80 },
			"kubernetes.service.ports[1].port", "repeats the port and protocol of kubernetes.service.ports[0]", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := goodKube()
			tc.mutate(&e)
			ps := e.Check()
			wantOne(t, ps, tc.key, tc.text, tc.hidden)
			if _, err := e.Spec(); err == nil || err.Error() != ps[0].Error() {
				t.Errorf("Spec error = %v, want %v", err, ps[0])
			}
		})
	}
}

// TestKubernetesStatesNothing: the empty string and the word default state no id on both keys of
// a pair; a pair, a single unnamed port, the same port with another protocol, targetPort 0, an
// empty cpu, a pull Secret alone, an image account alone and the absent optional keys are fine.
func TestKubernetesStatesNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*KubernetesEnv)
	}{
		{"empty pairs", func(e *KubernetesEnv) {
			e.SecurityContext, e.ContainerSecurity = SecurityContext{}, ContainerSecurity{}
		}},
		{"default pairs", func(e *KubernetesEnv) {
			e.SecurityContext = SecurityContext{RunAsUser: "default", FSGroup: "default"}
			e.ContainerSecurity = ContainerSecurity{RunAsUser: "default", RunAsGroup: "default"}
		}},
		{"mixed pair", func(e *KubernetesEnv) { e.SecurityContext = SecurityContext{FSGroup: "default"} }},
		{"zero ids", func(e *KubernetesEnv) { e.ContainerSecurity = ContainerSecurity{RunAsUser: "0", RunAsGroup: "0"} }},
		{"one unnamed", func(e *KubernetesEnv) { e.Service.Ports = []ServicePort{{Port: 80}} }},
		{"no ports", func(e *KubernetesEnv) { e.Service.Ports = nil }},
		{"same port, other protocol", func(e *KubernetesEnv) { e.Service.Ports[1].Port, e.Service.Ports[1].Protocol = 80, "UDP" }},
		{"no type", func(e *KubernetesEnv) { e.Service.Type = "" }},
		{"empty cpu", func(e *KubernetesEnv) { e.CPU = ptr("") }},
		{"optional nil", func(e *KubernetesEnv) { e.Replicas, e.CPU, e.ReadOnlyRootFilesystem = nil, nil, nil }},
		{"no extra hosts", func(e *KubernetesEnv) { e.ExtraHosts = nil }},
		{"a host gateway entry", func(e *KubernetesEnv) { e.ExtraHosts = goodHosts() }},
		{"one replica", func(e *KubernetesEnv) { e.Replicas = ptr(1) }},
		{"no spread", func(e *KubernetesEnv) { e.Placement.Spread = "" }},
		{"oc and no files", func(e *KubernetesEnv) {
			e.Kubernetes.CLI, e.Kubernetes.ContextFile, e.Kubernetes.Context = "oc", "", ""
		}},
		{"no secrets", func(e *KubernetesEnv) { e.Secrets = Secrets{} }},
		{"pull secret alone", func(e *KubernetesEnv) { e.Secrets.ImagePull.Existing = "app-pull" }},
		{"image account alone", func(e *KubernetesEnv) {
			e.Secrets.ImagePull = Existing{}
			e.Image.User, e.Image.Pass = "robot", "s3cret"
		}},
		{"no memory", func(e *KubernetesEnv) { e.Resources.Memory = "" }},
		{"no timezone", func(e *KubernetesEnv) { e.Timezone = "" }},
		{"no pull policy", func(e *KubernetesEnv) { e.Kubernetes.ImagePullPolicy = "" }},
	} {
		e := goodKube()
		tc.mutate(&e)
		if ps := e.Check(); len(ps) != 0 {
			t.Errorf("%s: %v", tc.name, ps)
		}
	}
	for _, spread := range []string{"none", "preferred", "required"} {
		e := goodKube()
		e.Placement.Spread = spread
		if ps := e.Check(); len(ps) != 0 {
			t.Errorf("spread %q: %v", spread, ps)
		}
	}
	for _, typ := range []string{"ClusterIP", "NodePort", "LoadBalancer"} {
		e := goodKube()
		e.Service.Type = typ
		if ps := e.Check(); len(ps) != 0 {
			t.Errorf("type %q: %v", typ, ps)
		}
	}
}

// TestKubernetesClient: the three keys are written as given.
func TestKubernetesClient(t *testing.T) {
	want := kube.Config{CLI: "kubectl", ContextFile: "/etc/kube/config", Context: "remote"}
	if got := goodKube().Client(); got != want {
		t.Errorf("Client() = %+v, want %+v", got, want)
	}
}

// TestKubernetesSpec: the mapped fields; the container pair as RunAs; Root only when the optional
// key is there.
func TestKubernetesSpec(t *testing.T) {
	spec, err := goodKube().Spec()
	if err != nil {
		t.Fatal(err)
	}
	if spec.Name != "app" || spec.Image != (workload.Image{Registry: "ghcr.io", Repository: "team/app", Tag: "1.0.0"}) ||
		spec.PullPolicy != "IfNotPresent" || spec.RunAs.String() != "1000:3000" || spec.Timezone != "UTC" ||
		spec.Memory != "512Mi" || spec.CPU != "500m" || spec.Root != workload.RootReadOnly ||
		!reflect.DeepEqual(spec.ExtraHosts, specHosts()[:1]) {
		t.Errorf("Spec = %+v", spec)
	}
	for _, cpu := range []*string{nil, ptr("")} {
		e := goodKube()
		e.CPU = cpu
		if spec, err := e.Spec(); err != nil || spec.CPU != "" {
			t.Errorf("CPU for %v = %q, %v; want none", cpu, spec.CPU, err)
		}
	}
	for _, tc := range []struct {
		root *bool
		want workload.RootFS
	}{{nil, workload.RootUnset}, {ptr(true), workload.RootReadOnly}, {ptr(false), workload.RootWritable}} {
		e := goodKube()
		e.ReadOnlyRootFilesystem = tc.root
		if spec, err := e.Spec(); err != nil || spec.Root != tc.want {
			t.Errorf("Root for %v = %v, %v; want %v", tc.root, spec.Root, err, tc.want)
		}
	}
	e := goodKube()
	e.SecurityContext, e.ContainerSecurity = SecurityContext{}, ContainerSecurity{}
	if spec, err := e.Spec(); err != nil || spec.RunAs.Stated() {
		t.Errorf("no ids: RunAs = %+v, %v", spec.RunAs, err)
	}
	e.Kubernetes.Name = ""
	if spec, err := e.Spec(); err == nil || spec.Name != "" {
		t.Errorf("a bad set has a Spec: %+v, %v", spec, err)
	}
}

// TestKubernetesHostGatewayEntries: an entry at host-gateway has no form on Kubernetes, so Check
// does not report it and Spec leaves it out, whatever its place in the list; its names are still
// checked and still count for the once-only rule; an entry that has no address is not a gateway
// entry.
func TestKubernetesHostGatewayEntries(t *testing.T) {
	e := goodKube()
	e.ExtraHosts = []ExtraHost{
		{IP: workload.HostGateway, Hostnames: []string{"host.internal"}},
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal"}},
		{IP: workload.HostGateway, Hostnames: []string{"other.internal"}},
		{IP: "2001:db8::5", Hostnames: []string{"mq2.internal"}},
	}
	spec, err := e.Spec()
	want := []workload.ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal"}}, {IP: "2001:db8::5", Hostnames: []string{"mq2.internal"}},
	}
	if ps := e.Check(); len(ps) != 0 || err != nil || !reflect.DeepEqual(spec.ExtraHosts, want) {
		t.Errorf("Check = %v, Spec = %+v, %v; want no problem and %+v", ps, spec.ExtraHosts, err, want)
	}

	e.ExtraHosts = e.ExtraHosts[:1]
	if spec, err := e.Spec(); err != nil || spec.ExtraHosts != nil {
		t.Errorf("only a gateway entry: ExtraHosts = %v, %v; want none", spec.ExtraHosts, err)
	}

	e.ExtraHosts = []ExtraHost{{IP: workload.HostGateway, Hostnames: []string{"a.internal", "Bad_Name"}},
		{IP: workload.HostGateway}, {IP: "10.0.0.5", Hostnames: []string{"a.internal"}}}
	ps := e.Check()
	if got := keysOf(ps); strings.Join(got, " ") != "extraHosts[0].hostnames[1] extraHosts[1].hostnames extraHosts[2].hostnames[0]" {
		t.Fatalf("keys = %v", got)
	}
	if !strings.Contains(ps[2].Error(), `"a.internal": is already listed at extraHosts[0].hostnames[0]`) {
		t.Errorf("the name of a gateway entry does not count: %v", ps[2])
	}
	if spec, err := e.Spec(); err == nil || len(spec.ExtraHosts) != 0 {
		t.Errorf("a bad list has a Spec: %+v, %v", spec.ExtraHosts, err)
	}
}

// TestKubernetesUnwrittenNothingWithoutGateway: no entry, and entries at plain addresses, leave
// nothing unwritten.
func TestKubernetesUnwrittenNothingWithoutGateway(t *testing.T) {
	e := goodKube()
	e.ExtraHosts = nil
	if ps := e.Unwritten(); ps != nil {
		t.Errorf("no entries: Unwritten = %v, want nil", ps)
	}
	e.ExtraHosts = []ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal"}},
		{IP: "2001:db8::5", Hostnames: []string{"mq2.internal"}},
		{IP: "host-gateway2", Hostnames: []string{"mq3.internal"}},
	}
	if ps := e.Unwritten(); ps != nil {
		t.Errorf("plain addresses: Unwritten = %v, want nil", ps)
	}
}

// TestKubernetesUnwrittenOneProblemPerGatewayEntry: each entry at host-gateway is one problem at
// the key of its own ip, in list order, whose text starts with the key and says what to write
// instead; for the same set Check has nothing to report and Spec holds the address entry only.
func TestKubernetesUnwrittenOneProblemPerGatewayEntry(t *testing.T) {
	e := goodKube()
	e.ExtraHosts = []ExtraHost{
		{IP: workload.HostGateway, Hostnames: []string{"host.internal"}},
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal"}},
		{IP: workload.HostGateway, Hostnames: []string{"other.internal"}},
	}
	ps := e.Unwritten()
	if got := strings.Join(keysOf(ps), " "); got != "extraHosts[0].ip extraHosts[2].ip" {
		t.Fatalf("keys = %q, want extraHosts[0].ip extraHosts[2].ip", got)
	}
	for _, p := range ps {
		if !strings.HasPrefix(p.Error(), p.Key+" ") {
			t.Errorf("text %q does not start with its key %q", p.Error(), p.Key)
		}
		for _, want := range []string{workload.HostGateway, "no form on Kubernetes", "hostAliases", "write the host's address"} {
			if !strings.Contains(p.Error(), want) {
				t.Errorf("text %q does not hold %q", p.Error(), want)
			}
		}
	}
	if cs := e.Check(); len(cs) != 0 {
		t.Errorf("Check = %v, want no problem for a gateway entry", cs)
	}
	spec, err := e.Spec()
	want := []workload.ExtraHost{{IP: "10.0.0.5", Hostnames: []string{"mq1.internal"}}}
	if err != nil || !reflect.DeepEqual(spec.ExtraHosts, want) {
		t.Errorf("Spec.ExtraHosts = %+v, %v; want %+v", spec.ExtraHosts, err, want)
	}
}

// TestKubernetesRunAs: the pod pair is runAsUser and fsGroup, the container pair runAsUser and
// runAsGroup, and each returns the problems of its own keys only.
func TestKubernetesRunAs(t *testing.T) {
	e := goodKube()
	pod, err := e.PodRunAs()
	if err != nil || pod.UID() != 1000 || pod.GID() != 2000 || !pod.Stated() {
		t.Errorf("PodRunAs = %+v, %v", pod, err)
	}
	ctr, err := e.ContainerRunAs()
	if err != nil || ctr.UID() != 1000 || ctr.GID() != 3000 {
		t.Errorf("ContainerRunAs = %+v, %v", ctr, err)
	}

	e.SecurityContext = SecurityContext{RunAsUser: "default", FSGroup: ""}
	if pod, err := e.PodRunAs(); err != nil || pod.Stated() {
		t.Errorf("PodRunAs with nothing stated = %+v, %v", pod, err)
	}

	e.SecurityContext.RunAsUser = "7"
	pod, err = e.PodRunAs()
	var p Problem
	if !errors.As(err, &p) || p.Key != "kubernetes.securityContext.fsGroup" || pod.Stated() {
		t.Errorf("PodRunAs with half a pair = %+v, %v", pod, err)
	}
	if _, err := e.ContainerRunAs(); err != nil {
		t.Errorf("ContainerRunAs saw a pod problem: %v", err)
	}
	e.ContainerSecurity.RunAsGroup = "x"
	if _, err := e.ContainerRunAs(); !errors.As(err, &p) || p.Key != "kubernetes.containerSecurity.runAsGroup" {
		t.Errorf("ContainerRunAs = %v", err)
	}
	if _, err := e.PodRunAs(); !errors.As(err, &p) || p.Key != "kubernetes.securityContext.fsGroup" {
		t.Errorf("PodRunAs = %v", err)
	}
}

// TestKubernetesServicePorts: each entry becomes a kubernetes.ServicePort with a targetPort of
// 0 filled in by the port; the error is the first problem of the entries and nothing else.
func TestKubernetesServicePorts(t *testing.T) {
	e := goodKube()
	got, err := e.ServicePorts()
	want := []kubernetes.ServicePort{
		{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"},
		{Name: "metrics", Port: 9090, TargetPort: 9090},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ServicePorts = %+v, %v; want %+v", got, err, want)
	}
	e.Service.Ports = nil
	if got, err := e.ServicePorts(); err != nil || len(got) != 0 {
		t.Errorf("no ports: %+v, %v", got, err)
	}
	e = goodKube()
	e.Kubernetes.Name = ""
	if _, err := e.ServicePorts(); err != nil {
		t.Errorf("ServicePorts saw a problem outside the ports: %v", err)
	}
	e.Service.Ports[1].Port = 0
	e.Service.Ports[0].Protocol = "SCTP"
	var p Problem
	if _, err := e.ServicePorts(); !errors.As(err, &p) || p.Key != "kubernetes.service.ports[0].protocol" {
		t.Errorf("ServicePorts error = %v", err)
	}
}

// TestKubernetesCheckOrder: with every key wrong, the problems come in the order of Tree.
func TestKubernetesCheckOrder(t *testing.T) {
	e := goodKube()
	e.Image = Image{ImageRef: ImageRef{Name: "Bad", Tag: "t"}, PassEnv: "$X"}
	e.Timezone = "Mars Base"
	e.Kubernetes = Kubernetes{CLI: "x", ContextFile: "~/c", Context: "-y", Name: "", Namespace: "Bad", ImagePullPolicy: "no"}
	e.ExtraHosts = []ExtraHost{{IP: "x"}}
	e.Replicas, e.CPU = ptr(0), ptr("0")
	e.Resources.Memory = "512m"
	e.Secrets = Secrets{Credentials: Existing{"Bad_1"}, ImagePull: Existing{"Bad_2"}}
	e.SecurityContext = SecurityContext{RunAsUser: "x", FSGroup: ""}
	e.ContainerSecurity = ContainerSecurity{RunAsUser: "", RunAsGroup: "1"}
	e.Placement.Spread = "no"
	e.Service = Service{Type: "no", Ports: []ServicePort{{Port: 0, TargetPort: -1, Protocol: "no"}, {Name: "Bad"}}}
	want := []string{
		"image.name", "image.passEnv", "timezone", "extraHosts[0].ip", "extraHosts[0].hostnames", "kubernetes.cli", "kubernetes.name", "kubernetes.namespace",
		"kubernetes.imagePullPolicy", "kubernetes.replicas", "kubernetes.resources.memory", "kubernetes.resources.cpu",
		"kubernetes.secrets.credentials.existing", "kubernetes.secrets.imagePull.existing",
		"kubernetes.secrets.imagePull.existing",
		"kubernetes.securityContext.runAsUser", "kubernetes.securityContext.fsGroup",
		"kubernetes.containerSecurity.runAsUser", "kubernetes.placement.spread", "kubernetes.service.type",
		"kubernetes.service.ports[0].name", "kubernetes.service.ports[0].port", "kubernetes.service.ports[0].targetPort",
		"kubernetes.service.ports[0].protocol", "kubernetes.service.ports[1].name", "kubernetes.service.ports[1].port",
	}
	got := e.Check()
	if strings.Join(keysOf(got), " ") != strings.Join(want, " ") {
		t.Errorf("keys =\n%v\nwant\n%v", keysOf(got), want)
	}
	wantTreeOrder(t, got)
}
