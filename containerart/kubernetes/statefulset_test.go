package kubernetes_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// okStatefulSet is the smallest valid StatefulSet: a selector, a pod and no claim.
func okStatefulSet() kubernetes.StatefulSet {
	return kubernetes.StatefulSet{
		Meta: meta("db", "ns"), Replicas: 1, Selector: map[string]string{"app": "db"},
		Template: kubernetes.Template{Spec: podSpec(brokerIdentity(), "db", "solace/db", "1.0")},
	}
}

// TestStatefulSetOptionalFields: with no service name and no claim the document has neither
// `serviceName` nor `volumeClaimTemplates`; a stated service name is written between the
// selector and the template, the claims after the template, and a claim with no class has no
// `storageClassName` line.
func TestStatefulSetOptionalFields(t *testing.T) {
	out := text(t, kindManifest(okStatefulSet()))
	for _, absent := range []string{"serviceName", "volumeClaimTemplates", "restartPolicy"} {
		if strings.Contains(out, absent) {
			t.Errorf("minimal StatefulSet carries %q", absent)
		}
	}
	out = readGolden(t, "statefulset")
	inOrder(t, "statefulset spec", out, []string{"  replicas: 3\n", "  selector:\n", "  serviceName: \"dbstore-hl\"\n", "  template:\n", "  volumeClaimTemplates:\n"})
	if got := strings.Count(out, "storageClassName"); got != 1 {
		t.Errorf("%d storageClassName lines, want 1 (the second claim has no class)", got)
	}
	if got := strings.Count(out, "- ReadWriteOnce\n"); got != 2 {
		t.Errorf("%d ReadWriteOnce lines, want 2", got)
	}
}

// TestStatefulSetRefusals: the service name, each claim template field, a claim named like
// a placement volume, a Secret volume or the config volume, a repeated claim, a restart word
// other than Always and the shared rules of replicas and selector.
func TestStatefulSetRefusals(t *testing.T) {
	claim := func(c kubernetes.ClaimTemplate) func(*kubernetes.StatefulSet) {
		return func(s *kubernetes.StatefulSet) { s.ClaimTemplates = []kubernetes.ClaimTemplate{c} }
	}
	rows := []struct {
		name string
		mut  func(*kubernetes.StatefulSet)
		want string
	}{
		{"bad service name", func(s *kubernetes.StatefulSet) { s.ServiceName = "A_" }, "serviceName: must be"},
		{"service name is a subdomain", func(s *kubernetes.StatefulSet) { s.ServiceName = "a.b" }, "serviceName: must be"},
		{"zero replicas", func(s *kubernetes.StatefulSet) { s.Replicas = 0 }, "replicas"},
		{"no selector", func(s *kubernetes.StatefulSet) { s.Selector = nil }, "selector"},
		{"restart Never", func(s *kubernetes.StatefulSet) { s.Template.Spec.Restart = "Never" }, "restart"},
		{"bad claim name", claim(kubernetes.ClaimTemplate{Name: "A_", Storage: "1Gi"}), "claimTemplates[0].name: must be"},
		{"bad storage", claim(kubernetes.ClaimTemplate{Name: "d", Storage: "lots"}), "claimTemplates[0].storage"},
		{"empty storage", claim(kubernetes.ClaimTemplate{Name: "d"}), "claimTemplates[0].storage"},
		{"bad class", claim(kubernetes.ClaimTemplate{Name: "d", Storage: "1Gi", StorageClass: "A_"}), "claimTemplates[0].storageClass"},
		{"repeated claim", func(s *kubernetes.StatefulSet) {
			s.ClaimTemplates = []kubernetes.ClaimTemplate{{Name: "d", Storage: "1Gi"}, {Name: "d", Storage: "1Gi"}}
		}, "claimTemplates[1].name: is the same name as claimTemplates[0]"},
		{"claim named like a volume", func(s *kubernetes.StatefulSet) {
			s.Template.Placement.Volumes = []kubernetes.Volume{{Name: "d"}}
			s.ClaimTemplates = []kubernetes.ClaimTemplate{{Name: "d", Storage: "1Gi"}}
		}, "claimTemplates[0].name: is the name of a volume of the pod"},
		{"claim named like a Secret volume", func(s *kubernetes.StatefulSet) {
			s.Template.Spec.Secrets = credSecrets()
			s.ClaimTemplates = []kubernetes.ClaimTemplate{{Name: "creds", Storage: "1Gi"}}
		}, "claimTemplates[0].name: is the name of a volume of the pod"},
		{"claim named like the config volume", func(s *kubernetes.StatefulSet) {
			s.Template.Spec.Configs = []workload.Config{{Name: "c", Target: "/etc/c.conf", Content: "x"}}
			s.Template.ConfigMap, s.Template.ConfigVolume = "cm", "cfg"
			s.ClaimTemplates = []kubernetes.ClaimTemplate{{Name: "cfg", Storage: "1Gi"}}
		}, "claimTemplates[0].name: is the name of a volume of the pod"},
		{"mount of an unknown volume", func(s *kubernetes.StatefulSet) {
			s.Template.Mounts = []kubernetes.VolumeMount{{Volume: "d", Path: "/d"}}
		}, "mounts[0].volume"},
	}
	for _, r := range rows {
		s := okStatefulSet()
		r.mut(&s)
		err := refuse(t, r.name, kindManifest(s))
		if !strings.Contains(err.Error(), r.want) {
			t.Errorf("%s: want %q in %v", r.name, r.want, err)
		}
	}
}

// TestStatefulSetName: a StatefulSet name is a DNS label of at most 52 characters.
func TestStatefulSetName(t *testing.T) {
	for name, ok := range map[string]bool{
		strings.Repeat("a", 52): true, strings.Repeat("a", 53): false, "a.b": false, "A": false, "a-b": true,
	} {
		s := okStatefulSet()
		s.Meta.Name = name
		if ok {
			text(t, kindManifest(s))
			continue
		}
		err := refuse(t, "name "+name, kindManifest(s))
		if !strings.Contains(err.Error(), "name: must be a DNS label of at most 52") {
			t.Errorf("name %q: %v", name, err)
		}
	}
}

// TestStatefulSetClaimMountable: a mount may name a claim template.
func TestStatefulSetClaimMountable(t *testing.T) {
	s := okStatefulSet()
	s.ClaimTemplates = []kubernetes.ClaimTemplate{{Name: "data", Storage: "1Gi"}}
	s.Template.Mounts = []kubernetes.VolumeMount{{Volume: "data", Path: "/data", Writable: true}}
	out := text(t, kindManifest(s))
	if !strings.Contains(out, `- name: "data"`+"\n              mountPath: \"/data\"\n") {
		t.Errorf("the claim mount is not written:\n%s", out)
	}
}
