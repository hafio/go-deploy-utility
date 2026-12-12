package envblock

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestKindString: each kind has the word the page writes, and an unknown one says so.
func TestKindString(t *testing.T) {
	for k, want := range map[Kind]string{
		KindString: "string", KindBool: "bool", KindBoolOrUnset: "bool or unset", KindInt: "int",
		KindStrings: "list of strings", KindList: "list", Kind(0): "kind 0", Kind(99): "kind 99",
	} {
		if got := k.String(); got != want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(k), got, want)
		}
	}
}

// TestTreeCountsAndOrder: 51 common keys and 20 optional ones, no path twice, in file order
// (image, timezone, extraHosts, docker, podman, kubernetes), with the keys of an optional block
// together.
func TestTreeCountsAndOrder(t *testing.T) {
	tree := Tree()
	var common, optional int
	seen := map[string]bool{}
	starts := map[string]int{}
	for i, k := range tree {
		if seen[k.Path] {
			t.Errorf("%s is in the tree twice", k.Path)
		}
		seen[k.Path] = true
		if k.Optional {
			optional++
		} else {
			common++
		}
		if k.Block != "" && !k.Optional {
			t.Errorf("%s is in the block %s but is not optional", k.Path, k.Block)
		}
		if k.Block != "" && !strings.HasPrefix(k.Path, k.Block+".") {
			t.Errorf("%s is not under its block %s", k.Path, k.Block)
		}
		if k.Block != "" && i > 0 && tree[i-1].Block != k.Block {
			starts[k.Block]++
		}
		if k.Block != "" && i == 0 {
			starts[k.Block]++
		}
	}
	for block, n := range starts {
		if n != 1 {
			t.Errorf("the keys of %s are in %d runs, want one", block, n)
		}
	}
	if common != 51 || optional != 20 {
		t.Errorf("tree has %d common and %d optional keys, want 51 and 20", common, optional)
	}
	var sections []string
	for _, k := range tree {
		s, _, _ := strings.Cut(k.Path, ".")
		s = strings.TrimSuffix(s, "[]")
		if len(sections) == 0 || sections[len(sections)-1] != s {
			sections = append(sections, s)
		}
	}
	if want := []string{"image", "timezone", "extraHosts", "docker", "podman", "kubernetes"}; !slices.Equal(sections, want) {
		t.Errorf("sections = %v, want %v", sections, want)
	}
	blocks := map[string]int{}
	for _, k := range tree {
		if k.Block != "" {
			blocks[k.Block]++
		}
	}
	if !reflect.DeepEqual(blocks, map[string]int{"docker.healthCheck": 6, "podman.healthCheck": 6, "extraHosts[]": 2}) {
		t.Errorf("optional blocks = %v, want the two healthCheck blocks of six keys and the two keys of an extraHosts entry",
			blocks)
	}
	optionalKeys := map[string]bool{}
	for _, k := range tree {
		if k.Optional {
			optionalKeys[k.Path] = true
		}
	}
	for _, p := range []string{"docker.resources.cpu", "podman.resources.cpu", "extraHosts"} {
		if !optionalKeys[p] {
			t.Errorf("%s is not an optional key of the tree", p)
		}
	}
}

// TestTreeIsFresh: changing the slice a call returned does not change the next one.
func TestTreeIsFresh(t *testing.T) {
	first := Tree()
	first[0].Path = "changed"
	first[1].Kind = 0
	if got := Tree(); got[0].Path != "image.registry" || got[1].Kind != KindString {
		t.Errorf("Tree() after a change = %+v, %+v", got[0], got[1])
	}
}

// treeRoot composes the blocks the way a tool does, with every optional key.
type treeRoot struct {
	Image      Image       `yaml:"image"`
	Timezone   string      `yaml:"timezone"`
	ExtraHosts []ExtraHost `yaml:"extraHosts"`
	Docker     tDocker     `yaml:"docker"`
	Podman     tPodman     `yaml:"podman"`
	Kubernetes tKube       `yaml:"kubernetes"`
}

type tDocker struct {
	Docker    `yaml:",inline"`
	Network   Network `yaml:"network"`
	Resources struct {
		Resources `yaml:",inline"`
		CPU       string `yaml:"cpu"`
	} `yaml:"resources"`
	HealthCheck HealthCheck `yaml:"healthCheck"`
}

type tPodman struct {
	Podman    `yaml:",inline"`
	Network   Network `yaml:"network"`
	Resources struct {
		Resources `yaml:",inline"`
		CPU       string `yaml:"cpu"`
	} `yaml:"resources"`
	HealthCheck HealthCheck `yaml:"healthCheck"`
}

type tKube struct {
	Kubernetes `yaml:",inline"`
	Replicas   int `yaml:"replicas"`
	Resources  struct {
		KubeResources `yaml:",inline"`
		CPU           string `yaml:"cpu"`
	} `yaml:"resources"`
	Secrets           Secrets         `yaml:"secrets"`
	SecurityContext   SecurityContext `yaml:"securityContext"`
	ContainerSecurity struct {
		ContainerSecurity      `yaml:",inline"`
		ReadOnlyRootFilesystem *bool `yaml:"readOnlyRootFilesystem"`
	} `yaml:"containerSecurity"`
	Placement Placement `yaml:"placement"`
	Service   Service   `yaml:"service"`
}

// yamlPaths walks a struct type by its yaml tags, through inline fields and lists of structs,
// and records the Go type at every path.
func yamlPaths(t reflect.Type, prefix string, out map[string]reflect.Type) {
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("yaml")
		name, opts, _ := strings.Cut(tag, ",")
		if opts == "inline" {
			if name != "" {
				panic(f.Name + ": an inline tag names no key")
			}
			yamlPaths(f.Type, prefix, out)
			continue
		}
		if name == "" {
			panic(t.String() + "." + f.Name + " has no yaml name")
		}
		if opts != "" {
			panic(t.String() + "." + f.Name + " has yaml options other than inline: " + opts)
		}
		path := prefix + name
		out[path] = f.Type
		elem := f.Type
		if elem.Kind() == reflect.Slice {
			elem = elem.Elem()
			path += "[]"
		}
		yamlPaths(elem, path+".", out)
	}
}

func kindOf(t reflect.Type) Kind {
	switch {
	case t == reflect.TypeFor[string]():
		return KindString
	case t == reflect.TypeFor[bool]():
		return KindBool
	case t == reflect.TypeFor[*bool]():
		return KindBoolOrUnset
	case t == reflect.TypeFor[int]():
		return KindInt
	case t == reflect.TypeFor[[]string]():
		return KindStrings
	case t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Struct:
		return KindList
	}
	return 0
}

// TestBlockTagsMatchTheTree: the yaml tags of the blocks, composed as a tool composes them, name
// exactly the paths of Tree with the kinds of Tree. A block has a plain yaml name on every key and
// the inline tag and nothing else on a block it holds.
func TestBlockTagsMatchTheTree(t *testing.T) {
	paths := map[string]reflect.Type{}
	yamlPaths(reflect.TypeFor[treeRoot](), "", paths)
	tree := Tree()
	for _, k := range tree {
		typ, there := paths[k.Path]
		if !there {
			t.Errorf("%s is in the tree but no block has it", k.Path)
			continue
		}
		if got := kindOf(typ); got != k.Kind {
			t.Errorf("%s: the block field is %v (%v), the tree says %v", k.Path, typ, got, k.Kind)
		}
		delete(paths, k.Path)
	}
	var extra []string
	for p := range paths {
		extra = append(extra, p)
	}
	slices.Sort(extra)
	// What is left is the mapping nodes themselves: image, docker.network and so on.
	for _, p := range extra {
		if kindOf(paths[p]) != 0 {
			t.Errorf("%s is a key of a block that the tree lacks", p)
		}
	}
}

// TestBlocksHaveNoUnmarshaler: a block with an UnmarshalYAML method would make yaml.v3 refuse the
// other keys of every struct that inlines it, so none of them may have one, on the value or the
// pointer.
func TestBlocksHaveNoUnmarshaler(t *testing.T) {
	for _, v := range []any{ImageRef{}, Image{}, Docker{}, Podman{}, Network{}, Resources{}, HealthCheck{},
		Kubernetes{}, KubeResources{}, Existing{}, Secrets{}, SecurityContext{}, ContainerSecurity{}, Placement{},
		ServicePort{}, Service{}, ExtraHost{}} {
		typ := reflect.TypeOf(v)
		for _, m := range []string{"UnmarshalYAML", "UnmarshalText", "UnmarshalJSON"} {
			if _, there := typ.MethodByName(m); there {
				t.Errorf("%v has a method %s", typ, m)
			}
			if _, there := reflect.PointerTo(typ).MethodByName(m); there {
				t.Errorf("*%v has a method %s", typ, m)
			}
		}
	}
}

// TestRootfulKey: the key rootless.Decide names is the one in the tree.
func TestRootfulKey(t *testing.T) {
	if KeyRootful != "podman.rootful" || !slices.ContainsFunc(Tree(), func(k Key) bool { return k.Path == KeyRootful }) {
		t.Errorf("KeyRootful = %q is not a key of the tree", KeyRootful)
	}
}
