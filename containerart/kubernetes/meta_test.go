package kubernetes_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// TestMetaOrder: metadata is written name, namespace, labels, annotations, then the
// body; a cluster-wide kind writes no namespace line.
func TestMetaOrder(t *testing.T) {
	m := meta("creds", "ns")
	m.Annotations = []kubernetes.Annotation{{Key: "example.com/note", Value: "x"}}
	got := lines(text(t, one(okSecret(m))))
	at := []int{idx(got, "metadata:"), idx(got, "  name:"), idx(got, "  namespace:"), idx(got, "  labels:"),
		idx(got, "  annotations:"), idx(got, "type:")}
	if !slices.IsSorted(at) || slices.Contains(at, -1) {
		t.Errorf("metadata, name, namespace, labels, annotations and type are at lines %v, want them present and increasing", at)
	}
	for name, d := range map[string]kubernetes.Doc{
		"Namespace": kubernetes.Namespace{Meta: meta("ns", "")},
		"PersistentVolume": kubernetes.PersistentVolume{
			Meta: meta("pv", ""), Storage: "1Gi", NFSServer: "nfs1", NFSPath: "/x",
		},
	} {
		if out := text(t, one(d)); strings.Contains(out, "namespace:") {
			t.Errorf("%s is cluster-wide but writes a namespace line:\n%s", name, out)
		}
	}
}

// TestOwnershipLabels: the five ownership labels come in the order Identity.Labels returns
// them; with no solution and no developer there are three; the owner is held to
// Identity.Check for Kubernetes.
func TestOwnershipLabels(t *testing.T) {
	full := connectorIdentity()
	got := text(t, one(okSecret(meta("s", "ns"))))
	if !strings.Contains(got, ownership(full)) {
		t.Errorf("the labels and annotations are not those of Identity.Labels in order:\n%s", got)
	}
	if err := artifacttest.CheckKubernetesOwnership(got, full); err != nil {
		t.Errorf("CheckKubernetesOwnership: %v", err)
	}
	lean := workload.Identity{Tool: "solace-util", Instance: "lean"}
	got = text(t, kubernetes.Manifest{Owner: lean, Docs: []kubernetes.Doc{okSecret(meta("s", "ns"))}})
	for _, label := range []string{"services.solace.com/solution", "services.solace.com/developed-by", "deploy.solace.com/version"} {
		if strings.Contains(got, label) {
			t.Errorf("an identity without it still wrote %s:\n%s", label, got)
		}
	}
	if !strings.Contains(got, ownership(lean)) || strings.Count(got, `"services.solace.com/product"`) != 1 {
		t.Errorf("want the three labels of a lean identity:\n%s", got)
	}
	for name, id := range map[string]workload.Identity{
		"no tool":      {Instance: "i"},
		"no instance":  {Tool: "t"},
		"bad solution": {Tool: "t", Instance: "i", Solution: "a b " + marker},
		"bad version":  {Tool: "t", Instance: "i", Version: "1+" + marker},
	} {
		refuse(t, name, kubernetes.Manifest{Owner: id, Docs: []kubernetes.Doc{okSecret(meta("s", "ns"))}})
	}
}

// TestAnnotations: the lib annotation comes first, then the version when set, then the
// tool's own in the given order; a repeated key, a key under a reserved prefix, an invalid
// key and a value with a control character are refused without echoing; a 64 character
// value is accepted.
func TestAnnotations(t *testing.T) {
	with := func(as ...kubernetes.Annotation) kubernetes.Manifest {
		m := meta("s", "ns")
		m.Annotations = as
		return one(okSecret(m))
	}
	digest := strings.Repeat("ab", 32)
	got := text(t, with(kubernetes.Annotation{Key: "b.example.com/x", Value: "1"}, kubernetes.Annotation{Key: "a.example.com/y", Value: digest}))
	want := ownership(connectorIdentity()) + "    \"b.example.com/x\": \"1\"\n    \"a.example.com/y\": \"" + digest + "\"\n"
	if !strings.Contains(got, want) {
		t.Errorf("annotations are not lib, version, then the tool's in order:\n%s", got)
	}
	for _, c := range []struct {
		name string
		m    kubernetes.Manifest
		want string
	}{
		{"repeated key", with(kubernetes.Annotation{Key: "a/x"}, kubernetes.Annotation{Key: "a/x"}), "annotations[1].key: is the same key as annotations[0]"},
		{"lib key", with(kubernetes.Annotation{Key: "deploy.solace.com/lib", Value: "x"}), `annotations[0].key "deploy.solace.com/"`},
		{"managed-by prefix", with(kubernetes.Annotation{Key: "app.kubernetes.io/managed-by"}), "annotations[0].key"},
		{"invalid key", with(kubernetes.Annotation{Key: "a b " + marker}), "annotations[0].key: must be a Kubernetes qualified name"},
		{"empty key", with(kubernetes.Annotation{}), "annotations[0].key: is empty"},
		{"control character", with(kubernetes.Annotation{Key: "a/x", Value: "v\x00" + marker}), "annotations[0].value: "},
	} {
		err := refuse(t, c.name, c.m)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

// TestUnownedWritesNothing: an unowned RegistrySecret carries no label and no
// annotation, and a Raw is written as given; annotations on an unowned Secret are
// refused.
func TestUnownedWritesNothing(t *testing.T) {
	got := text(t, one(regcred()))
	if strings.Contains(got, "labels:") || strings.Contains(got, "annotations:") || strings.Contains(got, "deploy.solace.com") {
		t.Errorf("an unowned Secret carries ownership:\n%s", got)
	}
	m := fixtureBOperator()
	if err := artifacttest.CheckKubernetesOwnership(text(t, m), m.Owner, operatorUnowned()...); err != nil {
		t.Errorf("the unowned documents of the operator stream: %v", err)
	}
	r := regcred()
	r.Meta.Annotations = []kubernetes.Annotation{{Key: "example.com/x", Value: "y"}}
	err := refuse(t, "annotations on an unowned Secret", one(r))
	if !strings.Contains(err.Error(), "annotations: is set on a document that carries no label") {
		t.Errorf("err = %v, want the unowned annotation refusal", err)
	}
}

// TestNameRules: a Namespace name is a DNS label, a Service name a letter-first DNS
// label and everything else a DNS subdomain; the namespace is a DNS label, required on a
// namespaced kind and refused on a cluster-wide one. A refused name is not shown.
func TestNameRules(t *testing.T) {
	svc := func(name string) kubernetes.Doc {
		return kubernetes.Service{Meta: meta(name, "ns"), Type: "ClusterIP", Selector: map[string]string{"app": "x"},
			Ports: []kubernetes.ServicePort{{Port: 80, TargetPort: 80}}}
	}
	long := strings.Repeat("a", 64)
	for _, c := range []struct {
		name string
		d    kubernetes.Doc
		want string
	}{
		{"namespace label", kubernetes.Namespace{Meta: meta("ns-1", "")}, ""},
		{"namespace with a dot", kubernetes.Namespace{Meta: meta("a.b", "")}, "name: must be a DNS label"},
		{"namespace upper case", kubernetes.Namespace{Meta: meta("Ns"+marker, "")}, "name: must be a DNS label"},
		{"namespace with a namespace", kubernetes.Namespace{Meta: meta("ns", "other")}, "namespace: is set on a cluster-wide object"},
		{"volume with a namespace", kubernetes.PersistentVolume{Meta: meta("pv", "ns"), Storage: "1Gi", NFSServer: "nfs1", NFSPath: "/x"},
			"namespace: is set on a cluster-wide object"},
		{"service letter first", svc("svc1"), ""},
		{"service digit first", svc("1svc"), "name: must be a DNS label that starts with a letter"},
		{"service with a dot", svc("a.b"), "name: must be a DNS label that starts with a letter"},
		{"secret subdomain", okSecret(meta("a.b-c.d", "ns")), ""},
		{"secret digit first", okSecret(meta("1a", "ns")), ""},
		{"secret label of 64", okSecret(meta(long, "ns")), "name: must be a DNS subdomain"},
		{"secret upper case", okSecret(meta("S"+marker, "ns")), "name: must be a DNS subdomain"},
		{"secret underscore", okSecret(meta("a_b", "ns")), "name: must be a DNS subdomain"},
		{"secret without a namespace", okSecret(meta("s", "")), "namespace: is empty"},
		{"secret with a bad namespace", okSecret(meta("s", "Bad_"+marker)), "namespace: must be a DNS label"},
	} {
		got, err := one(c.d).Render()
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: refused: %v", c.name, err)
			}
			continue
		}
		if err == nil || got != nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
			continue
		}
		if strings.Contains(err.Error(), marker) || strings.Contains(err.Error(), long) {
			t.Errorf("%s: the refused value was shown: %v", c.name, err)
		}
	}
}
