package kubernetes_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
)

// TestObjects: one Object per typed document, in order, with the cluster-wide flag on a
// Namespace and a PersistentVolume and Size equal to the document as Render writes it; a
// Raw is not listed; a Custom is listed under its own kind; and the errors are Render's.
func TestObjects(t *testing.T) {
	m := fixtureAStorage()
	m.Docs = append(m.Docs, brokerCR("ns"), rawServiceAccount("ns"))
	got, err := m.Objects()
	if err != nil {
		t.Fatalf("Objects refused: %v", err)
	}
	want := []kubernetes.Object{
		{Kind: "Namespace", Name: "ns", ClusterWide: true},
		{Kind: "ConfigMap", Name: "solmq-config", Namespace: "ns"},
		{Kind: "PersistentVolume", Name: "solmq-libs-ns", ClusterWide: true},
		{Kind: "PersistentVolumeClaim", Name: "solmq-libs", Namespace: "ns"},
		{Kind: "Service", Name: "solmq", Namespace: "ns"},
		{Kind: "PubSubPlusEventBroker", Name: "dev-broker", Namespace: "ns"},
	}
	if len(got) != len(want) {
		t.Fatalf("Objects listed %d documents, want %d (a Raw is not listed): %+v", len(got), len(want), got)
	}
	for i, d := range m.Docs[:len(want)] {
		want[i].Size = len(render(t, kubernetes.Manifest{Owner: m.Owner, Docs: []kubernetes.Doc{d}}))
		if got[i] != want[i] {
			t.Errorf("Objects[%d] = %+v, want %+v", i, got[i], want[i])
		}
		if got[i].Size <= 0 {
			t.Errorf("Objects[%d].Size = %d, want the length of the document", i, got[i].Size)
		}
	}

	bad := kubernetes.Manifest{Docs: []kubernetes.Doc{kubernetes.Secret{Meta: meta("s", "ns")}, nil}}
	objs, err := bad.Objects()
	_, renderErr := bad.Render()
	if objs != nil || err == nil || renderErr == nil || err.Error() != renderErr.Error() {
		t.Errorf("Objects of a refused manifest = %v, %v, want nil and the error of Render: %v", objs, err, renderErr)
	}
	if !strings.Contains(err.Error(), "docs[1]: is nil") {
		t.Errorf("err = %v", err)
	}
}

// TestObjectLimit: the kubectl apply allowance of K16, 262144 bytes less the 4096 apply
// keeps for its own annotation.
func TestObjectLimit(t *testing.T) {
	limit := int(kubernetes.ObjectLimit)
	if limit != 258048 {
		t.Errorf("ObjectLimit = %d, want 258048", limit)
	}
}
