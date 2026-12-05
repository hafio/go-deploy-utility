package workload

import (
	"strings"
	"unicode"
)

// Identity is the gdu 1 identity: who deployed the container and which one it is.
// M writes the five ownership labels from it (see Labels), the same on every sink.
// Every value that is set is held to the Kubernetes label-value grammar on every
// sink, so the five labels read the same everywhere: at most 63 letters, digits,
// '-', '_' and '.', starting and ending with a letter or digit.
type Identity struct {
	// Tool is required. It is the value of the managed-by and product labels.
	Tool string

	// Instance is required. It is the value of deploy.solace.com/instance.
	Instance string

	// Solution is optional. Empty leaves the services.solace.com/solution label
	// out (S4).
	Solution string

	// DevelopedBy is optional. Empty leaves the services.solace.com/developed-by
	// label out (S4).
	DevelopedBy string

	// Version is read on Kubernetes only, for deploy.solace.com/version, and empty
	// omits it. Compose and quadlet ignore it, so a tool upgrade alone changes no
	// byte of their output (D2).
	Version string
}

// Label is one of the tool's own labels. On Kubernetes it is a pod template label.
// Its key is held to CheckLabelKey and its value to CheckLabelValue.
type Label struct {
	// Key is the label key, never under a reserved prefix.
	Key string

	// Value is the label value. Leave it empty when Var is set.
	Value string

	// Var is read on compose only. When set, the renderer writes "${Var:-}" in
	// place of Value, so the value comes from the environment compose runs with.
	// Quadlet and Kubernetes refuse it.
	Var string
}

// DigestLabel is the redeploy label. The zero value is no digest. On compose the
// label is "${EnvVar:-}", written last. On quadlet the renderer writes the digest
// of the unit text and ignores EnvVar. Kubernetes refuses a set digest.
type DigestLabel struct {
	// Key is the label key. Empty means no digest label, and EnvVar is then ignored.
	Key string

	// EnvVar is the compose variable that carries the digest, read on compose only.
	EnvVar string
}

// ReservedLabelPrefixes returns, as a fresh slice, the key prefixes a tool may not
// use for its own labels: M's three and the prefixes the engines and Kubernetes
// keep for themselves. A key is refused when it starts with one, in that letter
// case. The Namespace-only pod-security.kubernetes.io/ is not listed: a tool passes no
// label on a Namespace (kubernetes.Namespace carries the ownership labels only), so the
// prefix is added when a step gives Namespace tool labels.
func ReservedLabelPrefixes() []string {
	return []string{
		"app.kubernetes.io/managed-by",
		"services.solace.com/",
		"deploy.solace.com/",
		"com.docker.compose.",
		"io.containers.",
		"io.podman.",
		"run.oci.",
		"io.kubernetes.cri-o.",
		"container.apparmor.security.beta.kubernetes.io/",
		"seccomp.security.alpha.kubernetes.io/",
	}
}

// Labels returns the five ownership labels in the decided order: managed-by,
// product, solution, developed-by and instance. An empty Solution or DevelopedBy
// leaves its label out. The slice is fresh. It checks nothing: Spec.Check does, so
// a renderer reads Labels from a Spec that has passed.
func (i Identity) Labels() []Label {
	ls := make([]Label, 0, 5)
	ls = append(ls,
		Label{Key: "app.kubernetes.io/managed-by", Value: i.Tool},
		Label{Key: "services.solace.com/product", Value: i.Tool})
	if i.Solution != "" {
		ls = append(ls, Label{Key: "services.solace.com/solution", Value: i.Solution})
	}
	if i.DevelopedBy != "" {
		ls = append(ls, Label{Key: "services.solace.com/developed-by", Value: i.DevelopedBy})
	}
	return append(ls, Label{Key: "deploy.solace.com/instance", Value: i.Instance})
}

// Check applies the identity rules for a sink and returns the first problem. Tool
// and Instance are required. Solution, DevelopedBy and, on Kubernetes only, Version
// may be empty, and are held to the label-value grammar when set. No message
// carries a value.
func (i Identity) Check(sink Sink) *FieldError {
	if f := checkSink("identity", sink); f != nil {
		return f
	}
	for _, v := range [...]struct {
		field, value string
		required     bool
		skip         bool
	}{
		{"identity.tool", i.Tool, true, false},
		{"identity.instance", i.Instance, true, false},
		{"identity.solution", i.Solution, false, false},
		{"identity.developedBy", i.DevelopedBy, false, false},
		{"identity.version", i.Version, false, sink != SinkKubernetes},
	} {
		switch {
		case v.skip:
		case v.value == "" && v.required:
			return fail(v.field, "is empty: this identity value is required, so state it, for example solmq-conn-util")
		case !validLabelValue(v.value):
			return fail(v.field, "must be a label value: at most 63 letters, digits, '-', '_' or '.', starting and "+
				"ending with a letter or digit (the value is not shown)")
		}
	}
	return nil
}

// validLabelValue reports whether s is a Kubernetes label value: empty, or at most
// 63 letters, digits, '-', '_' and '.', starting and ending with a letter or digit.
func validLabelValue(s string) bool {
	if s == "" {
		return true
	}
	if len(s) > 63 || !isAlnum(s[0]) || !isAlnum(s[len(s)-1]) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !isAlnum(c) && c != '-' && c != '_' && c != '.' {
			return false
		}
	}
	return true
}

// validQualifiedName reports whether s is a Kubernetes qualified name: an optional
// lower-case DNS subdomain of at most 253 characters and '/', then a name of 1 to
// 63 letters, digits, '-', '_' and '.', starting and ending with a letter or digit.
func validQualifiedName(s string) bool {
	prefix, name, hasPrefix := strings.Cut(s, "/")
	if !hasPrefix {
		name = s
	} else {
		if len(prefix) > 253 {
			return false
		}
		for _, part := range strings.Split(prefix, ".") {
			if !ValidDNSLabel(part) {
				return false
			}
		}
	}
	return name != "" && validLabelValue(name)
}

// CheckLabelKey checks a label key a tool supplies, per sink (D3). Every sink
// refuses an empty key and a key that starts with a reserved prefix
// (ReservedLabelPrefixes, matched in letter case at the start); the prefix is shown
// as a fixed-list word and the key never is. Kubernetes then takes only a qualified
// name: an optional lower-case DNS subdomain of at most 253 characters and '/', then
// a name of 1 to 63 letters, digits, '-', '_' and '.', starting and ending with a
// letter or digit. Compose and quadlet take any CheckText text with no whitespace
// (unicode.IsSpace), '=' or '$', and no length limit: the compose writer refuses
// '$' and a space in a data key, and podman splits key=value at the first '=', so
// one rule keeps a compose description valid on quadlet. A description valid on
// compose may therefore be refused on Kubernetes.
func CheckLabelKey(sink Sink, key string) *FieldError {
	const field = "label key"
	if f := checkSink(field, sink); f != nil {
		return f
	}
	if key == "" {
		return fail(field, "is empty: write a label key such as example.com/role")
	}
	for _, p := range ReservedLabelPrefixes() {
		if strings.HasPrefix(key, p) {
			return failValue(field, p, "starts with this prefix, which M or the container engine keeps for itself (the "+
				"key is not shown): choose another prefix")
		}
	}
	if sink == SinkKubernetes {
		if validQualifiedName(key) {
			return nil
		}
		return fail(field, "must be a Kubernetes qualified name: an optional lower-case DNS subdomain of up to 253 "+
			"characters and '/', then a name of 1 to 63 letters, digits, '-', '_' or '.' that starts and ends with a "+
			"letter or digit (the key is not shown)")
	}
	if f := CheckText(key); f != nil {
		return f.At(field)
	}
	if strings.ContainsFunc(key, unicode.IsSpace) || strings.ContainsAny(key, "=$") {
		return fail(field, "holds whitespace, '=' or '$', which a "+sink.String()+" label line cannot carry (the key is "+
			"not shown): remove the character")
	}
	return nil
}

// CheckLabelValue checks a label value a tool supplies. Every sink takes CheckText
// text. Kubernetes also takes the label-value grammar: empty, or at most 63
// letters, digits, '-', '_' and '.', starting and ending with a letter or digit.
// The value is never echoed.
func CheckLabelValue(sink Sink, v string) *FieldError {
	const field = "label value"
	if f := checkSink(field, sink); f != nil {
		return f
	}
	if f := CheckText(v); f != nil {
		return f.At(field)
	}
	if sink == SinkKubernetes && !validLabelValue(v) {
		return fail(field, "must be a Kubernetes label value: at most 63 letters, digits, '-', '_' or '.', starting and "+
			"ending with a letter or digit (the value is not shown)")
	}
	return nil
}

// Check applies the label rules for a sink and returns the first problem. The key
// passes CheckLabelKey. When Var is set it must pass CheckComposeVar, Value must be
// empty and the sink must be compose; otherwise Value passes CheckLabelValue. No
// message carries a key or a value.
func (l Label) Check(sink Sink) *FieldError {
	if f := CheckLabelKey(sink, l.Key); f != nil {
		return f.At("label.key")
	}
	if l.Var == "" {
		if f := CheckLabelValue(sink, l.Value); f != nil {
			return f.At("label.value")
		}
		return nil
	}
	if l.Value != "" {
		return fail("label.var", "is set together with a value: write the value or the variable, not both")
	}
	if sink != SinkCompose {
		return fail("label.var", "is read on compose only: a "+sink.String()+" label has no variable to read; write a "+
			"value instead")
	}
	return CheckComposeVar(l.Var).At("label.var")
}

// Check applies the digest rules for a sink. The zero value is no digest and passes.
// A set Key must pass CheckLabelKey. Compose needs EnvVar and holds it to
// CheckComposeVar; quadlet ignores EnvVar. Kubernetes refuses a set digest, which
// has no place in a pod template.
func (d DigestLabel) Check(sink Sink) *FieldError {
	if f := checkSink("digest", sink); f != nil {
		return f
	}
	if d.Key == "" {
		return nil
	}
	if sink == SinkKubernetes {
		return fail("digest.key", "has no Kubernetes form: a Deployment carries no redeploy digest label; remove the digest")
	}
	if f := CheckLabelKey(sink, d.Key); f != nil {
		return f.At("digest.key")
	}
	if sink == SinkCompose {
		if d.EnvVar == "" {
			return fail("digest.envVar", "is empty: compose reads the digest from this environment variable; name it")
		}
		return CheckComposeVar(d.EnvVar).At("digest.envVar")
	}
	return nil
}
