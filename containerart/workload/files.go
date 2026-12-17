package workload

import (
	"errors"
	"path"
	"strconv"
	"strings"
	"unicode"
)

// Relabel is the SELinux relabel option of a bind mount (Q8).
type Relabel int

const (
	// RelabelNone writes no relabel option. It is the zero value.
	RelabelNone Relabel = iota

	// RelabelShared writes the z option: the content is shared between containers.
	RelabelShared

	// RelabelPrivate writes the Z option: the content is private to this container.
	RelabelPrivate
)

// Mount is a host bind mount, written in compose's short syntax and as a quadlet
// Volume= line. Kubernetes has no host bind mount and refuses it. The zero value is
// read-only (ruling 9): the flag is inverted so that a forgotten field writes the
// ro option.
type Mount struct {
	// Source is an absolute host path, held to CheckMountSource.
	Source string

	// Target is a clean absolute path in the container with no ':'.
	Target string

	// Writable false writes the ro option.
	Writable bool

	// Relabel is none (the zero value), z or Z.
	Relabel Relabel
}

// Secret is a secret file. The value never enters the description. Compose reads
// EnvVar and Kubernetes reads Key and Volume; the other sinks ignore the fields
// they do not read (D2), so a tool fills one Secret for any sink.
type Secret struct {
	// Name is the compose secret name, the podman secret name or the Kubernetes
	// Secret name. Compose lets it start with '.', '_' or '-'; the others need a
	// letter or digit.
	Name string

	// Target is the absolute file path in the container, as for a mount.
	Target string

	// EnvVar is read on compose only: the variable the environment provider reads.
	EnvVar string

	// Key is read on Kubernetes only: the key inside the Secret.
	Key string

	// Volume is read on Kubernetes only: the volume name. The same Volume is one
	// projected volume.
	Volume string
}

// Config is a file whose text is held in a secret on every platform. Compose: a
// secrets: entry read from EnvVar, and the tool hands Content over in the environment
// compose runs with. Kubernetes: a key of the workload's config Secret, mounted by
// subPath. Quadlet: a Secret= line named Name, with the podman secret created by the
// tool from Content. EnvVar is read on compose only and Key on Kubernetes only; the
// other sinks ignore them.
type Config struct {
	// Name is the compose secret name or the podman secret name, held to the same
	// rule as a Secret's.
	Name string

	// Target is the absolute file path in the container, as for a mount.
	Target string

	// EnvVar is read on compose only: the variable compose reads the text from. It
	// is required there and held to CheckComposeVar, as a Secret's EnvVar is.
	EnvVar string

	// Key is read on Kubernetes only: the key in the config Secret. Empty means the
	// basename of Target.
	Key string

	// Content is the text, held to CheckInlineText, kept as given and never echoed.
	// Empty is refused.
	Content string
}

// checkTarget checks a path inside the container: valid text, absolute, with no ':'
// and equal to its path.Clean, so that two paths are nested or equal exactly when
// their text says so. The path is not echoed.
func checkTarget(field, target string) *FieldError {
	if f := CheckText(target); f != nil {
		return f.At(field)
	}
	if !strings.HasPrefix(target, "/") || strings.Contains(target, ":") || path.Clean(target) != target {
		return fail(field, "must be a clean absolute path with no ':': start with '/', and leave out '..', '.', "+
			"doubled or trailing '/' (the value is not shown); for example /etc/app/app.yml")
	}
	return nil
}

// CheckContainerPath checks a path inside the container: valid text, absolute, with no
// ':' and equal to its path.Clean, the rule a mount, secret and config target take. It
// names field in the error. The path is not echoed.
func CheckContainerPath(field, p string) *FieldError { return checkTarget(field, p) }

// quadletTarget refuses a container path that a quadlet unit line cannot carry: in
// `Secret=<name>,type=mount,target=<path>` a comma starts another option, which S9 says
// M never sets, a trailing backslash joins the next line to this one, and whitespace
// or a quote splits or ends the value. It holds the mount source rule (quadletUnsafe)
// plus whitespace and the comma. The path is not echoed. Compose and Kubernetes take
// such a path, which YAML quotes.
func quadletTarget(field, target string) *FieldError {
	if strings.ContainsFunc(target, unicode.IsSpace) || strings.ContainsAny(target, quadletUnsafe+",") {
		return fail(field, "must not hold whitespace, a quote, a backtick, a backslash, '$' or ',' on quadlet (the value is "+
			"not shown): the unit line cannot carry them")
	}
	return nil
}

// checkObjectName checks the name of a secret or a config: at most 253 letters,
// digits, '.', '_' and '-'. Quadlet and Kubernetes start it with a letter or digit; on
// compose any of those characters may come first, as the compose spec's key pattern
// for top-level secrets and configs (^[a-zA-Z0-9._-]+$) allows, so a name such as
// _GEN_PASSWORD renders. On Kubernetes each part between dots must also be a DNS
// label, so the name is a DNS subdomain. The name is not echoed.
func checkObjectName(field string, sink Sink, name string) *FieldError {
	ok := name != "" && len(name) <= 253 && (sink == SinkCompose || isAlnum(name[0]))
	for i := 0; ok && i < len(name); i++ {
		c := name[i]
		ok = isAlnum(c) || c == '.' || c == '_' || c == '-'
	}
	if ok && sink == SinkKubernetes {
		ok = ValidDNSSubdomain(name)
	}
	switch {
	case ok:
		return nil
	case sink == SinkCompose:
		return fail(field, "must be 1 to 253 letters, digits, '.', '_' or '-' (the value is not shown)")
	}
	return failf(field, "must be at most 253 letters, digits, '.', '_' or '-', starting with a letter or digit; on "+
		"Kubernetes also a DNS subdomain of lower-case labels with no '_' (the value is not shown)")
}

// CheckSecretName checks the name of a secret in the engine's store for a sink, with
// the rule a Secret's Name passes: at most 253 letters, digits, '.', '_' and '-',
// starting with a letter or digit (on compose, any of them first), and on Kubernetes
// also a DNS subdomain. A client holds every name it is given to this rule, so it
// creates only names a unit can mount. The name is not echoed.
func CheckSecretName(sink Sink, name string) *FieldError {
	if f := checkSink("secret name", sink); f != nil {
		return f
	}
	return checkObjectName("secret name", sink, name)
}

// ValidDataKey reports whether s is a Secret key: 1 to 253 letters, digits, '-', '_' and
// '.', and not "." or "..". Secret.Check and Config.Check hold their Kubernetes key to it,
// and the Kubernetes documents hold every data key to it.
func ValidDataKey(s string) bool {
	if s == "" || len(s) > 253 || s == "." || s == ".." {
		return false
	}
	for i := 0; i < len(s); i++ {
		if c := s[i]; !isAlnum(c) && c != '-' && c != '_' && c != '.' {
			return false
		}
	}
	return true
}

// Check applies the mount rules for a sink and returns the first problem. The
// source passes CheckMountSource, which refuses every mount on Kubernetes. The
// target is a clean absolute path with no ':', and on quadlet holds no whitespace,
// quote, backtick, backslash, '$' or ','. Relabel is one of the three values.
// No message carries a path.
func (m Mount) Check(sink Sink) *FieldError {
	if f := CheckMountSource(sink, m.Source); f != nil {
		return f.At("mount.source")
	}
	if f := checkTarget("mount.target", m.Target); f != nil {
		return f
	}
	if sink == SinkQuadlet {
		if f := quadletTarget("mount.target", m.Target); f != nil {
			return f
		}
	}
	if m.Relabel < RelabelNone || m.Relabel > RelabelPrivate {
		return failf("mount.relabel", "is %d, which is not a relabel option: use RelabelNone, RelabelShared or "+
			"RelabelPrivate", int(m.Relabel))
	}
	return nil
}

// Check applies the secret rules for a sink and returns the first problem. The name
// is checked as for a config, and the target as for a mount, quadlet's target rule
// included. Compose needs EnvVar, held to CheckComposeVar. Kubernetes needs Key, a
// Secret key, and Volume, a DNS label. Each refusal names the field. The other sinks
// ignore the fields they do not read. No message carries a name or a path.
func (s Secret) Check(sink Sink) *FieldError {
	if f := checkSink("secret", sink); f != nil {
		return f
	}
	if f := checkObjectName("secret.name", sink, s.Name); f != nil {
		return f
	}
	if f := checkTarget("secret.target", s.Target); f != nil {
		return f
	}
	if sink == SinkQuadlet {
		if f := quadletTarget("secret.target", s.Target); f != nil {
			return f
		}
	}
	switch sink {
	case SinkCompose:
		if s.EnvVar == "" {
			return fail("secret.envVar", "is empty: compose reads the secret from this environment variable; name it")
		}
		return CheckComposeVar(s.EnvVar).At("secret.envVar")
	case SinkKubernetes:
		if !ValidDataKey(s.Key) {
			return fail("secret.key", "must name a key of the Secret: 1 to 253 letters, digits, '-', '_' or '.' (the "+
				"value is not shown); for example password")
		}
		if !ValidDNSLabel(s.Volume) {
			return fail("secret.volume", "must be a DNS label naming the volume: 1 to 63 lower-case letters, digits "+
				"and '-' (the value is not shown); for example secrets")
		}
	}
	return nil
}

// Check applies the config rules for a sink and returns the first problem. The name
// and target are checked as for a secret, Content must not be empty and passes
// CheckInlineText, on compose EnvVar is required and passes CheckComposeVar, and on
// Kubernetes a set Key is a Secret key. The other sinks ignore EnvVar and Key. No
// message carries a name, a path or the content; the content is described by a byte
// offset.
func (c Config) Check(sink Sink) *FieldError {
	if f := checkSink("config", sink); f != nil {
		return f
	}
	if f := checkObjectName("config.name", sink, c.Name); f != nil {
		return f
	}
	if f := checkTarget("config.target", c.Target); f != nil {
		return f
	}
	if sink == SinkQuadlet {
		if f := quadletTarget("config.target", c.Target); f != nil {
			return f
		}
	}
	if c.Content == "" {
		return fail("config.content", "is empty: a config of nothing is a mistake; write the file's text")
	}
	if f := CheckInlineText(c.Content); f != nil {
		return f.At("config.content")
	}
	if sink == SinkCompose {
		if c.EnvVar == "" {
			return fail("config.envVar", "is empty: compose reads the config from this environment variable; name it")
		}
		return CheckComposeVar(c.EnvVar).At("config.envVar")
	}
	if sink == SinkKubernetes && c.Key != "" && !ValidDataKey(c.Key) {
		return fail("config.key", "must be a Secret key: 1 to 253 letters, digits, '-', '_' or '.' (the value is "+
			"not shown); leave it empty to use the basename of the target")
	}
	return nil
}

// targetRef is one container path of a secret, a config or a mount, with the field that
// holds it and whether it is a mount.
type targetRef struct {
	field string
	path  string
	mount bool
}

// under reports whether child lies below parent. A path is not under itself.
func under(child, parent string) bool {
	return child != parent && strings.HasPrefix(child, strings.TrimSuffix(parent, "/")+"/")
}

// targetProblems finds the C5 problems among the three lists, in list order.
func targetProblems(secrets []Secret, configs []Config, mounts []Mount) []*FieldError {
	var all []targetRef
	for i, s := range secrets {
		all = append(all, targetRef{"secrets[" + strconv.Itoa(i) + "].target", s.Target, false})
	}
	for i, c := range configs {
		all = append(all, targetRef{"configs[" + strconv.Itoa(i) + "].target", c.Target, false})
	}
	for i, m := range mounts {
		all = append(all, targetRef{"mounts[" + strconv.Itoa(i) + "].target", m.Target, true})
	}
	var out []*FieldError
	for j, b := range all {
		for _, a := range all[:j] {
			switch {
			case a.path == b.path:
				out = append(out, failf(b.field, "is the same path as %s: give each secret, config and mount its own "+
					"target (the path is not shown)", a.field))
			case a.mount != b.mount && (under(b.path, a.path) || under(a.path, b.path)):
				out = append(out, failf(b.field, "lies inside, or holds, the path of %s, and a mount hides or is hidden "+
					"by a file there: move one of them (the path is not shown)", a.field))
			}
		}
	}
	return out
}

// CheckTargets applies the C5 and duplicate rules to the container paths of the
// three lists. Two equal paths anywhere across the three lists are refused, and so
// is a secret or config path equal to or inside a mount path, or a mount path inside
// a secret or config path. A mount inside another mount is allowed. It returns the
// errors.Join of every problem found, each a *FieldError that names both fields by
// index and never shows a path, and nil when there is none. The paths are compared
// as written, so a caller checks each with Secret.Check, Config.Check and
// Mount.Check first.
func CheckTargets(secrets []Secret, configs []Config, mounts []Mount) error {
	problems := targetProblems(secrets, configs, mounts)
	errs := make([]error, len(problems))
	for i, f := range problems {
		errs[i] = f
	}
	return errors.Join(errs...)
}
