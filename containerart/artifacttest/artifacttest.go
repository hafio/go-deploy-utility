// Package artifacttest checks rendered compose files, quadlet units and Kubernetes
// documents for what both tools promise: privileges stated and never widened,
// quadlet keys within the tool's podman floor, secrets mounted at absolute paths, the
// network a file states, and the ownership labels on a compose service, a quadlet unit
// and every Kubernetes document that is owned (with the lib annotation on the last).
//
// The Check functions are pure and return one error listing every problem, so
// their rules are testable without a fake testing.T. The Assert functions wrap
// them for a tool's own tests, which pass in every artifact shape the tool
// renders: a token smuggled in behind a conditional only fails for the shape
// that writes it.
package artifacttest

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/libver"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// Widening returns the spellings that would widen a container's privileges in a
// compose file or a quadlet unit: extended privileges, no-new-privileges turned
// off, added capabilities, host devices, kernel tunables, a relaxed SELinux or
// seccomp confinement, and the host's pid, ipc or user namespace. It is the union
// of both tools' lists, keeping the broader spelling where they differed, plus the
// podman flags that can ride a quadlet PodmanArgs= line.
//
// The four podman flag spellings of host networking are in it, since a quadlet
// PodmanArgs= line must never carry one. The compose key and the quadlet key of host
// networking are not (see HostNetwork and AssertNetwork: solace-util writes them when
// the operator asks), and neither are the Kubernetes spellings (see KubernetesWidening).
// Each call returns a new slice.
func Widening() []string {
	return []string{
		"privileged: true", "--privileged", "Privileged=true",
		"no-new-privileges:false", "no-new-privileges=false", "NoNewPrivileges=false",
		"cap_add", "AddCapability", "SYS_ADMIN",
		"devices:", "AddDevice",
		"sysctls:", "Sysctl=",
		"SecurityLabelDisable", "label=disable", "label:disable",
		"SeccompProfile=", "unconfined", "Unconfined",
		"pid: host", "ipc: host",
		"--cap-add", "--device", "--sysctl",
		"--pid=host", "--pid host", "--ipc=host", "--ipc host", "--userns=host", "--userns host",
		"--network=host", "--network host", "--net=host", "--net host",
	}
}

// HostNetwork returns the compose and quadlet spellings of host networking, then
// the podman flags that can ride a quadlet PodmanArgs= line. The compose spelling
// is always first and the quadlet key second, so a caller can pick either. The four
// flags are also in Widening.
// solmq-conn-util forbids host networking in every artifact. solace-util writes it
// only when the operator asks, and checks that no other shape carries it.
//
// HostNetwork stays exported until the last adoption step, when AssertNetwork, which
// checks the one network an artifact states, replaces it.
func HostNetwork() []string {
	return []string{"network_mode: host", "Network=host",
		"--network=host", "--network host", "--net=host", "--net host"}
}

// CheckAbsent reports every token found in the artifact. Spaces, tabs and quotes
// are dropped from both before matching, and case is folded, so "privileged:true",
// a quoted "privileged" key and "privileged: True" are all caught by
// "privileged: true". A match inside a longer word is reported as well: the check
// errs on the strict side. Two tokens that differ only in case or spacing are
// reported once, under the first spelling.
func CheckAbsent(artifact string, tokens []string) error {
	flat := squeeze(artifact)
	var found []string
	var errs []error
	seen := make(map[string]bool, len(tokens))
	for _, tok := range tokens {
		t := squeeze(tok)
		switch {
		case t == "":
			errs = append(errs, fmt.Errorf("token %q is empty once spaces and quotes are dropped, so it would match anything; fix the token list", tok))
		case seen[t]:
		case strings.Contains(flat, t):
			found = append(found, strconv.Quote(tok))
		}
		seen[t] = true
	}
	if len(found) > 0 {
		errs = append(errs, fmt.Errorf("carries %s, which the container posture forbids; take it out of the renderer", strings.Join(found, ", ")))
	}
	return errors.Join(errs...)
}

// squeeze drops spaces, tabs and quotes, and folds case.
func squeeze(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '"', '\'':
			return -1
		}
		return r
	}, s))
}

// CheckComposePosture reports a compose file that does not carry compose.Posture
// exactly once at service indent, or that spells no-new-privileges with the
// deprecated ':' separator. Both tools render one service per file.
func CheckComposePosture(artifact string) error {
	var errs []error
	// Counted by its first line: the block ends in a newline, so counting the
	// whole block would miss a second copy written straight after the first.
	first := compose.Posture[:strings.Index(compose.Posture, "\n")+1]
	switch n := strings.Count(artifact, "\n"+first); {
	case n != 1:
		errs = append(errs, fmt.Errorf("want the posture block (compose.Posture) exactly once at service indent, got %d: privileged: false, cap_drop ALL and no-new-privileges=true are stated, never inherited", n))
	case !strings.Contains(artifact, "\n"+compose.Posture):
		errs = append(errs, errors.New("the posture block is incomplete or out of order; write compose.Posture as it is"))
	}
	if strings.Contains(artifact, "no-new-privileges:") {
		errs = append(errs, errors.New("no-new-privileges uses the deprecated ':' separator, which dockerd warns about on every create; write it as compose.Posture does, with '='"))
	}
	return errors.Join(errs...)
}

// CheckQuadletPosture reports a unit in which a line of quadlet.Posture is
// missing, written more than once, or outside [Container]. Elsewhere quadlet does
// not read it: in [Service], NoNewPrivileges is systemd's own key and binds podman
// instead of the container.
func CheckQuadletPosture(unit string) error {
	var errs []error
	lines := unitLines(unit)
	for _, want := range strings.Split(strings.TrimSuffix(quadlet.Posture, "\n"), "\n") {
		in, out := 0, 0
		for _, l := range lines {
			switch {
			case l.text != want:
			case l.section == "[Container]":
				in++
			default:
				out++
			}
		}
		switch {
		case in+out == 0:
			errs = append(errs, fmt.Errorf("%s is missing; write quadlet.Posture into [Container]", want))
		case out > 0:
			errs = append(errs, fmt.Errorf("%s sits outside [Container], where quadlet does not read it; move it into [Container]", want))
		case in > 1:
			errs = append(errs, fmt.Errorf("%s is written %d times; write it once", want, in))
		}
	}
	return errors.Join(errs...)
}

// CheckQuadletKeys reports every [Container] key that podman at floor (such as
// "4.7") does not accept. Quadlet refuses a unit carrying a key it does not know,
// so each key is a version floor of its own, and a newer key fails the unit on
// every older host. A key missing from the release table is reported too: add it
// with the podman release that introduced it, read from
// pkg/systemd/quadlet/quadlet.go at that tag.
func CheckQuadletKeys(unit, floor string) error {
	limit, err := parseRelease(floor)
	if err != nil {
		return err
	}
	since := quadletKeySince()
	var errs []error
	for _, l := range unitLines(unit) {
		t := strings.TrimSpace(l.text)
		if l.section != "[Container]" || t == "" || t[0] == '#' || t[0] == ';' {
			continue
		}
		key, _, ok := strings.Cut(t, "=")
		if !ok {
			errs = append(errs, fmt.Errorf("line %d in [Container] is not KEY=VALUE: %q", l.no, l.text))
			continue
		}
		key = strings.TrimSpace(key)
		rel, known := since[key]
		switch {
		case !known:
			errs = append(errs, fmt.Errorf("line %d: [Container] key %s is not in the release table; add it with the podman release that introduced it, and raise the floor if that is newer than %s", l.no, key, floor))
		case rel[0] > limit[0] || rel[0] == limit[0] && rel[1] > limit[1]:
			errs = append(errs, fmt.Errorf("line %d: [Container] key %s needs podman %d.%d, above the floor %s; a host on an older podman refuses the unit", l.no, key, rel[0], rel[1], floor))
		}
	}
	return errors.Join(errs...)
}

// quadletKeySince maps each [Container] key M writes, as a field of the description or as
// a tool's extra, to the podman release that first accepts it. Memory is listed although M
// does not write it: it set solace-util's floor at 5.5 before the memory cap moved to
// PodmanArgs=--memory=, and it stays so that writing it again fails the check.
//
// ReadOnly, Tmpfs and Pull were read on 2026-12-05 from pkg/systemd/quadlet/quadlet.go
// at the release tags of github.com/containers/podman: KeyReadOnly is in the
// supported-key list of v4.4.0, the first release with quadlet; KeyTmpfs is absent from
// v4.4.0 and present in v4.5.0; KeyPull is absent from v4.5.0 and present in v4.6.0.
// The quadlet reference carries no "added in" lines for them.
//
// AddHost was read on 2026-12-13 at the release tags of the same repository:
// RELEASE_NOTES.md at v5.3.0 lists under Features "Quadlet `.container` and `.pod` files
// now support a new key, `AddHost`, to add hosts to the container or pod.";
// pkg/systemd/quadlet/quadlet.go at v5.3.0 defines KeyAddHost, lists it in
// supportedContainerKeys and maps it to --add-host; the key list of the same file at
// v5.2.5 goes from KeyAddDevice to KeyAllTags with no KeyAddHost.
func quadletKeySince() map[string][2]int {
	since := map[string][2]int{}
	for _, r := range []struct {
		release [2]int
		keys    []string
	}{
		{[2]int{4, 4}, []string{"Image", "ContainerName", "User", "Group", "NoNewPrivileges", "DropCapability",
			"PodmanArgs", "Network", "PublishPort", "Volume", "Environment", "Label", "ReadOnly"}},
		{[2]int{4, 5}, []string{"HealthCmd", "HealthInterval", "HealthTimeout", "HealthRetries",
			"HealthStartPeriod", "Secret", "Tmpfs"}},
		{[2]int{4, 6}, []string{"HostName", "Pull"}},
		{[2]int{4, 7}, []string{"ShmSize", "Ulimit"}},
		{[2]int{5, 3}, []string{"AddHost"}},
		{[2]int{5, 5}, []string{"Memory"}},
	} {
		for _, k := range r.keys {
			since[k] = r.release
		}
	}
	return since
}

// parseRelease reads a MAJOR.MINOR podman release.
func parseRelease(v string) ([2]int, error) {
	major, minor, ok := strings.Cut(v, ".")
	x, err1 := strconv.Atoi(major)
	y, err2 := strconv.Atoi(minor)
	if !ok || err1 != nil || err2 != nil || x < 0 || y < 0 {
		return [2]int{}, fmt.Errorf("podman floor %q is not MAJOR.MINOR; pass the release the tool documents, such as 4.7", v)
	}
	return [2]int{x, y}, nil
}

// CheckSecretTargets reports a secret that is not mounted at an absolute path. A
// bare name or a relative target lands under the engine's own /run/secrets, where
// the application never looks, and nothing reports it: the service just fails to
// authenticate later.
//
// In a compose file it reads only the service-level secrets: block at indent 4.
// Each item must be the long syntax, a source: with a target: that starts with '/'
// once quotes are stripped. A service-level secrets: written in any other shape is
// reported rather than skipped, since a check that cannot read a block would pass
// it: a value on the key's own line (a flow list), or a block with no item. An item
// is a "- " line at indent 4, the key's own indent, as writer.Marshal lays it out, or
// at indent 6, as the parked compose.ServiceSecrets does. The top-level secrets: map and inline
// content: blocks are never read. In a quadlet unit it reads every Secret= line in
// [Container], which must carry a target= option that starts with '/'. CRLF line
// endings are read as LF.
func CheckSecretTargets(artifact string) error {
	artifact = strings.ReplaceAll(artifact, "\r\n", "\n")
	items, errs := composeSecretItems(strings.Split(artifact, "\n"))
	for _, item := range items {
		if err := checkComposeSecret(item); err != nil {
			errs = append(errs, err)
		}
	}
	for _, l := range unitLines(artifact) {
		value, ok := strings.CutPrefix(strings.TrimSpace(l.text), "Secret=")
		if !ok || l.section != "[Container]" {
			continue
		}
		opts := strings.Split(value, ",")
		target, found := "", false
		for _, o := range opts[1:] {
			if v, ok := strings.CutPrefix(o, "target="); ok {
				target, found = v, true
			}
		}
		switch {
		case !found:
			errs = append(errs, fmt.Errorf("line %d: Secret=%s has no target=, so podman mounts it under its own /run/secrets; give it an absolute target=", l.no, opts[0]))
		case !strings.HasPrefix(target, "/"):
			errs = append(errs, fmt.Errorf("line %d: Secret=%s mounts at %q, which is not an absolute path; give it an absolute target=", l.no, opts[0], target))
		}
	}
	return errors.Join(errs...)
}

// composeSecretItems returns the items of every service-level secrets: block,
// each as its trimmed lines, and an error for each service-level secrets: it
// cannot read. A block runs from a line at indent 4 that is "secrets:" and nothing
// else to the next non-blank line at indent 4 or less that is not a "- " line, and an
// item starts at a "- " line at indent 4 or 6: the first one sets the indent of the
// rest.
func composeSecretItems(lines []string) ([][]string, []error) {
	var items [][]string
	var errs []error
	in, cur, open, itemAt := false, -1, 0, 0
	// end closes the open block, reporting one that held no item it could read.
	end := func() {
		if in && cur < 0 {
			errs = append(errs, fmt.Errorf("line %d: the service's secrets: has no item, so its targets cannot be checked; "+
				"write each secret as a \"- source:\" item under secrets:", open))
		}
		in, cur = false, -1
	}
	for i, l := range lines {
		t := strings.TrimSpace(l)
		indent := len(l) - len(strings.TrimLeft(l, " "))
		switch {
		case indent == 4 && t == "secrets:":
			end()
			in, cur, open, itemAt = true, -1, i+1, 0
		case indent == 4 && strings.HasPrefix(t, "secrets:"):
			end()
			errs = append(errs, fmt.Errorf("line %d: the service's %s is not a block this check can read, so its targets cannot be checked; "+
				"write secrets: on its own line with one \"- source:\" item per secret", i+1, t))
		case !in || t == "":
		case indent <= 4 && !(indent == 4 && strings.HasPrefix(t, "- ")):
			end()
		case strings.HasPrefix(t, "- ") && (indent == itemAt || itemAt == 0 && (indent == 4 || indent == 6)):
			itemAt = indent
			items = append(items, []string{t})
			cur = len(items) - 1
		case cur >= 0:
			items[cur] = append(items[cur], t)
		}
	}
	end()
	return items, errs
}

// checkComposeSecret checks one service-level secrets: item.
func checkComposeSecret(item []string) error {
	first := strings.TrimPrefix(item[0], "- ")
	name, long := strings.CutPrefix(first, "source:")
	if !long {
		return fmt.Errorf("service secret %s uses the short syntax, which mounts it under the engine's own /run/secrets; write a source: and an absolute target:", first)
	}
	name = strings.TrimSpace(name)
	for _, l := range item[1:] {
		v, ok := strings.CutPrefix(l, "target:")
		if !ok {
			continue
		}
		if v = strings.Trim(strings.TrimSpace(v), `"'`); !strings.HasPrefix(v, "/") {
			return fmt.Errorf("service secret %s mounts at %q, which is not an absolute path; give it an absolute target:", name, v)
		}
		return nil
	}
	return fmt.Errorf("service secret %s has no target:, so it mounts under the engine's own /run/secrets; give it an absolute target:", name)
}

// unitLine is one line of a unit with the section it sits in, such as
// "[Container]", or "" before the first section.
type unitLine struct {
	section string
	text    string
	no      int
}

// unitLines splits a unit into its lines, leaving out the section headers. A
// section runs from its header to the next line that starts with '['.
func unitLines(unit string) []unitLine {
	var out []unitLine
	section := ""
	for i, text := range strings.Split(unit, "\n") {
		if strings.HasPrefix(text, "[") {
			section = strings.TrimSpace(text)
			continue
		}
		out = append(out, unitLine{section: section, text: text, no: i + 1})
	}
	return out
}

// kubeDoc is one document of a Kubernetes stream, read as lines: its kind, its metadata
// name, and the lines under metadata.labels and metadata.annotations, trimmed.
type kubeDoc struct {
	kind, name          string
	labels, annotations []string
}

// kubeScalar returns the text of a scalar value: a double-quoted string unquoted, a
// single-quoted one with its quotes dropped, anything else as it stands.
func kubeScalar(v string) string {
	v = strings.TrimSpace(v)
	if u, err := strconv.Unquote(v); err == nil && strings.HasPrefix(v, `"`) {
		return u
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return v[1 : len(v)-1]
	}
	return v
}

// parseKubeDoc reads the kind, the metadata name and the label and annotation lines of
// one document. It reads lines, not YAML: the kind at column 0, and under a column-0
// `metadata:` the name, `labels:` and `annotations:` at indent 2 and their lines below.
func parseKubeDoc(lines []string) kubeDoc {
	var d kubeDoc
	inMeta, section := false, ""
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "kind:"):
			d.kind = kubeScalar(strings.TrimPrefix(l, "kind:"))
			inMeta, section = false, ""
		case l == "metadata:":
			inMeta, section = true, ""
		case l != "" && l[0] != ' ' && l[0] != '#':
			inMeta, section = false, ""
		case inMeta && strings.HasPrefix(l, "    "):
			switch section {
			case "labels":
				d.labels = append(d.labels, strings.TrimSpace(l))
			case "annotations":
				d.annotations = append(d.annotations, strings.TrimSpace(l))
			}
		case inMeta && len(l) > 2 && strings.HasPrefix(l, "  ") && l[2] != ' ':
			t := strings.TrimSpace(l)
			section = ""
			switch {
			case strings.HasPrefix(t, "name:"):
				d.name = kubeScalar(strings.TrimPrefix(t, "name:"))
			case t == "labels:" || t == "annotations:":
				section = strings.TrimSuffix(t, ":")
			}
		}
	}
	return d
}

// kubeDocs splits a stream at its "---" lines and reads each document that holds a
// line. A stream ends in a newline, which leaves an empty last piece that is dropped.
func kubeDocs(stream string) []kubeDoc {
	var out []kubeDoc
	var lines []string
	flush := func() {
		if strings.TrimSpace(strings.Join(lines, "")) != "" {
			out = append(out, parseKubeDoc(lines))
		}
		lines = nil
	}
	for _, l := range strings.Split(strings.ReplaceAll(stream, "\r\n", "\n"), "\n") {
		if l == "---" {
			flush()
			continue
		}
		lines = append(lines, l)
	}
	flush()
	return out
}

// CheckKubernetesOwnership reports every document of a rendered Kubernetes stream that
// does not carry the ownership of id. An owned document carries, under metadata, the
// labels app.kubernetes.io/managed-by, services.solace.com/product,
// services.solace.com/solution and services.solace.com/developed-by (the last two when
// set) and deploy.solace.com/instance, exactly and in the order id.Labels returns them,
// and, first among its annotations, deploy.solace.com/lib with the module's lib value
// (go-deploy-devel on an unstamped build) and, when id.Version is set, the version
// annotation next. A document named in unowned, as "Kind/name" such as
// "Secret/regcred" or "Namespace/operator-system" (an unowned image-pull Secret, a
// vendor document), must carry no label and no annotation, and a name that matches no
// document is reported. A stream with no document is reported. The labels must be
// exactly those, except on a `kind: Pod`, whose labels must begin with them and may go
// on with the pod's own. Labels of a pod template or of a selector are not read: only
// metadata at indent 2.
func CheckKubernetesOwnership(stream string, id workload.Identity, unowned ...string) error {
	docs := kubeDocs(stream)
	if len(docs) == 0 {
		return errors.New("the stream holds no document, so there is nothing to check; pass the rendered manifest")
	}
	var want, wantAnn []string
	for _, l := range id.Labels() {
		want = append(want, strconv.Quote(l.Key)+": "+strconv.Quote(l.Value))
	}
	wantAnn = append(wantAnn, strconv.Quote("deploy.solace.com/lib")+": "+strconv.Quote(libver.Annotation()))
	if id.Version != "" {
		wantAnn = append(wantAnn, strconv.Quote("deploy.solace.com/version")+": "+strconv.Quote(id.Version))
	}
	var errs []error
	seen := map[string]bool{}
	for i, d := range docs {
		who := d.kind + "/" + d.name
		seen[who] = true
		// A Pod is the pod itself: its metadata carries its tool labels after the
		// ownership labels, so only the first ones are read there.
		got := d.labels
		if d.kind == "Pod" && len(got) > len(want) {
			got = got[:len(want)]
		}
		switch {
		case slices.Contains(unowned, who):
			if len(d.labels) > 0 || len(d.annotations) > 0 {
				errs = append(errs, fmt.Errorf("document %d (%s) is named as unowned and carries %d label(s) and %d annotation(s); "+
					"write it with none", i, who, len(d.labels), len(d.annotations)))
			}
		case !slices.Equal(got, want):
			errs = append(errs, fmt.Errorf("document %d (%s) carries the labels %q, want exactly %q in that order (a Pod may "+
				"carry its own labels after them); stamp it from Identity.Labels", i, who, d.labels, want))
		case len(d.annotations) < len(wantAnn) || !slices.Equal(d.annotations[:len(wantAnn)], wantAnn):
			errs = append(errs, fmt.Errorf("document %d (%s) carries the annotations %q, want %q first; stamp the lib annotation "+
				"and the version", i, who, d.annotations, wantAnn))
		}
	}
	for _, name := range unowned {
		if !seen[name] {
			errs = append(errs, fmt.Errorf("the unowned name %q matches no document of the stream; name it as Kind/name", name))
		}
	}
	return errors.Join(errs...)
}

// CheckNetwork reports an artifact that does not state exactly the network want. The
// artifact is a compose file or a quadlet unit as M's renderers write them, told apart by a
// [Container] section line. want is "" for the default M writes when no mode is set, or a
// network word. On compose the default is the service listing the project network
// `default` under `networks:` with no `network_mode`, and a word is `network_mode: WORD`
// with no `networks:` list on the service. On quadlet the default is `Network=private` and
// a word is `Network=WORD`. An artifact that states no network, or two (a `network_mode`
// and a `networks:` list, or two Network= lines), is reported, and so is a want that is not
// a word M accepts for the artifact's sink (workload.ValidNetwork). Only the service's own
// keys are read: the top-level `networks:` of a compose file is not.
func CheckNetwork(artifact, want string) error {
	artifact = strings.ReplaceAll(artifact, "\r\n", "\n")
	sink, read := workload.SinkCompose, composeNetworks
	if isQuadlet(artifact) {
		sink, read = workload.SinkQuadlet, quadletNetworks
	}
	if f := workload.ValidNetwork(sink, want); f != nil {
		return fmt.Errorf("the expected network %q is not one M writes on %s (%w); pass one of those words, or \"\" for the default",
			want, sink, f)
	}
	stated, errs := read(artifact)
	switch {
	case len(errs) > 0:
		return errors.Join(errs...)
	case len(stated) == 0:
		return fmt.Errorf("the %s artifact states no network, want %s; write the network mode as M's renderer does", sink, describeNetwork(sink, want))
	case len(stated) > 1:
		return fmt.Errorf("the %s artifact states %d networks (%s), want exactly one, %s", sink, len(stated), strings.Join(stated, "; "), describeNetwork(sink, want))
	case stated[0] != networkForm(sink, want):
		return fmt.Errorf("the %s artifact states %s, want %s", sink, stated[0], describeNetwork(sink, want))
	}
	return nil
}

// isQuadlet reports whether the artifact has a [Container] section line, which a compose file
// has not.
func isQuadlet(artifact string) bool {
	for _, l := range strings.Split(artifact, "\n") {
		if strings.TrimSpace(l) == "[Container]" {
			return true
		}
	}
	return false
}

// networkForm is the one statement of the network want in the sink's own words, as
// composeNetworks and quadletNetworks name what they read: the compose default is the list
// `networks: default`, a compose word `network_mode: WORD`, and quadlet `Network=WORD` with
// private for the default.
func networkForm(sink workload.Sink, want string) string {
	switch {
	case sink == workload.SinkQuadlet && want == "":
		return "Network=private"
	case sink == workload.SinkQuadlet:
		return "Network=" + want
	case want == "":
		return "networks: [default]"
	}
	return "network_mode: " + want
}

// describeNetwork words networkForm for a message.
func describeNetwork(sink workload.Sink, want string) string {
	form := networkForm(sink, want)
	if want == "" {
		return form + ", the default M writes for an absent mode"
	}
	return form
}

// composeNetworks reads the network statements at service indent 4: each `network_mode:` as
// `network_mode: WORD` and each `networks:` block as `networks: [ITEM, ...]`, in file order. A
// `networks:` with a value on its own line, which this check cannot read, is an error.
func composeNetworks(artifact string) ([]string, []error) {
	lines := strings.Split(artifact, "\n")
	var stated []string
	var errs []error
	for i, l := range lines {
		if indentOf(l) != 4 {
			continue
		}
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "network_mode:"):
			stated = append(stated, "network_mode: "+kubeScalar(strings.TrimPrefix(t, "network_mode:")))
		case t == "networks:":
			var items []string
			for _, m := range lines[i+1:] {
				if m == "" {
					continue
				}
				item, ok := strings.CutPrefix(strings.TrimSpace(m), "- ")
				if indentOf(m) != 4 || !ok {
					break
				}
				items = append(items, kubeScalar(item))
			}
			stated = append(stated, "networks: ["+strings.Join(items, ", ")+"]")
		case strings.HasPrefix(t, "networks:"):
			errs = append(errs, fmt.Errorf("line %d: the service's %s is not a block this check can read; write networks: on its own line with one \"- NAME\" item per network", i+1, t))
		}
	}
	return stated, errs
}

// quadletNetworks reads the Network= lines of [Container] as `Network=WORD`, in file order.
func quadletNetworks(artifact string) ([]string, []error) {
	var stated []string
	for _, l := range unitLines(artifact) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l.text), "Network="); ok && l.section == "[Container]" {
			stated = append(stated, "Network="+strings.TrimSpace(v))
		}
	}
	return stated, nil
}

// mOwnedLabelPrefixes are the label key prefixes M stamps on its own, the first three of
// workload.ReservedLabelPrefixes: a tool's own label may not begin with one.
func mOwnedLabelPrefixes() []string {
	return []string{"app.kubernetes.io/managed-by", "services.solace.com/", "deploy.solace.com/"}
}

// CheckComposeOwnership reports a compose file whose service labels do not begin with
// id.Labels(), exactly and in that order, as compose.File.Render writes them (`"key": "value"`
// under the service's `labels:`; fewer than five when Solution or DevelopedBy is empty), or
// that carries a later label under a prefix M owns (app.kubernetes.io/managed-by,
// services.solace.com/, deploy.solace.com/). A file with no labels is reported. Only the
// service's own labels (indent 4) are read. The messages name label keys, and never a value.
func CheckComposeOwnership(artifact string, id workload.Identity) error {
	lines := strings.Split(strings.ReplaceAll(artifact, "\r\n", "\n"), "\n")
	var got []string
	blocks := 0
	for i, l := range lines {
		if l != "    labels:" {
			continue
		}
		blocks++
		for _, m := range lines[i+1:] {
			if m != "" && indentOf(m) <= 4 {
				break
			}
			if m != "" {
				got = append(got, strings.TrimSpace(m))
			}
		}
	}
	var want []string
	for _, l := range id.Labels() {
		want = append(want, strconv.Quote(l.Key)+": "+strconv.Quote(l.Value))
	}
	if blocks > 1 {
		return fmt.Errorf("the compose file has %d labels: blocks at service indent, want one; write the service once", blocks)
	}
	return checkOwnerLabels("the compose file", got, want, composeLabelKey)
}

// composeLabelKey returns the key of a compose label line: the quoted key before the colon, or
// the bare text before it.
func composeLabelKey(line string) string {
	if q, err := strconv.QuotedPrefix(line); err == nil {
		if k, err := strconv.Unquote(q); err == nil {
			return k
		}
	}
	k, _, _ := strings.Cut(line, ":")
	return k
}

// CheckQuadletOwnership reports a quadlet unit whose Label= lines in [Container] do not begin
// with id.Labels(), exactly and in that order, as quadlet.Unit.Render writes them
// (`Label="key=value"`; fewer than five when Solution or DevelopedBy is empty), or that
// carries a later label under a prefix M owns (app.kubernetes.io/managed-by,
// services.solace.com/, deploy.solace.com/). A unit with no Label= line is reported. The
// messages name label keys, and never a value.
func CheckQuadletOwnership(unit string, id workload.Identity) error {
	var got []string
	for _, l := range unitLines(strings.ReplaceAll(unit, "\r\n", "\n")) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l.text), "Label="); ok && l.section == "[Container]" {
			got = append(got, v)
		}
	}
	var want []string
	for _, l := range id.Labels() {
		want = append(want, strconv.Quote(l.Key+"="+l.Value))
	}
	return checkOwnerLabels("the unit", got, want, quadletLabelKey)
}

// quadletLabelKey returns the key of the value of a Label= line: the text before the first '='
// once a quoted value is unquoted.
func quadletLabelKey(value string) string {
	if u, err := strconv.Unquote(value); err == nil {
		value = u
	}
	k, _, _ := strings.Cut(value, "=")
	return k
}

// checkOwnerLabels compares the label lines of one artifact, as it wrote them, with the lines
// the identity's labels give: each of want in place, then no later label under a prefix M owns.
// keyOf reads the key of a line. what names the artifact.
func checkOwnerLabels(what string, got, want []string, keyOf func(string) string) error {
	if len(got) == 0 {
		return fmt.Errorf("%s carries no labels, want the ownership labels first; stamp them from Identity.Labels", what)
	}
	var errs []error
	for i, w := range want {
		switch {
		case i >= len(got):
			errs = append(errs, fmt.Errorf("%s has no label %d, want the key %s there; stamp the ownership labels from Identity.Labels", what, i, keyOf(w)))
		case got[i] == w:
		case keyOf(got[i]) == keyOf(w):
			errs = append(errs, fmt.Errorf("%s label %d (%s) carries a value other than the identity's; stamp it from Identity.Labels", what, i, keyOf(w)))
		default:
			errs = append(errs, fmt.Errorf("%s label %d is the key %s, want %s; the ownership labels come first, in the order Identity.Labels returns them", what, i, keyOf(got[i]), keyOf(w)))
		}
	}
	for i := len(want); i < len(got); i++ {
		key := keyOf(got[i])
		for _, p := range mOwnedLabelPrefixes() {
			if strings.HasPrefix(key, p) {
				errs = append(errs, fmt.Errorf("%s label %d uses the key %s, under the prefix %s that M owns; a tool's own label must not use it", what, i, key, p))
				break
			}
		}
	}
	return errors.Join(errs...)
}

// KubernetesWidening returns the spellings that would widen a pod's privileges: privilege
// escalation or a privileged container, a writable root or a root user turned back on,
// the host's network, pid, ipc and user namespaces, host paths and ports, an unconfined
// profile and the capability SYS_ADMIN. Each call returns a new slice. Host networking is
// also in HostNetwork, for the compose and quadlet spellings.
func KubernetesWidening() []string {
	return []string{
		"allowPrivilegeEscalation: true", "privileged: true", "runAsNonRoot: false", "readOnlyRootFilesystem: false",
		"hostNetwork", "hostPID", "hostIPC", "hostUsers", "shareProcessNamespace", "hostPath", "hostPort",
		"SYS_ADMIN", "unconfined", "procMount",
	}
}

// indentOf returns the number of leading spaces of a line.
func indentOf(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }

// pad returns n spaces.
func pad(n int) string { return strings.Repeat(" ", n) }

// indented returns the lines of block, which is newline-terminated, each with n spaces in
// front.
func indented(block string, n int) []string {
	lines := strings.Split(strings.TrimSuffix(block, "\n"), "\n")
	for i, l := range lines {
		lines[i] = pad(n) + l
	}
	return lines
}

// CheckKubernetesPosture reports a rendered Kubernetes workload that does not state its
// privileges. It reads lines, at the depth it finds: the line `containers:` at indent n
// opens a pod spec whose lines sit at n, so a Deployment (n = 6), a CronJob (n = 10) and a
// bare Pod (n = 2) are read by one rule. In that pod spec the line
// `automountServiceAccountToken: false` must appear once at n, and the `securityContext:`
// at n must appear once and end with posture.KubernetesSeccompLines indented by n+2.
// Each item of `containers:` and `initContainers:` (a "- " at n) must hold one
// `securityContext:` at n+2 whose block begins with posture.KubernetesContainerLines
// indented by n+2; the container block goes on with the lines that vary. A block is counted
// by its first line, as CheckComposePosture does, so an adjacent second copy is caught. A
// stream with no `containers:` line is reported. A Raw vendor document is not passed to
// it: its text is not M's.
func CheckKubernetesPosture(artifact string) error {
	lines := strings.Split(strings.ReplaceAll(artifact, "\r\n", "\n"), "\n")
	var errs []error
	pods := 0
	for i, l := range lines {
		if strings.TrimLeft(l, " ") != "containers:" {
			continue
		}
		pods++
		errs = append(errs, checkPod(lines, i, indentOf(l))...)
	}
	if pods == 0 {
		errs = append(errs, errors.New("the artifact holds no containers: list, so there is no pod to check; pass the rendered workload"))
	}
	return errors.Join(errs...)
}

// checkPod checks the pod spec whose containers: line is lines[at], at indent n. The pod spec
// is the run of lines around that line that sit at indent n or deeper.
func checkPod(lines []string, at, n int) []error {
	lo, hi := at, at
	for lo > 0 && (lines[lo-1] == "" || indentOf(lines[lo-1]) >= n) {
		lo--
	}
	for hi+1 < len(lines) && (lines[hi+1] == "" || indentOf(lines[hi+1]) >= n) {
		hi++
	}
	spec := lines[lo : hi+1]
	var errs []error
	auto := strings.TrimSuffix(posture.KubernetesAutomountLine, "\n")
	if c := countLine(spec, pad(n)+auto); c != 1 {
		errs = append(errs, fmt.Errorf("line %d: want %q exactly once in the pod spec at indent %d, got %d; state it, never inherit it", at+1, auto, n, c))
	}
	sec := pad(n) + "securityContext:"
	if c := countLine(spec, sec); c != 1 {
		errs = append(errs, fmt.Errorf("line %d: want the pod's securityContext exactly once at indent %d, got %d", at+1, n, c))
	} else {
		want := indented(posture.KubernetesSeccompLines, n+2)
		var block []string
		for _, l := range spec[slices.Index(spec, sec)+1:] {
			if l == "" || indentOf(l) <= n {
				break
			}
			block = append(block, l)
		}
		if len(block) < len(want) || !slices.Equal(block[len(block)-len(want):], want) {
			errs = append(errs, fmt.Errorf("line %d: the pod's securityContext must end with posture.KubernetesSeccompLines indented by %d", at+1, n+2))
		}
	}
	for j := lo; j <= hi; j++ {
		if lines[j] == pad(n)+"containers:" || lines[j] == pad(n)+"initContainers:" {
			errs = append(errs, checkContainers(lines, j, hi, n)...)
		}
	}
	return errs
}

// countLine counts the lines equal to want.
func countLine(lines []string, want string) int {
	c := 0
	for _, l := range lines {
		if l == want {
			c++
		}
	}
	return c
}

// checkContainers checks every item of the list that opens at lines[open], at indent n, and
// ends no later than lines[last]. An item starts at a "- " line at indent n, the indent
// of the key.
func checkContainers(lines []string, open, last, n int) []error {
	var errs []error
	list := strings.TrimSuffix(strings.TrimSpace(lines[open]), ":")
	want := indented(posture.KubernetesContainerLines, n+2)
	var item []string
	first := 0
	check := func() {
		at := slices.Index(item, want[0])
		switch c := countLine(item, want[0]); {
		case c != 1:
			errs = append(errs, fmt.Errorf("line %d: a container of the %s list must carry its securityContext exactly once at indent %d, got %d; write posture.KubernetesContainerLines", first+1, list, n+2, c))
		case len(item)-at < len(want) || !slices.Equal(item[at:at+len(want)], want):
			errs = append(errs, fmt.Errorf("line %d: the securityContext of a container of the %s list is incomplete or out of order; it must begin with posture.KubernetesContainerLines", first+1, list))
		}
	}
	for j := open + 1; j <= last; j++ {
		l := lines[j]
		dash := indentOf(l) == n && strings.HasPrefix(l[n:], "- ")
		if l != "" && indentOf(l) <= n && !dash {
			break
		}
		if dash {
			if item != nil {
				check()
			}
			item, first = nil, j
		}
		item = append(item, l)
	}
	check()
	return errs
}

// AssertAbsent fails the test when the artifact carries any of the tokens, such
// as Widening() or HostNetwork().
func AssertAbsent(t testing.TB, name, artifact string, tokens []string) {
	t.Helper()
	report(t, name, artifact, CheckAbsent(artifact, tokens))
}

// AssertComposePosture fails the test when the compose file does not state the
// posture block exactly once.
func AssertComposePosture(t testing.TB, name, artifact string) {
	t.Helper()
	report(t, name, artifact, CheckComposePosture(artifact))
}

// AssertQuadletPosture fails the test when the unit does not state each posture
// line exactly once in [Container].
func AssertQuadletPosture(t testing.TB, name, unit string) {
	t.Helper()
	report(t, name, unit, CheckQuadletPosture(unit))
}

// AssertQuadletKeys fails the test when a [Container] key is unknown or newer than
// floor.
func AssertQuadletKeys(t testing.TB, name, unit, floor string) {
	t.Helper()
	report(t, name, unit, CheckQuadletKeys(unit, floor))
}

// AssertSecretTargets fails the test when a secret is not mounted at an absolute
// path.
func AssertSecretTargets(t testing.TB, name, artifact string) {
	t.Helper()
	report(t, name, artifact, CheckSecretTargets(artifact))
}

// AssertKubernetesPosture fails the test when a workload of the stream does not state its
// posture at its depth.
func AssertKubernetesPosture(t testing.TB, name, stream string) {
	t.Helper()
	report(t, name, stream, CheckKubernetesPosture(stream))
}

// AssertKubernetesOwnership fails the test when a document of the stream does not carry
// the ownership of id, or an unowned one carries any.
func AssertKubernetesOwnership(t testing.TB, name, stream string, id workload.Identity, unowned ...string) {
	t.Helper()
	report(t, name, stream, CheckKubernetesOwnership(stream, id, unowned...))
}

// AssertNetwork fails the test when the compose file or quadlet unit does not state exactly the
// network want: "" for the default M writes for an absent mode, or a network word.
func AssertNetwork(t testing.TB, name, artifact, want string) {
	t.Helper()
	report(t, name, artifact, CheckNetwork(artifact, want))
}

// AssertComposeOwnership fails the test when the service's labels do not begin with the
// ownership of id, or a later label uses a key prefix M owns.
func AssertComposeOwnership(t testing.TB, name, artifact string, id workload.Identity) {
	t.Helper()
	report(t, name, artifact, CheckComposeOwnership(artifact, id))
}

// AssertQuadletOwnership fails the test when the unit's Label= lines do not begin with the
// ownership of id, or a later label uses a key prefix M owns.
func AssertQuadletOwnership(t testing.TB, name, unit string, id workload.Identity) {
	t.Helper()
	report(t, name, unit, CheckQuadletOwnership(unit, id))
}

// report fails the test with the artifact's name, the problems and the artifact.
func report(t testing.TB, name, artifact string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: %v\n%s", name, err, artifact)
	}
}
