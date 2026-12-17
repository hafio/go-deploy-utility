package kubernetes_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// configured is a Deployment whose Spec has one config and the ConfigSecret of the same name
// and keys beside it, in one namespace.
func configured() (kubernetes.ConfigSecret, kubernetes.Deployment) {
	cfgs := []workload.Config{{Name: "c", Target: "/etc/c.conf", Content: "x"}}
	d := okDeployment()
	d.Template.Spec.Configs = cfgs
	d.Template.ConfigSecret, d.Template.ConfigVolume = "cm", "cfg"
	return kubernetes.ConfigSecret{Meta: meta("cm", "ns"), Configs: cfgs}, d
}

// TestCrossDocumentConfigSecret: a workload whose ConfigSecret is in the manifest, in its
// namespace, with its keys, renders; a ConfigSecret that is missing, in another namespace or with
// other keys is refused, and an ordinary Secret of the name does not count. Neither a
// ConfigSecret's own problems nor the workload's are reported twice.
func TestCrossDocumentConfigSecret(t *testing.T) {
	cm, d := configured()
	text(t, deployManifest(cm, d))
	text(t, deployManifest(d, cm))

	other := cm
	other.Meta = meta("other", "ns")
	elsewhere := cm
	elsewhere.Meta = meta("cm", "other")
	keys := cm
	keys.Configs = []workload.Config{{Name: "c", Target: "/etc/other.conf", Content: "x"}}
	more := cm
	more.Configs = append([]workload.Config{{Name: "e", Target: "/etc/e.conf", Content: "x"}}, cm.Configs...)
	for name, m := range map[string]kubernetes.Manifest{
		"no ConfigSecret":      deployManifest(d),
		"ordinary Secret":      deployManifest(okSecret(meta("cm", "ns")), d),
		"other name":           deployManifest(other, d),
		"other namespace":      deployManifest(elsewhere, d),
		"other keys":           deployManifest(keys, d),
		"more keys in the map": deployManifest(more, d),
	} {
		err := refuse(t, name, m)
		if !strings.Contains(err.Error(), `kubernetes: Deployment "app": configSecret`) {
			t.Errorf("%s: %v", name, err)
		}
	}

	bad := cm
	bad.Configs = nil
	err := refuse(t, "unclean ConfigSecret", deployManifest(bad, d))
	if strings.Contains(err.Error(), `Deployment "app": configSecret`) {
		t.Errorf("a ConfigSecret that failed its own check is reported again through the workload: %v", err)
	}

	d.Template.ConfigSecret = ""
	err = refuse(t, "unclean workload", deployManifest(cm, d))
	if n := strings.Count(err.Error(), "configSecret"); n != 1 {
		t.Errorf("an unclean workload is read by the cross-document pass: %d mentions in %v", n, err)
	}
}

// TestCrossDocumentIdentity: a workload whose Spec.Identity differs from the manifest's owner
// is refused, naming the field; an owner that failed its own check adds no second report.
func TestCrossDocumentIdentity(t *testing.T) {
	d := okDeployment()
	d.Template.Spec.Identity = brokerIdentity()
	err := refuse(t, "identity", deployManifest(d))
	var f *workload.FieldError
	if !errors.As(err, &f) || !strings.Contains(err.Error(), `Deployment "app": identity: differs from the manifest owner`) {
		t.Errorf("identity: %v", err)
	}

	m := deployManifest(okDeployment())
	m.Owner.Tool = ""
	err = refuse(t, "bad owner", m)
	if strings.Contains(err.Error(), "differs from the manifest owner") {
		t.Errorf("a failed owner is compared: %v", err)
	}
}

// TestWorkloadPodLabelsInMetadata: only a Pod carries Spec.Labels in its metadata; the
// controllers carry them in the template and Meta holds the ownership labels alone.
func TestWorkloadPodLabelsInMetadata(t *testing.T) {
	d := okDeployment()
	d.Template.Spec.Labels = []workload.Label{{Key: "tool/x", Value: "y"}}
	out := text(t, deployManifest(d))
	head, tmpl, _ := strings.Cut(out, "  template:\n")
	if strings.Contains(head, "tool/x") || !strings.Contains(tmpl, `"tool/x": "y"`) {
		t.Errorf("Deployment labels are misplaced:\n%s", out)
	}
}
