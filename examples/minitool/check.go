package main

import (
	"errors"
	"fmt"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/envblock"
	"github.com/hafio/go-deploy-utility/exitcode"
)

// The three platforms, as the --platform flag and the messages spell them.
const (
	platformDocker     = "docker"
	platformPodman     = "podman"
	platformKubernetes = "kubernetes"
)

// platforms lists the platforms in the order the usage text names them.
func platforms() []string { return []string{platformDocker, platformPodman, platformKubernetes} }

// The shared blocks of each platform, as the module's sets that check them. A set holds the
// blocks of one platform and the top-level image, timezone and extra hosts; the module checks
// it and maps it to a workload.Spec.

func (e *Env) dockerSet() envblock.DockerEnv {
	return envblock.DockerEnv{Image: e.Image, Timezone: e.Timezone, ExtraHosts: e.ExtraHosts,
		Docker: e.Docker.Docker, Network: e.Docker.Network, Resources: e.Docker.Resources}
}

func (e *Env) podmanSet() envblock.PodmanEnv {
	return envblock.PodmanEnv{Image: e.Image, Timezone: e.Timezone, ExtraHosts: e.ExtraHosts,
		Podman: e.Podman.Podman, Network: e.Podman.Network, Resources: e.Podman.Resources}
}

func (e *Env) kubeSet() envblock.KubernetesEnv {
	k := e.Kubernetes
	return envblock.KubernetesEnv{Image: e.Image, Timezone: e.Timezone, ExtraHosts: e.ExtraHosts,
		Kubernetes: k.Kubernetes, Resources: k.Resources, Secrets: k.Secrets,
		SecurityContext: k.SecurityContext, ContainerSecurity: k.ContainerSecurity.ContainerSecurity,
		Placement: k.Placement, Service: k.Service,
		ReadOnlyRootFilesystem: k.ContainerSecurity.ReadOnlyRootFilesystem}
}

// problem is one finding of the tool's own, in the form the module's are: the key, then why
// and what to write instead.
func problem(key, format string, args ...any) envblock.Problem {
	return envblock.Problem{Key: key, Err: &workload.FieldError{Field: key, Rule: fmt.Sprintf(format, args...)}}
}

// problems returns every reason the env file cannot be applied on platform, in this order:
// the module's check of the shared keys, then the tool's own rules. It checks only the
// platform asked for, so a file that is wrong for podman still deploys to docker.
func (e *Env) problems(platform string) []envblock.Problem {
	var ps []envblock.Problem
	switch platform {
	case platformDocker:
		ps = e.dockerSet().Check()
	case platformPodman:
		ps = e.podmanSet().Check()
	case platformKubernetes:
		set := e.kubeSet()
		ps = set.Check()
		// A standard Kubernetes field the tool applies on docker and podman, and cannot
		// apply here: refused at load, never dropped in silence.
		ps = append(ps, set.Unwritten()...)
		ps = append(ps, e.kubeRefusals()...)
	}
	return append(ps, e.ownRules()...)
}

// ownRules are the tool's rules for every platform: the two keys it adds, and the registry
// login it does not do.
func (e *Env) ownRules() []envblock.Problem {
	var ps []envblock.Problem
	switch {
	case e.Greeting == "":
		ps = append(ps, problem("greeting", "is empty: write the text the container reads from %s", e.GreetingPath))
	default:
		if f := workload.CheckInlineText(e.Greeting); f != nil {
			ps = append(ps, envblock.Problem{Key: "greeting", Err: f.At("greeting")})
		}
	}
	if f := workload.CheckContainerPath("greetingPath", e.GreetingPath); f != nil {
		ps = append(ps, envblock.Problem{Key: "greetingPath", Err: f})
	}
	if i := e.Image; i.User != "" || i.UserEnv != "" || i.Pass != "" || i.PassEnv != "" {
		ps = append(ps, problem("image.user", "is set, with image.userEnv, image.pass or image.passEnv: minitool "+
			"does not log in to a registry; remove the four keys and pull a public image, or log in with the "+
			"engine before the deploy"))
	}
	return ps
}

// kubeRefusals are the Kubernetes keys the shared tree makes every tool accept and this tool
// has nothing to apply them to.
func (e *Env) kubeRefusals() []envblock.Problem {
	var ps []envblock.Problem
	k := e.Kubernetes
	if k.Secrets.Credentials.Existing != "" {
		ps = append(ps, problem("kubernetes.secrets.credentials.existing", "names a Secret, and minitool mounts "+
			"no credentials: remove the key"))
	}
	if s := k.Placement.Spread; s != "" && s != "none" {
		ps = append(ps, problem("kubernetes.placement.spread", "asks for a spread, and minitool writes one "+
			"replica with no affinity: write none, or remove the key"))
	}
	return ps
}

// check returns nil when the env file can be applied on platform, and otherwise one usage
// error that lists every problem, each starting with its key: the file is what the operator
// gave the tool, so it ends the command with exit 2.
func (e *Env) check(platform string) error {
	ps := e.problems(platform)
	if len(ps) == 0 {
		return nil
	}
	errs := make([]error, len(ps))
	for i, p := range ps {
		errs[i] = p
	}
	return exitcode.AsUsage(fmt.Errorf("%s: the env file cannot be applied:\n%w", platform, errors.Join(errs...)))
}
