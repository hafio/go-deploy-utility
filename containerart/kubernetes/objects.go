package kubernetes

import (
	"net/netip"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// Namespace is a Namespace document. It carries the ownership labels and annotations
// and no tool label of its own, so Meta.Namespace must be empty. It replaces
// kube.NamespaceManifest.
type Namespace struct {
	Meta Meta
}

// ConfigMap is a ConfigMap of inline files. Each Config is one data key, the key of the
// Config or else the basename of its Target, written sorted and as a block scalar (the
// text is kept as given; a text that would need |+ is written as a quoted string
// instead, P8). Config.Name is checked, since it is a unique name on every sink, and is
// not written. Data keys must be unique and Configs not empty.
type ConfigMap struct {
	Meta Meta

	// Configs are held to Config.Check for Kubernetes.
	Configs []workload.Config
}

// PersistentVolume is a cluster-wide NFS PersistentVolume that outlives its claim and
// is read-only: the reclaim policy Retain and the access mode ReadWriteMany are stated
// by M, as is `readOnly: true` on the NFS source. NFS is the only source (K17).
type PersistentVolume struct {
	// Meta.Namespace must be empty.
	Meta Meta

	// Storage is the capacity, a Kubernetes quantity such as 2Gi.
	Storage string

	// NFSServer is a host name (workload.ValidHostName) or an IP literal.
	NFSServer string

	// NFSPath is a clean absolute path on the server.
	NFSPath string
}

// PersistentVolumeClaim claims one named volume with ReadWriteMany and an empty
// storageClassName, so no class is chosen and the claim binds to VolumeName only.
type PersistentVolumeClaim struct {
	Meta Meta

	// Storage is the request, a Kubernetes quantity such as 2Gi.
	Storage string

	// VolumeName is the PersistentVolume to bind, a DNS subdomain.
	VolumeName string
}

// Service is a Service with one or more ports. A port is named only when stated:
// Kubernetes needs names when there are several.
type Service struct {
	Meta Meta

	// Type is ClusterIP, NodePort or LoadBalancer, held to workload.ValidServiceType.
	// M writes no default.
	Type string

	// Selector picks the pods, not empty: each key a label key and each value a label
	// value, for Kubernetes.
	Selector map[string]string

	// Ports is at least one port, each held to the rules of ServicePort.
	Ports []ServicePort
}

// ServicePort is one port of a Service. Port is `port` and TargetPort is `targetPort`,
// each from 1 to 65535. Protocol is empty, TCP or UDP, and is written only when stated.
// Name is a DNS label, written only when stated, required when the Service has several
// ports and never repeated.
type ServicePort struct {
	Name       string
	Port       int
	TargetPort int
	Protocol   string
}

func (n Namespace) doc() docInfo {
	return typed("Namespace", nameLabel, scopeCluster, n.Meta)
}

// configData checks configs and returns the data of the ConfigMap they make, by key,
// with every problem found.
func configData(configs []workload.Config) (map[string]string, []error) {
	var errs []error
	if len(configs) == 0 {
		errs = append(errs, fail("configs", "is empty: a ConfigMap of nothing is a mistake; add at least one config"))
	}
	data := map[string]string{}
	first := map[string]int{}
	for i, c := range configs {
		at := index("configs", i)
		if f := c.Check(workload.SinkKubernetes); f != nil {
			errs = append(errs, pathed(at, f))
			continue
		}
		key := c.Key
		if key == "" {
			key = path.Base(c.Target)
			if !workload.ValidDataKey(key) {
				errs = append(errs, fail(at+".key", "is empty and the basename of the target is not a ConfigMap key: "+
					"name the key (1 to 253 letters, digits, '-', '_' or '.') or rename the target (the value is not shown)"))
				continue
			}
		}
		if j, dup := first[key]; dup {
			errs = append(errs, fail(at+".key", "is the same ConfigMap key as "+index("configs", j)+": give one of them "+
				"its own key (the key is not shown)"))
			continue
		}
		first[key] = i
		data[key] = c.Content
	}
	return data, errs
}

func (c ConfigMap) doc() docInfo {
	d := typed("ConfigMap", nameSubdomain, scopeNamespaced, c.Meta)
	loaded, _ := configData(c.Configs)
	d.configKeys = sortedKeys(loaded)
	d.check = func() []error {
		_, errs := configData(c.Configs)
		return errs
	}
	d.body = func() ([]writer.Entry, error) {
		data, _ := configData(c.Configs)
		keys := make([]string, 0, len(data))
		for k := range data {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		es := make([]writer.Entry, len(keys))
		for i, k := range keys {
			es[i] = writer.DataKV(k, writer.Block(data[k]))
		}
		return []writer.Entry{writer.KV("data", writer.Map(es...))}, nil
	}
	return d
}

// quantity checks a storage size as the Kubernetes quantity grammar and names the field.
func quantity(field, s string) *workload.FieldError {
	return workload.ValidMemory(workload.SinkKubernetes, s).At(field)
}

// nfsServer checks the server of an NFS volume: an IP literal without a zone, or a host
// name. The value is not echoed.
func nfsServer(s string) *workload.FieldError {
	if a, err := netip.ParseAddr(s); err == nil && a.Zone() == "" {
		return nil
	}
	return workload.ValidHostName(s).At("nfsServer")
}

// nfsPath checks the exported path of an NFS volume: valid text and a clean absolute
// path. The value is not echoed.
func nfsPath(s string) *workload.FieldError {
	if f := workload.CheckText(s); f != nil {
		return f.At("nfsPath")
	}
	if !strings.HasPrefix(s, "/") || path.Clean(s) != s {
		return fail("nfsPath", "must be a clean absolute path: start with '/', and leave out '..', '.', doubled or "+
			"trailing '/' (the value is not shown); for example /exports/libs")
	}
	return nil
}

func (p PersistentVolume) doc() docInfo {
	d := typed("PersistentVolume", nameSubdomain, scopeCluster, p.Meta)
	d.check = func() []error {
		var out []error
		for _, f := range []*workload.FieldError{quantity("storage", p.Storage), nfsServer(p.NFSServer), nfsPath(p.NFSPath)} {
			if f != nil {
				out = append(out, f)
			}
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) {
		return []writer.Entry{writer.KV("spec", writer.Map(
			writer.KV("persistentVolumeReclaimPolicy", writeWord("Retain")),
			writer.KV("capacity", writer.Map(writer.KV("storage", writer.Str(p.Storage)))),
			writer.KV("accessModes", writer.Seq(writeWord("ReadWriteMany"))),
			writer.KV("nfs", writer.Map(
				writer.KV("server", writer.Str(p.NFSServer)),
				writer.KV("path", writer.Str(p.NFSPath)),
				writer.KV("readOnly", writer.Bool(true)),
			)),
		))}, nil
	}
	return d
}

func (p PersistentVolumeClaim) doc() docInfo {
	d := typed("PersistentVolumeClaim", nameSubdomain, scopeNamespaced, p.Meta)
	d.check = func() []error {
		var out []error
		if f := quantity("storage", p.Storage); f != nil {
			out = append(out, f)
		}
		if !workload.ValidDNSSubdomain(p.VolumeName) {
			out = append(out, fail("volumeName", "must name the PersistentVolume to bind, a DNS subdomain (the value is "+
				"not shown)"))
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) {
		return []writer.Entry{writer.KV("spec", writer.Map(
			writer.KV("storageClassName", writer.Str("")),
			writer.KV("volumeName", writer.Str(p.VolumeName)),
			writer.KV("accessModes", writer.Seq(writeWord("ReadWriteMany"))),
			writer.KV("resources", writer.Map(writer.KV("requests", writer.Map(writer.KV("storage", writer.Str(p.Storage)))))),
		))}, nil
	}
	return d
}

// sortedKeys returns the keys of m in byte order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (s Service) doc() docInfo {
	d := typed("Service", nameService, scopeNamespaced, s.Meta)
	d.check = func() []error {
		var out []error
		add := func(f *workload.FieldError) {
			if f != nil {
				out = append(out, f)
			}
		}
		add(workload.ValidServiceType(s.Type).At("type"))
		if len(s.Selector) == 0 {
			add(fail("selector", "is empty: a Service with no selector selects no pod; name the labels of its pods"))
		}
		for _, k := range sortedKeys(s.Selector) {
			add(workload.CheckLabelKey(workload.SinkKubernetes, k).At("selector.key"))
			add(workload.CheckLabelValue(workload.SinkKubernetes, s.Selector[k]).At("selector.value"))
		}
		if len(s.Ports) == 0 {
			add(fail("ports", "is empty: a Service with no port selects nothing to expose; add at least one port"))
		}
		seen := map[string]bool{}
		pairs := map[string]int{}
		for i, p := range s.Ports {
			at := index("ports", i)
			if p.Port < 1 || p.Port > 65535 {
				add(failNum(at+".port", p.Port, "is outside 1 to 65535"))
			} else {
				pair := strconv.Itoa(p.Port) + "/" + p.Protocol
				if p.Protocol == "" {
					pair = strconv.Itoa(p.Port) + "/TCP"
				}
				if j, ok := pairs[pair]; ok {
					add(failNum(at+".port", p.Port, "repeats the port and protocol of "+index("ports", j)+
						": a Service cannot have two ports with the same number and protocol (an empty protocol is TCP);"+
						" change the port or the protocol"))
				} else {
					pairs[pair] = i
				}
			}
			if p.TargetPort < 1 || p.TargetPort > 65535 {
				add(failNum(at+".targetPort", p.TargetPort, "is outside 1 to 65535"))
			}
			if p.Protocol != "" && p.Protocol != "TCP" && p.Protocol != "UDP" {
				add(fail(at+".protocol", "must be TCP or UDP in upper case, or empty (the value is not shown)"))
			}
			switch {
			case p.Name == "" && len(s.Ports) > 1:
				add(fail(at+".name", "is empty: a Service with several ports names each of them; write a DNS label"))
			case p.Name != "" && !workload.ValidDNSLabel(p.Name):
				add(fail(at+".name", "must be a DNS label (the value is not shown)"))
			case p.Name != "" && seen[p.Name]:
				add(fail(at+".name", "repeats the name of an earlier port: each port needs its own name"))
			}
			seen[p.Name] = true
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) {
		sel := make([]writer.Entry, 0, len(s.Selector))
		for _, k := range sortedKeys(s.Selector) {
			sel = append(sel, writer.DataKV(k, writer.Str(s.Selector[k])))
		}
		ports := make([]writer.Node, 0, len(s.Ports))
		for _, p := range s.Ports {
			var port []writer.Entry
			if p.Name != "" {
				port = append(port, writer.KV("name", writer.Str(p.Name)))
			}
			port = append(port,
				writer.KV("port", writer.Int(int64(p.Port))),
				writer.KV("targetPort", writer.Int(int64(p.TargetPort))),
			)
			if p.Protocol != "" {
				port = append(port, writer.KV("protocol", writer.Word([]string{"TCP", "UDP"}, p.Protocol)))
			}
			ports = append(ports, writer.Map(port...))
		}
		return []writer.Entry{writer.KV("spec", writer.Map(
			writer.KV("type", writer.Word([]string{"ClusterIP", "NodePort", "LoadBalancer"}, s.Type)),
			writer.KV("selector", writer.Map(sel...)),
			writer.KV("ports", writer.Seq(ports...)),
		))}, nil
	}
	return d
}
