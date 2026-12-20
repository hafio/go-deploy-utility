package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/envblock"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/tilde"
	"gopkg.in/yaml.v3"
)

// defaultEnvFile is the env file a command reads when --env is not given.
const defaultEnvFile = "env.yaml"

// defaultGreetingPath is where the container finds the greeting when the env file does not say.
const defaultGreetingPath = "/config/greeting.txt"

// Env is the env file: the tool's own keys first, then the shared blocks of the module. A
// platform section holds the module's block inlined, beside the keys of the tool's own that
// the block does not have; the tool never spells a key twice (yaml.v3 panics if it does, and
// envblocktest.Assert catches that in the tool's tests).
type Env struct {
	// Greeting is the text of the file the container reads. It is held in a secret on every
	// platform: it is in no compose file and no unit, and the Kubernetes manifest carries it
	// in a Secret.
	Greeting string `yaml:"greeting"`

	// GreetingPath is the absolute path in the container where the file is mounted.
	GreetingPath string `yaml:"greetingPath"`

	Image      envblock.Image       `yaml:"image"`
	Timezone   string               `yaml:"timezone"`
	ExtraHosts []envblock.ExtraHost `yaml:"extraHosts"`
	Docker     Docker               `yaml:"docker"`
	Podman     Podman               `yaml:"podman"`
	Kubernetes Kubernetes           `yaml:"kubernetes"`
}

// Docker is the docker section: the module's block, with the nodes the block leaves to the tool.
type Docker struct {
	envblock.Docker `yaml:",inline"`
	Network         envblock.Network   `yaml:"network"`
	Resources       envblock.Resources `yaml:"resources"`
}

// Podman is the podman section.
type Podman struct {
	envblock.Podman `yaml:",inline"`
	Network         envblock.Network   `yaml:"network"`
	Resources       envblock.Resources `yaml:"resources"`
}

// Kubernetes is the kubernetes section.
type Kubernetes struct {
	envblock.Kubernetes `yaml:",inline"`
	Resources           envblock.KubeResources   `yaml:"resources"`
	Secrets             envblock.Secrets         `yaml:"secrets"`
	SecurityContext     envblock.SecurityContext `yaml:"securityContext"`
	ContainerSecurity   ContainerSecurity        `yaml:"containerSecurity"`
	Placement           envblock.Placement       `yaml:"placement"`
	Service             envblock.Service         `yaml:"service"`
}

// ContainerSecurity is the module's block with the optional key that states the root file
// system, which the tool defaults to read-only.
type ContainerSecurity struct {
	envblock.ContainerSecurity `yaml:",inline"`
	ReadOnlyRootFilesystem     *bool `yaml:"readOnlyRootFilesystem"`
}

// decodeEnv decodes data into v strictly: a key no struct names is an error, so a misspelled
// key fails the load instead of being dropped. An empty document decodes to the zero value.
// This is the decoder envblocktest holds the tool's structs to.
func decodeEnv(data []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

var (
	unknownKeyLine = regexp.MustCompile(`^line (\d+): field (\S+) not found in type `)
	wrongTypeLine  = regexp.MustCompile(`^line (\d+): cannot unmarshal`)
	anyLine        = regexp.MustCompile(`^line (\d+):`)
)

// describeDecode words a decode failure for the operator. yaml.v3 names a Go type and echoes
// the start of a value of the wrong kind, and the value may be the greeting, so each line of
// its type error is rewritten: an unknown key is named, anything else is told by its line
// alone. A syntax error holds no value and passes as it is.
func describeDecode(err error) error {
	var te *yaml.TypeError
	if !errors.As(err, &te) {
		return err
	}
	lines := make([]string, 0, len(te.Errors))
	for _, l := range te.Errors {
		switch {
		case unknownKeyLine.MatchString(l):
			m := unknownKeyLine.FindStringSubmatch(l)
			lines = append(lines, "line "+m[1]+": unknown key "+strconv.Quote(m[2])+
				": check the spelling against the keys in the README")
		case wrongTypeLine.MatchString(l):
			lines = append(lines, "line "+anyLine.FindStringSubmatch(l)[1]+
				": the value has the wrong type for its key (the value is not shown)")
		case anyLine.MatchString(l):
			lines = append(lines, "line "+anyLine.FindStringSubmatch(l)[1]+
				": the line is not valid here (the detail is not shown)")
		default:
			lines = append(lines, "the document is not valid (the detail is not shown)")
		}
	}
	return errors.New(strings.Join(lines, "\n"))
}

// loadEnv reads and decodes the env file, fills the tool's defaults and expands the one path
// key that takes a leading '~'. Every error is a usage error: the file is what the operator
// gave the tool.
func loadEnv(path string, home func() (string, error)) (*Env, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, exitcode.Usagef("%w; pass --env with the path of the env file", err)
	}
	var e Env
	if err := decodeEnv(data, &e); err != nil {
		return nil, exitcode.Usagef("env file %s does not decode:\n%w", path, describeDecode(err))
	}
	cf, err := tilde.Expand("kubernetes.contextFile", e.Kubernetes.ContextFile, home)
	if err != nil {
		return nil, exitcode.AsUsage(err)
	}
	e.Kubernetes.ContextFile = cf
	e.fillDefaults()
	return &e, nil
}

// fillDefaults sets what the tool defaults, after decoding and before any check: the module
// fills no default of its own. The root file system is read-only unless the file says
// otherwise, on every platform.
func (e *Env) fillDefaults() {
	if e.GreetingPath == "" {
		e.GreetingPath = defaultGreetingPath
	}
	for _, p := range []**bool{&e.Docker.ReadOnlyRoot, &e.Podman.ReadOnlyRoot,
		&e.Kubernetes.ContainerSecurity.ReadOnlyRootFilesystem} {
		if *p == nil {
			v := true
			*p = &v
		}
	}
	if e.Kubernetes.Service.Type == "" && len(e.Kubernetes.Service.Ports) > 0 {
		e.Kubernetes.Service.Type = "ClusterIP"
	}
}
