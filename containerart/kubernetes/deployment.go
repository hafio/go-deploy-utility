package kubernetes

import (
	"slices"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// Deployment is an apps/v1 Deployment of one pod. Its Meta carries the ownership labels
// and annotations; its pod template carries the Selector pairs and Spec.Labels only, so a
// tool upgrade restarts no pod. The name is a DNS subdomain. The restart word is Always
// or empty, and writes no line: Always is the one legal value and the API default.
type Deployment struct {
	Meta Meta

	// Replicas is 1 or more. M writes no default.
	Replicas int

	// Selector is not empty: each key a label key and each value a label value for
	// Kubernetes, and no Spec.Labels key repeats a selector key. It is immutable on a
	// live object. The pod template labels are these pairs in sorted order, then
	// Spec.Labels.
	Selector map[string]string

	Template Template
}

// replicaProblems checks a replica count.
func replicaProblems(n int) []error {
	if n < 1 {
		return []error{failNum("replicas", n, "must be 1 or more: M writes no default, so state how many pods to run")}
	}
	return nil
}

// selectorProblems checks the selector of a controller: not empty, each pair a label
// key and value, and no Spec.Labels key repeating a selector key (the template labels
// are the selector pairs, then Spec.Labels).
func selectorProblems(sel map[string]string, labels []workload.Label) []error {
	var errs []error
	if len(sel) == 0 {
		errs = append(errs, fail("selector", "is empty: a selector picks the pods of this workload, so name at least one "+
			"label"))
	}
	for _, k := range sortedKeys(sel) {
		if f := workload.CheckLabelKey(workload.SinkKubernetes, k); f != nil {
			errs = append(errs, f.At("selector.key"))
		}
		if f := workload.CheckLabelValue(workload.SinkKubernetes, sel[k]); f != nil {
			errs = append(errs, f.At("selector.value"))
		}
	}
	for i, l := range labels {
		if _, dup := sel[l.Key]; dup {
			errs = append(errs, fail(index("labels", i)+".key", "repeats a selector key: the selector pairs are already "+
				"pod labels, so keep the label in one place (the key is not shown)"))
		}
	}
	return errs
}

// controller returns the document of a kind that has a selector and a pod template, and
// has replicas unless it is a DaemonSet (counted false). extra holds the problems of the
// kind's own fields, claims the claim template names a mount may use, middle the spec
// lines between the selector and the template and tail those after it.
func controller(kind templateKind, rule nameRule, m Meta, counted bool, replicas int, sel map[string]string, t Template,
	extra []error, claims []string, middle, tail []writer.Entry) docInfo {
	d := t.info(kind, "apps/v1", rule, m)
	d.check = func() []error {
		var errs []error
		if counted {
			errs = replicaProblems(replicas)
		}
		return slices.Concat(errs, selectorProblems(sel, t.Spec.Labels), extra, t.problems(kind, claims))
	}
	d.body = func() ([]writer.Entry, error) {
		var es []writer.Entry
		if counted {
			es = append(es, writer.KV("replicas", writer.Int(int64(replicas))))
		}
		es = append(es, selectorEntry(sel))
		es = append(es, middle...)
		es = append(es, writer.KV("template", t.templateNode(kind, sel)))
		return []writer.Entry{writer.KV("spec", writer.Map(append(es, tail...)...))}, nil
	}
	return d
}

func (d Deployment) doc() docInfo {
	return controller(kindDeployment, nameSubdomain, d.Meta, true, d.Replicas, d.Selector, d.Template, nil, nil, nil, nil)
}
