package kubernetes

import "github.com/hafio/go-deploy-utility/containerart/writer"

// ReplicaSet is an apps/v1 ReplicaSet: the body of a Deployment under another kind. The
// restart word is Always or empty.
type ReplicaSet struct {
	Meta Meta

	// Replicas is 1 or more.
	Replicas int

	// Selector follows the rule of a Deployment's.
	Selector map[string]string

	Template Template
}

// DaemonSet is an apps/v1 DaemonSet: one pod per node, so it has no replica count. The
// restart word is Always or empty.
type DaemonSet struct {
	Meta Meta

	// Selector follows the rule of a Deployment's.
	Selector map[string]string

	Template Template
}

// Pod is a core/v1 Pod, the pod itself with no controller around it: it has no selector,
// no replicas and no template, and its `spec` is the pod spec. Spec.Labels are its own
// labels, written after the five ownership labels in its metadata (the object is the pod,
// so nothing is held out of a template). Its restart word is Always, OnFailure or Never,
// written as stated, and nothing when empty (the API default is Always).
type Pod struct {
	Meta Meta

	Template Template
}

func (r ReplicaSet) doc() docInfo {
	return controller(kindReplicaSet, nameSubdomain, r.Meta, true, r.Replicas, r.Selector, r.Template, nil, nil, nil, nil)
}

func (d DaemonSet) doc() docInfo {
	return controller(kindDaemonSet, nameSubdomain, d.Meta, false, 0, d.Selector, d.Template, nil, nil, nil, nil)
}

func (p Pod) doc() docInfo {
	d := p.Template.info(kindPod, "v1", nameSubdomain, p.Meta)
	d.podLabels = p.Template.Spec.Labels
	d.check = func() []error { return p.Template.problems(kindPod, nil) }
	d.body = func() ([]writer.Entry, error) {
		return []writer.Entry{writer.KV("spec", writer.Map(p.Template.podEntries(kindPod)...))}, nil
	}
	return d
}
