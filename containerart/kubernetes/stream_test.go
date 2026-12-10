package kubernetes_test

import (
	"slices"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
)

// streamObj is the Object the scan is expected to return.
func streamObj(kind, name, ns string, size int) kubernetes.Object {
	return kubernetes.Object{Kind: kind, Name: name, Namespace: ns, Size: size}
}

// TestStreamObjects: the scan splits at "---" lines at column 0 only, reads kind, name and
// namespace as its comment says, leaves a field it cannot read empty, and counts each
// document's bytes with its final newline and without the separator.
func TestStreamObjects(t *testing.T) {
	const (
		cm  = "kind: ConfigMap\nmetadata:\n  name: cm\n  namespace: ns\n"
		sec = "kind: Secret\nmetadata:\n  name: sec\n"
		pod = "kind: Pod\nmetadata:\n  name: p\n  namespace: other\n"
	)
	rows := []struct {
		desc string
		in   string
		want []kubernetes.Object
	}{
		{"one document, no separator", cm, []kubernetes.Object{streamObj("ConfigMap", "cm", "ns", len(cm))}},
		{"several documents", cm + "---\n" + sec + "---\n" + pod, []kubernetes.Object{
			streamObj("ConfigMap", "cm", "ns", len(cm)), streamObj("Secret", "sec", "", len(sec)),
			streamObj("Pod", "p", "other", len(pod)),
		}},
		{"leading separator", "---\n" + cm, []kubernetes.Object{streamObj("ConfigMap", "cm", "ns", len(cm))}},
		{"trailing separator", cm + "---\n", []kubernetes.Object{streamObj("ConfigMap", "cm", "ns", len(cm))}},
		{"trailing separator with no newline", cm + "---", []kubernetes.Object{streamObj("ConfigMap", "cm", "ns", len(cm))}},
		{"separators with a note, a space and a tab", cm + "--- # note\n" + sec + "--- \n" + pod + "---\t\n" + sec,
			[]kubernetes.Object{
				streamObj("ConfigMap", "cm", "ns", len(cm)), streamObj("Secret", "sec", "", len(sec)),
				streamObj("Pod", "p", "other", len(pod)), streamObj("Secret", "sec", "", len(sec)),
			}},
		{"four dashes, a word and an indented separator do not split",
			"kind: A\n----\n---x\n  ---\nmetadata:\n  name: n\n",
			[]kubernetes.Object{streamObj("A", "n", "", len("kind: A\n----\n---x\n  ---\nmetadata:\n  name: n\n"))}},
		{"CRLF line ends", "kind: A\r\nmetadata:\r\n  name: n\r\n  namespace: ns\r\n---\r\nkind: B\r\n",
			[]kubernetes.Object{
				streamObj("A", "n", "ns", len("kind: A\r\nmetadata:\r\n  name: n\r\n  namespace: ns\r\n")),
				streamObj("B", "", "", len("kind: B\r\n")),
			}},
		{"comment-only and blank-only documents are skipped", "# only a note\n\n---\n\n  \t\n---\n  # indented note\n---\nkind: A\n",
			[]kubernetes.Object{streamObj("A", "", "", len("kind: A\n"))}},
		{"separators only", "---\n---\n---", nil},
		{"a document with no kind or metadata still counts", "foo: bar\n---\nkind: A\n",
			[]kubernetes.Object{streamObj("", "", "", len("foo: bar\n")), streamObj("A", "", "", len("kind: A\n"))}},
		{"double quotes", "kind: \"A\"\nmetadata:\n  name: \"n\"\n  namespace: \"ns\"\n",
			[]kubernetes.Object{streamObj("A", "n", "ns", len("kind: \"A\"\nmetadata:\n  name: \"n\"\n  namespace: \"ns\"\n"))}},
		{"single quotes", "kind: 'A'\nmetadata:\n  name: 'n'\n  namespace: 'ns'\n",
			[]kubernetes.Object{streamObj("A", "n", "ns", len("kind: 'A'\nmetadata:\n  name: 'n'\n  namespace: 'ns'\n"))}},
		{"a quote of the other kind or unmatched is not removed or read",
			"kind: \"A'\nmetadata:\n  name: \"n\"x\n  namespace: 'ns\n",
			[]kubernetes.Object{streamObj("", "", "", len("kind: \"A'\nmetadata:\n  name: \"n\"x\n  namespace: 'ns\n"))}},
		{"a trailing comment is removed", "kind: A # c\nmetadata:   # c\n  name: n   # c\n  namespace: \"ns\" # c\n",
			[]kubernetes.Object{streamObj("A", "n", "ns", len("kind: A # c\nmetadata:   # c\n  name: n   # c\n  namespace: \"ns\" # c\n"))}},
		{"a hash that is not a comment is kept", "kind: A\nmetadata:\n  name: a#b\n  namespace: \"a #b\"\n",
			[]kubernetes.Object{streamObj("A", "a#b", "a #b", len("kind: A\nmetadata:\n  name: a#b\n  namespace: \"a #b\"\n"))}},
		{"a value that is only a comment is empty", "kind: # c\nmetadata:\n  name: # c\n",
			[]kubernetes.Object{streamObj("", "", "", len("kind: # c\nmetadata:\n  name: # c\n"))}},
		{"a deeper name is ignored", "kind: A\nmetadata:\n  labels:\n    name: deep\n  name: top\n  ownerReferences:\n    - name: owner\n",
			[]kubernetes.Object{streamObj("A", "top", "", len("kind: A\nmetadata:\n  labels:\n    name: deep\n  name: top\n  ownerReferences:\n    - name: owner\n"))}},
		{"only a deeper name", "kind: A\nmetadata:\n  labels:\n    name: deep\n    namespace: deep\n",
			[]kubernetes.Object{streamObj("A", "", "", len("kind: A\nmetadata:\n  labels:\n    name: deep\n    namespace: deep\n"))}},
		{"the level is the first indented line's, whatever it is", "kind: A\nmetadata:\n    name: n\n  namespace: shallow\n",
			[]kubernetes.Object{streamObj("A", "n", "", len("kind: A\nmetadata:\n    name: n\n  namespace: shallow\n"))}},
		{"namespace absent", sec, []kubernetes.Object{streamObj("Secret", "sec", "", len(sec))}},
		{"metadata absent", "kind: A\nspec:\n  name: n\n", []kubernetes.Object{streamObj("A", "", "", len("kind: A\nspec:\n  name: n\n"))}},
		{"flow-style metadata", "kind: A\nmetadata: {name: n, namespace: ns}\n",
			[]kubernetes.Object{streamObj("A", "", "", len("kind: A\nmetadata: {name: n, namespace: ns}\n"))}},
		{"flow-style metadata is not followed into the next lines", "kind: A\nmetadata: {name: n}\n  name: x\n",
			[]kubernetes.Object{streamObj("A", "", "", len("kind: A\nmetadata: {name: n}\n  name: x\n"))}},
		{"kind absent", "metadata:\n  name: n\n", []kubernetes.Object{streamObj("", "n", "", len("metadata:\n  name: n\n"))}},
		{"an empty kind and a block scalar are empty", "kind:\nmetadata:\n  name: |\n    n\n",
			[]kubernetes.Object{streamObj("", "", "", len("kind:\nmetadata:\n  name: |\n    n\n"))}},
		{"the first name and namespace win, and a repeated kind is not read", "kind: A\nkind: B\nmetadata:\n  name: n1\n  name: n2\n  namespace: s1\n  namespace: s2\nmetadata:\n  name: n3\n",
			[]kubernetes.Object{streamObj("", "n1", "s1", len("kind: A\nkind: B\nmetadata:\n  name: n1\n  name: n2\n  namespace: s1\n  namespace: s2\nmetadata:\n  name: n3\n"))}},
		{"a kind repeated a third time stays unread", "kind: A\nkind: A\nkind: A\n",
			[]kubernetes.Object{streamObj("", "", "", len("kind: A\nkind: A\nkind: A\n"))}},
		{"the block ends at the next line of column 0", "kind: A\nmetadata:\n  labels:\n    x: y\nspec:\n  name: n\n  namespace: s\n",
			[]kubernetes.Object{streamObj("A", "", "", len("kind: A\nmetadata:\n  labels:\n    x: y\nspec:\n  name: n\n  namespace: s\n"))}},
		{"a comment or a blank line does not end the block", "kind: A\nmetadata:\n# c\n\n  name: n\n",
			[]kubernetes.Object{streamObj("A", "n", "", len("kind: A\nmetadata:\n# c\n\n  name: n\n"))}},
		{"kind is read only at column 0", "spec:\n  kind: Inner\n kind: Other\nkind: A\n",
			[]kubernetes.Object{streamObj("A", "", "", len("spec:\n  kind: Inner\n kind: Other\nkind: A\n"))}},
		{"size counts a final newline only when there is one", "kind: A\n---\nkind: B",
			[]kubernetes.Object{streamObj("A", "", "", 8), streamObj("B", "", "", 7)}},
		{"empty stream", "", nil},
	}
	for _, r := range rows {
		got := kubernetes.StreamObjects([]byte(r.in))
		if !slices.Equal(got, r.want) {
			t.Errorf("%s: StreamObjects(%q) = %+v, want %+v", r.desc, r.in, got, r.want)
		}
	}
	if got := kubernetes.StreamObjects(nil); len(got) != 0 {
		t.Errorf("nil stream: got %+v, want no object", got)
	}
}

// TestStreamObjectsAgreesWithObjects: for every fixture manifest that holds no Raw (Objects
// does not list a Raw, the scan lists every document), the scan of the stream Render wrote
// returns the Kind, Name, Namespace and Size, in the order, that Manifest.Objects returns,
// with ClusterWide left false.
func TestStreamObjectsAgreesWithObjects(t *testing.T) {
	checked := 0
	for _, g := range goldens() {
		if g.refs || g.name == "b_operator" {
			continue
		}
		want, err := g.m.Objects()
		if err != nil {
			t.Fatalf("%s: Objects refused: %v", g.name, err)
		}
		for i := range want {
			want[i].ClusterWide = false
		}
		got := kubernetes.StreamObjects(render(t, g.m))
		if !slices.Equal(got, want) {
			t.Errorf("%s: StreamObjects = %+v, want Manifest.Objects %+v", g.name, got, want)
		}
		checked++
	}
	if checked == 0 {
		t.Error("no fixture was compared")
	}
}
