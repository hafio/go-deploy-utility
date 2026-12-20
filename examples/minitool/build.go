package main

import (
	"strconv"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/podman"
)

// tool is the name the ownership labels carry on every platform.
const tool = "minitool"

// The names the compose artifact reads from the environment of the compose child: the
// greeting, which is never in the file, and the digest label that makes compose recreate the
// container when the file or the greeting changes.
const (
	greetingVar = "MINITOOL_GREETING"
	digestVar   = "MINITOOL_DEPLOY_DIGEST"
	digestKey   = "minitool/deploy-sha256"
)

// owner is the identity every artifact carries. Each platform names its instance after the
// platform's own name key, so two instances of the tool never share an object.
func owner(instance, version string) workload.Identity {
	return workload.Identity{Tool: tool, Instance: instance, Version: version}
}

// greeting is the file the container reads, as the module's Config: its text is held in a
// secret on every platform and is never in a rendered compose file or quadlet unit.
func (e *Env) greeting(name string) workload.Config {
	return workload.Config{Name: name + "-greeting", Target: e.GreetingPath, EnvVar: greetingVar,
		Content: e.Greeting}
}

// composeArtifact is what docker needs: the compose file, the compose child's environment and
// the client configuration.
type composeArtifact struct {
	Client  containercli.Config
	Project string
	Service string
	File    []byte

	// Env is the environment of the compose child alone: the greeting and the digest.
	Env []string
}

// composeArtifact checks the env file for docker and renders the compose file.
func (e *Env) composeArtifact(version string) (composeArtifact, error) {
	if err := e.check(platformDocker); err != nil {
		return composeArtifact{}, err
	}
	set := e.dockerSet()
	spec, err := set.Spec()
	if err != nil {
		return composeArtifact{}, exitcode.AsUsage(err)
	}
	spec.Identity = owner(spec.Name, version)
	spec.Configs = []workload.Config{e.greeting(spec.Name)}
	spec.Digest = workload.DigestLabel{Key: digestKey, EnvVar: digestVar}
	file, err := compose.File{Project: e.Docker.ProjectName, Service: spec}.Render()
	if err != nil {
		return composeArtifact{}, exitcode.AsUsage(err)
	}
	env := []string{greetingVar + "=" + e.Greeting}
	_, digest := containercli.ComposeDigestEntry(file, env, digestVar)
	return composeArtifact{Client: set.Client(), Project: e.Docker.ProjectName, Service: spec.Name, File: file,
		Env: append(env, digest)}, nil
}

// unitArtifact is what podman needs: the quadlet unit, the podman secret and the clients'
// configuration.
type unitArtifact struct {
	Engine  containercli.Config
	Podman  podman.Config
	Rootful bool
	Name    string
	Unit    quadlet.File
	Owner   workload.Identity

	// Secret is the podman secret that holds the greeting, and Value its content.
	Secret string
	Value  []byte

	// Hosts is true when the unit writes AddHost=, which needs podman.Floor.
	Hosts bool
}

// unitArtifact checks the env file for podman and renders the quadlet unit.
func (e *Env) unitArtifact(version string) (unitArtifact, error) {
	if err := e.check(platformPodman); err != nil {
		return unitArtifact{}, err
	}
	set := e.podmanSet()
	spec, err := set.Spec()
	if err != nil {
		return unitArtifact{}, exitcode.AsUsage(err)
	}
	id := owner(spec.Name, version)
	spec.Identity = id
	cfg := e.greeting(spec.Name)
	spec.Configs = []workload.Config{cfg}
	unit, err := quadlet.Unit{Spec: spec, Description: tool + " " + spec.Name,
		Rootful: e.Podman.Rootful}.Render()
	if err != nil {
		return unitArtifact{}, exitcode.AsUsage(err)
	}
	engine := set.Client()
	engine.Rootless = !e.Podman.Rootful
	return unitArtifact{Engine: engine, Podman: podman.Config{CLI: e.Podman.CLI}, Rootful: e.Podman.Rootful,
		Name: spec.Name, Unit: unit, Owner: id, Secret: cfg.Name, Value: []byte(e.Greeting),
		Hosts: len(e.ExtraHosts) > 0}, nil
}

// kubeArtifact is what Kubernetes needs: the manifest, the stream it renders to and the
// client's configuration.
type kubeArtifact struct {
	Client    kube.Config
	Manifest  kubernetes.Manifest
	Stream    []byte
	Name      string
	Namespace string
}

// kubeArtifact checks the env file for Kubernetes and renders the manifest: the config
// Secret that holds the greeting, the Deployment that mounts it and, when the file lists a
// port, a Service. The Namespace is not written: the tool uses one that exists.
func (e *Env) kubeArtifact(version string) (kubeArtifact, error) {
	if err := e.check(platformKubernetes); err != nil {
		return kubeArtifact{}, err
	}
	set := e.kubeSet()
	spec, err := set.Spec()
	if err != nil {
		return kubeArtifact{}, exitcode.AsUsage(err)
	}
	pod, err := set.PodRunAs()
	if err != nil {
		return kubeArtifact{}, exitcode.AsUsage(err)
	}
	ports, err := set.ServicePorts()
	if err != nil {
		return kubeArtifact{}, exitcode.AsUsage(err)
	}
	k := e.Kubernetes
	id := owner(k.Name, version)
	spec.Identity = id
	spec.Configs = []workload.Config{e.greeting(k.Name)}
	for _, p := range ports {
		n := strconv.Itoa(p.TargetPort)
		spec.Ports = append(spec.Ports, workload.Port{Host: n, Container: n, Name: p.Name})
	}
	at := func(name string) kubernetes.Meta { return kubernetes.Meta{Name: name, Namespace: k.Namespace} }
	selector := map[string]string{"app": k.Name}
	configName := k.Name + "-config"
	place := kubernetes.Placement{RunAs: pod}
	if s := k.Secrets.ImagePull.Existing; s != "" {
		place.ImagePullSecrets = []string{s}
	}
	docs := []kubernetes.Doc{
		kubernetes.ConfigSecret{Meta: at(configName), Configs: spec.Configs},
		kubernetes.Deployment{Meta: at(k.Name), Replicas: 1, Selector: selector, Template: kubernetes.Template{
			Spec: spec, ConfigSecret: configName, ConfigVolume: "greeting", Placement: place}},
	}
	if len(ports) > 0 {
		docs = append(docs, kubernetes.Service{Meta: at(k.Name), Type: k.Service.Type, Selector: selector,
			Ports: ports})
	}
	m := kubernetes.Manifest{Owner: id, Docs: docs}
	stream, err := m.Render()
	if err != nil {
		return kubeArtifact{}, exitcode.AsUsage(err)
	}
	return kubeArtifact{Client: set.Client(), Manifest: m, Stream: stream, Name: k.Name,
		Namespace: k.Namespace}, nil
}
