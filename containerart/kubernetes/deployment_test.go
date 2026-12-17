package kubernetes_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// TestDeploymentGolden: the five Deployment fixtures are written byte for byte to their
// files (TestRenderGolden holds the bytes; this holds the shape): each has one Deployment
// document, apps/v1, with the ownership labels of the owner.
func TestDeploymentGolden(t *testing.T) {
	for _, g := range deploymentGoldens() {
		out := readGolden(t, g.name)
		if got := strings.Count(out, "kind: Deployment\n"); got != 1 {
			t.Errorf("%s: %d Deployment documents, want 1", g.name, got)
		}
		if !strings.Contains(out, "apiVersion: apps/v1\nkind: Deployment\n") {
			t.Errorf("%s: no apps/v1 Deployment", g.name)
		}
		artifacttest.AssertKubernetesOwnership(t, g.name, out, g.m.Owner)
	}
}

// TestPostureBytes: the smallest Deployment carries the posture lines of internal/posture
// at the depth of a Deployment's pod spec, byte for byte.
func TestPostureBytes(t *testing.T) {
	out := text(t, deployManifest(okDeployment()))
	for _, want := range []string{
		"      automountServiceAccountToken: false\n",
		"      securityContext:\n        seccompProfile:\n          type: RuntimeDefault\n",
		"        securityContext:\n          allowPrivilegeEscalation: false\n          privileged: false\n" +
			"          capabilities:\n            drop:\n            - ALL\n          readOnlyRootFilesystem: true\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("posture lines missing:\n%s\nin:\n%s", want, out)
		}
	}
	artifacttest.AssertKubernetesPosture(t, "minimal", out)
}

// TestDeploymentLineOrder: the pod spec and the container write their keys in the order of
// the plan's tables.
func TestDeploymentLineOrder(t *testing.T) {
	out := readGolden(t, "a_deployment_full")
	inOrder(t, "pod spec", out, []string{
		"      automountServiceAccountToken:", "      imagePullSecrets:", "      nodeSelector:", "      tolerations:",
		"      affinity:", "      securityContext:", "      initContainers:", "      containers:", "      volumes:",
	})
	inOrder(t, "container", out[strings.Index(out, "      containers:"):], []string{
		"        image:", "        securityContext:", "        ports:", "        env:", "        volumeMounts:",
		"        livenessProbe:", "        readinessProbe:", "        resources:",
	})
	inOrder(t, "deployment spec", out, []string{"  replicas: 1\n", "  selector:\n", "  template:\n"})
}

// inOrder fails the test unless every token is in out, each after the one before it.
func inOrder(t *testing.T, what, out string, tokens []string) {
	t.Helper()
	at := 0
	for _, tok := range tokens {
		i := strings.Index(out[at:], tok)
		if i < 0 {
			t.Errorf("%s: %q is missing or out of order", what, tok)
			return
		}
		at += i + len(tok)
	}
}

// TestDeploymentZeroValues: every optional field at its zero value writes no line.
func TestDeploymentZeroValues(t *testing.T) {
	out := text(t, deployManifest(okDeployment()))
	for _, absent := range []string{
		"imagePullSecrets", "nodeSelector", "tolerations", "affinity", "initContainers", "volumes:", "env:", "ports:",
		"resources:", "livenessProbe", "readinessProbe", "restartPolicy", "runAsUser", "runAsGroup", "runAsNonRoot",
		"fsGroup", "imagePullPolicy", "volumeMounts", "serviceName", "metadata:\n      labels:\n        \"app\": \"app\"\n        \"",
		"hostAliases", "initialDelaySeconds",
	} {
		if strings.Contains(out, absent) {
			t.Errorf("minimal Deployment carries %q", absent)
		}
	}
}

// TestDeploymentRestart: an empty word and Always write no line; any other word is refused.
func TestDeploymentRestart(t *testing.T) {
	for _, word := range []string{"", "Always"} {
		d := okDeployment()
		d.Template.Spec.Restart = word
		if out := text(t, deployManifest(d)); strings.Contains(out, "restartPolicy") {
			t.Errorf("restart %q wrote a restartPolicy line", word)
		}
	}
	for _, word := range []string{"Never", "OnFailure", "Sometimes"} {
		d := okDeployment()
		d.Template.Spec.Restart = word
		err := refuse(t, "restart "+word, deployManifest(d))
		if !strings.Contains(err.Error(), "restart") {
			t.Errorf("restart %q: the error does not name the field: %v", word, err)
		}
	}
}

// TestDeploymentReplicasAndSelector: a replica count below 1, an empty selector, a bad
// selector key or value and a label that repeats a selector key are each refused.
func TestDeploymentReplicasAndSelector(t *testing.T) {
	rows := []struct {
		name string
		mut  func(*kubernetes.Deployment)
		want string
	}{
		{"zero replicas", func(d *kubernetes.Deployment) { d.Replicas = 0 }, "replicas"},
		{"negative replicas", func(d *kubernetes.Deployment) { d.Replicas = -2 }, "replicas"},
		{"nil selector", func(d *kubernetes.Deployment) { d.Selector = nil }, "selector"},
		{"bad selector key", func(d *kubernetes.Deployment) { d.Selector = map[string]string{"-bad": "v"} }, "selector.key"},
		{"bad selector value", func(d *kubernetes.Deployment) { d.Selector = map[string]string{"app": "a b"} }, "selector.value"},
		{"label repeats a selector key", func(d *kubernetes.Deployment) {
			d.Template.Spec.Labels = []workload.Label{{Key: "app", Value: "x"}}
		}, "labels[0].key"},
	}
	for _, r := range rows {
		d := okDeployment()
		r.mut(&d)
		err := refuse(t, r.name, deployManifest(d))
		if !strings.Contains(err.Error(), r.want) {
			t.Errorf("%s: want %q in %v", r.name, r.want, err)
		}
	}
}

// TestDeploymentErrorPrefix: a problem reads `kubernetes: Deployment "NAME": field: rule`
// and wraps the *workload.FieldError and the *writer.Error behind it.
func TestDeploymentErrorPrefix(t *testing.T) {
	d := okDeployment()
	d.Replicas = 0
	err := refuse(t, "replicas", deployManifest(d))
	if !strings.HasPrefix(err.Error(), `kubernetes: Deployment "app": replicas`) {
		t.Errorf("prefix: %v", err)
	}
	var f *workload.FieldError
	if !errors.As(err, &f) || f.Field != "replicas" {
		t.Errorf("errors.As did not reach the replicas FieldError: %v", err)
	}

	d = okDeployment()
	d.Template.Extra = []kubernetes.Setting{{Key: "terminationGracePeriodSeconds", Value: writer.Interp("X")}}
	err = refuse(t, "extra value", deployManifest(d))
	var w *writer.Error
	if !errors.As(err, &w) {
		t.Errorf("errors.As did not reach the *writer.Error: %v", err)
	}
	if !strings.Contains(err.Error(), "extra[0]") {
		t.Errorf("the extra is not named: %v", err)
	}
}

// TestDeploymentCollectsEveryProblem: one Render reports the replica count, the selector,
// a Spec problem and a placement problem together.
func TestDeploymentCollectsEveryProblem(t *testing.T) {
	d := okDeployment()
	d.Replicas = 0
	d.Selector = nil
	d.Template.Spec.Name = ""
	d.Template.Spec.CPU = "x"
	err := refuse(t, "many", deployManifest(d))
	for _, want := range []string{"replicas", "selector", "name", "cpu"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("want %q in %v", want, err)
		}
	}
}

// TestDeploymentRefusesNeverEchoesFreeText: the marker pasted into every free text of a
// Deployment is refused and never shown.
func TestDeploymentRefusesNeverEchoesFreeText(t *testing.T) {
	bad := marker + "\x00"
	rows := []struct {
		name string
		mut  func(*kubernetes.Deployment)
	}{
		{"env value", func(d *kubernetes.Deployment) {
			d.Template.Spec.Env = []workload.EnvVar{{Name: "A", Value: bad}}
		}},
		{"label value", func(d *kubernetes.Deployment) {
			d.Template.Spec.Labels = []workload.Label{{Key: "k", Value: bad}}
		}},
		{"image tag", func(d *kubernetes.Deployment) { d.Template.Spec.Image.Tag = bad }},
		{"selector value", func(d *kubernetes.Deployment) { d.Selector = map[string]string{"app": bad} }},
		{"node selector value", func(d *kubernetes.Deployment) {
			d.Template.Placement.NodeSelector = map[string]string{"zone": bad}
		}},
		{"init command", func(d *kubernetes.Deployment) {
			d.Template.Init = []kubernetes.Init{{Spec: initSpec(), Command: []string{bad}}}
		}},
		{"health token", func(d *kubernetes.Deployment) {
			d.Template.Spec.Health = &workload.Health{Test: []string{bad}, Interval: 1, Timeout: 1, Retries: 1}
		}},
		{"container extra key", func(d *kubernetes.Deployment) {
			d.Template.ContainerExtra = []kubernetes.Setting{{Key: "x" + marker + "-", Value: writer.Str("v")}}
		}},
		{"toleration value", func(d *kubernetes.Deployment) {
			d.Template.Placement.Tolerations = []kubernetes.Toleration{{Key: "k", Value: bad}}
		}},
		{"pull secret", func(d *kubernetes.Deployment) {
			d.Template.Placement.ImagePullSecrets = []string{marker + "_"}
		}},
		{"config secret", func(d *kubernetes.Deployment) {
			d.Template.Spec.Configs = []workload.Config{{Name: "c", Target: "/etc/c", Content: "x"}}
			d.Template.ConfigSecret, d.Template.ConfigVolume = marker+"_", "cfg"
		}},
	}
	for _, r := range rows {
		d := okDeployment()
		r.mut(&d)
		refuse(t, r.name, deployManifest(d))
	}
}

// initSpec is the Spec of an init container: no identity, an image with a tag, a read-only
// root.
func initSpec() workload.Spec { return podSpec(workload.Identity{}, "init", "solace/init", "1.0") }
