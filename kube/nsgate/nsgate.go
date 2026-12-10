// Package nsgate decides whether a namespace a deployment leaves behind may be
// offered for deletion: only when nothing but this deployment's own leftovers and
// what Kubernetes puts in every namespace remains.
//
// The gate is a convenience, so every way out of it short of a confirmed delete keeps
// the namespace, and none of them fails the remove that ran it. A tool runs it in
// this order, keeping the namespace with a warning at the first step that does not
// pass:
//
//  1. Decide, from the flags and whether there is a terminal. A Keep ends the gate
//     before anything is read or probed. --no-prompt alone never deletes a namespace;
//     it takes --delete-namespace as well.
//  2. Protected: the cluster's own namespaces are never deleted.
//  3. Read, then Listing.Occupants: a listing that is refused, fails or cannot be read
//     keeps the namespace, and so does any occupant, which the warning names.
//  4. rbac.Run of DeleteProbeFor, before asking, so nobody is asked and then refused.
//  5. The questions, worded by the tool: a yes, then the typed namespace name
//     (confirm.Prompter.Ask and AskName). Decide has already settled that --no-prompt
//     with --delete-namespace needs neither.
//  6. kube.Client.DeleteNamespace; a failure is a warning too.
package nsgate

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/kube/rbac"
	"github.com/hafio/go-deploy-utility/runner"
)

// DeleteNamespaceName is the bare name a tool registers its delete-namespace flag under,
// so both tools spell it one way. Decide's reasons name it with confirm.NoPromptName.
const DeleteNamespaceName = "delete-namespace"

// Object names one object a deployment created: its kind (any case) and name. It is
// kube.Object, so the tools and the kube client hold one type.
type Object = kube.Object

// matches reports whether o is kind/name, the kind in any case.
func matches(o Object, kind, name string) bool {
	return strings.EqualFold(o.Kind, kind) && o.Name == name
}

// Protected reports whether ns must never be deleted: the cluster's own namespaces,
// and an empty name, which names nothing that could be checked.
// It is kube.Protected, the one list the kube client's DeleteNamespace refuses too.
func Protected(ns string) bool { return kube.Protected(ns) }

// List asks what is in ns in one call: `get
// all,persistentvolumeclaims,secrets,configmaps -n <ns> -o json`. It has no
// --ignore-not-found, with which kubectl prints nothing at all for an empty list; a
// namespace that is already gone lists as an empty one. base is the guarded kubectl
// argv, and it is copied. Replaced by Read, which reads no Secret or ConfigMap value.
func List(base []string, ns string) runner.Cmd {
	argv := make([]string, 0, len(base)+6)
	argv = append(argv, base...)
	return runner.Cmd{Argv: append(argv, "get", "all,persistentvolumeclaims,secrets,configmaps", "-n", ns,
		"-o", "json")}
}

// DeleteProbe is the permission the delete needs, checked before the operator is
// asked. Replaced by DeleteProbeFor, which asks about the one namespace.
func DeleteProbe() rbac.Probe { return rbac.Probe{Verb: "delete", Resource: "namespaces"} }

// DeleteProbeFor is the permission the delete of the one namespace ns needs, asked in the
// namespace itself, so an identity that may delete only this namespace passes. It is
// checked before the operator is asked.
func DeleteProbeFor(ns string) rbac.Probe {
	return rbac.Probe{Verb: "delete", Resource: "namespaces", Name: ns}
}

type ref struct{ Kind, Name, UID string }

type item struct {
	Kind     string
	Type     string
	Metadata struct {
		Name, UID         string
		DeletionTimestamp string
		Annotations       map[string]string
		OwnerReferences   []ref
	}
}

// Occupants reads List's answer and returns what still occupies the namespace, as
// sorted kind/name with the kind in lower case. Replaced by Listing.Occupants. None of
// these counts:
//
//   - an object being deleted (it has a deletionTimestamp);
//   - an Event, LimitRange or ResourceQuota, which describe the namespace;
//   - what Kubernetes puts in every namespace: ConfigMap kube-root-ca.crt,
//     ServiceAccount default, and the default service account's token Secret;
//   - an object in owned, the deployment's own objects by kind and name;
//   - an object whose ownerReference names an object in owned, by kind and name, or
//     one already left out, by uid when both carry one and by kind and name
//     otherwise. This is followed to the end, so a Deployment's ReplicaSet and its
//     Pods, or a custom resource's StatefulSet and its Pods, are left out with it,
//     even when the root itself is not listed.
//
// A nil owned counts every object of a deployment too. An answer that is empty, not
// JSON, has no items, or holds an object with no kind or name is an error: the
// namespace is kept rather than judged from what could not be read.
func Occupants(out string, owned []Object) ([]string, error) {
	out = strings.TrimSpace(out)
	if out == "" {
		return nil, errors.New("nsgate: the namespace listing came back empty, so what is in the namespace " +
			"is unknown; it is kept")
	}
	var doc struct{ Items *[]item }
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return nil, fmt.Errorf("nsgate: the namespace listing is not JSON (%w); it is kept", err)
	}
	if doc.Items == nil {
		return nil, errors.New("nsgate: the namespace listing has no items, so what is in the namespace is " +
			"unknown; it is kept")
	}
	items := *doc.Items
	nodes := make([]node, len(items))
	gone := make([]bool, len(items))
	for i, it := range items {
		if it.Kind == "" || it.Metadata.Name == "" {
			return nil, fmt.Errorf("nsgate: the namespace listing holds an object with no kind or name "+
				"(item %d); it is kept", i)
		}
		nodes[i] = node{kind: it.Kind, name: it.Metadata.Name, uid: it.Metadata.UID,
			owners: it.Metadata.OwnerReferences}
		gone[i] = discounted(it, owned)
	}
	follow(nodes, gone, owned, nil)
	var left []string
	for i, it := range items {
		if !gone[i] {
			left = append(left, strings.ToLower(it.Kind)+"/"+it.Metadata.Name)
		}
	}
	sort.Strings(left)
	return left, nil
}

// discounted reports whether it is left out on its own account.
func discounted(it item, owned []Object) bool {
	m := it.Metadata
	switch {
	case m.DeletionTimestamp != "":
		return true
	case it.Kind == "Event" || it.Kind == "LimitRange" || it.Kind == "ResourceQuota":
		return true
	case it.Kind == "ConfigMap" && m.Name == "kube-root-ca.crt",
		it.Kind == "ServiceAccount" && m.Name == "default":
		return true
	case it.Kind == "Secret" && it.Type == "kubernetes.io/service-account-token" &&
		m.Annotations["kubernetes.io/service-account.name"] == "default":
		return true
	}
	return ownedHas(owned, it.Kind, m.Name)
}

// ownedHas reports whether owned holds kind/name, the kind in any case.
func ownedHas(owned []Object, kind, name string) bool {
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
func follow(nodes []node, gone []bool, owned []Object, extra func(i int) bool) {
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
func ownedBy(n node, nodes []node, gone []bool, owned []Object) bool {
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
