package kubernetes_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// okTemplate is the template of a valid pod of the broker's identity.
func okTemplate() kubernetes.Template {
	return kubernetes.Template{Spec: podSpec(brokerIdentity(), "w", "solace/w", "1.0")}
}

// TestReplicaSetAndDaemonSet: a ReplicaSet has replicas and a DaemonSet has none; both have
// a selector, refuse the shared problems and write no restartPolicy.
func TestReplicaSetAndDaemonSet(t *testing.T) {
	sel := map[string]string{"app": "w"}
	rs := kubernetes.ReplicaSet{Meta: meta("w", "ns"), Replicas: 2, Selector: sel, Template: okTemplate()}
	ds := kubernetes.DaemonSet{Meta: meta("w", "ns"), Selector: sel, Template: okTemplate()}
	if out := text(t, kindManifest(rs)); !strings.Contains(out, "kind: ReplicaSet\n") || !strings.Contains(out, "  replicas: 2\n") {
		t.Errorf("ReplicaSet:\n%s", out)
	}
	if out := text(t, kindManifest(ds)); !strings.Contains(out, "apiVersion: apps/v1\nkind: DaemonSet\n") || strings.Contains(out, "replicas") {
		t.Errorf("DaemonSet:\n%s", out)
	}
	rs.Replicas = 0
	if err := refuse(t, "replicaset replicas", kindManifest(rs)); !strings.Contains(err.Error(), `ReplicaSet "w": replicas`) {
		t.Errorf("ReplicaSet replicas: %v", err)
	}
	for _, word := range []string{"Never", "OnFailure"} {
		rs.Replicas = 1
		rs.Template.Spec.Restart = word
		ds.Template.Spec.Restart = word
		refuse(t, "replicaset "+word, kindManifest(rs))
		refuse(t, "daemonset "+word, kindManifest(ds))
	}
	ds.Template.Spec.Restart = ""
	ds.Selector = nil
	if err := refuse(t, "daemonset selector", kindManifest(ds)); !strings.Contains(err.Error(), `DaemonSet "w": selector`) {
		t.Errorf("DaemonSet selector: %v", err)
	}
}

// TestPod: a Pod writes `spec` as the pod spec, its labels after the five ownership labels,
// the restart word as stated and nothing when empty, and refuses a word outside the three.
func TestPod(t *testing.T) {
	p := kubernetes.Pod{Meta: meta("w", "ns"), Template: okTemplate()}
	out := text(t, kindManifest(p))
	if strings.Contains(out, "restartPolicy") || !strings.Contains(out, "apiVersion: v1\nkind: Pod\n") {
		t.Errorf("a Pod with no restart word:\n%s", out)
	}
	for _, word := range []string{"Always", "OnFailure", "Never"} {
		p.Template.Spec.Restart = word
		if out := text(t, kindManifest(p)); !strings.Contains(out, "spec:\n  automountServiceAccountToken: false\n  restartPolicy: "+word+"\n") {
			t.Errorf("restart %s:\n%s", word, out)
		}
	}
	p.Template.Spec.Restart = "Sometimes"
	refuse(t, "pod restart", kindManifest(p))

	out = readGolden(t, "pod")
	inOrder(t, "pod labels", out, []string{`"deploy.solace.com/instance": "dev-broker"`, `"solace-util/role": "probe"`, "  annotations:"})
	if strings.Contains(out, "template:") || strings.Contains(out, "selector") {
		t.Errorf("a Pod has no template or selector:\n%s", out)
	}
}

// TestPodLabelsRefused: a Pod label that repeats an ownership label key is refused, and a
// bad label value is refused without being shown.
func TestPodLabelsRefused(t *testing.T) {
	p := kubernetes.Pod{Meta: meta("w", "ns"), Template: okTemplate()}
	p.Template.Spec.Labels = []workload.Label{{Key: "app.kubernetes.io/managed-by", Value: "x"}}
	refuse(t, "pod label repeats an ownership key", kindManifest(p))
	p.Template.Spec.Labels = []workload.Label{{Key: "k", Value: marker + "\x00"}}
	refuse(t, "pod label value", kindManifest(p))
}
