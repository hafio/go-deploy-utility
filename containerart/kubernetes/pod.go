package kubernetes

import (
	"fmt"
	"path"
	"slices"
	"strconv"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// Placement is where a pod runs and what it mounts: image pull secrets, node selection,
// tolerations, affinity, the pod's own user and the volumes the pod declares. Every field
// is optional and a zero value writes nothing.
type Placement struct {
	// ImagePullSecrets name the Secrets that pull the image, DNS subdomains, unique.
	ImagePullSecrets []string

	// NodeSelector is written sorted by key, each key a label key and each value a label
	// value for Kubernetes.
	NodeSelector map[string]string

	// Tolerations are written in the given order.
	Tolerations []Toleration

	// Affinity is the tree written under `affinity` (K12): a tool converts its own
	// spread choice into one, and `writer.EmptyMap()` keeps a `{}`. It is checked by
	// writing it, so a problem of the tree is a *writer.Error. Nil writes nothing.
	Affinity writer.Node

	// RunAs is the pod's user: its UID is the pod `runAsUser` and its GID the `fsGroup`
	// (P11). Build one with workload.RunAsIDs. The zero value writes no identity line.
	RunAs workload.RunAs

	// Volumes are the volumes the pod declares besides the config Secret and the Secret
	// volumes: a claim, or an emptyDir. A mount names one.
	Volumes []Volume
}

// Toleration is one toleration of a node taint. An empty one is refused.
type Toleration struct {
	// Key and Value are free text. Value is refused with the operator Exists.
	Key   string
	Value string

	// Operator is Equal or Exists. Empty writes Equal: the line is always stated.
	Operator string

	// Effect is NoSchedule, PreferNoSchedule or NoExecute. Empty leaves it out.
	Effect string

	// Seconds is tolerationSeconds, written when set. A stated 0 is a value.
	Seconds *int64
}

// Init is one init container: a Spec with the same checks and the same posture as the
// main container, an optional command and mounts of the pod's volumes. It writes the
// name, image, pull policy, command, security context, environment and mounts, and
// refuses every other Spec field that has no init form: ports, health, labels, restart,
// secrets, configs and memory. Spec.Identity must be zero: the Template's identity
// is checked for it, so a tool states the identity once.
type Init struct {
	Spec workload.Spec

	// Command is the container's command, written when set; each token is checked as
	// text and written with '$' doubled.
	Command []string

	// Mounts name volumes of Placement.Volumes.
	Mounts []VolumeMount
}

// Volume is a volume a pod declares. A claim names a PersistentVolumeClaim; with no
// claim the volume is an emptyDir, written `emptyDir: {}`.
type Volume struct {
	// Name is a DNS label, unique among the pod's volumes.
	Name string

	// Claim is the PersistentVolumeClaim, a DNS subdomain. Empty is an emptyDir.
	Claim string
}

// VolumeMount mounts a volume of the pod into a container. The zero value is read-only
// (ruling 9): a mount writes `readOnly: true` unless Writable is set, which writes
// nothing.
type VolumeMount struct {
	// Volume names a volume of Placement.Volumes, or a claim template of a StatefulSet.
	Volume string

	// Path is a clean absolute path with no ':', checked by workload.CheckContainerPath.
	Path string

	// Writable leaves the mount writable.
	Writable bool
}

// TCPProbe is a liveness probe on a TCP port: the kubelet restarts the container when
// the port stops answering. HTTP probes wait for a tool that needs one.
type TCPProbe struct {
	// Port is 1 to 65535.
	Port int

	// InitialDelaySeconds is 0 or more. Zero writes no line.
	InitialDelaySeconds int

	// PeriodSeconds is above 0.
	PeriodSeconds int
}

// Setting is one key of a pod spec or of a container that the description does not model,
// as compose.Setting is for a service: the key is a Kubernetes keyword, written bare, and
// the value is any writer node. Keys inside a map value are the tool's data and are
// written with writer.DataKV. An Interp is refused by the Kubernetes dialect.
type Setting struct {
	Key   string
	Value writer.Node
}

// failNum is a FieldError that shows a number, which S8 allows.
func failNum(field string, n int, rule string) *workload.FieldError {
	return &workload.FieldError{Field: field, Rule: rule, Value: strconv.Itoa(n)}
}

// checkExtras returns every problem of a list of extras. list names the field (extra or
// containerExtra), what says what the keys belong to, and deny is the deny-list lookup
// of internal/posture. A key is checked for being empty, then for the deny list, then for
// a repeat, and an extra that passes is given to the writer alone, so its verdict on the
// key and the value is reported here and the full tree is only written when nothing is
// wrong. A key is echoed only when it is on the deny list.
func checkExtras(list, what string, extra []Setting, deny func(string) (string, bool)) []error {
	var errs []error
	seen := map[string]int{}
	for i, x := range extra {
		at := index(list, i)
		if x.Key == "" {
			errs = append(errs, fail(at, "the key is empty: name a "+what+" key, for example terminationGracePeriodSeconds"))
			continue
		}
		if reason, denied := deny(x.Key); denied {
			errs = append(errs, &workload.FieldError{Field: at, Value: x.Key, Rule: reason})
			continue
		}
		if first, dup := seen[x.Key]; dup {
			errs = append(errs, fail(at, "repeats the key of "+index(list, first)+" (the key is not shown): keep one"))
			continue
		}
		seen[x.Key] = i
		_, err := writer.Marshal(writer.Map(writer.KV(x.Key, x.Value)), writer.Kubernetes)
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("%s: %w", at, e))
		}
	}
	return errs
}

// extraEntries returns the extras as entries, in the given order.
func extraEntries(extra []Setting) []writer.Entry {
	es := make([]writer.Entry, len(extra))
	for i, x := range extra {
		es[i] = writer.KV(x.Key, x.Value)
	}
	return es
}

// mountProblems returns the problems of a list of mounts: a volume the pod does not
// declare, a path that is not a clean absolute path, and a path used twice. known holds
// the mountable volume names and taken the paths already used, with the field that
// uses each; both are read, and taken is added to.
func mountProblems(list string, ms []VolumeMount, known map[string]bool, taken map[string]string) []error {
	var errs []error
	for i, m := range ms {
		at := index(list, i)
		if !known[m.Volume] {
			errs = append(errs, fail(at+".volume", "names no volume the pod declares: declare it in placement.volumes "+
				"(or, on a StatefulSet, as a claim template), or name another (the name is not shown)"))
		}
		if f := workload.CheckContainerPath(at+".path", m.Path); f != nil {
			errs = append(errs, f)
			continue
		}
		if first, dup := taken[m.Path]; dup {
			errs = append(errs, fail(at+".path", "is the same path as "+first+": give each mount its own path (the path "+
				"is not shown)"))
			continue
		}
		taken[m.Path] = at
	}
	return errs
}

// placementProblems returns the problems of the Placement apart from its volumes, which
// the Template checks with the other volume names: pull secrets, node selector,
// tolerations and affinity.
func placementProblems(p Placement) []error {
	var errs []error
	pulls := map[string]int{}
	for i, n := range p.ImagePullSecrets {
		at := index("placement.imagePullSecrets", i)
		if !workload.ValidDNSSubdomain(n) {
			errs = append(errs, fail(at, "must be the name of a Secret, a DNS subdomain (the value is not shown)"))
			continue
		}
		if j, dup := pulls[n]; dup {
			errs = append(errs, fail(at, "is the same Secret as "+index("placement.imagePullSecrets", j)+": keep one (the "+
				"name is not shown)"))
			continue
		}
		pulls[n] = i
	}
	for _, k := range sortedKeys(p.NodeSelector) {
		if f := workload.CheckLabelKey(workload.SinkKubernetes, k); f != nil {
			errs = append(errs, f.At("placement.nodeSelector.key"))
		}
		if f := workload.CheckLabelValue(workload.SinkKubernetes, p.NodeSelector[k]); f != nil {
			errs = append(errs, f.At("placement.nodeSelector.value"))
		}
	}
	for i, t := range p.Tolerations {
		at := index("placement.tolerations", i)
		if t == (Toleration{}) {
			errs = append(errs, fail(at, "is empty: a toleration with no key, operator, value, effect or seconds matches "+
				"nothing useful; fill it or remove it"))
			continue
		}
		if !slices.Contains([]string{"", "Equal", "Exists"}, t.Operator) {
			errs = append(errs, fail(at+".operator", "must be Equal or Exists, or empty for Equal (the value is not shown)"))
		}
		if !slices.Contains([]string{"", "NoSchedule", "PreferNoSchedule", "NoExecute"}, t.Effect) {
			errs = append(errs, fail(at+".effect", "must be NoSchedule, PreferNoSchedule or NoExecute, or empty (the value "+
				"is not shown)"))
		}
		if t.Operator == "Exists" && t.Value != "" {
			errs = append(errs, fail(at+".value", "is set with the operator Exists, which matches any value: remove it"))
		}
		for _, f := range []*workload.FieldError{workload.CheckText(t.Key).At(at + ".key"), workload.CheckText(t.Value).At(at + ".value")} {
			if f != nil {
				errs = append(errs, f)
			}
		}
	}
	if p.Affinity != nil {
		_, err := writer.Marshal(writer.Map(writer.KV("affinity", p.Affinity)), writer.Kubernetes)
		for _, e := range flatten(err) {
			errs = append(errs, fmt.Errorf("placement.affinity: %w", e))
		}
	}
	return errs
}

// secretVolume is one projected volume of Secrets: the volume name, the directory it is
// mounted at and its sources, one per distinct Secret name in first-appearance order.
type secretVolume struct {
	name    string
	dir     string
	sources []secretSource
}

// secretSource is one Secret of a projected volume with the items it supplies.
type secretSource struct {
	name  string
	items []secretItem
}

// secretItem is one key of a Secret and the file name it is written as.
type secretItem struct {
	key  string
	file string
}

// secretVolumes groups the Secrets by Volume, in first-appearance order. A Secret that
// fails its own check is left out, so a check that follows reads only what can be written.
func secretVolumes(secrets []workload.Secret) []secretVolume {
	var out []secretVolume
	at := map[string]int{}
	for _, s := range secrets {
		if s.Check(workload.SinkKubernetes) != nil {
			continue
		}
		i, ok := at[s.Volume]
		if !ok {
			i = len(out)
			at[s.Volume] = i
			out = append(out, secretVolume{name: s.Volume, dir: path.Dir(s.Target)})
		}
		v := &out[i]
		j := slices.IndexFunc(v.sources, func(x secretSource) bool { return x.name == s.Name })
		if j < 0 {
			j = len(v.sources)
			v.sources = append(v.sources, secretSource{name: s.Name})
		}
		v.sources[j].items = append(v.sources[j].items, secretItem{key: s.Key, file: path.Base(s.Target)})
	}
	return out
}
