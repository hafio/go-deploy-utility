package workload

import (
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"
)

// RootFS states whether the root file system is read-only. It has no default: the
// tool states one (ruling 9).
type RootFS int

const (
	// RootUnset is the zero value. Spec.Check refuses it.
	RootUnset RootFS = iota

	// RootReadOnly writes read_only: true, ReadOnly=true or
	// readOnlyRootFilesystem: true.
	RootReadOnly

	// RootWritable writes nothing (C3: a file that is writable stays free of the
	// read-only line).
	RootWritable
)

// EnvVar is one environment variable of the container. The name is held to
// ValidEnvName and the value to CheckText.
type EnvVar struct {
	Name  string
	Value string
}

// ValidEnvName reports whether name may name an environment variable set inside the
// container: ASCII letters, digits, '_', '-' and '.', not starting with a digit, and
// neither "." nor starting with "..", which is Kubernetes' own rule. So
// JAVA_TOOL_OPTIONS, logging.level and redundancy_group_node_solace-primary_connectvia
// pass. It is wider than envref.ValidName, which stays the rule for a variable that a
// shell or compose reads on the host: a shell cannot expand a name with '-' or '.', but
// the program in the container reads it from its environment, and every sink writes
// the name quoted.
func ValidEnvName(name string) bool {
	if name == "" || name[0] >= '0' && name[0] <= '9' || name == "." || strings.HasPrefix(name, "..") {
		return false
	}
	for i := 0; i < len(name); i++ {
		if c := name[i]; !isAlnum(c) && c != '_' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

// Check applies the name and value rules. The value is never echoed, and neither is
// a name that fails the name rules, since that is most likely a secret pasted into
// the wrong place. The error's field is "env"; Spec.Check names it from the variable.
func (e EnvVar) Check() *FieldError {
	if !ValidEnvName(e.Name) {
		return fail("env", "the name is not a valid environment variable name (the value is not shown, in case it is "+
			"a secret): use letters, digits, '_', '-' or '.', not starting with a digit or \"..\"")
	}
	if f := CheckText(e.Value); f != nil {
		return f.At("env")
	}
	return nil
}

// Spec is the container description. One Spec is one container, and a tool fills it
// once for the sink it renders. The zero value of an optional field writes nothing;
// a required field left at its zero value (Identity, Name, Image, Root) is an error,
// and no field defaults to writable, root, host or widened (ruling 9).
//
// An input that only one sink reads is ignored on the other sinks (D2):
// Identity.Version, Secret.EnvVar, Secret.Key, Secret.Volume, Config.Key and
// DigestLabel.EnvVar. A feature a sink cannot express is refused on that sink with the
// field named: HostName, CPUSet, ShmSize, Ulimits, Mounts, Network, Label.Var, Digest
// and an ExtraHost at HostGateway on Kubernetes, Label.Var on quadlet, and Port.Name on
// compose and quadlet.
type Spec struct {
	// Identity is required: Tool and Instance non-empty.
	Identity Identity

	// Name is required: the container name, a DNS label.
	Name string

	// Image is required, with a tag or a digest (S7).
	Image Image

	// PullPolicy is checked by ValidPullPolicy. Empty writes nothing, which leaves the
	// engine's or cluster's own default.
	PullPolicy string

	// HostName is an RFC 1123 host name. Empty writes nothing. Kubernetes refuses it.
	HostName string

	// RunAs is the numeric user. The zero value is not stated and writes nothing.
	RunAs RunAs

	// Restart is checked by ValidRestart. Empty writes always on compose and quadlet,
	// and nothing on Kubernetes.
	Restart string

	// Root is required: RootReadOnly or RootWritable.
	Root RootFS

	// Timezone is an IANA name, written as TZ. Empty writes nothing. Env must not also
	// hold TZ.
	Timezone string

	// Env keeps its given order. Names are unique.
	Env []EnvVar

	// Ports are left out later under host or none networking; they are checked here
	// all the same. A port name is written on Kubernetes only, where the names are
	// unique; compose and quadlet refuse it.
	Ports []Port

	// Network is checked by ValidNetwork. Empty is the deploy's own network on compose
	// and Network=private on quadlet. Kubernetes refuses it.
	Network string

	// Memory is checked by ValidMemory. Empty writes nothing.
	Memory string

	// CPU is the number of CPUs the container may use, checked by ValidCPU: a count
	// such as 1.5 on compose and quadlet, a quantity such as 500m on Kubernetes, where
	// it is the request and the limit beside Memory. Empty writes nothing. CPUSet may be
	// set beside it.
	CPU string

	// CPUSet is checked by ValidCPUSet. Empty writes nothing. Kubernetes refuses it.
	CPUSet string

	// ShmSize is checked by ValidShmSize. Empty writes nothing. Kubernetes refuses it.
	ShmSize string

	// Ulimits are checked one by one and their names are unique. Kubernetes refuses
	// them.
	Ulimits []Ulimit

	// ExtraHosts are host names the container resolves to a fixed address, checked one
	// by one; a host name is listed once across every entry. Kubernetes refuses an entry
	// at HostGateway.
	ExtraHosts []ExtraHost

	// Secrets are files at absolute targets. Names are unique.
	Secrets []Secret

	// Configs are inline files. Names are unique.
	Configs []Config

	// Mounts are host bind mounts. Kubernetes refuses them.
	Mounts []Mount

	// Health is the exec-form probe. Nil writes nothing, and the image's own check
	// applies.
	Health *Health

	// Labels are the tool's own labels, written after M's five. Keys are unique.
	Labels []Label

	// Digest is the redeploy label. The zero value writes nothing.
	Digest DigestLabel
}

// pathed renames the check f of a value type to the path of that value in a Spec. The
// check names its fields as type.member, such as secret.target, and the path replaces
// the type, giving secrets[1].target.
func pathed(prefix string, f *FieldError) *FieldError {
	if f == nil {
		return nil
	}
	_, member, _ := strings.Cut(f.Field, ".")
	c := *f
	c.Field = prefix + "." + strings.Replace(member, "start-period", "startPeriod", 1)
	return &c
}

// index writes a list path such as secrets[1].
func index(list string, i int) string { return list + "[" + strconv.Itoa(i) + "]" }

// Check runs every field check for the sink, then the cross-field checks, and returns
// the errors.Join of every *FieldError found, or nil. No problem stops the rest. Each
// error's Field is the lower-camel path of the value in the Spec: identity.tool,
// pullPolicy, env["NAME"], secrets[1].target. A zero Sink or an unknown one returns one
// error and checks nothing else.
//
// The order is: identity, name, image, pull policy, host name, restart, root and time
// zone; the environment; ports and their names; network, memory, CPU count, CPU list,
// shared memory, ulimits and extra hosts; secrets, configs and mounts, then their
// targets and, on quadlet and compose, a Secret and a Config of one name; the health
// probe, labels and digest, then label keys and, on compose, variable names; and last, on
// Kubernetes, the container port, config Secret key and secret volume layout rules
// (kubernetesProblems).
func (s Spec) Check(sink Sink) error {
	if f := checkSink("sink", sink); f != nil {
		return f
	}
	var errs []error
	add := func(f *FieldError) {
		if f != nil {
			errs = append(errs, f)
		}
	}

	add(s.Identity.Check(sink))
	add(CheckName(s.Name))
	add(s.Image.Check())
	add(ValidPullPolicy(sink, s.PullPolicy).At("pullPolicy"))
	if s.HostName != "" {
		if sink == SinkKubernetes {
			add(fail("hostName", "has no Kubernetes form: a Deployment has no host name field; remove the field"))
		} else {
			add(ValidHostName(s.HostName).At("hostName"))
		}
	}
	add(ValidRestart(sink, s.Restart).At("restart"))
	if s.Root != RootReadOnly && s.Root != RootWritable {
		add(fail("root", "is not stated: set RootReadOnly or RootWritable; M has no default"))
	}
	if s.Timezone != "" {
		add(ValidTimezone(s.Timezone).At("timezone"))
	}

	envNames := map[string]bool{}
	for i, e := range s.Env {
		path := index("env", i)
		if ValidEnvName(e.Name) {
			path = "env[" + strconv.Quote(e.Name) + "]"
			if envNames[e.Name] {
				add(fail(path, "is set twice: keep one entry for this variable"))
			}
			envNames[e.Name] = true
			if e.Name == "TZ" && s.Timezone != "" {
				add(fail(path, "is set beside timezone, which writes TZ itself: remove one of them"))
			}
		}
		add(e.Check().At(path))
	}

	portNames := map[string]string{}
	for i, p := range s.Ports {
		if f := p.Check(); f != nil {
			add(f.At(index("ports", i)))
		} else if sink == SinkKubernetes && p.Host != p.Container {
			add(fail(index("ports", i), "publishes a host port other than the container port, which a Deployment cannot "+
				"do (no hostPort): publish the container port itself, or remove the port"))
		}
		at := index("ports", i) + ".name"
		switch {
		case p.Name == "":
		case sink != SinkKubernetes:
			add(failf(at, "has no %s form: only a Kubernetes container port takes a name; remove the field", sink))
		case ValidPortName(p.Name) != nil:
			add(ValidPortName(p.Name).At(at))
		case portNames[p.Name] != "":
			add(failValue(at, p.Name, "is the same port name as "+portNames[p.Name]+": give each container port its own "+
				"name"))
		default:
			portNames[p.Name] = at
		}
	}

	add(ValidNetwork(sink, s.Network).At("network"))
	if s.Memory != "" {
		add(ValidMemory(sink, s.Memory).At("memory"))
	}
	if s.CPU != "" {
		add(ValidCPU(sink, s.CPU).At("cpu"))
	}
	if s.CPUSet != "" {
		if sink == SinkKubernetes {
			add(fail("cpuSet", "has no Kubernetes form: a Deployment has no CPU list field; remove the field"))
		} else {
			add(ValidCPUSet(s.CPUSet).At("cpuSet"))
		}
	}
	if s.ShmSize != "" {
		add(ValidShmSize(sink, s.ShmSize).At("shmSize"))
	}
	limits := map[string]bool{}
	for i, u := range s.Ulimits {
		add(u.Check(sink).At(index("ulimits", i)))
		if slices.Contains(UlimitNames(), u.Name) {
			if limits[u.Name] {
				add(failValue(index("ulimits", i), u.Name, "is set twice: keep one entry for this limit"))
			}
			limits[u.Name] = true
		}
	}
	hosts := map[string]string{}
	for i, h := range s.ExtraHosts {
		add(pathed(index("extraHosts", i), h.Check(sink)))
		for j, n := range h.Hostnames {
			if !ValidDNSSubdomain(n) {
				continue
			}
			at := index(index("extraHosts", i)+".hostnames", j)
			if first, dup := hosts[n]; dup {
				add(failValue(at, n, "is already listed at "+first+": a name resolves to one address, so list it under "+
					"one entry"))
				continue
			}
			hosts[n] = at
		}
	}

	// One Kubernetes Secret supplies several keys, each mounted by its own entry (P2),
	// so there an entry is the Secret name and the key together; '/' is in neither.
	secretWhat := "name"
	if sink == SinkKubernetes {
		secretWhat = "Secret name and key"
	}
	secretNames := make([]string, len(s.Secrets))
	for i, sec := range s.Secrets {
		add(pathed(index("secrets", i), sec.Check(sink)))
		secretNames[i] = sec.Name
		if sink == SinkKubernetes {
			secretNames[i] = sec.Name + "/" + sec.Key
		}
	}
	configNames := make([]string, len(s.Configs))
	for i, c := range s.Configs {
		add(pathed(index("configs", i), c.Check(sink)))
		configNames[i] = c.Name
	}
	for i, m := range s.Mounts {
		add(pathed(index("mounts", i), m.Check(sink)))
	}
	for _, f := range duplicateNames("secrets", secretWhat, secretNames) {
		add(f)
	}
	for _, f := range duplicateNames("configs", "name", configNames) {
		add(f)
	}
	for _, f := range targetProblems(s.Secrets, s.Configs, s.Mounts) {
		add(f)
	}
	// On quadlet a Config is a podman secret beside the Secrets, in one store, and on
	// compose both are entries of the one top-level secrets map, so a shared name would
	// be one secret with two payloads. Kubernetes keeps two namespaces.
	if sink == SinkQuadlet || sink == SinkCompose {
		for i, c := range s.Configs {
			if j := slices.Index(secretNames, c.Name); j >= 0 {
				add(failf(index("configs", i)+".name", "has the same name as %s: on %s both are secrets in "+
					"one store, so give each its own name (the name is not shown)", index("secrets", j), sink))
			}
		}
	}

	if s.Health != nil {
		add(pathed("health", s.Health.Check(sink)))
	}
	keys := map[string]string{}
	labelKey := func(path, key string) {
		if CheckLabelKey(sink, key) != nil {
			return
		}
		if first, ok := keys[key]; ok {
			add(failf(path+".key", "is the same label key as %s: keep one label for this key (the key is not shown)", first))
			return
		}
		keys[key] = path + ".key"
	}
	for i, l := range s.Labels {
		add(pathed(index("labels", i), l.Check(sink)))
		labelKey(index("labels", i), l.Key)
	}
	add(pathed("digest", s.Digest.Check(sink)))
	if s.Digest.Key != "" {
		labelKey("digest", s.Digest.Key)
	}

	if sink == SinkCompose {
		vars := map[string]string{}
		variable := func(path, name string) {
			if CheckComposeVar(name) != nil {
				return
			}
			if first, ok := vars[name]; ok {
				add(failf(path, "is the same variable as %s, and compose reads one variable once: choose another name",
					first))
				return
			}
			vars[name] = path
		}
		for i, sec := range s.Secrets {
			variable(index("secrets", i)+".envVar", sec.EnvVar)
		}
		for i, c := range s.Configs {
			variable(index("configs", i)+".envVar", c.EnvVar)
		}
		if s.Digest.Key != "" {
			variable("digest.envVar", s.Digest.EnvVar)
		}
		for i, l := range s.Labels {
			variable(index("labels", i)+".var", l.Var)
		}
	}
	if sink == SinkKubernetes {
		for _, f := range kubernetesProblems(s) {
			add(f)
		}
	}
	return errors.Join(errs...)
}

// configKey returns the Secret key a Config writes: its Key, else the basename of its
// Target.
func configKey(c Config) string {
	if c.Key != "" {
		return c.Key
	}
	return path.Base(c.Target)
}

// kubernetesProblems finds the cross-field problems only a Kubernetes pod has: a container
// port is one number with no bind address; each config Secret key is written once; the
// Secrets of one volume share one directory, and no two volumes or a volume and a config
// file share a path (settled point 18). Two Secrets of one volume with one file name have
// one target, which targetProblems already refuses, so that case is not repeated here. It
// reads only the entries that passed their own check, so nothing is reported twice. No
// message carries a name or a path.
func kubernetesProblems(s Spec) []*FieldError {
	var out []*FieldError
	for i, p := range s.Ports {
		if p.Check() != nil {
			continue
		}
		switch {
		case p.IP != "":
			out = append(out, fail(index("ports", i), "has a bind address, which a container port cannot take on "+
				"Kubernetes (containerPort is one number): remove it"))
		case strings.Contains(p.Container, "-"):
			out = append(out, fail(index("ports", i), "is a range, and a container port is one number on Kubernetes: "+
				"write one port"))
		}
	}
	keys := map[string]int{}
	for i, c := range s.Configs {
		if c.Check(SinkKubernetes) != nil {
			continue
		}
		at := index("configs", i) + ".key"
		key := configKey(c)
		if !ValidDataKey(key) {
			out = append(out, fail(at, "is empty and the basename of the target is not a Secret key: name the key "+
				"(1 to 253 letters, digits, '-', '_' or '.') or rename the target (the value is not shown)"))
			continue
		}
		if j, dup := keys[key]; dup {
			out = append(out, failf(at, "is the same Secret key as %s: give one of them its own key (the key is not "+
				"shown)", index("configs", j)))
			continue
		}
		keys[key] = i
	}
	for i, b := range s.Secrets {
		if b.Check(SinkKubernetes) != nil {
			continue
		}
		at := index("secrets", i) + ".target"
		for j, a := range s.Secrets[:i] {
			if a.Check(SinkKubernetes) != nil {
				continue
			}
			sameDir := path.Dir(a.Target) == path.Dir(b.Target)
			switch {
			case a.Volume == b.Volume && !sameDir:
				out = append(out, failf(at, "is in another directory than %s, which shares its volume: one volume is "+
					"one directory mount, so put them in one directory (the path is not shown)", index("secrets", j)))
			case a.Volume != b.Volume && sameDir:
				out = append(out, failf(at, "is in the directory of %s, which is another volume: a directory is one "+
					"mount, so give each volume its own directory (the path is not shown)", index("secrets", j)))
			}
		}
		for j, c := range s.Configs {
			if c.Check(SinkKubernetes) == nil && c.Target == path.Dir(b.Target) {
				out = append(out, failf(at, "is in a directory that is also the target of %s: a file and a directory "+
					"cannot share a path (the path is not shown)", index("configs", j)))
			}
		}
	}
	return out
}

// duplicateNames reports each name in names that an earlier entry of the same list
// already uses; what says what a name is made of. The name is not shown; the fields
// are named by index.
func duplicateNames(list, what string, names []string) []*FieldError {
	var out []*FieldError
	first := map[string]int{}
	for i, n := range names {
		if j, ok := first[n]; ok {
			out = append(out, failf(index(list, i)+".name", "has the same %s as %s: give each entry its own %s (the "+
				"name is not shown)", what, index(list, j), what))
			continue
		}
		first[n] = i
	}
	return out
}
