package podman_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
)

// TestChanged: every branch of the running-container compare, with its reason.
func TestChanged(t *testing.T) {
	const key, digest = "solace-util.deploy-sha256", "abc123"
	labels := map[string]string{key: digest}
	ids := map[string]string{"s1": "id1", "s2": "id2"}
	store := map[string]string{"s1": "id1", "s2": "id2", "extra": "id9"}
	for _, c := range []struct {
		name    string
		running podman.RunningUnit
		digest  string
		store   map[string]string
		changed bool
		reason  string
	}{
		{"same digest and ids", podman.RunningUnit{Labels: labels, SecretIDs: ids}, digest, store, false, ""},
		{"no secrets", podman.RunningUnit{Labels: labels}, digest, map[string]string{}, false, ""},
		{"nil store is a failed read", podman.RunningUnit{Labels: labels, SecretIDs: ids}, digest, nil, true,
			"secret store not read"},
		{"nil store with no secrets", podman.RunningUnit{Labels: labels}, digest, nil, true, "secret store not read"},
		{"empty unit digest", podman.RunningUnit{Labels: labels}, "", map[string]string{}, true, "no unit digest"},
		{"nil labels", podman.RunningUnit{SecretIDs: ids}, digest, store, true, "digest label missing"},
		{"other label only", podman.RunningUnit{Labels: map[string]string{"x": digest}}, digest, store, true,
			"digest label missing"},
		{"empty label", podman.RunningUnit{Labels: map[string]string{key: ""}}, digest, store, true,
			"digest label missing"},
		{"digest differs", podman.RunningUnit{Labels: map[string]string{key: "other"}, SecretIDs: ids}, digest, store, true,
			"digest differs"},
		{"secret missing from store", podman.RunningUnit{Labels: labels, SecretIDs: ids}, digest,
			map[string]string{"s1": "id1"}, true, "secret s2 missing"},
		{"secret id differs", podman.RunningUnit{Labels: labels, SecretIDs: ids}, digest,
			map[string]string{"s1": "id1", "s2": "new"}, true, "secret s2 replaced"},
		{"recorded id empty", podman.RunningUnit{Labels: labels, SecretIDs: map[string]string{"s1": ""}}, digest,
			map[string]string{"s1": ""}, true, "secret s1 replaced"},
		{"first sorted name is reported", podman.RunningUnit{Labels: labels, SecretIDs: ids}, digest,
			map[string]string{"s1": "x", "s2": "y"}, true, "secret s1 replaced"},
		{"nil store wins over a digest mismatch", podman.RunningUnit{Labels: map[string]string{key: "other"}, SecretIDs: ids},
			digest, nil, true, "secret store not read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			changed, reason := podman.Changed(c.running, key, c.digest, c.store)
			if changed != c.changed || reason != c.reason {
				t.Errorf("Changed = %v, %q; want %v, %q", changed, reason, c.changed, c.reason)
			}
			if strings.Contains(reason, "id1") || strings.Contains(reason, "id2") {
				t.Errorf("the reason shows an ID: %q", reason)
			}
		})
	}
}
