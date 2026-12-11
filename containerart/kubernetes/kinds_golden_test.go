package kubernetes_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/goldentest"
)

// TestKindGoldens: each of the six goldens of the other kinds holds one document of its
// kind, written twice to the same bytes, with the ownership of the broker's identity, the
// posture at the depth of its kind (6 for a controller, 10 for a CronJob, 2 for a Pod) and
// the facts its fixture was built for.
func TestKindGoldens(t *testing.T) {
	facts := map[string][]string{
		"statefulset": {"apiVersion: apps/v1\nkind: StatefulSet\n", "  replicas: 3\n", "  serviceName: \"dbstore-hl\"\n", "volumeClaimTemplates:"},
		"replicaset":  {"apiVersion: apps/v1\nkind: ReplicaSet\n", "  replicas: 2\n"},
		"daemonset":   {"apiVersion: apps/v1\nkind: DaemonSet\n", "\"kubernetes.io/os\": \"linux\"", "operator: Exists\n", "effect: NoSchedule\n"},
		"job":         {"apiVersion: batch/v1\nkind: Job\n", "  backoffLimit: 0\n", "  ttlSecondsAfterFinished: 600\n", "restartPolicy: OnFailure\n"},
		"cronjob":     {"apiVersion: batch/v1\nkind: CronJob\n", "  concurrencyPolicy: Forbid\n", "restartPolicy: Never\n"},
		"pod":         {"apiVersion: v1\nkind: Pod\n", "spec:\n  automountServiceAccountToken: false\n  restartPolicy: Always\n"},
	}
	for _, g := range kindGoldens() {
		got := string(g.output(t))
		if err := goldentest.File(filepath.Join("testdata", g.name+".golden"), []byte(got), false); err != nil {
			t.Error(err)
		}
		if got != string(g.output(t)) {
			t.Errorf("%s: differs between two writes", g.name)
		}
		if strings.Count(got, "\nkind: ")+boolInt(strings.HasPrefix(got, "kind: ")) != 1 {
			t.Errorf("%s: want one document of one kind", g.name)
		}
		for _, want := range facts[g.name] {
			if !strings.Contains(got, want) {
				t.Errorf("%s: %q is missing", g.name, want)
			}
		}
		artifacttest.AssertKubernetesOwnership(t, g.name, got, brokerIdentity())
		artifacttest.AssertKubernetesPosture(t, g.name, got)
	}
	if got := readGolden(t, "pod"); !strings.Contains(got, "\n  containers:\n") {
		t.Errorf("pod: the pod spec is not at depth 2")
	}
	if got := readGolden(t, "cronjob"); !strings.Contains(got, "\n          containers:\n") {
		t.Errorf("cronjob: the pod spec is not at depth 10")
	}
}

// boolInt is 1 for true and 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
