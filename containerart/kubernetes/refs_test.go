package kubernetes_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
)

// refs returns the name-only stream of m, failing the test on a refusal.
func refs(t *testing.T, m kubernetes.Manifest) string {
	t.Helper()
	b, err := m.Refs()
	if err != nil {
		t.Fatalf("Refs refused: %v", err)
	}
	return string(b)
}

// refKinds returns the kind of each document of a stream, in order, unquoted.
func refKinds(out string) []string {
	var kinds []string
	for _, l := range lines(out) {
		if v, ok := strings.CutPrefix(l, "kind: "); ok {
			if u, err := strconv.Unquote(v); err == nil {
				v = u
			}
			kinds = append(kinds, v)
		}
	}
	return kinds
}

// TestRefsReverseOrder: the documents are named in the reverse of the given order, so a
// remove deletes the workload before the claim it holds.
func TestRefsReverseOrder(t *testing.T) {
	got := refKinds(refs(t, fixtureRefs()))
	want := []string{"ServiceAccount", "PubSubPlusEventBroker", "Service", "PersistentVolumeClaim", "PersistentVolume",
		"Secret", "Secret", "Secret", "ConfigMap"}
	if !slices.Equal(got, want) {
		t.Errorf("kinds = %v, want %v", got, want)
	}
	out := refs(t, kubernetes.Manifest{Docs: []kubernetes.Doc{
		okSecret(meta("first", "ns")), okSecret(meta("second", "ns")), okSecret(meta("third", "ns")),
	}})
	if a, b, c := strings.Index(out, `"first"`), strings.Index(out, `"second"`), strings.Index(out, `"third"`); !(c < b && b < a) {
		t.Errorf("names are not reversed (first %d, second %d, third %d):\n%s", a, b, c, out)
	}
}

// TestRefsNameOnly: every line is apiVersion, kind, metadata, name, namespace or a
// separator; no data, label, annotation or spec byte, and never the marker held by a
// Secret value, reaches the stream (K3).
func TestRefsNameOnly(t *testing.T) {
	out := refs(t, fixtureRefs())
	for _, l := range lines(out) {
		key, _, _ := strings.Cut(strings.TrimSpace(l), ":")
		if l != "---" && !slices.Contains([]string{"apiVersion", "kind", "metadata", "name", "namespace"}, key) {
			t.Errorf("line %q is more than a kind, a name and a namespace", l)
		}
	}
	for _, token := range []string{marker, "\ndata:", "labels", "annotations", "spec", "type:", "deploy.solace.com", "stringData"} {
		if strings.Contains(out, token) {
			t.Errorf("the name-only stream carries %q:\n%s", token, out)
		}
	}
}

// TestRefsLeavesOutNamespace: a Namespace, typed or a Raw, is not named; a manifest
// that is only a Namespace has nothing left to remove and is refused.
func TestRefsLeavesOutNamespace(t *testing.T) {
	ns := kubernetes.Namespace{Meta: meta("ns", "")}
	for name, d := range map[string]kubernetes.Doc{"typed": ns, "vendor": rawNamespace()} {
		got := refs(t, kubernetes.Manifest{Docs: []kubernetes.Doc{d, okSecret(meta("s", "ns"))}})
		if kinds := refKinds(got); !slices.Equal(kinds, []string{"Secret"}) {
			t.Errorf("%s Namespace: kinds = %v, want only the Secret", name, kinds)
		}
		_, err := kubernetes.Manifest{Docs: []kubernetes.Doc{d}}.Refs()
		if err == nil || !strings.Contains(err.Error(), "no document is left to remove") {
			t.Errorf("%s Namespace alone: err = %v, want nothing left to remove", name, err)
		}
	}
}

// TestRefsLeavesOutCRD: a vendor CustomResourceDefinition is not named, a Raw of another
// kind is, and a Raw whose kind cannot be read is refused.
func TestRefsLeavesOutCRD(t *testing.T) {
	got := refKinds(refs(t, kubernetes.Manifest{Docs: []kubernetes.Doc{rawCRD(), rawServiceAccount("ns")}}))
	if !slices.Equal(got, []string{"ServiceAccount"}) {
		t.Errorf("kinds = %v, want only the ServiceAccount", got)
	}
	bad := rawServiceAccount("ns")
	bad.Kind = "service " + marker
	_, err := kubernetes.Manifest{Docs: []kubernetes.Doc{rawCRD(), bad}}.Refs()
	if err == nil || !strings.Contains(err.Error(), "kind: must be an upper-camel kind name") || strings.Contains(err.Error(), marker) {
		t.Errorf("err = %v, want the kind refusal without the kind", err)
	}
}

// TestRefsAcceptsEmptySecret: Refs checks names and not data, so a Secret with no data is
// named, and Render refuses it.
func TestRefsAcceptsEmptySecret(t *testing.T) {
	m := one(kubernetes.Secret{Meta: meta("stores", "ns")})
	if got := refs(t, m); !strings.Contains(got, `name: "stores"`) {
		t.Errorf("the empty Secret is not named:\n%s", got)
	}
	if err := refuse(t, "render", m); !strings.Contains(err.Error(), "data: is empty") {
		t.Errorf("Render err = %v, want the empty data refusal", err)
	}
}

// TestRefsClusterWide: a PersistentVolume is named with no namespace line.
func TestRefsClusterWide(t *testing.T) {
	got := refs(t, one(kubernetes.PersistentVolume{Meta: meta("pv", "")}))
	if want := "apiVersion: v1\nkind: PersistentVolume\nmetadata:\n  name: \"pv\"\n"; got != want {
		t.Errorf("refs of a PersistentVolume =\n%s\nwant\n%s", got, want)
	}
}

// TestRefsRefusals: a nil document, an empty manifest, a bad name and a missing namespace
// are refused with the same prefixes as Render, and the owner is not required.
func TestRefsRefusals(t *testing.T) {
	for _, c := range []struct {
		name string
		docs []kubernetes.Doc
		want string
	}{
		{"nil document", []kubernetes.Doc{nil}, "kubernetes: docs[0]: is nil"},
		{"no document", nil, "kubernetes: manifest: has no document"},
		{"bad name", []kubernetes.Doc{okSecret(meta("Bad_"+marker, "ns"))}, "kubernetes: Secret: name: must be a DNS subdomain"},
		{"no namespace", []kubernetes.Doc{okSecret(meta("s", ""))}, `kubernetes: Secret "s": namespace: is empty`},
	} {
		_, err := kubernetes.Manifest{Docs: c.docs}.Refs()
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), marker) {
			t.Errorf("%s: err = %v, want it to contain %q and not the marker", c.name, err, c.want)
		}
	}
}
