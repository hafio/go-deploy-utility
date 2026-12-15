package envblock

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// ptr returns a pointer to a copy of v.
func ptr[T any](v T) *T { return &v }

func goodImage() Image {
	return Image{ImageRef: ImageRef{Registry: "ghcr.io", Name: "team/app", Tag: "1.0.0"}}
}

func goodHealth() HealthCheck {
	return HealthCheck{Enabled: true, Cmd: []string{"/usr/bin/check", "--quiet"}, Interval: "30s",
		Timeout: "5s", StartPeriod: "10s", Retries: 3}
}

// goodHosts is a list of two entries: an address with two names, and the host gateway. The
// first entry alone is good on every platform; the second has no Kubernetes form.
func goodHosts() []ExtraHost {
	return []ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq2.internal"}},
		{IP: workload.HostGateway, Hostnames: []string{"host.internal"}},
	}
}

// specHosts is goodHosts as a Spec holds them.
func specHosts() []workload.ExtraHost {
	var out []workload.ExtraHost
	for _, h := range goodHosts() {
		out = append(out, workload.ExtraHost{IP: h.IP, Hostnames: h.Hostnames})
	}
	return out
}

// eng is the keys docker and podman share, so one table holds both platforms.
type eng struct {
	Image     Image
	Timezone  string
	Name      string
	Restart   string
	Pull      string
	RunAs     string
	Root      *bool
	Network   Network
	Resources Resources
	Health    *HealthCheck
	CPU       *string
	Hosts     []ExtraHost
}

func goodEng() eng {
	return eng{
		Image: goodImage(), Timezone: "Europe/Paris", Name: "app", Restart: "always", Pull: "missing",
		RunAs: "1000:1000", Root: ptr(true),
		Network:   Network{Mode: "bridge", Ports: []string{"8080:8080", "127.0.0.1:9090:9090/tcp"}},
		Resources: Resources{Memory: "512m", CPUSet: "0-1"}, Health: ptr(goodHealth()), CPU: ptr("1.5"), Hosts: goodHosts(),
	}
}

func (e eng) docker() DockerEnv {
	return DockerEnv{
		Image: e.Image, Timezone: e.Timezone,
		Docker: Docker{CLI: "docker", Compose: "plugin", Context: "remote", ProjectName: "app_stack", Name: e.Name,
			Restart: e.Restart, ImagePullPolicy: e.Pull, RunAs: e.RunAs, ReadOnlyRoot: e.Root},
		Network: e.Network, Resources: e.Resources, Health: e.Health, CPU: e.CPU, ExtraHosts: e.Hosts,
	}
}

func (e eng) podman() PodmanEnv {
	return PodmanEnv{
		Image: e.Image, Timezone: e.Timezone,
		Podman: Podman{CLI: "podman", Name: e.Name, Restart: e.Restart, ImagePullPolicy: e.Pull, RunAs: e.RunAs,
			ReadOnlyRoot: e.Root},
		Network: e.Network, Resources: e.Resources, Health: e.Health, CPU: e.CPU, ExtraHosts: e.Hosts,
	}
}

func goodDocker() DockerEnv { return goodEng().docker() }

func goodPodman() PodmanEnv { return goodEng().podman() }

func goodKube() KubernetesEnv {
	return KubernetesEnv{
		Image: goodImage(), Timezone: "UTC",
		Kubernetes: Kubernetes{CLI: "kubectl", ContextFile: "/etc/kube/config", Context: "remote", Name: "app",
			Namespace: "apps", ImagePullPolicy: "IfNotPresent"},
		Resources:         KubeResources{Memory: "512Mi"},
		Secrets:           Secrets{Credentials: Existing{"app-credentials"}, ImagePull: Existing{"app-pull"}},
		SecurityContext:   SecurityContext{RunAsUser: "1000", FSGroup: "2000"},
		ContainerSecurity: ContainerSecurity{RunAsUser: "1000", RunAsGroup: "3000"},
		Placement:         Placement{Spread: "preferred"},
		Service: Service{Type: "ClusterIP", Ports: []ServicePort{
			{Name: "http", Port: 80, TargetPort: 8080, Protocol: "TCP"}, {Name: "metrics", Port: 9090}}},
		Replicas: ptr(2), CPU: ptr("500m"), ReadOnlyRootFilesystem: ptr(true), ExtraHosts: goodHosts()[:1],
	}
}

// keysOf returns the keys of the problems, in order.
func keysOf(ps []Problem) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Key)
	}
	return out
}

// wantOne holds ps to exactly one problem on key whose text starts with the key and holds text,
// and does not show hidden.
func wantOne(t *testing.T, ps []Problem, key, text, hidden string) {
	t.Helper()
	if len(ps) != 1 {
		t.Fatalf("want one problem on %s, got %d: %v", key, len(ps), ps)
	}
	p := ps[0]
	if p.Key != key {
		t.Errorf("key = %q, want %q (%v)", p.Key, key, p)
	}
	if !strings.HasPrefix(p.Error(), p.Key+" ") && !strings.HasPrefix(p.Error(), p.Key+":") {
		t.Errorf("text %q does not start with its key %q", p.Error(), p.Key)
	}
	if !strings.Contains(p.Error(), text) {
		t.Errorf("text %q does not hold %q", p.Error(), text)
	}
	if hidden != "" && strings.Contains(p.Error(), hidden) {
		t.Errorf("text %q shows %q", p.Error(), hidden)
	}
}

var indexRe = regexp.MustCompile(`\[[0-9]+\]`)

// treeIndex returns the position in Tree of a problem key, or -1.
func treeIndex(key string) int {
	norm := indexRe.ReplaceAllString(key, "[]")
	paths := make([]string, 0, 80)
	for _, k := range Tree() {
		paths = append(paths, k.Path)
	}
	if i := slices.Index(paths, norm); i >= 0 {
		return i
	}
	return slices.Index(paths, strings.TrimSuffix(norm, "[]"))
}

// wantTreeOrder fails when the keys of ps are not in the order of Tree, or one is not in it. The
// entries of a list come one after the other, each with its keys in the order of Tree.
func wantTreeOrder(t *testing.T, ps []Problem) {
	t.Helper()
	last := [3]int{-1, 0, 0}
	for _, p := range ps {
		at := treeIndex(p.Key)
		if at < 0 {
			t.Errorf("problem key %q is not a path of Tree", p.Key)
		}
		pos := [3]int{at, 0, at}
		if m := indexRe.FindStringIndex(p.Key); m != nil {
			n, _ := strconv.Atoi(p.Key[m[0]+1 : m[1]-1])
			pos = [3]int{treeIndex(p.Key[:m[0]]), n, at}
		}
		if slices.Compare(pos[:], last[:]) < 0 {
			t.Errorf("problem %q comes after a later key of the tree: %v", p.Key, keysOf(ps))
		}
		last = pos
	}
}
