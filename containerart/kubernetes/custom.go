package kubernetes

import (
	"slices"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// Custom is a custom resource a tool describes as a tree, such as B's
// PubSubPlusEventBroker (K5). apiVersion and kind are the tool's text and are written
// quoted; the body is the tree under `spec`, with its numbers bare and its text quoted.
// Custom refuses every kind M types, built or not (K6), so nobody writes a Deployment
// around the hardening lines, and it refuses CustomResourceDefinition, ClusterRole and
// ClusterRoleBinding (K4): a CRD is never modelled, and a tool that must apply the
// vendor's passes it as a Raw. The kind is shown in a refusal, being a fixed word.
type Custom struct {
	// Meta names the resource; its Namespace is required.
	Meta Meta

	// APIVersion is `group/version`, or a bare version. The group is a DNS subdomain
	// and the version a DNS label that starts with a letter.
	APIVersion string

	// Kind is an upper-camel kind name such as PubSubPlusEventBroker.
	Kind string

	// Spec is the tree written under `spec`, a writer.Map. It is written with the
	// Kubernetes dialect, so a problem of the tree is a *writer.Error that names a path
	// under spec and never a scalar.
	Spec writer.Node
}

// Raw is one document of a vendor, written as given (K9): no label, no annotation, and
// no change to its text. A tool uses it for what it applies but does not model, such as
// an operator bundle. APIVersion, Kind, Name and Namespace name the document for the
// manifest and for Refs; they must match what Text says (a line scan, not a parser, so
// the first apiVersion and kind lines at column 0 are the document's own). Text must be
// one document: no line that starts a new one, and valid inline text.
type Raw struct {
	APIVersion string
	Kind       string

	// Name is 1 to 253 letters, digits, '-', '_', '.' and ':'. Namespace is empty for a
	// cluster-wide kind, else a DNS label.
	Name      string
	Namespace string

	// Text is the document as the vendor wrote it. Render adds a final newline when it
	// has none, and never echoes it.
	Text []byte
}

// typedKinds returns, as a fresh slice, every kind M types, built or not: Custom
// refuses them all (K6). The six of this part are built; the seven workload kinds are
// built in the next part of R5, and the eleven after them wait for their own steps.
// A kind stays in the list once built, since a typed kind is never a Custom. ConfigMap
// stays too: M types it but no longer builds it, since the configs of a workload are a
// Secret (ConfigSecret), and Custom still refuses it.
func typedKinds() []string {
	return []string{
		"Namespace", "Secret", "ConfigMap", "PersistentVolume", "PersistentVolumeClaim", "Service",
		"Deployment", "StatefulSet", "ReplicaSet", "DaemonSet", "Job", "CronJob", "Pod",
		"Ingress", "NetworkPolicy", "PodDisruptionBudget", "HorizontalPodAutoscaler", "ServiceAccount", "Role",
		"RoleBinding", "ResourceQuota", "LimitRange", "PriorityClass", "StorageClass",
	}
}

// validAPIVersion reports whether v is `group/version` or a bare version: the group a DNS
// subdomain, the version a DNS label that starts with a letter.
func validAPIVersion(v string) bool {
	group, version, hasGroup := strings.Cut(v, "/")
	if !hasGroup {
		version = v
	} else if !workload.ValidDNSSubdomain(group) {
		return false
	}
	return workload.ValidDNSLabel(version) && version[0] >= 'a' && version[0] <= 'z'
}

// validKind reports whether k is a kind name: 1 to 63 letters and digits, starting with
// an upper-case letter.
func validKind(k string) bool {
	if k == "" || len(k) > 63 || k[0] < 'A' || k[0] > 'Z' {
		return false
	}
	for i := 1; i < len(k); i++ {
		if c := k[i]; !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// identProblems checks the apiVersion and the kind a tool supplies. The values are
// not echoed.
func identProblems(apiVersion, kind string) []error {
	var out []error
	if !validAPIVersion(apiVersion) {
		out = append(out, fail("apiVersion", "must be group/version or a version: a DNS subdomain, '/', then a "+
			"lower-case DNS label that starts with a letter, for example pubsubplus.solace.com/v1beta1 (the value is "+
			"not shown)"))
	}
	if !validKind(kind) {
		out = append(out, fail("kind", "must be an upper-camel kind name: 1 to 63 letters and digits that start with "+
			"an upper-case letter, for example PubSubPlusEventBroker (the value is not shown)"))
	}
	return out
}

func (c Custom) doc() docInfo {
	d := typed(c.Kind, nameSubdomain, scopeNamespaced, c.Meta)
	d.apiVersion, d.quoted, d.kindOK = c.APIVersion, true, validKind(c.Kind)
	if !d.kindOK {
		d.shown = "Custom"
	}
	d.ident = func() []error {
		out := identProblems(c.APIVersion, c.Kind)
		switch {
		case slices.Contains(typedKinds(), c.Kind):
			out = append(out, &workload.FieldError{Field: "kind", Value: c.Kind, Rule: "is a kind M types (Deployment, " +
				"Secret, Service, ...), so a custom resource cannot take its name: use the typed document for it"})
		case slices.Contains([]string{"CustomResourceDefinition", "ClusterRole", "ClusterRoleBinding"}, c.Kind):
			out = append(out, &workload.FieldError{Field: "kind", Value: c.Kind, Rule: "is never modelled (K4, K6): " +
				"a CRD, a ClusterRole and a ClusterRoleBinding are the vendor's, so pass the vendor's text as a Raw"})
		}
		return out
	}
	d.check = func() []error {
		_, err := writer.Marshal(writer.Map(writer.KV("spec", c.Spec)), writer.Kubernetes)
		return flatten(err)
	}
	d.body = func() ([]writer.Entry, error) { return []writer.Entry{writer.KV("spec", c.Spec)}, nil }
	return d
}

// marker reports whether a line ends one YAML document or starts the next.
func marker(line string) bool {
	for _, m := range [...]string{"---", "..."} {
		if rest, ok := strings.CutPrefix(line, m); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			return true
		}
	}
	return false
}

// topLevel returns the values of the lines `key: value` at column 0, with a quote pair
// and a trailing comment removed.
func topLevel(lines []string, key string) []string {
	var out []string
	for _, l := range lines {
		v, ok := strings.CutPrefix(l, key+":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if i := strings.Index(v, " #"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		out = append(out, v)
	}
	return out
}

// textProblems checks the text of a Raw against its fields: one document, valid text,
// and one apiVersion and one kind line at column 0 that equal the fields. Nothing of the
// text is echoed.
func (r Raw) textProblems() []error {
	var out []error
	if len(r.Text) == 0 {
		return []error{fail("text", "is empty: pass the vendor's document")}
	}
	text := string(r.Text)
	if f := workload.CheckInlineText(text); f != nil {
		out = append(out, f.At("text"))
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if marker(l) {
			out = append(out, fail("text", "line "+strconv.Itoa(i+1)+" starts or ends a YAML document: pass one document "+
				"per Raw"))
			break
		}
	}
	for _, f := range [...]struct{ key, want string }{{"apiVersion", r.APIVersion}, {"kind", r.Kind}} {
		switch got := topLevel(lines, f.key); {
		case len(got) != 1:
			out = append(out, fail("text", "holds "+strconv.Itoa(len(got))+" "+f.key+" lines at column 0, and a "+
				"document holds exactly one"))
		case got[0] != f.want:
			out = append(out, fail("text", "its "+f.key+" line differs from the field of that name (the values are not "+
				"shown): make them the same"))
		}
	}
	return out
}

func (r Raw) doc() docInfo {
	d := typed(r.Kind, nameVendor, scopeEither, Meta{Name: r.Name, Namespace: r.Namespace})
	d.apiVersion, d.quoted, d.kindOK = r.APIVersion, true, validKind(r.Kind)
	if !d.kindOK {
		d.shown = "Raw"
	}
	d.unowned, d.isRaw, d.raw = true, true, r.Text
	d.ident = func() []error { return identProblems(r.APIVersion, r.Kind) }
	d.check = r.textProblems
	return d
}
