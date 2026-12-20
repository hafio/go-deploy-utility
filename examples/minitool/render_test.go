package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/artifacttest"
	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/goldentest"
	"github.com/hafio/go-deploy-utility/podman"
)

// updateGolden is the update switch of the golden tests: set MINITOOL_UPDATE_GOLDEN=1 to
// rewrite testdata/golden from what the renderers write, then read the diff. It is the
// tool's own, and goldentest.File takes it as a parameter.
func updateGolden() bool { return os.Getenv("MINITOOL_UPDATE_GOLDEN") == "1" }

// goldenName is the file of platform's artifact under testdata/golden.
var goldenName = map[string]string{
	platformDocker:     "docker-compose.yml",
	platformPodman:     "hello.container",
	platformKubernetes: "kubernetes.yaml",
}

func TestRenderMatchesGolden(t *testing.T) {
	e := sample(t)
	for _, p := range platforms() {
		t.Run(p, func(t *testing.T) {
			got, err := e.render(p, testVersion)
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			if err := goldentest.File(filepath.Join("testdata", "golden", goldenName[p]), got, updateGolden()); err != nil {
				t.Errorf("%v\nrewrite the golden files with MINITOOL_UPDATE_GOLDEN=1 once the change is meant", err)
			}
			if err := goldentest.CheckASCII(got); err != nil {
				t.Errorf("the %s artifact is not plain ASCII: %v", p, err)
			}
		})
	}
}

// variants are env files that change what each renderer writes, so a posture token that a
// conditional writes is caught in the shape that writes it.
func variants(t *testing.T) map[string]*Env {
	return map[string]*Env{
		"sample": sample(t),
		"writable root": sampleWith(t, func(e *Env) {
			no := false
			e.Docker.ReadOnlyRoot, e.Podman.ReadOnlyRoot = &no, &no
			e.Kubernetes.ContainerSecurity.ReadOnlyRootFilesystem = &no
		}),
		"host network, no ports": sampleWith(t, func(e *Env) {
			e.Docker.Network.Mode, e.Podman.Network.Mode = "host", "host"
			e.Docker.Network.Ports, e.Podman.Network.Ports = nil, nil
			e.Kubernetes.Service.Ports = nil
		}),
		"no extra hosts, no limits": sampleWith(t, func(e *Env) {
			e.ExtraHosts = nil
			e.Docker.Resources.Memory, e.Podman.Resources.Memory = "", ""
			e.Kubernetes.Resources.Memory = ""
		}),
		"rootful podman": sampleWith(t, func(e *Env) { e.Podman.Rootful = true }),
	}
}

func TestArtifactsKeepThePosture(t *testing.T) {
	id := owner("hello", testVersion)
	for name, e := range variants(t) {
		t.Run(name, func(t *testing.T) {
			compose, err := e.composeArtifact(testVersion)
			if err != nil {
				t.Fatalf("composeArtifact: %v", err)
			}
			unit, err := e.unitArtifact(testVersion)
			if err != nil {
				t.Fatalf("unitArtifact: %v", err)
			}
			kube, err := e.kubeArtifact(testVersion)
			if err != nil {
				t.Fatalf("kubeArtifact: %v", err)
			}
			file, content, stream := string(compose.File), string(unit.Unit.Content), string(kube.Stream)

			artifacttest.AssertComposePosture(t, "compose file", file)
			artifacttest.AssertAbsent(t, "compose file", file, artifacttest.Widening())
			artifacttest.AssertSecretTargets(t, "compose file", file)
			artifacttest.AssertComposeOwnership(t, "compose file", file, id)

			artifacttest.AssertQuadletPosture(t, "quadlet unit", content)
			artifacttest.AssertAbsent(t, "quadlet unit", content, artifacttest.Widening())
			artifacttest.AssertQuadletKeys(t, "quadlet unit", content, podman.Floor)
			artifacttest.AssertSecretTargets(t, "quadlet unit", content)
			artifacttest.AssertQuadletOwnership(t, "quadlet unit", content, id)

			artifacttest.AssertAbsent(t, "kubernetes stream", stream, artifacttest.KubernetesWidening())
			artifacttest.AssertKubernetesPosture(t, "kubernetes stream", stream)
			artifacttest.AssertKubernetesOwnership(t, "kubernetes stream", stream, id)
		})
	}
}

func TestArtifactsStateTheNetwork(t *testing.T) {
	e := sample(t)
	compose, err := e.composeArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := e.unitArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	artifacttest.AssertNetwork(t, "compose file", string(compose.File), "bridge")
	artifacttest.AssertNetwork(t, "quadlet unit", string(unit.Unit.Content), "bridge")
}

func TestOnlyKubernetesCarriesTheGreeting(t *testing.T) {
	e := sample(t)
	compose, _ := e.composeArtifact(testVersion)
	unit, _ := e.unitArtifact(testVersion)
	kube, _ := e.kubeArtifact(testVersion)
	if strings.Contains(string(compose.File), e.Greeting) {
		t.Error("the compose file holds the greeting: it belongs in the environment of the compose child")
	}
	if strings.Contains(string(unit.Unit.Content), e.Greeting) {
		t.Error("the quadlet unit holds the greeting: it belongs in the podman secret")
	}
	if strings.Contains(string(kube.Stream), e.Greeting) {
		t.Error("the Kubernetes stream holds the greeting as plain text: a Secret holds it as base64")
	}
	if !strings.Contains(string(kube.Stream), "aGVsbG8gZnJvbSBtaW5pdG9vbA==") {
		t.Error("the Kubernetes stream does not hold the greeting as the base64 of its text")
	}
}

func TestComposeArtifactEnvironment(t *testing.T) {
	e := sample(t)
	a, err := e.composeArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Env) != 2 || a.Env[0] != greetingVar+"=hello from minitool" || !strings.HasPrefix(a.Env[1], digestVar+"=") {
		t.Fatalf("env = %v, want the greeting and then the digest", a.Env)
	}
	if want := containercli.ComposeDigest(a.File, a.Env[:1]); a.Env[1] != digestVar+"="+want {
		t.Errorf("digest entry = %q, want the digest of the file and the greeting", a.Env[1])
	}
	other := sampleWith(t, func(e *Env) { e.Greeting = "another greeting" })
	b, _ := other.composeArtifact(testVersion)
	if a.Env[1] == b.Env[1] {
		t.Error("the digest is the same for another greeting: compose would not recreate the container")
	}
	if a.Service != "hello" || a.Project != "hello" || a.Client.Engine != containercli.Docker {
		t.Errorf("artifact = %q, %q, %q", a.Service, a.Project, a.Client.Engine)
	}
}

func TestUnitArtifact(t *testing.T) {
	a, err := sample(t).unitArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if a.Unit.Name != "hello.container" || a.Unit.Service != "hello.service" || a.Secret != "hello-greeting" ||
		string(a.Value) != "hello from minitool" || !a.Hosts || a.Rootful || !a.Engine.Rootless {
		t.Errorf("artifact = %+v", a)
	}
	if rootful, _ := sampleWith(t, func(e *Env) { e.Podman.Rootful = true }).unitArtifact(testVersion); rootful.Engine.Rootless {
		t.Error("rootful podman is read as rootless")
	}
	if none, _ := sampleWith(t, func(e *Env) { e.ExtraHosts = nil }).unitArtifact(testVersion); none.Hosts {
		t.Error("a file with no extra host asks for the podman floor")
	}
}

func TestKubeArtifactDocuments(t *testing.T) {
	a, err := sample(t).kubeArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Manifest.Docs) != 3 || a.Name != "hello" || a.Namespace != "apps" {
		t.Errorf("artifact = %d docs, %q in %q; want the config Secret, the Deployment and the Service",
			len(a.Manifest.Docs), a.Name, a.Namespace)
	}
	noPorts, err := sampleWith(t, func(e *Env) { e.Kubernetes.Service.Ports = nil }).kubeArtifact(testVersion)
	if err != nil || len(noPorts.Manifest.Docs) != 2 {
		t.Errorf("without a port: %d docs, %v; want no Service", len(noPorts.Manifest.Docs), err)
	}
	pull, err := sampleWith(t, func(e *Env) { e.Kubernetes.Secrets.ImagePull.Existing = "regcred" }).kubeArtifact(testVersion)
	if err != nil || !strings.Contains(string(pull.Stream), "regcred") {
		t.Errorf("an existing pull Secret is not named in the Deployment: %v", err)
	}
}

func TestRenderRefusesWhatTheRendererRefuses(t *testing.T) {
	// A target the module's checks of the env keys accept and a quadlet line cannot carry.
	comma := sampleWith(t, func(e *Env) { e.GreetingPath = "/config/a,b" })
	if _, err := comma.unitArtifact(testVersion); !exitcode.IsUsage(err) {
		t.Errorf("podman: err = %v, want a usage error for a target the unit cannot carry", err)
	}
	// A version that is not a label value, which only Kubernetes writes.
	if _, err := sample(t).kubeArtifact("not a label!"); !exitcode.IsUsage(err) {
		t.Errorf("kubernetes: err = %v, want a usage error for a version that is not a label value", err)
	}
}

func TestEveryArtifactRefusesABrokenFile(t *testing.T) {
	broken := sampleWith(t, func(e *Env) { e.Greeting = "" })
	if _, err := broken.composeArtifact(testVersion); !exitcode.IsUsage(err) {
		t.Errorf("compose: err = %v", err)
	}
	if _, err := broken.unitArtifact(testVersion); !exitcode.IsUsage(err) {
		t.Errorf("unit: err = %v", err)
	}
	if _, err := broken.kubeArtifact(testVersion); !exitcode.IsUsage(err) {
		t.Errorf("kubernetes: err = %v", err)
	}
}
