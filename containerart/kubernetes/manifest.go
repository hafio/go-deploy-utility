// Package kubernetes renders the Kubernetes documents both tools write, as one
// stream of YAML documents. A Manifest holds the owner (the identity every document is
// labelled with) and the documents in the order they are written; Render writes them,
// Refs writes the name-only form a remove needs, and Objects lists what Render wrote.
//
// The package writes nothing to disk and runs nothing. Every check is made before any
// byte is written, every problem is collected, and no message holds free text: not a
// Secret value, a registry login, Secret or Raw text, an annotation, or a scalar of
// a custom body (S8). It imports workload, writer and the module's internal packages
// only.
package kubernetes

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// ObjectLimit is the size in bytes beyond which `kubectl apply` cannot store one
// document: the 262144 bytes an annotation set may hold, less the 4096 that apply
// keeps for itself (K16). Object.Size is compared against it by the caller. The refusal
// over the limit and the warning belong to the tool and to the kube client, not here.
const ObjectLimit = 262144 - 4096

// Doc is one document of a Manifest: one of the kinds of this package. The interface is
// sealed, so a tool cannot add a kind that skips the checks and the ownership labels.
type Doc interface{ doc() docInfo }

// Manifest is a stream of documents, written in the given order.
//
// The Owner stamps every document with the five ownership labels and the lib
// annotation, except a Raw and a RegistrySecret that is Unowned: those carry neither
// (K9, K10). Owner is checked for Kubernetes by every method that writes data.
type Manifest struct {
	// Owner is the identity of the tool and the instance. Tool and Instance are
	// required; Version, when set, becomes the deploy.solace.com/version annotation.
	Owner workload.Identity

	// Docs are the documents, in the order they are written. A nil entry is refused.
	Docs []Doc
}

// Object is one document as Render wrote it, for the caller's size check and listing.
type Object struct {
	// Kind and Name are the document's own; Namespace is empty for a cluster-wide one.
	Kind      string
	Name      string
	Namespace string

	// ClusterWide is true for a Namespace and a PersistentVolume.
	ClusterWide bool

	// Size is the number of bytes of this document as Render writes it, counting its
	// final newline and not the "---" line between documents (K16, see ObjectLimit).
	Size int
}

// docInfo is what a document tells the Manifest: how to name it, check it and write it.
// Each kind builds one in its doc method, with its own closures.
type docInfo struct {
	// kind and apiVersion are what the document writes. For a typed kind they are M's
	// words, written bare; for a Custom or a Raw they are the tool's text, written
	// quoted (quoted).
	kind       string
	apiVersion string
	quoted     bool

	// shown is the kind as a message names it: kind when it can be shown, the type's own
	// word (Custom, Raw) when the tool's kind is not a plain kind name. kindOK is true
	// when kind is readable, which is always for a typed kind.
	shown  string
	kindOK bool

	meta Meta
	rule nameRule
	sc   scope

	// unowned documents carry no label and no annotation; raw documents are written as
	// text.
	unowned bool
	raw     []byte
	isRaw   bool

	// podLabels are a Pod's own labels (Spec.Labels), written after the ownership labels;
	// no other kind sets any.
	podLabels []workload.Label

	// wl is set by a workload kind and configKeys by a ConfigSecret: what the cross-document
	// pass of walk compares, the config Secret a pod mounts and the identity it was built for.
	wl         *workloadRef
	configKeys []string

	// ident checks the kind and the apiVersion a tool supplies (Custom, Raw). check
	// checks everything else the document holds, and body writes its lines after
	// metadata. Refs runs ident and the name and namespace checks only.
	ident func() []error
	check func() []error
	body  func() ([]writer.Entry, error)
}

// workloadRef is what a workload kind tells the cross-document pass of walk.
type workloadRef struct {
	// configSecret is the name of the config Secret its configs mount, empty when it has none.
	configSecret string

	// keys are the config Secret data keys its configs mount, in byte order.
	keys []string

	// identity is the Identity of its Spec.
	identity workload.Identity
}

// noProblems is the check of a field a kind does not have.
func noProblems() []error { return nil }

// noBody is the body of a kind with no lines after metadata.
func noBody() ([]writer.Entry, error) { return nil, nil }

// typed starts the docInfo of a kind M writes by name: bare apiVersion and kind words.
func typed(kind string, rule nameRule, sc scope, m Meta) docInfo {
	return docInfo{
		kind:       kind,
		apiVersion: "v1",
		shown:      kind,
		kindOK:     true,
		meta:       m,
		rule:       rule,
		sc:         sc,
		ident:      noProblems,
		check:      noProblems,
		body:       noBody,
	}
}

// problems returns every problem of the document, in this order: the name, the
// namespace, the kind and apiVersion, then (when full) the annotations and the rest. A
// Refs check is not full: it reads names only.
func (d docInfo) problems(full bool) []error {
	var out []error
	add := func(f *workload.FieldError) {
		if f != nil {
			out = append(out, f)
		}
	}
	add(nameProblem(d.rule, d.meta.Name))
	add(scopeProblem(d.sc, d.meta.Namespace))
	out = append(out, d.ident()...)
	if full {
		if d.unowned && len(d.meta.Annotations) > 0 {
			add(fail("annotations", "is set on a document that carries no label and no annotation: remove them, or "+
				"write the document owned"))
		}
		for _, f := range annotationProblems(d.meta.Annotations) {
			add(f)
		}
		out = append(out, d.check()...)
	}
	return out
}

// write returns the bytes of the document: the text of a Raw as given, or the tree of a
// typed kind, which is apiVersion, kind and metadata, then the body.
func (d docInfo) write(owner workload.Identity) ([]byte, error) {
	if d.isRaw {
		return d.raw, nil
	}
	body, err := d.body()
	entries := append(d.head(), metaEntry(d, owner))
	b, merr := writer.Marshal(writer.Map(append(entries, body...)...), writer.Kubernetes)
	return b, errors.Join(err, merr)
}

// head returns the apiVersion and kind entries.
func (d docInfo) head() []writer.Entry {
	if d.quoted {
		return []writer.Entry{writer.KV("apiVersion", writer.Str(d.apiVersion)), writer.KV("kind", writer.Str(d.kind))}
	}
	return []writer.Entry{
		writer.KV("apiVersion", writeWord(d.apiVersion)),
		writer.KV("kind", writeWord(d.kind)),
	}
}

// writeWord is a bare word that M owns. The list holds the word itself: the writer
// refuses a word outside its list, and a word M picked is never outside it.
func writeWord(w string) writer.Node { return writer.Word([]string{w}, w) }

// prefix is the start of every message about the document: kind and, when the name
// passed its check, the name.
func (d docInfo) prefix() string {
	if nameProblem(d.rule, d.meta.Name) == nil {
		return "kubernetes: " + d.shown + " " + strconv.Quote(d.meta.Name) + ": "
	}
	return "kubernetes: " + d.shown + ": "
}

// walk checks the manifest and returns its documents with every problem found. A full
// walk also checks the owner, the annotations, the data of each document, the repeated
// documents and the cross-document rules of crossProblems; the walk of Refs checks names
// only.
func (m Manifest) walk(full bool) ([]docInfo, []error) {
	var errs []error
	ownerPassed := true
	if full {
		if f := m.Owner.Check(workload.SinkKubernetes); f != nil {
			errs = append(errs, fmt.Errorf("kubernetes: owner: %w", f))
			ownerPassed = false
		}
	}
	if len(m.Docs) == 0 {
		errs = append(errs, errors.New("kubernetes: manifest: has no document: list at least one"))
	}
	var es []docInfo
	var clean []bool
	seen := map[string]int{}
	for i, doc := range m.Docs {
		if doc == nil {
			errs = append(errs, fmt.Errorf("kubernetes: docs[%d]: is nil: remove the entry or give it a document", i))
			continue
		}
		info := doc.doc()
		own := info.problems(full)
		errs = append(errs, prefixed(info.prefix(), errors.Join(own...))...)
		es = append(es, info)
		clean = append(clean, len(own) == 0)
		if full && info.kindOK && nameProblem(info.rule, info.meta.Name) == nil {
			key := info.kind + "\x00" + info.meta.Namespace + "\x00" + info.meta.Name
			if first, dup := seen[key]; dup {
				errs = append(errs, fmt.Errorf("%sdocs[%d] repeats docs[%d]: one kind, namespace and name is written "+
					"once, so remove one", info.prefix(), i, first))
			} else {
				seen[key] = i
			}
		}
	}
	if full {
		errs = append(errs, m.crossProblems(es, clean, ownerPassed)...)
	}
	return es, errs
}

// crossProblems is the cross-document pass of a full walk. It reads only the documents that
// had no problem of their own (clean), and compares a workload's identity with the owner
// only when the owner passed, so nothing is reported twice. A workload that mounts configs
// must have a ConfigSecret document of its namespace and name in the manifest, holding the
// same data keys, so a mount cannot name a key the Secret lacks.
func (m Manifest) crossProblems(es []docInfo, clean []bool, ownerPassed bool) []error {
	var errs []error
	// A ConfigSecret that failed its own check is still found, so a workload is not told it is
	// missing, but its keys are not compared. An ordinary Secret of the name is not one.
	type configSecretRef struct {
		keys  []string
		clean bool
	}
	maps := map[string]configSecretRef{}
	for i, d := range es {
		if d.configKeys != nil {
			maps[d.meta.Namespace+"\x00"+d.meta.Name] = configSecretRef{keys: d.configKeys, clean: clean[i]}
		}
	}
	for i, d := range es {
		if !clean[i] || d.wl == nil {
			continue
		}
		var found []error
		if ownerPassed && d.wl.identity != m.Owner {
			found = append(found, fail("identity", "differs from the manifest owner: build both from one Identity"))
		}
		if d.wl.configSecret != "" {
			ref, ok := maps[d.meta.Namespace+"\x00"+d.wl.configSecret]
			switch {
			case !ok:
				found = append(found, fail("configSecret", "names no ConfigSecret document of this namespace in the manifest: "+
					"add the ConfigSecret, or name the one the manifest holds (the name is not shown)"))
			case ref.clean && !slices.Equal(ref.keys, d.wl.keys):
				found = append(found, fail("configSecret", "holds other data keys than the configs this workload mounts: "+
					"build the ConfigSecret from the same configs (the keys are not shown)"))
			}
		}
		errs = append(errs, prefixed(d.prefix(), errors.Join(found...))...)
	}
	return errs
}

// build checks the manifest and writes every document. It writes only when nothing was
// found, so a value is never reported twice, and a problem of the writer is reported
// through the same prefix as a check.
func (m Manifest) build() ([]docInfo, [][]byte, error) {
	es, errs := m.walk(true)
	var docs [][]byte
	if len(errs) == 0 {
		for _, d := range es {
			b, err := d.write(m.Owner)
			errs = append(errs, prefixed(d.prefix(), err)...)
			docs = append(docs, b)
		}
	}
	if len(errs) > 0 {
		return nil, nil, errors.Join(errs...)
	}
	return es, docs, nil
}

// Render checks the manifest and writes it. It checks, in order and collecting every
// problem: the Owner for Kubernetes; each document in the given order, a nil one
// being a problem; and that no two documents are of one kind, namespace and name. Only
// when nothing was found is each document written, with the Kubernetes dialect of the
// writer, and the documents joined with one "---" line between them and one final
// newline. A manifest with no document is refused.
//
// Every problem reads `kubernetes: KIND "NAME": ...`, or `kubernetes: KIND: ...` when
// the name failed its own check and is not shown, `kubernetes: owner: ...` for the
// identity, and `kubernetes: docs[N]: ...` for a nil document. It wraps its cause with
// %w, so errors.As reaches the *workload.FieldError and the *writer.Error. No message
// holds free text (S8). Render returns nil and an error, never a partial stream.
//
// Every document is written metadata first: name, namespace, the five ownership labels
// in the order Identity.Labels returns them, then the annotations (lib, version, the
// tool's own), and then its body. The ownership labels and annotations are never in a
// selector or a pod template.
func (m Manifest) Render() ([]byte, error) {
	_, docs, err := m.build()
	if err != nil {
		return nil, err
	}
	return writer.Join(docs...), nil
}

// Refs writes the documents of the manifest by kind, name and namespace only, in
// reverse order, for a remove (K3): the stream holds no data of any Secret and no label
// or annotation, so a remove reads no value. It leaves out a Namespace, which goes only
// through the namespace gate and its own delete, and a Raw whose kind is
// CustomResourceDefinition (K4) or Namespace, so that the manifest a tool deploys is the
// one it removes. It refuses a Raw whose kind cannot be read. It checks names, never
// data, so a Secret with no data is accepted here and refused by Render; and it does not
// check the Owner. It refuses a manifest from which nothing is left to remove.
func (m Manifest) Refs() ([]byte, error) {
	es, errs := m.walk(false)
	var docs [][]byte
	if len(errs) == 0 {
		for i := len(es) - 1; i >= 0; i-- {
			d := es[i]
			if d.kind == "Namespace" || (d.isRaw && d.kind == "CustomResourceDefinition") {
				continue
			}
			root := writer.Map(append(d.head(), writer.KV("metadata", writer.Map(nameEntries(d)...)))...)
			b, err := writer.Marshal(root, writer.Kubernetes)
			errs = append(errs, prefixed(d.prefix(), err)...)
			docs = append(docs, b)
		}
		if len(docs) == 0 {
			errs = append(errs, errors.New("kubernetes: refs: no document is left to remove: a Namespace and a "+
				"CustomResourceDefinition are never named by a remove"))
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return writer.Join(docs...), nil
}

// Objects lists the typed documents of the manifest, in order, from the same checks as
// Render (it returns the same errors) with the size of each as Render writes it (K15,
// K16). A Raw is not listed: M knows its kind and name, not its content.
func (m Manifest) Objects() ([]Object, error) {
	es, docs, err := m.build()
	if err != nil {
		return nil, err
	}
	var out []Object
	for i, d := range es {
		if d.isRaw {
			continue
		}
		out = append(out, Object{
			Kind:        d.kind,
			Name:        d.meta.Name,
			Namespace:   d.meta.Namespace,
			ClusterWide: d.sc == scopeCluster,
			Size:        len(docs[i]),
		})
	}
	return out, nil
}

// prefixed returns each problem inside err, with the document prefix in front and the
// cause wrapped with %w.
func prefixed(prefix string, err error) []error {
	var out []error
	for _, e := range flatten(err) {
		out = append(out, fmt.Errorf("%s%w", prefix, e))
	}
	return out
}

// flatten returns the errors an errors.Join holds, looking inside nested joins, or the
// error itself when it is not one. It returns nothing for a nil error.
func flatten(err error) []error {
	if err == nil {
		return nil
	}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []error
		for _, e := range j.Unwrap() {
			out = append(out, flatten(e)...)
		}
		return out
	}
	return []error{err}
}
