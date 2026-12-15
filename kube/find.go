package kube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// Find is what a find for --all matches on. An object that matches any key is kept. At
// least one key must be set.
type Find struct {
	// Label is a label key or key=value, matched in Go on metadata.labels: the key is
	// present, or the key has exactly that value. It is held to clientcore.CheckLabel's
	// grammar.
	Label string

	// NameContains matches an object whose metadata.name holds it.
	NameContains string

	// ImageNames match an object when the image name (containercli.ImageName) of the image of any container
	// or init container of its pod spec equals one of them. The pod spec is spec (Pod),
	// spec.template.spec (Deployment, StatefulSet, DaemonSet, ReplicaSet, Job) or
	// spec.jobTemplate.spec.template.spec (CronJob); other kinds have none.
	ImageNames []string

	// Namespace is the namespace to read; empty reads every namespace.
	Namespace string
}

// Find reads the objects of one kind and keeps those that match any key of f, read-only:
// one `get <kind> -o json` with --all-namespaces when f.Namespace is empty and -n <ns>
// otherwise. No selector is passed; labels, names and images are matched in Go. The answer
// is a List document ({"apiVersion":"v1","kind":"List","items":[...]}) holding the matched
// items byte for byte as the answer holds them, in listing order, so a parser of
// `get -o json` reads it as it would the kubectl answer. The Result is the get's.
//
// Refused before anything runs, with the value never shown: a find with no key; a kind
// that is not one word (no control, whitespace or shell character, no leading '-', no
// ',' or '/'); a Secret kind, since Secrets are read only as names (Get with Output name);
// a Label that is no key or key=value; and a namespace that is no DNS label. An answer that
// is no JSON document with items is runner.ErrUnanswered; a refused read is
// runner.ErrRefused (IsForbidden).
func (c *Client) Find(ctx context.Context, kind string, f Find) ([]byte, runner.Result, error) {
	op := c.op("get (find)")
	if err := checkFindKind(op, kind); err != nil {
		return nil, notRun(), err
	}
	images := make([]string, 0, len(f.ImageNames))
	for _, n := range f.ImageNames {
		if n != "" {
			images = append(images, n)
		}
	}
	if f.Label == "" && f.NameContains == "" && len(images) == 0 {
		return nil, notRun(), notStarted(op, errors.New("a find needs a key: set a label, a part of a name "+
			"or an image name"))
	}
	if f.Label != "" {
		if err := clientcore.CheckLabel(f.Label); err != nil {
			return nil, notRun(), notStarted(op, err)
		}
	}
	if err := checkOptionalNamespace(op, f.Namespace); err != nil {
		return nil, notRun(), err
	}
	o := GetOptions{Namespace: f.Namespace, AllNamespaces: f.Namespace == "", Output: "json"}
	out, res, err := c.core.Answer(ctx, op, command(getArgs(o, kind), nil, notFoundRule()))
	if err != nil {
		return nil, res, err
	}
	var list struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the answer is not a JSON document with items (its text is not shown)")}
	}
	kept := make([]json.RawMessage, 0, len(list.Items))
	for _, raw := range list.Items {
		if findMatches(raw, f, images) {
			kept = append(kept, raw)
		}
	}
	// The items are written back byte for byte, each one already valid JSON read from the
	// answer, so the document needs no encoder and cannot fail.
	var doc bytes.Buffer
	doc.WriteString(`{"apiVersion":"v1","kind":"List","items":[`)
	for i, raw := range kept {
		if i > 0 {
			doc.WriteByte(',')
		}
		doc.Write(raw)
	}
	doc.WriteString(`]}`)
	return doc.Bytes(), res, nil
}

// checkFindKind holds the kind of a find to one word, and refuses a Secret.
func checkFindKind(op, kind string) error {
	if charset.CheckValue("kind", kind) != nil || strings.HasPrefix(kind, "-") ||
		strings.ContainsAny(kind, ",/") {
		return notStarted(op, errors.New("the kind must be one word, with no control, whitespace or shell "+
			"character, no ',' or '/' and not starting with '-' (the value is not shown)"))
	}
	if readsSecret([]string{kind}) {
		return notStarted(op, errors.New("a Secret is never read by a find: Secrets are read only as names, "+
			"with Get and Output name (the value is not shown)"))
	}
	return nil
}

// podSpecPath is, per kind, the keys from the object to its pod spec.
var podSpecPath = map[string][]string{
	"Pod":         {"spec"},
	"Deployment":  {"spec", "template", "spec"},
	"StatefulSet": {"spec", "template", "spec"},
	"DaemonSet":   {"spec", "template", "spec"},
	"ReplicaSet":  {"spec", "template", "spec"},
	"Job":         {"spec", "template", "spec"},
	"CronJob":     {"spec", "jobTemplate", "spec", "template", "spec"},
}

// findMatches reports whether the item raw matches any key of f. An item that cannot be
// read matches nothing.
func findMatches(raw json.RawMessage, f Find, images []string) bool {
	var item struct {
		Kind     string `json:"kind"`
		Metadata struct {
			Name   string            `json:"name"`
			Labels map[string]string `json:"labels"`
		} `json:"metadata"`
	}
	if json.Unmarshal(raw, &item) != nil {
		return false
	}
	if f.NameContains != "" && strings.Contains(item.Metadata.Name, f.NameContains) {
		return true
	}
	if f.Label != "" {
		key, val, hasVal := strings.Cut(f.Label, "=")
		if got, ok := item.Metadata.Labels[key]; ok && (!hasVal || got == val) {
			return true
		}
	}
	if len(images) > 0 {
		for _, img := range podImages(raw, item.Kind) {
			name := clientcore.ImageName(img)
			for _, want := range images {
				if name == want {
					return true
				}
			}
		}
	}
	return false
}

// podImages is the image of every container and init container in the pod spec of the
// item raw of the given kind; none for a kind with no pod spec.
func podImages(raw json.RawMessage, kind string) []string {
	path, ok := podSpecPath[kind]
	if !ok {
		return nil
	}
	cur := raw
	for _, key := range path {
		var m map[string]json.RawMessage
		if json.Unmarshal(cur, &m) != nil || m[key] == nil {
			return nil
		}
		cur = m[key]
	}
	var spec struct {
		Containers     []struct{ Image string } `json:"containers"`
		InitContainers []struct{ Image string } `json:"initContainers"`
	}
	if json.Unmarshal(cur, &spec) != nil {
		return nil
	}
	var out []string
	for _, c := range spec.Containers {
		out = append(out, c.Image)
	}
	for _, c := range spec.InitContainers {
		out = append(out, c.Image)
	}
	return out
}
