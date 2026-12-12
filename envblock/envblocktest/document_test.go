package envblocktest

import (
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/envblock"
	"github.com/hafio/go-deploy-utility/goldentest"
)

// TestSampleMatchesTheGolden: Sample is the committed file testdata/sample.yaml, and is plain
// ASCII.
func TestSampleMatchesTheGolden(t *testing.T) {
	if err := goldentest.File(filepath.Join("testdata", "sample.yaml"), Sample(), false); err != nil {
		t.Error(err)
	}
	if err := goldentest.CheckASCII(Sample()); err != nil {
		t.Error(err)
	}
}

// TestSampleHoldsEveryCommonKey: the sample document has a line for each common key and none
// for an optional one.
func TestSampleHoldsEveryCommonKey(t *testing.T) {
	doc := string(Sample())
	if strings.Contains(doc, "healthCheck") || strings.Contains(doc, "replicas") ||
		strings.Contains(doc, "cpu:") || strings.Contains(doc, "readOnlyRootFilesystem") ||
		strings.Contains(doc, "extraHosts") {
		t.Errorf("Sample holds an optional key:\n%s", doc)
	}
	for _, k := range envblock.Tree() {
		if k.Optional || k.Kind == envblock.KindList {
			continue
		}
		leaf := k.Path[strings.LastIndexAny(k.Path, ".]")+1:]
		if !regexp.MustCompile("(?m)^ *" + regexp.QuoteMeta(leaf) + ":").MatchString(doc) {
			t.Errorf("Sample has no line for %s", k.Path)
		}
	}
}

// TestSampleValuesMatchTheTree: the table has a value for every key of the tree except a list,
// and for nothing else; each value has the key's kind; and each string uses only characters that
// need no escaping in a double-quoted YAML string.
func TestSampleValuesMatchTheTree(t *testing.T) {
	vals := sampleValues()
	safe := regexp.MustCompile(`^[A-Za-z0-9 ./:_@=+,~-]*$`)
	seen := map[string]bool{}
	for _, k := range envblock.Tree() {
		if k.Kind == envblock.KindList {
			if _, there := vals[k.Path]; there {
				t.Errorf("%s: a list has no sample value", k.Path)
			}
			continue
		}
		seen[k.Path] = true
		v, there := vals[k.Path]
		if !there {
			t.Errorf("%s: no sample value", k.Path)
			continue
		}
		want := wantType(k.Kind)
		if k.Kind == envblock.KindBoolOrUnset {
			want = reflect.TypeFor[bool]()
		}
		if got := reflect.TypeOf(v); got != want {
			t.Errorf("%s: sample value has type %v, want %v", k.Path, got, want)
		}
		for _, s := range stringsOf(v) {
			if !safe.MatchString(s) {
				t.Errorf("%s: sample string %q needs escaping", k.Path, s)
			}
		}
	}
	for path := range vals {
		if !seen[path] {
			t.Errorf("%s: a sample value for a key the tree lacks", path)
		}
	}
}

func stringsOf(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []string:
		return v
	}
	return nil
}

// TestSampleValuesPassTheChecks: the sets built from the sample values have no problem and a
// Spec, so the sample is a document a tool's own checks accept.
func TestSampleValuesPassTheChecks(t *testing.T) {
	var r root
	fill(reflect.ValueOf(&r).Elem(), "", sampleValues())
	k := r.Kubernetes
	cpu, dockerCPU, podmanCPU := k.Resources.CPU, r.Docker.Resources.CPU, r.Podman.Resources.CPU
	docker := envblock.DockerEnv{Image: r.Image, Timezone: r.Timezone, ExtraHosts: r.ExtraHosts,
		Docker: r.Docker.Docker, Network: r.Docker.Network, Resources: r.Docker.Resources.Resources,
		Health: &r.Docker.HealthCheck, CPU: &dockerCPU}
	podman := envblock.PodmanEnv{Image: r.Image, Timezone: r.Timezone, ExtraHosts: r.ExtraHosts,
		Podman: r.Podman.Podman, Network: r.Podman.Network, Resources: r.Podman.Resources.Resources,
		Health: &r.Podman.HealthCheck, CPU: &podmanCPU}
	kube := envblock.KubernetesEnv{Image: r.Image, Timezone: r.Timezone, ExtraHosts: r.ExtraHosts,
		Kubernetes: k.Kubernetes,
		Resources:  k.Resources.KubeResources, Secrets: k.Secrets, SecurityContext: k.SecurityContext,
		ContainerSecurity: k.ContainerSecurity.ContainerSecurity, Placement: k.Placement, Service: k.Service,
		Replicas: &k.Replicas, CPU: &cpu, ReadOnlyRootFilesystem: k.ContainerSecurity.ReadOnlyRootFilesystem}
	for name, ps := range map[string][]envblock.Problem{
		"docker": docker.Check(), "podman": podman.Check(), "kubernetes": kube.Check(),
	} {
		for _, p := range ps {
			t.Errorf("%s: sample value refused: %v", name, p)
		}
	}
	if _, err := docker.Spec(); err != nil {
		t.Errorf("docker Spec: %v", err)
	}
	if _, err := podman.Spec(); err != nil {
		t.Errorf("podman Spec: %v", err)
	}
	if _, err := kube.Spec(); err != nil {
		t.Errorf("kubernetes Spec: %v", err)
	}
}

// TestDocumentWithOptionalKeys: the optional keys come out in their nodes, in the tree's order,
// in the same plain style, a list's dashes at the column of its key.
func TestDocumentWithOptionalKeys(t *testing.T) {
	doc := document(envblock.Tree(), func(envblock.Key) bool { return true })
	for _, want := range []string{
		"timezone: \"UTC\"\nextraHosts:\n- ip: \"10.0.0.5\"\n  hostnames:\n  - \"mq1.internal\"\ndocker:\n",
		"  resources:\n    memory: \"512m\"\n    cpu: \"1.5\"\n    cpuset: \"0-1\"\n  healthCheck:\n",
		"  healthCheck:\n    enabled: true\n    cmd:\n    - \"/usr/bin/check\"\n    - \"--quiet\"\n" +
			"    interval: \"30s\"\n    timeout: \"5s\"\n    startPeriod: \"10s\"\n    retries: 3\n",
		"  imagePullPolicy: \"IfNotPresent\"\n  replicas: 2\n  resources:\n    memory: \"512Mi\"\n    cpu: \"500m\"\n",
		"    runAsGroup: \"1000\"\n    readOnlyRootFilesystem: true\n  placement:\n",
		"    ports:\n    - name: \"http\"\n      port: 8080\n      targetPort: 8080\n      protocol: \"TCP\"\n",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("document lacks %q:\n%s", want, doc)
		}
	}
	sample := string(Sample())
	if head := sample[:strings.Index(sample, "docker:")]; !strings.HasPrefix(doc, head) {
		t.Errorf("document does not open as the sample does:\n%s", doc)
	}
}

// TestStrictDoc: the document of the top level is the bare key, a node nests it in block style
// and a list entry puts it in a one-entry list whose dash sits at the column of its key.
func TestStrictDoc(t *testing.T) {
	for _, tc := range []struct{ node, want string }{
		{"", "zzNotAKey: 1"},
		{"image", "image:\n  zzNotAKey: 1"},
		{"docker.network", "docker:\n  network:\n    zzNotAKey: 1"},
		{"extraHosts[]", "extraHosts:\n- zzNotAKey: 1"},
		{"kubernetes.service.ports[]", "kubernetes:\n  service:\n    ports:\n    - zzNotAKey: 1"},
		{"a.l[].m", "a:\n  l:\n  - m:\n      zzNotAKey: 1"},
	} {
		if got := strictDoc(tc.node); got != tc.want {
			t.Errorf("strictDoc(%q) = %q, want %q", tc.node, got, tc.want)
		}
	}
	if UnknownKey != "zzNotAKey" {
		t.Errorf("UnknownKey = %q", UnknownKey)
	}
}

// TestNodes: a node is listed once, parents first, in the order of the tree, and only for keys
// the tool has.
func TestNodes(t *testing.T) {
	tree := []envblock.Key{
		{Path: "timezone"}, {Path: "a.b.c"}, {Path: "a.d"}, {Path: "a.b.e"}, {Path: "x.y"}, {Path: "a.l[].k"},
	}
	has := func(k envblock.Key) bool { return k.Path != "x.y" }
	want := []string{"", "a", "a.b", "a.l[]"}
	if got := nodes(tree, has); !slices.Equal(got, want) {
		t.Errorf("nodes = %q, want %q", got, want)
	}
	if got := where(""); got != "the top level" {
		t.Errorf("where(\"\") = %q", got)
	}
	if got := where("a.b"); got != "the node a.b" {
		t.Errorf("where(a.b) = %q", got)
	}
}

// walked holds a pointer section, a list of pointers and a pointer inline block.
type walked struct {
	Placement *envblock.Placement     `yaml:"placement"`
	Ports     []*envblock.ServicePort `yaml:"ports"`
	Empty     []envblock.ServicePort  `yaml:"empty"`
	Tail      *envblock.Existing      `yaml:",inline"`
}

// TestShapeAndValuesLookThroughPointersAndLists: shape sees the keys behind a pointer, a list of
// pointers and a pointer inline block; values reads the first entry of a list, and nothing behind a
// nil pointer or in an empty list.
func TestShapeAndValuesLookThroughPointersAndLists(t *testing.T) {
	paths := map[string]reflect.Type{}
	shape(reflect.TypeFor[walked](), "", paths)
	for _, p := range []string{"placement.spread", "ports[].name", "ports[].targetPort", "existing", "empty"} {
		if _, there := paths[p]; !there {
			t.Errorf("shape has no %s: %v", p, paths)
		}
	}
	if _, there := paths["empty[].port"]; !there {
		t.Errorf("shape has no keys behind an empty list's type")
	}

	w := walked{Ports: []*envblock.ServicePort{{Name: "http", Port: 80}, {Name: "second"}}}
	vals := map[string]reflect.Value{}
	values(reflect.ValueOf(&w), "", vals)
	if got := vals["ports[].name"].String(); got != "http" {
		t.Errorf("ports[].name = %q, want the first entry", got)
	}
	for _, p := range []string{"placement.spread", "empty[].name", "existing"} {
		if _, there := vals[p]; there {
			t.Errorf("values has %s behind a nil pointer or an empty list", p)
		}
	}

	w = walked{Placement: &envblock.Placement{Spread: "none"}, Tail: &envblock.Existing{Existing: "s"}}
	vals = map[string]reflect.Value{}
	values(reflect.ValueOf(&w), "", vals)
	if vals["placement.spread"].String() != "none" || vals["existing"].String() != "s" {
		t.Errorf("values did not read through the pointers: %v", vals)
	}
}

// holder holds itself, as yaml.Node does.
type holder struct {
	Name string    `yaml:"name"`
	Next *holder   `yaml:"next"`
	Kids []*holder `yaml:"kids"`
}

// TestShapeStopsAtAStructThatHoldsItself: a tool key of a type that holds itself ends the walk
// instead of running for ever, and the keys after it are still read.
func TestShapeStopsAtAStructThatHoldsItself(t *testing.T) {
	paths := map[string]reflect.Type{}
	shape(reflect.TypeFor[struct {
		Affinity holder `yaml:"affinity"`
		After    string `yaml:"after"`
	}](), "", paths)
	for _, p := range []string{"affinity.name", "affinity.next", "affinity.kids", "after"} {
		if _, there := paths[p]; !there {
			t.Errorf("shape has no %s: %v", p, paths)
		}
	}
	if _, there := paths["affinity.next.name"]; there {
		t.Errorf("shape walked into the struct a second time: %v", paths)
	}
}

// TestTypeOKAndDescribe: a list wants a slice of structs, an optional key may be a pointer, a
// *bool key may not be anything else, and the wanted type is described accordingly.
func TestTypeOKAndDescribe(t *testing.T) {
	str := reflect.TypeFor[string]()
	for _, tc := range []struct {
		key  envblock.Key
		typ  reflect.Type
		ok   bool
		desc string
	}{
		{envblock.Key{Kind: envblock.KindString}, str, true, "string"},
		{envblock.Key{Kind: envblock.KindString}, reflect.TypeFor[*string](), false, "string"},
		{envblock.Key{Kind: envblock.KindString, Optional: true}, reflect.TypeFor[*string](), true, "string or *string"},
		{envblock.Key{Kind: envblock.KindBoolOrUnset}, reflect.TypeFor[*bool](), true, "*bool"},
		{envblock.Key{Kind: envblock.KindBoolOrUnset, Optional: true}, reflect.TypeFor[bool](), false, "*bool"},
		{envblock.Key{Kind: envblock.KindList}, reflect.TypeFor[[]envblock.ServicePort](), true, "a slice of structs"},
		{envblock.Key{Kind: envblock.KindList}, reflect.TypeFor[[]*envblock.ServicePort](), true, "a slice of structs"},
		{envblock.Key{Kind: envblock.KindList}, reflect.TypeFor[[]string](), false, "a slice of structs"},
		{envblock.Key{Kind: envblock.KindList}, str, false, "a slice of structs"},
		{envblock.Key{Kind: envblock.KindStrings}, reflect.TypeFor[[]string](), true, "[]string"},
	} {
		if got := typeOK(tc.key, tc.typ); got != tc.ok {
			t.Errorf("typeOK(%+v, %v) = %v, want %v", tc.key, tc.typ, got, tc.ok)
		}
		if got := describe(tc.key); got != tc.desc {
			t.Errorf("describe(%+v) = %q, want %q", tc.key, got, tc.desc)
		}
	}
}
