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

import "github.com/hafio/go-deploy-utility/kube/rbac"

// DeleteNamespaceName is the bare name a tool registers its delete-namespace flag under,
// so both tools spell it one way. Decide's reasons name it with confirm.NoPromptName.
const DeleteNamespaceName = "delete-namespace"

// DeleteProbeFor is the permission the delete of the one namespace ns needs, asked in the
// namespace itself, so an identity that may delete only this namespace passes. It is
// checked before the operator is asked.
func DeleteProbeFor(ns string) rbac.Probe {
	return rbac.Probe{Verb: "delete", Resource: "namespaces", Name: ns}
}

type ref struct{ Kind, Name, UID string }
