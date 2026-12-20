package nsgate

import (
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/kube"
)

// Occupants returns what still occupies the namespace Read listed, sorted by kube.Object's
// String (then by the kind as written) and without repeats: the same kind and name listed
// twice, as an Event is under two API groups, counts once. The Kind of an Object is the kind
// as listed, such as Ingress. A zero Listing has no occupants. None of these counts:
//
//   - an object being deleted (it has a deletionTimestamp);
//   - an Event (apiVersion v1 or the group events.k8s.io), a LimitRange or a ResourceQuota
//     (v1), which describe the namespace;
//   - what Kubernetes puts in every namespace (all v1): ConfigMap kube-root-ca.crt,
//     ServiceAccount default, and the default service account's token Secret;
//   - a PodMetrics (group metrics.k8s.io), a view of a Pod, which is listed itself;
//   - an Endpoints (v1) named as a Service in owned, or as a listed Service (v1) that does
//     not count itself;
//   - an object in owned, the deployment's own objects by kind (any case) and name, in any
//     API group;
//   - an object whose ownerReference names an object in owned, by kind and name, or one
//     already left out, by uid when both carry one and by kind and name otherwise. This is
//     followed to the end, so a Deployment's ReplicaSet and its Pods, or a custom
//     resource's StatefulSet and its Pods, are left out with it, even when the root itself
//     is not listed.
//
// The built-in rows are held to their API group, so a custom resource of kind Event in
// another group counts. No label is read. A nil owned counts every object of a deployment
// too. What a platform adds to every namespace (OpenShift, a service mesh) counts, and the
// warning names it.
func (l Listing) Occupants(owned []kube.Object) []kube.Object {
	nodes := make([]node, len(l.items))
	gone := make([]bool, len(l.items))
	for i, e := range l.items {
		nodes[i] = node{kind: e.kind, name: e.name, uid: e.uid, owners: e.owners}
		gone[i] = e.discounted(owned)
	}
	follow(nodes, gone, owned, func(i int) bool {
		e := l.items[i]
		return e.core && e.kind == "Endpoints" && l.serviceGone(gone, owned, e.name)
	})
	var left []kube.Object
	for i, e := range l.items {
		if !gone[i] {
			left = append(left, kube.Object{Kind: e.kind, Name: e.name})
		}
	}
	slices.SortFunc(left, func(a, b kube.Object) int {
		if c := strings.Compare(a.String(), b.String()); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	return slices.Compact(left)
}

// discounted reports whether e is left out on its own account.
func (e entry) discounted(owned []kube.Object) bool {
	switch {
	case e.deleted != "":
		return true
	case e.kind == "Event" && (e.core || e.group == groupEvents):
		return true
	case e.kind == "PodMetrics" && e.group == groupMetrics:
		return true
	case e.core && e.coreDefault():
		return true
	}
	return ownedHas(owned, e.kind, e.name)
}

// coreDefault reports whether e, a v1 object, is one the namespace's own policy or
// Kubernetes puts in every namespace.
func (e entry) coreDefault() bool {
	switch e.kind {
	case "LimitRange", "ResourceQuota":
		return true
	case "ConfigMap":
		return e.name == "kube-root-ca.crt"
	case "ServiceAccount":
		return e.name == "default"
	case "Secret":
		return e.typ == "kubernetes.io/service-account-token" && e.saName == "default"
	}
	return false
}

// serviceGone reports whether a Service named name is in owned, or is listed (v1) and
// already left out.
func (l Listing) serviceGone(gone []bool, owned []kube.Object, name string) bool {
	if ownedHas(owned, "Service", name) {
		return true
	}
	for j, s := range l.items {
		if gone[j] && s.core && s.kind == "Service" && s.name == name {
			return true
		}
	}
	return false
}

// ownedHas reports whether owned holds kind/name, the kind in any case.
func ownedHas(owned []kube.Object, kind, name string) bool {
	for _, o := range owned {
		if matches(o, kind, name) {
			return true
		}
	}
	return false
}

// node is what the owner walk reads of an object: its kind, name and uid, and its
// owners.
type node struct {
	kind, name, uid string
	owners          []ref
}

// follow marks in gone every object that one of owned, or one already marked, owns,
// and then every object extra (when not nil) says to leave out, until nothing more
// changes: each pass can only add to gone.
func follow(nodes []node, gone []bool, owned []kube.Object, extra func(i int) bool) {
	for changed := true; changed; {
		changed = false
		for i, n := range nodes {
			if !gone[i] && (ownedBy(n, nodes, gone, owned) || (extra != nil && extra(i))) {
				gone[i], changed = true, true
			}
		}
	}
}

// ownedBy reports whether one of n's owners is in owned or already left out.
func ownedBy(n node, nodes []node, gone []bool, owned []kube.Object) bool {
	for _, r := range n.owners {
		if ownedHas(owned, r.Kind, r.Name) {
			return true
		}
		for j, owner := range nodes {
			if !gone[j] {
				continue
			}
			if r.UID != "" && owner.uid != "" {
				if r.UID == owner.uid {
					return true
				}
				continue
			}
			if strings.EqualFold(r.Kind, owner.kind) && r.Name == owner.name {
				return true
			}
		}
	}
	return false
}

// matches reports whether o is kind/name, the kind in any case.
func matches(o kube.Object, kind, name string) bool {
	return strings.EqualFold(o.Kind, kind) && o.Name == name
}
