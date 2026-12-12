package envblocktest

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/envblock"
)

// The fake roots compose envblock's blocks the way a tool does. T is the type of timezone, R of
// kubernetes.replicas, H of docker.healthCheck and E of extraHosts, so a test can spoil one key
// at a time.
type fakeRoot[T, R, H, E any] struct {
	Image      envblock.Image `yaml:"image"`
	Timezone   T              `yaml:"timezone"`
	ExtraHosts E              `yaml:"extraHosts"`
	Docker     fakeDocker[H]  `yaml:"docker"`
	Podman     fakePodman     `yaml:"podman"`
	Kubernetes fakeKube[R]    `yaml:"kubernetes"`

	// Keys of the tool's own are not in the tree and are ignored.
	DataDir string `yaml:"dataDir"`
	Plain   string
	Skipped string `yaml:"-"`
}

type fakeDocker[H any] struct {
	envblock.Docker `yaml:",inline"`
	Network         envblock.Network    `yaml:"network"`
	Resources       fakeEngineResources `yaml:"resources"`
	HealthCheck     H                   `yaml:"healthCheck"`
}

type fakePodman struct {
	envblock.Podman `yaml:",inline"`
	Network         envblock.Network     `yaml:"network"`
	Resources       fakeEngineResources  `yaml:"resources"`
	HealthCheck     envblock.HealthCheck `yaml:"healthCheck"`
}

type fakeEngineResources struct {
	envblock.Resources `yaml:",inline"`
	CPU                string `yaml:"cpu"`
}

type fakeKube[R any] struct {
	envblock.Kubernetes `yaml:",inline"`
	Replicas            R                        `yaml:"replicas"`
	Resources           fakeKubeResources        `yaml:"resources"`
	Secrets             envblock.Secrets         `yaml:"secrets"`
	SecurityContext     envblock.SecurityContext `yaml:"securityContext"`
	ContainerSecurity   fakeContainerSecurity    `yaml:"containerSecurity"`
	Placement           envblock.Placement       `yaml:"placement"`
	Service             envblock.Service         `yaml:"service"`
}

type fakeKubeResources struct {
	envblock.KubeResources `yaml:",inline"`
	CPU                    string `yaml:"cpu"`
}

type fakeContainerSecurity struct {
	envblock.ContainerSecurity `yaml:",inline"`
	ReadOnlyRootFilesystem     *bool `yaml:"readOnlyRootFilesystem"`
}

// root is the tool that has every key, optional ones included.
type root = fakeRoot[string, int, envblock.HealthCheck, []envblock.ExtraHost]

// leanRoot is the tool that has the common keys only: no optional key of any kind.
type leanRoot struct {
	Image      envblock.Image `yaml:"image"`
	Timezone   string         `yaml:"timezone"`
	Docker     leanDocker     `yaml:"docker"`
	Podman     leanPodman     `yaml:"podman"`
	Kubernetes leanKube       `yaml:"kubernetes"`
}

type leanDocker struct {
	envblock.Docker `yaml:",inline"`
	Network         envblock.Network   `yaml:"network"`
	Resources       envblock.Resources `yaml:"resources"`
}

type leanPodman struct {
	envblock.Podman `yaml:",inline"`
	Network         envblock.Network   `yaml:"network"`
	Resources       envblock.Resources `yaml:"resources"`
}

type leanKube struct {
	envblock.Kubernetes `yaml:",inline"`
	Resources           envblock.KubeResources     `yaml:"resources"`
	Secrets             envblock.Secrets           `yaml:"secrets"`
	SecurityContext     envblock.SecurityContext   `yaml:"securityContext"`
	ContainerSecurity   envblock.ContainerSecurity `yaml:"containerSecurity"`
	Placement           envblock.Placement         `yaml:"placement"`
	Service             envblock.Service           `yaml:"service"`
}

// halfHost holds one of the two keys of an extraHosts entry.
type halfHost struct {
	IP string `yaml:"ip"`
}

// halfHealth holds two keys of the healthCheck block.
type halfHealth struct {
	Enabled bool     `yaml:"enabled"`
	Cmd     []string `yaml:"cmd"`
}

// fill sets every leaf of the struct v that the table has a value for, by yaml path, and gives
// a list of structs one entry. It stands in for a decoder that lands every value.
func fill(v reflect.Value, prefix string, vals map[string]any) {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	for _, f := range yamlFields(v.Type()) {
		fv := v.Field(f.index)
		if f.inline {
			fill(fv, prefix, vals)
			continue
		}
		path := join(prefix, f.name)
		if want, leaf := vals[path]; leaf {
			if fv.Kind() == reflect.Pointer {
				fv.Set(reflect.New(fv.Type().Elem()))
				fv = fv.Elem()
			}
			fv.Set(reflect.ValueOf(want))
		} else if _, list := inner(f.typ); list {
			fv.Set(reflect.MakeSlice(fv.Type(), 1, 1))
			fill(fv.Index(0), path+"[]", vals)
		} else {
			fill(fv, path, vals)
		}
	}
}

// decodeAs is a fake Decode that refuses a document holding the unknown key and otherwise
// fills the value with the sample, as a decoder that lands every value does. tweak, when set,
// changes the filled value.
func decodeAs(tweak func(v any)) func(doc []byte, v any) error {
	return func(doc []byte, v any) error {
		if strings.Contains(string(doc), UnknownKey) {
			return errors.New("field " + UnknownKey + " not found")
		}
		fill(reflect.ValueOf(v).Elem(), "", sampleValues())
		if tweak != nil {
			tweak(v)
		}
		return nil
	}
}

// toolOf builds a Tool whose root struct is T.
func toolOf[T any](decode func(doc []byte, v any) error) Tool {
	return Tool{New: func() any { return new(T) }, Decode: decode}
}

// findings returns the text Check reports, or "" for nil.
func findings(t *testing.T, tool Tool) string {
	t.Helper()
	err := Check(tool)
	if err == nil {
		return ""
	}
	return err.Error()
}

func mustHold(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("findings do not hold %q:\n%s", w, got)
		}
	}
}

// TestCheckPassesATool: a tool with every key, one with pointer optional keys, one that holds
// no healthCheck block, and one with the common keys only all pass.
func TestCheckPassesATool(t *testing.T) {
	for name, tool := range map[string]Tool{
		"every key":        toolOf[root](decodeAs(nil)),
		"pointer optional": toolOf[fakeRoot[string, *int, envblock.HealthCheck, []*envblock.ExtraHost]](decodeAs(nil)),
		"no health check":  toolOf[fakeRoot[string, int, struct{}, []envblock.ExtraHost]](decodeAs(nil)),
		"common keys only": toolOf[leanRoot](decodeAs(nil)),
	} {
		t.Run(name, func(t *testing.T) {
			if got := findings(t, tool); got != "" {
				t.Errorf("Check found %s", got)
			}
		})
	}
}

// TestCheckRefusesAToolWithoutTheFunctions: a nil New or Decode, and a New that does not
// return a pointer to a struct, are refused alone and call nothing.
func TestCheckRefusesAToolWithoutTheFunctions(t *testing.T) {
	never := func([]byte, any) error { t.Error("Decode was called"); return nil }
	for _, tc := range []struct {
		name string
		tool Tool
		want string
	}{
		{"nil New", Tool{Decode: never}, "Tool.New and Tool.Decode must both be set"},
		{"nil Decode", Tool{New: func() any { return new(root) }}, "Tool.New and Tool.Decode must both be set"},
		{"nil value", Tool{New: func() any { return nil }, Decode: never}, "must return a pointer to the root struct, got <nil>"},
		{"a value", Tool{New: func() any { return root{} }, Decode: never}, "got envblocktest.fakeRoot"},
		{"pointer to a string", Tool{New: func() any { return new(string) }, Decode: never}, "got *string"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mustHold(t, findings(t, tc.tool), tc.want)
		})
	}
}

// TestCheckFindsMissingCommonKeys: a root with one key says what else is missing and ends the
// check there, so Decode is never called.
func TestCheckFindsMissingCommonKeys(t *testing.T) {
	type tiny struct {
		Timezone string `yaml:"timezone"`
	}
	never := func([]byte, any) error { t.Error("Decode was called after a shape finding"); return nil }
	got := findings(t, toolOf[tiny](never))
	mustHold(t, got,
		"shape: the common key image.registry is missing: add a field with its yaml name under the right node, "+
			"of Go type string",
		"shape: the common key docker.readOnlyRoot is missing", "of Go type *bool",
		"shape: the common key docker.network.ports is missing", "of Go type []string",
		"shape: the common key kubernetes.service.ports is missing", "of Go type a slice of structs",
		"shape: the common key kubernetes.service.ports[].port is missing", "of Go type int",
	)
	if strings.Contains(got, "timezone") {
		t.Errorf("timezone is there but is reported:\n%s", got)
	}
	if strings.Contains(got, "healthCheck") {
		t.Errorf("an optional key is reported as missing:\n%s", got)
	}
}

// TestCheckFindsAWrongType: a common key of the wrong type and an optional key of the wrong type
// are named with the type the tree wants; a pointer to an optional key's type is fine.
func TestCheckFindsAWrongType(t *testing.T) {
	got := findings(t, toolOf[fakeRoot[int, string, envblock.HealthCheck, []envblock.ExtraHost]](decodeAs(nil)))
	mustHold(t, got,
		"shape: timezone has Go type int, want string",
		"shape: kubernetes.replicas has Go type string, want int or *int")
	if strings.Count(got, "shape:") != 2 {
		t.Errorf("want two findings, got:\n%s", got)
	}
}

// TestCheckFindsAHalfOptionalBlock: a healthCheck with some of its keys names what it has and
// what it lacks, once.
func TestCheckFindsAHalfOptionalBlock(t *testing.T) {
	got := findings(t, toolOf[fakeRoot[string, int, halfHealth, []envblock.ExtraHost]](decodeAs(nil)))
	mustHold(t, got, "shape: the optional block docker.healthCheck is half there: it has "+
		"docker.healthCheck.enabled, docker.healthCheck.cmd but lacks docker.healthCheck.interval, "+
		"docker.healthCheck.timeout, docker.healthCheck.startPeriod, docker.healthCheck.retries")
	if strings.Count(got, "shape:") != 1 {
		t.Errorf("want one finding, got:\n%s", got)
	}
}

// TestCheckFindsAHalfExtraHostEntry: an extraHosts entry with one of its two keys names what it
// has and what it lacks, once.
func TestCheckFindsAHalfExtraHostEntry(t *testing.T) {
	got := findings(t, toolOf[fakeRoot[string, int, envblock.HealthCheck, []halfHost]](decodeAs(nil)))
	mustHold(t, got, "shape: the optional block extraHosts[] is half there: it has extraHosts[].ip but lacks "+
		"extraHosts[].hostnames; hold the whole of the block's envblock type (HealthCheck or ExtraHost), or none of it")
	if strings.Count(got, "shape:") != 1 {
		t.Errorf("want one finding, got:\n%s", got)
	}
}

// TestCheckFindsASampleThatDoesNotDecode: a Decode that fails on the sample says so, wraps the
// cause, and is not blamed for strictness, since an error is a refusal.
func TestCheckFindsASampleThatDoesNotDecode(t *testing.T) {
	cause := errors.New("line 3: cannot unmarshal")
	tool := toolOf[root](func([]byte, any) error { return cause })
	err := Check(tool)
	if !errors.Is(err, cause) {
		t.Fatalf("Check = %v, want it to wrap the decode error", err)
	}
	mustHold(t, err.Error(), "sample: the sample document does not decode: line 3: cannot unmarshal")
	if strings.Contains(err.Error(), "strict:") {
		t.Errorf("a decoder that errors is strict, got:\n%v", err)
	}
}

// TestCheckFindsAValueThatDoesNotLand: a value that lands elsewhere, a *bool left nil, an empty
// list and a decoder that fills nothing are each found at their path.
func TestCheckFindsAValueThatDoesNotLand(t *testing.T) {
	got := findings(t, toolOf[root](decodeAs(func(v any) {
		r := v.(*root)
		r.Image.Registry = "other.example.com"
		r.Docker.ReadOnlyRoot = nil
		r.Docker.Network.Ports = nil
		r.Kubernetes.Service.Ports = nil
		r.ExtraHosts = nil
		r.Docker.Resources.CPU = ""
	})))
	mustHold(t, got,
		`sample: image.registry: the document says "registry.example.com" but the decoded struct holds `+
			`"other.example.com": the value did not land in the field`,
		"sample: docker.readOnlyRoot: the document says true but the decoded struct holds <nil>",
		`sample: docker.network.ports: the document says []string{"8080:8080"} but the decoded struct holds []string(nil)`,
		"sample: kubernetes.service.ports[].name: the decoded struct holds no field there",
		"sample: kubernetes.service.ports[].port: the decoded struct holds no field there",
		"sample: extraHosts[].ip: the decoded struct holds no field there",
		`sample: docker.resources.cpu: the document says "1.5" but the decoded struct holds ""`)
	if strings.Contains(got, "image.name") {
		t.Errorf("a value that landed is reported:\n%s", got)
	}

	// A decoder that fills nothing: sections held by value exist, so only the values differ.
	got = findings(t, toolOf[root](func(doc []byte, v any) error {
		if strings.Contains(string(doc), UnknownKey) {
			return errors.New("unknown key")
		}
		return nil
	}))
	mustHold(t, got, "sample: image.registry: the document says", "sample: kubernetes.service.ports[].name: the decoded struct holds no field")
}

// TestCheckFindsALenientDecoder: a decoder that accepts the unknown key is named at every node
// the tool has, in the order of nodes, and the optional healthCheck blocks count.
func TestCheckFindsALenientDecoder(t *testing.T) {
	lenient := func(doc []byte, v any) error {
		fill(reflect.ValueOf(v).Elem(), "", sampleValues())
		return nil
	}
	got := findings(t, toolOf[root](lenient))
	var at []string
	for _, line := range strings.Split(got, "\n") {
		if rest, ok := strings.CutPrefix(line, "strict: a document with the unknown key "+UnknownKey+" at "); ok {
			at = append(at, strings.SplitN(rest, " was accepted", 2)[0])
		}
	}
	want := []string{
		"the top level", "the node image", "the node extraHosts[]", "the node docker", "the node docker.network", "the node docker.resources",
		"the node docker.healthCheck", "the node podman", "the node podman.network", "the node podman.resources",
		"the node podman.healthCheck", "the node kubernetes", "the node kubernetes.resources",
		"the node kubernetes.secrets", "the node kubernetes.secrets.credentials",
		"the node kubernetes.secrets.imagePull", "the node kubernetes.securityContext",
		"the node kubernetes.containerSecurity", "the node kubernetes.placement", "the node kubernetes.service",
		"the node kubernetes.service.ports[]",
	}
	if !slices.Equal(at, want) {
		t.Errorf("strict findings at %q\nwant %q", at, want)
	}
	mustHold(t, got, "decode strictly, so that a misspelled key is an error")

	// A tool with no docker healthCheck block has no node for it.
	got = findings(t, toolOf[fakeRoot[string, int, struct{}, []envblock.ExtraHost]](lenient))
	if strings.Contains(got, "node docker.healthCheck") || !strings.Contains(got, "node podman.healthCheck") {
		t.Errorf("a node the tool lacks is reported:\n%s", got)
	}
}

// TestCheckCatchesAPanic: a Decode that panics is one finding with the hint, whether it panics on
// every document or only on the first strictness document, and the panic does not escape.
func TestCheckCatchesAPanic(t *testing.T) {
	always := func([]byte, any) error { panic("duplicated key 'name' in struct main.Clash") }
	onUnknown := func(doc []byte, v any) error {
		if strings.Contains(string(doc), UnknownKey) {
			panic("duplicated key 'name'")
		}
		return decodeAs(nil)(doc, v)
	}
	for name, decode := range map[string]func([]byte, any) error{"always": always, "on a strictness document": onUnknown} {
		t.Run(name, func(t *testing.T) {
			err := Check(toolOf[root](decode))
			if err == nil {
				t.Fatal("Check found nothing for a decoder that panics")
			}
			mustHold(t, err.Error(), "panic: Decode panicked (duplicated key 'name'", "spelled like a key of an inlined block")
			if strings.Count(err.Error(), "panic:") != 1 {
				t.Errorf("want the panic once, got:\n%v", err)
			}
		})
	}
}

// recorder stands in for *testing.T so Assert's failure path can be observed without failing
// this test.
type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// TestAssertRecordsTheFindings: a good tool records nothing; a bad one records one
// report that holds every finding.
func TestAssertRecordsTheFindings(t *testing.T) {
	r := &recorder{TB: t}
	Assert(r, toolOf[root](decodeAs(nil)))
	if len(r.errs) != 0 {
		t.Errorf("Assert on a good tool recorded %q", r.errs)
	}
	r = &recorder{TB: t}
	Assert(r, toolOf[fakeRoot[int, int, envblock.HealthCheck, []envblock.ExtraHost]](decodeAs(nil)))
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], "shape: timezone has Go type int, want string") {
		t.Errorf("Assert recorded %q, want one report holding the finding", r.errs)
	}
}

// tagged exercises every way a field is named or skipped.
type tagged struct {
	Plain   string
	Named   string `yaml:"named,omitempty"`
	Skipped string `yaml:"-"`
	hidden  string
	Both    string             `yaml:"both,omitempty,inline"`
	In      envblock.Placement `yaml:",inline"`
}

// TestYamlFields: a field with no tag has the lower-cased name, a tag's options other than
// inline are ignored, `-` and an unexported field are skipped, and a non-struct has no fields.
func TestYamlFields(t *testing.T) {
	_ = tagged{hidden: "x"}
	var got []string
	for _, f := range yamlFields(reflect.TypeFor[tagged]()) {
		got = append(got, fmt.Sprintf("%s/%t", f.name, f.inline))
	}
	want := []string{"plain/false", "named/false", "both/true", "in/true"}
	if !slices.Equal(got, want) {
		t.Errorf("yamlFields = %q, want %q", got, want)
	}
	if f := yamlFields(reflect.TypeFor[string]()); f != nil {
		t.Errorf("yamlFields(string) = %v, want none", f)
	}
}
