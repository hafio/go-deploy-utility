// Package envblocktest holds a tool's own structs to the shared env keys of package envblock.
// A tool composes envblock's blocks into structs of its own and decodes its env file into them
// with a YAML decoder this module does not have; envblocktest runs that decoder against the
// tree of keys and says what does not fit.
//
// The tool hands in a Tool: New returns a pointer to a zero value of its root struct, and
// Decode is the tool's own strict decode of a document into it. Check holds the tool to four
// rules and returns every finding in one error, Assert fails a test with it.
//
//  1. Shape. The root struct is walked by its yaml tags, through inline fields, pointers and
//     lists of structs; a field with no yaml tag has the lower-cased field name (yaml.v3's rule)
//     and a field tagged `-` or not exported is skipped. Every common key of envblock.Tree is
//     there with its Go type, an optional key that is there has its type (or a pointer to it),
//     and an optional block is whole or absent. A tool's other fields are ignored, and a
//     struct that holds itself (yaml.Node) is walked once.
//  2. The sample decodes. Decode of a document with every common key, and the optional keys the
//     shape has, returns no error, and every value of the document is found at its path in the
//     struct. Sample is the document of the common keys.
//  3. Strictness. For the top level and for every mapping node and list entry of the tree that
//     the tool has, a document holding one unknown key (UnknownKey) there is refused.
//  4. No panic. yaml.v3 panics while it builds a decoder when a key of the tool's struct is
//     spelled like a key of an inlined block; a panic in Decode is caught and reported once,
//     with that hint.
//
// A shape finding ends the check: the decode rules would only repeat it. Check parses no YAML
// itself and keeps no state; the documents are generated from the tree and a table of sample
// values, in the plainest block style, every string in double quotes.
package envblocktest

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/envblock"
)

// UnknownKey is the key no struct has, which the strictness documents hold.
const UnknownKey = "zzNotAKey"

// Tool is a tool's way to its own root struct.
type Tool struct {
	// New returns a pointer to a zero root struct.
	New func() any

	// Decode is the tool's own strict decode of doc into v, a value New returned.
	Decode func(doc []byte, v any) error
}

// Sample returns a YAML document that holds every common key of envblock.Tree with a value that
// passes envblock's own checks, in the order of the tree.
func Sample() []byte {
	return []byte(document(envblock.Tree(), func(k envblock.Key) bool { return !k.Optional }))
}

// Assert fails t with the findings of Check, if there are any.
func Assert(t testing.TB, tool Tool) {
	t.Helper()
	if err := Check(tool); err != nil {
		t.Errorf("envblocktest: the tool does not follow the shared env keys:\n%v", err)
	}
}

// Check holds tool to the four rules of the package and returns every finding joined, or nil.
// A Tool with a nil function, and a New that does not return a pointer to a struct, are
// refused alone.
func Check(tool Tool) error {
	if tool.New == nil || tool.Decode == nil {
		return errors.New("envblocktest: Tool.New and Tool.Decode must both be set")
	}
	root := tool.New()
	t := reflect.TypeOf(root)
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("envblocktest: Tool.New must return a pointer to the root struct, got %T", root)
	}
	paths := map[string]reflect.Type{}
	shape(t.Elem(), "", paths)
	tree := envblock.Tree()
	if found := shapeFindings(tree, paths); len(found) > 0 {
		return errors.Join(found...)
	}

	has := func(k envblock.Key) bool {
		_, there := paths[k.Path]
		return there
	}
	include := func(k envblock.Key) bool { return !k.Optional || has(k) }
	var found []error
	panicked := false
	notePanic := func(o outcome) {
		if !panicked {
			panicked = true
			found = append(found, fmt.Errorf("panic: Decode panicked (%v); yaml.v3 does that when a key of the "+
				"tool's struct is spelled like a key of an inlined block: rename the tool's key, or move it "+
				"into a struct of its own", o.err))
		}
	}

	o := try(tool, document(tree, include))
	switch {
	case o.panicked:
		notePanic(o)
	case o.err != nil:
		found = append(found, fmt.Errorf("sample: the sample document does not decode: %w", o.err))
	default:
		found = append(found, landed(tree, include, o.v)...)
	}
	for _, node := range nodes(tree, has) {
		o := try(tool, strictDoc(node))
		switch {
		case o.panicked:
			notePanic(o)
		case o.err == nil:
			found = append(found, fmt.Errorf("strict: a document with the unknown key %s at %s was accepted: "+
				"decode strictly, so that a misspelled key is an error", UnknownKey, where(node)))
		}
	}
	return errors.Join(found...)
}

// where names a node for a finding.
func where(node string) string {
	if node == "" {
		return "the top level"
	}
	return "the node " + node
}

// outcome is what one call of Decode did.
type outcome struct {
	v        any
	err      error
	panicked bool
}

// try decodes doc into a fresh value, recovering a panic.
func try(tool Tool, doc string) (o outcome) {
	defer func() {
		if r := recover(); r != nil {
			o = outcome{panicked: true, err: fmt.Errorf("%v", r)}
		}
	}()
	o.v = tool.New()
	o.err = tool.Decode([]byte(doc), o.v)
	return o
}

// yamlField is one field of a struct as yaml.v3 names it.
type yamlField struct {
	name   string
	inline bool
	typ    reflect.Type
	index  int
}

// yamlFields returns the fields of a struct type that yaml.v3 reads, in order. A type that is
// not a struct has none.
func yamlFields(t reflect.Type) []yamlField {
	if t.Kind() != reflect.Struct {
		return nil
	}
	var out []yamlField
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		tag := sf.Tag.Get("yaml")
		if tag == "-" || !sf.IsExported() {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if name == "" {
			name = strings.ToLower(sf.Name)
		}
		out = append(out, yamlField{name: name, inline: slices.Contains(strings.Split(opts, ","), "inline"),
			typ: sf.Type, index: i})
	}
	return out
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// deref follows pointers to the value; it reports false at a nil pointer.
func deref(v reflect.Value) (reflect.Value, bool) {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return v, false
		}
		v = v.Elem()
	}
	return v, true
}

// inner returns the type a field's type holds, looking through a pointer and a slice, and
// whether it was a slice.
func inner(t reflect.Type) (reflect.Type, bool) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	list := t.Kind() == reflect.Slice
	if list {
		t = t.Elem()
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}
	return t, list
}

// shape records the Go type of every key path a struct type has, through inline fields,
// pointers and lists of structs (a list entry's keys are under path[]). A struct that holds
// itself, as yaml.Node does, is walked once on each way down.
func shape(t reflect.Type, prefix string, out map[string]reflect.Type) {
	walk(t, prefix, out, map[reflect.Type]bool{})
}

// walk is shape with the struct types it is inside of, so that it stops at one it meets again.
func walk(t reflect.Type, prefix string, out map[string]reflect.Type, inside map[reflect.Type]bool) {
	if inside[t] {
		return
	}
	inside[t] = true
	defer delete(inside, t)
	for _, f := range yamlFields(t) {
		in, list := inner(f.typ)
		if f.inline {
			walk(in, prefix, out, inside)
			continue
		}
		path := join(prefix, f.name)
		out[path] = f.typ
		if list {
			path += "[]"
		}
		walk(in, path, out, inside)
	}
}

// values records the value at every key path of a decoded struct, as shape records the types.
// Of a list it reads the first entry.
func values(v reflect.Value, prefix string, out map[string]reflect.Value) {
	v, ok := deref(v)
	if !ok {
		return
	}
	for _, f := range yamlFields(v.Type()) {
		fv := v.Field(f.index)
		if f.inline {
			values(fv, prefix, out)
			continue
		}
		path := join(prefix, f.name)
		out[path] = fv
		if d, ok := deref(fv); ok && d.Kind() == reflect.Slice {
			if d.Len() > 0 {
				values(d.Index(0), path+"[]", out)
			}
			continue
		}
		values(fv, path, out)
	}
}

// wantType returns the Go type a kind stands for; a list has none.
func wantType(k envblock.Kind) reflect.Type {
	return map[envblock.Kind]reflect.Type{
		envblock.KindString:      reflect.TypeFor[string](),
		envblock.KindBool:        reflect.TypeFor[bool](),
		envblock.KindBoolOrUnset: reflect.TypeFor[*bool](),
		envblock.KindInt:         reflect.TypeFor[int](),
		envblock.KindStrings:     reflect.TypeFor[[]string](),
	}[k]
}

// typeOK reports whether a field of type t is right for the key: the kind's own type, or for an
// optional key also a pointer to it, or for a list a slice of structs.
func typeOK(k envblock.Key, t reflect.Type) bool {
	if k.Kind == envblock.KindList {
		in, list := inner(t)
		return list && in.Kind() == reflect.Struct
	}
	want := wantType(k.Kind)
	return t == want || k.Optional && k.Kind != envblock.KindBoolOrUnset && t == reflect.PointerTo(want)
}

// describe says which Go type a key wants.
func describe(k envblock.Key) string {
	if k.Kind == envblock.KindList {
		return "a slice of structs"
	}
	s := wantType(k.Kind).String()
	if k.Optional && k.Kind != envblock.KindBoolOrUnset {
		s += " or *" + s
	}
	return s
}

// shapeFindings holds the paths of a struct to the tree, in the order of the tree.
func shapeFindings(tree []envblock.Key, paths map[string]reflect.Type) []error {
	type state struct{ has, lacks []string }
	var out []error
	var order []string
	blocks := map[string]*state{}
	for _, k := range tree {
		t, there := paths[k.Path]
		switch {
		case !there && !k.Optional:
			out = append(out, fmt.Errorf("shape: the common key %s is missing: add a field with its yaml name "+
				"under the right node, of Go type %s", k.Path, describe(k)))
		case there && !typeOK(k, t):
			out = append(out, fmt.Errorf("shape: %s has Go type %s, want %s", k.Path, t, describe(k)))
		}
		if k.Block == "" {
			continue
		}
		b := blocks[k.Block]
		if b == nil {
			b = &state{}
			blocks[k.Block] = b
			order = append(order, k.Block)
		}
		if there {
			b.has = append(b.has, k.Path)
		} else {
			b.lacks = append(b.lacks, k.Path)
		}
	}
	for _, name := range order {
		if b := blocks[name]; len(b.has) > 0 && len(b.lacks) > 0 {
			out = append(out, fmt.Errorf("shape: the optional block %s is half there: it has %s but lacks %s; "+
				"hold the whole of the block's envblock type (HealthCheck or ExtraHost), or none of it", name,
				strings.Join(b.has, ", "), strings.Join(b.lacks, ", ")))
		}
	}
	return out
}

// plain returns the value a field holds, looking through pointers; a nil pointer gives nil.
func plain(v reflect.Value) any {
	d, ok := deref(v)
	if !ok {
		return nil
	}
	return d.Interface()
}

// landed finds every sample value at its path in the decoded struct.
func landed(tree []envblock.Key, include func(envblock.Key) bool, v any) []error {
	vals := map[string]reflect.Value{}
	values(reflect.ValueOf(v), "", vals)
	want := sampleValues()
	var out []error
	for _, k := range tree {
		if k.Kind == envblock.KindList || !include(k) {
			continue
		}
		fv, ok := vals[k.Path]
		if !ok {
			out = append(out, fmt.Errorf("sample: %s: the decoded struct holds no field there (an empty list or "+
				"a section that was not allocated): decode every key of the sample into it", k.Path))
		} else if got := plain(fv); !reflect.DeepEqual(got, want[k.Path]) {
			out = append(out, fmt.Errorf("sample: %s: the document says %#v but the decoded struct holds %#v: "+
				"the value did not land in the field", k.Path, want[k.Path], got))
		}
	}
	return out
}

// parentOf returns the node a path lies in: everything before its last dot.
func parentOf(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[:i]
	}
	return ""
}

// nodes returns every mapping node that holds a key the tool has, top level first, then in the
// order of the tree. The top level is "" and a list entry is written path[].
func nodes(tree []envblock.Key, has func(envblock.Key) bool) []string {
	seen := map[string]bool{}
	var out []string
	for _, k := range tree {
		if !has(k) {
			continue
		}
		var chain []string
		for p := parentOf(k.Path); ; p = parentOf(p) {
			chain = append(chain, p)
			if p == "" {
				break
			}
		}
		for i := len(chain) - 1; i >= 0; i-- {
			if !seen[chain[i]] {
				seen[chain[i]] = true
				out = append(out, chain[i])
			}
		}
	}
	return out
}

// strictDoc is a block-style document that holds one unknown key in a node: the top level has
// it bare, docker.network nests it two levels down, and a list entry (the Service ports) holds
// it in a one-entry list whose dash sits at the column of its key, as every document of this
// package is laid out.
func strictDoc(node string) string {
	var b strings.Builder
	col, dash := 0, false
	line := func(text string) {
		if dash {
			b.WriteString(strings.Repeat(" ", col-2) + "- " + text)
			return
		}
		b.WriteString(strings.Repeat(" ", col) + text)
	}
	if node != "" {
		for _, seg := range strings.Split(node, ".") {
			name, entry := strings.CutSuffix(seg, "[]")
			line(name + ":\n")
			col, dash = col+2, entry
		}
	}
	line(UnknownKey + ": 1")
	return b.String()
}

// docNode is one name in the document being written.
type docNode struct {
	name     string
	entry    bool // the name is a list that holds one entry, whose keys are the children
	leaf     any
	children []*docNode
}

// document writes the keys the tree has and include accepts, in the plainest block style: two
// spaces to a level, strings in double quotes, bools and ints bare, a list of strings as - "x"
// lines and a list of entries as - key: value with the entry's other keys aligned under it, the
// dashes of a list at the column of the key that holds it.
func document(tree []envblock.Key, include func(envblock.Key) bool) string {
	vals := sampleValues()
	root := &docNode{}
	for _, k := range tree {
		if k.Kind != envblock.KindList && include(k) {
			root.insert(strings.Split(k.Path, "."), vals[k.Path])
		}
	}
	var sb strings.Builder
	root.render(&sb, 0)
	return sb.String()
}

// insert adds the key whose path segments are segs below n.
func (n *docNode) insert(segs []string, leaf any) {
	name, entry := strings.CutSuffix(segs[0], "[]")
	var c *docNode
	for _, ch := range n.children {
		if ch.name == name {
			c = ch
		}
	}
	if c == nil {
		c = &docNode{name: name, entry: entry}
		n.children = append(n.children, c)
	}
	if len(segs) == 1 {
		c.leaf = leaf
		return
	}
	c.insert(segs[1:], leaf)
}

// render writes the children of n at an indentation of indent spaces.
func (n *docNode) render(sb *strings.Builder, indent int) {
	pad := strings.Repeat(" ", indent)
	for _, c := range n.children {
		switch {
		case len(c.children) == 0:
			c.writeLeaf(sb, pad)
		case c.entry:
			sb.WriteString(pad + c.name + ":\n")
			var in strings.Builder
			c.render(&in, indent+2)
			sb.WriteString(pad + "- " + strings.TrimPrefix(in.String(), pad+"  "))
		default:
			sb.WriteString(pad + c.name + ":\n")
			c.render(sb, indent+2)
		}
	}
}

// writeLeaf writes a key with a value.
func (c *docNode) writeLeaf(sb *strings.Builder, pad string) {
	switch v := c.leaf.(type) {
	case string:
		sb.WriteString(pad + c.name + `: "` + v + "\"\n")
	case bool:
		fmt.Fprintf(sb, "%s%s: %t\n", pad, c.name, v)
	case int:
		fmt.Fprintf(sb, "%s%s: %d\n", pad, c.name, v)
	case []string:
		sb.WriteString(pad + c.name + ":\n")
		for _, s := range v {
			sb.WriteString(pad + `- "` + s + "\"\n")
		}
	}
}
