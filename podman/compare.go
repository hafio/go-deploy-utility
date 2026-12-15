package podman

import (
	"fmt"
	"sort"
)

// RunningUnit is what a tool reads of the running container a quadlet unit started: its
// labels and its secret references, as containercli's Inspect gives them (Container.Labels,
// and name to ID from the container's secret references). A nil map is an empty one.
type RunningUnit struct {
	// Labels are the container's labels; the digest label is the one the quadlet writer
	// stamps from Spec.Digest.Key.
	Labels map[string]string

	// SecretIDs maps each secret name the container references to the ID the container
	// recorded when it started.
	SecretIDs map[string]string
}

// Changed reports whether the running container is out of date against the unit about to be
// deployed, and why. It runs nothing. digestKey is the digest label's key (one per tool,
// the Spec.Digest.Key the unit was written with), unitDigest is quadlet.File.Digest of the
// new unit, and store is the podman store's current secret IDs, name to ID, as
// Client.SecretIDs reads them. It decides, in this order:
//
//   - store is nil: changed, "secret store not read". A caller passes a nil store when
//     SecretIDs failed for any reason, including a partial answer, since a read error counts
//     as changed. An empty, non-nil store is a store with no secrets.
//   - unitDigest is empty: changed, "no unit digest".
//   - the digest label is missing or empty: changed, "digest label missing".
//   - the label differs from unitDigest: changed, "digest differs".
//   - a secret the container references is not in the store, or its recorded ID is empty or
//     differs from the store's: changed, naming the secret ("secret NAME missing" or
//     "secret NAME replaced"). Names are checked in sorted order, so the answer is stable.
//
// Otherwise it is not changed and the reason is empty. A secret in the store the container
// does not reference is not looked at: a new secret reaches the container through the
// unit text, which the digest covers. No secret value or ID is put in the reason.
func Changed(running RunningUnit, digestKey, unitDigest string, store map[string]string) (bool, string) {
	if store == nil {
		return true, "secret store not read"
	}
	if unitDigest == "" {
		return true, "no unit digest"
	}
	have := running.Labels[digestKey]
	if have == "" {
		return true, "digest label missing"
	}
	if have != unitDigest {
		return true, "digest differs"
	}
	names := make([]string, 0, len(running.SecretIDs))
	for n := range running.SecretIDs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		id, ok := store[n]
		switch {
		case !ok:
			return true, fmt.Sprintf("secret %s missing", n)
		case running.SecretIDs[n] == "" || id != running.SecretIDs[n]:
			return true, fmt.Sprintf("secret %s replaced", n)
		}
	}
	return false, ""
}
