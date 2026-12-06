package kubernetes

import (
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// StatefulSet is an apps/v1 StatefulSet: a Deployment's fields, plus the governing Service
// name and the per-replica claims. The name is a DNS label of at most 52 characters: each
// of its pods carries `controller-revision-hash: <name>-<10-character hash>` as a label
// value of at most 63, so a longer name is accepted by the API but creates no pod. The
// restart word is Always or empty, as for a Deployment.
type StatefulSet struct {
	Meta Meta

	// Replicas is 1 or more.
	Replicas int

	// Selector follows the rule of a Deployment's.
	Selector map[string]string

	// ServiceName is the governing Service, a DNS label. Empty writes no `serviceName`
	// line. The apps/v1 reference lists the field as required; the owner chose it
	// optional (open point 3), and a smoke row checks a StatefulSet without one.
	ServiceName string

	// ClaimTemplates are written as `volumeClaimTemplates`, one claim per replica per
	// template. Empty writes none. A template name is mountable through Template.Mounts
	// like a volume.
	ClaimTemplates []ClaimTemplate

	Template Template
}

// ClaimTemplate is one claim a StatefulSet makes for each replica. It asks for
// ReadWriteOnce, which M states.
type ClaimTemplate struct {
	// Name is a DNS label, unique and not the name of another volume of the pod.
	Name string

	// Storage is a Kubernetes quantity such as 1Gi.
	Storage string

	// StorageClass is a DNS subdomain. Empty writes no `storageClassName` line, which
	// leaves the cluster's default class.
	StorageClass string
}

// claimProblems checks the claim templates against the names the pod's volumes already use.
func claimProblems(claims []ClaimTemplate, taken map[string]bool) []error {
	var errs []error
	seen := map[string]int{}
	for i, c := range claims {
		at := index("claimTemplates", i)
		switch {
		case !workload.ValidDNSLabel(c.Name):
			errs = append(errs, fail(at+".name", "must be a DNS label: 1 to 63 lower-case letters, digits and '-' (the value "+
				"is not shown)"))
		case taken[c.Name]:
			errs = append(errs, fail(at+".name", "is the name of a volume of the pod (a Secret volume, the config volume or "+
				"placement.volumes): give the claim template its own name (the name is not shown)"))
		default:
			if j, dup := seen[c.Name]; dup {
				errs = append(errs, fail(at+".name", "is the same name as "+index("claimTemplates", j)+": give each claim "+
					"template its own name (the name is not shown)"))
			} else {
				seen[c.Name] = i
			}
		}
		if f := quantity(at+".storage", c.Storage); f != nil {
			errs = append(errs, f)
		}
		if c.StorageClass != "" && !workload.ValidDNSSubdomain(c.StorageClass) {
			errs = append(errs, fail(at+".storageClass", "must be a StorageClass name, a DNS subdomain (the value is not "+
				"shown)"))
		}
	}
	return errs
}

func (s StatefulSet) doc() docInfo {
	var extra []error
	if s.ServiceName != "" && !workload.ValidDNSLabel(s.ServiceName) {
		extra = append(extra, fail("serviceName", "must be the name of a Service, a DNS label (the value is not shown)"))
	}
	extra = append(extra, claimProblems(s.ClaimTemplates, s.Template.volumeNames())...)
	claims := make([]string, len(s.ClaimTemplates))
	for i, c := range s.ClaimTemplates {
		claims[i] = c.Name
	}
	var middle, tail []writer.Entry
	if s.ServiceName != "" {
		middle = append(middle, writer.KV("serviceName", writer.Str(s.ServiceName)))
	}
	if len(s.ClaimTemplates) > 0 {
		items := make([]writer.Node, len(s.ClaimTemplates))
		for i, c := range s.ClaimTemplates {
			spec := []writer.Entry{
				writer.KV("accessModes", writer.Seq(writeWord("ReadWriteOnce"))),
				writer.KV("resources", writer.Map(writer.KV("requests", writer.Map(writer.KV("storage", writer.Str(c.Storage)))))),
			}
			if c.StorageClass != "" {
				spec = append(spec, writer.KV("storageClassName", writer.Str(c.StorageClass)))
			}
			items[i] = writer.Map(writer.KV("metadata", writer.Map(writer.KV("name", writer.Str(c.Name)))),
				writer.KV("spec", writer.Map(spec...)))
		}
		tail = append(tail, writer.KV("volumeClaimTemplates", writer.Seq(items...)))
	}
	return controller(kindStatefulSet, nameLabel52, s.Meta, true, s.Replicas, s.Selector, s.Template, extra,
		claims, middle, tail)
}
