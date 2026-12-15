package quadlet

import "strings"

// SecretNames returns the podman secret names a written unit mounts: the first field of each
// Secret= line of its [Container] section, '%%' read back as '%', in the order of the unit,
// each name once. A tool's podman remove reads the unit it deployed with it, so the secrets it
// deletes are the ones that unit names, found by name and never through a store listing; the
// tool keeps only the names it owns (its own prefix). Comment lines, other sections and an
// empty name are skipped. It runs nothing.
func SecretNames(unit []byte) []string {
	var out []string
	seen := map[string]bool{}
	inContainer := false
	for _, line := range strings.Split(string(unit), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inContainer = line == "[Container]"
			continue
		}
		v, ok := strings.CutPrefix(line, "Secret=")
		if !ok || !inContainer {
			continue
		}
		name, _, _ := strings.Cut(v, ",")
		name = strings.ReplaceAll(strings.TrimSpace(name), "%%", "%")
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// StaleSecrets returns the secrets the previous unit mounts that the next one does not, in
// the order of the previous unit: what a redeploy removes from podman's store, so the store
// holds what the running unit uses. Both are read with SecretNames; a nil previous (a first
// deploy) gives nil. It runs nothing.
func StaleSecrets(previous, next []byte) []string {
	keep := map[string]bool{}
	for _, n := range SecretNames(next) {
		keep[n] = true
	}
	var out []string
	for _, n := range SecretNames(previous) {
		if !keep[n] {
			out = append(out, n)
		}
	}
	return out
}
