package kubernetes

import (
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/internal/libver"
)

const (
	// libKey is the annotation that names the module's version, and versionKey the one
	// that names the tool's own (Identity.Version). Both are information, never read
	// back; both sit under a reserved prefix, so a tool cannot set them itself.
	libKey     = "deploy.solace.com/lib"
	versionKey = "deploy.solace.com/version"
)

// Annotation is one annotation of a tool's own on a document, such as the digest of
// a certificate. The key is held to workload.CheckLabelKey for Kubernetes, which
// refuses a reserved prefix, so deploy.solace.com/lib cannot be set from here; the
// value is held to workload.CheckText only, since an annotation may be longer than a
// label value (a SHA-256 in hex is 64 characters). A key may appear once. Neither the
// key nor the value is ever echoed.
type Annotation struct {
	Key   string
	Value string
}

// Meta is the metadata a tool supplies for a document. M writes it in the order name,
// namespace, labels, annotations. The labels are the five ownership labels of
// Manifest.Owner and the tool has no label of its own here (the tool's labels belong to
// a pod template). The annotations are the lib annotation, the version when set, then
// Annotations in the given order.
type Meta struct {
	// Name is checked by the rule of the kind: a DNS label for a Namespace, a
	// letter-first DNS label for a Service, a DNS subdomain for everything else.
	Name string

	// Namespace is a DNS label. It is required on a namespaced kind and refused on a
	// cluster-wide one (Namespace, PersistentVolume).
	Namespace string

	// Annotations are the tool's own, written after M's.
	Annotations []Annotation
}

// nameRule says how the name of a document is checked.
type nameRule int

const (
	// nameSubdomain is a DNS subdomain, the rule of most kinds.
	nameSubdomain nameRule = iota

	// nameLabel is a DNS label, the rule of a Namespace.
	nameLabel

	// nameService is a DNS label that starts with a letter, the rule of a Service.
	nameService

	// nameLabel52 is a DNS label of at most 52 characters, the rule of a StatefulSet: each
	// of its pods carries a controller-revision-hash label of the name and 11 more
	// characters, a label value of at most 63.
	nameLabel52

	// nameSubdomain52 is a DNS subdomain of at most 52 characters, the rule of a CronJob:
	// the API refuses a longer name because the Job names it derives add 11.
	nameSubdomain52

	// nameVendor is the name of a vendor document of any kind: letters, digits and
	// '-', '_', '.' and ':', such as a ClusterRole's system:name.
	nameVendor
)

// scope says whether a document lives in a namespace.
type scope int

const (
	// scopeNamespaced requires a namespace.
	scopeNamespaced scope = iota

	// scopeCluster refuses one.
	scopeCluster

	// scopeEither takes one or none, for a vendor document whose kind M does not know.
	scopeEither
)

// fail is a FieldError with no value, the form every problem of this package takes.
func fail(field, rule string) *workload.FieldError {
	return &workload.FieldError{Field: field, Rule: rule}
}

// index writes a list path such as annotations[1].
func index(list string, i int) string { return list + "[" + strconv.Itoa(i) + "]" }

// pathed renames the check f of a workload value type to its place in a document, so
// config.target becomes configs[1].target.
func pathed(prefix string, f *workload.FieldError) *workload.FieldError {
	_, member, _ := strings.Cut(f.Field, ".")
	return f.At(prefix + "." + member)
}

// nameProblem returns the problem of a document name under rule, or nil. The name is
// never echoed.
func nameProblem(rule nameRule, name string) *workload.FieldError {
	switch rule {
	case nameLabel:
		return workload.CheckName(name)
	case nameService:
		if workload.ValidDNSLabel(name) && name[0] >= 'a' && name[0] <= 'z' {
			return nil
		}
		return fail("name", "must be a DNS label that starts with a letter: 1 to 63 lower-case letters, digits and "+
			"'-', for example solace-primary (the value is not shown)")
	case nameLabel52:
		if workload.ValidDNSLabel(name) && len(name) <= 52 {
			return nil
		}
		return fail("name", "must be a DNS label of at most 52 characters: lower-case letters, digits and '-', starting "+
			"and ending with a letter or digit (the value is not shown); each pod of a StatefulSet carries the name "+
			"in a label, which the name plus 11 characters must fit")
	case nameSubdomain52:
		if workload.ValidDNSSubdomain(name) && len(name) <= 52 {
			return nil
		}
		return fail("name", "must be a DNS subdomain of at most 52 characters: lower-case letters, digits, '-' and '.', "+
			"each part starting and ending with a letter or digit (the value is not shown); the API refuses a "+
			"longer CronJob name because the Job names it derives add 11")
	case nameVendor:
		ok := name != "" && len(name) <= 253 && name != "." && name != ".."
		for i := 0; ok && i < len(name); i++ {
			c := name[i]
			ok = c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.:", c) >= 0
		}
		if ok {
			return nil
		}
		return fail("name", "must be 1 to 253 letters, digits, '-', '_', '.' or ':' and not '.' or '..' (the value is "+
			"not shown)")
	}
	if workload.ValidDNSSubdomain(name) {
		return nil
	}
	return fail("name", "must be a DNS subdomain: lower-case letters, digits, '-' and '.', each part starting and "+
		"ending with a letter or digit, at most 253 characters (the value is not shown); for example solace-primary")
}

// scopeProblem returns the problem of a document's namespace under sc, or nil.
func scopeProblem(sc scope, ns string) *workload.FieldError {
	switch {
	case sc == scopeCluster && ns != "":
		return fail("namespace", "is set on a cluster-wide object, which has no namespace: remove it")
	case sc == scopeNamespaced && ns == "":
		return fail("namespace", "is empty: this object lives in a namespace, so name one")
	case ns != "" && !workload.ValidDNSLabel(ns):
		return fail("namespace", "must be a DNS label: 1 to 63 lower-case letters, digits and '-', starting and ending "+
			"with a letter or digit (the value is not shown)")
	}
	return nil
}

// annotationProblems returns the problems of a tool's annotations: a key that is not a
// qualified name outside the reserved prefixes, a key given twice, and a value that is
// not CheckText text. Nothing is echoed but a reserved prefix, which is a fixed word.
func annotationProblems(as []Annotation) []*workload.FieldError {
	var out []*workload.FieldError
	first := map[string]int{}
	for i, a := range as {
		at := index("annotations", i)
		if f := workload.CheckLabelKey(workload.SinkKubernetes, a.Key); f != nil {
			out = append(out, f.At(at+".key"))
		} else if j, dup := first[a.Key]; dup {
			out = append(out, fail(at+".key", "is the same key as "+index("annotations", j)+": keep one annotation for "+
				"this key (the key is not shown)"))
		} else {
			first[a.Key] = i
		}
		if f := workload.CheckText(a.Value); f != nil {
			out = append(out, f.At(at+".value"))
		}
	}
	return out
}

// nameEntries are the first lines of metadata: name, then namespace when there is one.
func nameEntries(d docInfo) []writer.Entry {
	es := []writer.Entry{writer.KV("name", writer.Str(d.meta.Name))}
	if d.meta.Namespace != "" {
		es = append(es, writer.KV("namespace", writer.Str(d.meta.Namespace)))
	}
	return es
}

// metaEntry is the metadata of an owned or unowned document. An owned one carries the
// ownership labels in the order Identity.Labels returns them, the document's own labels
// after them (a Pod's, the only kind that sets any) and the annotations; an unowned one
// (a Raw is never built here, an unowned RegistrySecret is) carries neither.
func metaEntry(d docInfo, owner workload.Identity) writer.Entry {
	es := nameEntries(d)
	if !d.unowned {
		var labels []writer.Entry
		for _, l := range owner.Labels() {
			labels = append(labels, writer.DataKV(l.Key, writer.Str(l.Value)))
		}
		for _, l := range d.podLabels {
			labels = append(labels, writer.DataKV(l.Key, writer.Str(l.Value)))
		}
		anns := []writer.Entry{writer.DataKV(libKey, writer.Str(libver.Annotation()))}
		if owner.Version != "" {
			anns = append(anns, writer.DataKV(versionKey, writer.Str(owner.Version)))
		}
		for _, a := range d.meta.Annotations {
			anns = append(anns, writer.DataKV(a.Key, writer.Str(a.Value)))
		}
		es = append(es, writer.KV("labels", writer.Map(labels...)), writer.KV("annotations", writer.Map(anns...)))
	}
	return writer.KV("metadata", writer.Map(es...))
}
