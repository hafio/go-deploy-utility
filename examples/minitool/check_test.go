package main

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
)

func TestCheckAcceptsTheSampleOnEveryPlatform(t *testing.T) {
	e := sample(t)
	for _, p := range platforms() {
		if err := e.check(p); err != nil {
			t.Errorf("%s: the sample is refused: %v", p, err)
		}
	}
}

func TestCheckRefuses(t *testing.T) {
	cases := []struct {
		name     string
		platform string
		mutate   func(*Env)
		key      string
	}{
		{"greeting empty", platformDocker, func(e *Env) { e.Greeting = "" }, "greeting"},
		{"greeting with a control character", platformPodman, func(e *Env) { e.Greeting = "a\x07b" }, "greeting"},
		{"greetingPath relative", platformKubernetes, func(e *Env) { e.GreetingPath = "config/greeting.txt" }, "greetingPath"},
		{"registry login", platformDocker, func(e *Env) { e.Image.User = "svc" }, "image.user"},
		{"registry login from the environment", platformPodman, func(e *Env) { e.Image.PassEnv = "REG_PASS" }, "image.user"},
		{"docker name", platformDocker, func(e *Env) { e.Docker.Name = "Not A Name" }, "docker.name"},
		{"docker project", platformDocker, func(e *Env) { e.Docker.ProjectName = "Bad" }, "docker.projectName"},
		{"podman port", platformPodman, func(e *Env) { e.Podman.Network.Ports = []string{"x"} }, "podman.network.ports[0]"},
		{"kubernetes namespace", platformKubernetes, func(e *Env) { e.Kubernetes.Namespace = "Apps" }, "kubernetes.namespace"},
		{"kubernetes credentials", platformKubernetes, func(e *Env) { e.Kubernetes.Secrets.Credentials.Existing = "creds" },
			"kubernetes.secrets.credentials.existing"},
		{"kubernetes spread", platformKubernetes, func(e *Env) { e.Kubernetes.Placement.Spread = "required" },
			"kubernetes.placement.spread"},
		{"host-gateway on kubernetes", platformKubernetes, func(e *Env) { e.ExtraHosts[0].IP = "host-gateway" },
			"extraHosts[0].ip"},
		{"read-only root unset on docker", platformDocker, func(e *Env) { e.Docker.ReadOnlyRoot = nil }, "docker.readOnlyRoot"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := sampleWith(t, c.mutate).check(c.platform)
			if err == nil {
				t.Fatalf("%s: the env file was accepted", c.platform)
			}
			if !exitcode.IsUsage(err) {
				t.Errorf("err = %v, want a usage error", err)
			}
			if !strings.HasPrefix(err.Error(), c.platform+": the env file cannot be applied:") {
				t.Errorf("err = %q, want it to start with the platform and the verdict", err)
			}
			if !strings.Contains(err.Error(), c.key) {
				t.Errorf("err = %q, want it to name the key %s", err, c.key)
			}
		})
	}
}

func TestCheckHostGatewayIsAppliedElsewhere(t *testing.T) {
	e := sampleWith(t, func(e *Env) { e.ExtraHosts[0].IP = "host-gateway" })
	for _, p := range []string{platformDocker, platformPodman} {
		if err := e.check(p); err != nil {
			t.Errorf("%s: host-gateway is refused although the engine applies it: %v", p, err)
		}
	}
	if err := e.check(platformKubernetes); err == nil {
		t.Error("kubernetes: host-gateway is accepted although a pod's hostAliases cannot take it")
	}
}

func TestCheckReportsEveryProblemAtOnce(t *testing.T) {
	e := sampleWith(t, func(e *Env) {
		e.Greeting = ""
		e.Docker.Name = "Bad Name"
		e.Image.Pass = "x"
	})
	err := e.check(platformDocker)
	for _, key := range []string{"greeting", "docker.name", "image.user"} {
		if err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("err = %v, want every problem listed, including %s", err, key)
		}
	}
}

func TestCheckLooksAtOnePlatform(t *testing.T) {
	e := sampleWith(t, func(e *Env) { e.Podman.Name = "Broken"; e.Kubernetes.Namespace = "Broken" })
	if err := e.check(platformDocker); err != nil {
		t.Errorf("docker is refused for a key of another platform: %v", err)
	}
	if err := e.check("nowhere"); err != nil {
		t.Errorf("an unknown platform = %v, want only the tool's own rules to run", err)
	}
}

func TestProblemNamesItsKey(t *testing.T) {
	p := problem("greeting", "is empty: write %s", "text")
	if p.Key != "greeting" || p.Error() != "greeting: is empty: write text" {
		t.Errorf("problem = %q (key %q)", p.Error(), p.Key)
	}
}
