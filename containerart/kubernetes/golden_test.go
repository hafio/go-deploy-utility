package kubernetes_test

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
)

// TestGoldenArtifactChecks: every written golden carries no widening spelling, no host
// network and no stringData; every workload golden carries the Kubernetes posture at its
// depth, no Kubernetes widening spelling and no "defaultMode: 400"; every rendered golden
// carries the ownership of its owner on each document but its named exemptions, which carry
// none; and the refs golden carries no data, label, annotation or Secret value at all.
func TestGoldenArtifactChecks(t *testing.T) {
	for _, g := range goldens() {
		got := string(g.output(t))
		artifacttest.AssertAbsent(t, g.name, got, artifacttest.Widening())
		artifacttest.AssertAbsent(t, g.name, got, artifacttest.HostNetwork())
		artifacttest.AssertAbsent(t, g.name, got, []string{"stringData"})
		if g.workload() {
			artifacttest.AssertKubernetesPosture(t, g.name, got)
			artifacttest.AssertAbsent(t, g.name, got, artifacttest.KubernetesWidening())
			artifacttest.AssertAbsent(t, g.name, got, []string{"defaultMode: 400"})
		}
		if !g.refs {
			artifacttest.AssertKubernetesOwnership(t, g.name, got, g.m.Owner, g.unowned...)
			continue
		}
		for _, token := range []string{"labels:", "annotations:", "\ndata:", "type:", "spec:", marker} {
			if strings.Contains(got, token) {
				t.Errorf("%s carries %q, which a name-only stream never holds", g.name, token)
			}
		}
	}
}
