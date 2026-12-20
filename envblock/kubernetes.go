package envblock

import (
	"strconv"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/kube"
)

// The keys of the problems a Kubernetes mapping reports under.
const (
	keyContextFile = "kubernetes.contextFile"
	keyPodIDs      = "kubernetes.securityContext."
	keyContainer   = "kubernetes.containerSecurity."
	keyServicePort = "kubernetes.service.ports"
)

// KubernetesEnv is the shared blocks of the kubernetes platform, handed in by a tool. The three
// optional single keys are nil where the tool has no such key; a key the tool has is passed as a
// pointer to its value, and an empty CPU counts as not stated. ExtraHosts is empty where the tool
// has no such key.
type KubernetesEnv struct {
	Image             Image
	Timezone          string
	ExtraHosts        []ExtraHost
	Kubernetes        Kubernetes
	Resources         KubeResources
	Secrets           Secrets
	SecurityContext   SecurityContext
	ContainerSecurity ContainerSecurity
	Placement         Placement
	Service           Service

	// Replicas is kubernetes.replicas, 1 or more when stated.
	Replicas *int

	// CPU is kubernetes.resources.cpu, a Kubernetes CPU quantity when stated.
	CPU *string

	// ReadOnlyRootFilesystem is kubernetes.containerSecurity.readOnlyRootFilesystem. Nil is
	// not a problem: Spec then leaves the root file system unset.
	ReadOnlyRootFilesystem *bool
}

// kubeBuilt is the one reading of a KubernetesEnv: every mapping and the problems found.
type kubeBuilt struct {
	spec      workload.Spec
	pod       workload.RunAs
	container workload.RunAs
	ports     []kubernetes.ServicePort
	problems  []Problem
}

// Check returns every problem of the kubernetes keys, in the order of Tree. The client keys are
// held to kube.Config.Check and only the first refusal of the three is reported. The name and
// the namespace are required DNS labels. The four ids are each empty, the word default or a
// plain id, and an identity pair is stated whole or not at all. A tool fills its defaults
// before it calls Check and runs its own rules after.
func (e KubernetesEnv) Check() []Problem { return e.build().problems }

// Spec returns the workload.Spec of the kubernetes keys: Name, Image, PullPolicy, RunAs (the
// container pair), Timezone, ExtraHosts, Memory, CPU (when stated) and, when
// ReadOnlyRootFilesystem is not nil, Root. An ExtraHosts entry whose ip is workload.HostGateway
// has no Kubernetes form: Check does not report it and Spec leaves it out, and Unwritten returns
// what Spec leaves out. Everything else is the tool's. A set with any problem has no Spec: the
// error is the first problem of Check.
func (e KubernetesEnv) Spec() (workload.Spec, error) {
	b := e.build()
	return specOrError(b.spec, b.problems)
}

// Unwritten returns what Spec leaves out: one problem for each ExtraHosts entry whose ip is
// workload.HostGateway, at the key of its ip (extraHosts[1].ip), in list order, or nil when there
// is none. A tool's validate reports these problems as errors; a command that calls only Check
// goes on without a word, and the entries are left out of what it writes (owner's ruling
// 2026-12-12). It reads ExtraHosts only, so it holds the entries to nothing else.
func (e KubernetesEnv) Unwritten() []Problem {
	var p probs
	for i, h := range e.ExtraHosts {
		if h.IP == workload.HostGateway {
			p.value(index(keyExtraHosts, i)+".ip", workload.HostGateway,
				"has no form on Kubernetes, since a pod's hostAliases takes an IP address only; write the host's address")
		}
	}
	return p.list
}

// Client returns the kube.Config the three client keys write, as written: a tool expands a
// leading ~ in contextFile first, since kube.Config refuses one.
func (e KubernetesEnv) Client() kube.Config {
	k := e.Kubernetes
	return kube.Config{CLI: k.CLI, ContextFile: k.ContextFile, Context: k.Context}
}

// PodRunAs returns the pod's pair, runAsUser and fsGroup, as a workload.RunAs with the group
// holding the fsGroup, or the zero RunAs when neither is stated. The error is the first problem
// of the securityContext keys.
func (e KubernetesEnv) PodRunAs() (workload.RunAs, error) {
	b := e.build()
	return b.pod, firstUnder(b.problems, keyPodIDs)
}

// ContainerRunAs returns the container's pair, runAsUser and runAsGroup, or the zero RunAs when
// neither is stated. The error is the first problem of the containerSecurity keys.
func (e KubernetesEnv) ContainerRunAs() (workload.RunAs, error) {
	b := e.build()
	return b.container, firstUnder(b.problems, keyContainer)
}

// ServicePorts returns one kubernetes.ServicePort per entry of service.ports, with a
// targetPort of 0 filled in with the port. The error is the first problem of the entries.
func (e KubernetesEnv) ServicePorts() ([]kubernetes.ServicePort, error) {
	b := e.build()
	return b.ports, firstUnder(b.problems, keyServicePort)
}

// build reads the kubernetes keys once.
func (e KubernetesEnv) build() kubeBuilt {
	var ps probs
	k := e.Kubernetes
	image, ips := e.Image.build("image")
	ps.list = append(ps.list, ips...)
	ps.when("timezone", e.Timezone, workload.ValidTimezone)
	hosts := ps.extraHosts(workload.SinkKubernetes, e.ExtraHosts)

	ps.kubeClient(k)
	ps.label("kubernetes.name", k.Name)
	ps.label("kubernetes.namespace", k.Namespace)
	ps.add("kubernetes.imagePullPolicy", workload.ValidPullPolicy(workload.SinkKubernetes, k.ImagePullPolicy))
	if r := e.Replicas; r != nil && *r < 1 {
		ps.value("kubernetes.replicas", strconv.Itoa(*r), "must be 1 or more: write the number of pods to run, "+
			"for example 2")
	}
	ps.when("kubernetes.resources.memory", e.Resources.Memory, func(s string) *workload.FieldError {
		return workload.ValidMemory(workload.SinkKubernetes, s)
	})
	cpu := ""
	if e.CPU != nil {
		cpu = *e.CPU
		ps.when("kubernetes.resources.cpu", cpu, workload.ValidKubeCPU)
	}
	secretName := func(s string) *workload.FieldError { return workload.CheckSecretName(workload.SinkKubernetes, s) }
	ps.when("kubernetes.secrets.credentials.existing", e.Secrets.Credentials.Existing, secretName)
	ps.when("kubernetes.secrets.imagePull.existing", e.Secrets.ImagePull.Existing, secretName)
	if i := e.Image; e.Secrets.ImagePull.Existing != "" && (i.User != "" || i.Pass != "" || i.UserEnv != "" || i.PassEnv != "") {
		ps.rule("kubernetes.secrets.imagePull.existing", "names a Secret while image.user, image.userEnv, "+
			"image.pass or image.passEnv also give a registry account: keep one -- remove the account to use the "+
			"named Secret, or remove the name to have the tool build the Secret from the account")
	}

	sc, cs := e.SecurityContext, e.ContainerSecurity
	pod := ps.idPair("kubernetes.securityContext.runAsUser", sc.RunAsUser, "kubernetes.securityContext.fsGroup",
		sc.FSGroup)
	container := ps.idPair("kubernetes.containerSecurity.runAsUser", cs.RunAsUser,
		"kubernetes.containerSecurity.runAsGroup", cs.RunAsGroup)

	switch e.Placement.Spread {
	case "", "none", "preferred", "required":
	default:
		ps.rule("kubernetes.placement.spread", "is not one of none, preferred or required (the value is not "+
			"shown): write one of them, or leave it empty for none")
	}
	ps.when("kubernetes.service.type", e.Service.Type, workload.ValidServiceType)
	ports := ps.servicePorts(keyServicePort, e.Service.Ports)

	spec := workload.Spec{
		Name: k.Name, Image: image, PullPolicy: k.ImagePullPolicy, RunAs: container, Timezone: e.Timezone,
		Memory: e.Resources.Memory, CPU: cpu, ExtraHosts: hosts,
	}
	if e.ReadOnlyRootFilesystem != nil {
		spec.Root = rootFS(*e.ReadOnlyRootFilesystem)
	}
	return kubeBuilt{spec: spec, pod: pod, container: container, ports: ports, problems: ps.list}
}

// kubeKey maps the field a clientcore.ConfigError of kube.Config.Check names to its key.
func kubeKey(field string) string {
	switch field {
	case "CLI":
		return "kubernetes.cli"
	case "ContextFile":
		return keyContextFile
	}
	return "kubernetes.context"
}

// kubeClient records the first refusal of the three client keys, in the order of Tree. The
// context file is held to charset.CheckHostPath here, since kube.Config.Check reports that
// refusal as a plain error that names a field of the Config.
func (p *probs) kubeClient(k Kubernetes) {
	if err := (kube.Config{CLI: k.CLI}).Check(); err != nil {
		p.config(kubeKey, err)
		return
	}
	if err := charset.CheckHostPath(keyContextFile, k.ContextFile); err != nil {
		p.err(keyContextFile, err)
		return
	}
	if err := (kube.Config{ContextFile: k.ContextFile}).Check(); err != nil {
		p.config(kubeKey, err)
		return
	}
	if err := (kube.Config{Context: k.Context}).Check(); err != nil {
		p.config(kubeKey, err)
	}
}

// label records a required key that must be a DNS label.
func (p *probs) label(key, v string) {
	if p.required(key, v) && !workload.ValidDNSLabel(v) {
		p.rule(key, "must be a DNS label: 1 to 63 lower-case letters, digits and '-', starting and ending "+
			"with a letter or digit (the value is not shown)")
	}
}

// idStated reports whether an id key states an id: the empty string and the word default do not.
func idStated(s string) bool { return s != "" && s != "default" }

// idPair holds two id keys to the rule that each stated one is a plain id and that both are
// stated or neither, and returns them as a RunAs: the first as the uid, the second as the gid.
// It returns the zero RunAs when neither is stated or any problem was found.
func (p *probs) idPair(k1, s1, k2, s2 string) workload.RunAs {
	keys := [2]string{k1, k2}
	vals := [2]string{s1, s2}
	stated := [2]bool{idStated(s1), idStated(s2)}
	before := len(p.list)
	var ids [2]uint32
	for i := range keys {
		switch {
		case stated[i]:
			id, f := workload.ParseID(vals[i])
			p.add(keys[i], f)
			ids[i] = id
		case stated[1-i]:
			p.rule(keys[i], "is not stated while %s is: state both or neither (the word default on both "+
				"writes none)", keys[1-i])
		}
	}
	if len(p.list) != before || !stated[0] {
		return workload.RunAs{}
	}
	ra, f := workload.RunAsIDs(ids[0], ids[1])
	p.add(k1, f)
	return ra
}

// servicePorts holds the entries of a Service to their rules and returns them as the renderer's
// ports, with a targetPort of 0 filled in with the port: a port from 1 to 65535, a targetPort of
// 0 or from 1 to 65535, a protocol that is empty, TCP or UDP, and a name that is a DNS label,
// required when there are several entries and never repeated, and no two entries with the same port
// and protocol (an empty protocol is TCP).
func (p *probs) servicePorts(key string, in []ServicePort) []kubernetes.ServicePort {
	var out []kubernetes.ServicePort
	seen := map[string]bool{}
	pairs := map[string]int{}
	for i, sp := range in {
		at := index(key, i)
		switch {
		case sp.Name == "":
			if len(in) > 1 {
				p.rule(at+".name", "is empty: name every port when a Service has several, with a DNS label "+
					"such as http")
			}
		case !workload.ValidDNSLabel(sp.Name):
			p.rule(at+".name", "must be a DNS label: 1 to 63 lower-case letters, digits and '-', starting and "+
				"ending with a letter or digit (the value is not shown)")
		case seen[sp.Name]:
			p.rule(at+".name", "is repeated: give each port of a Service its own name (the value is not shown)")
		}
		seen[sp.Name] = true
		if sp.Port < 1 || sp.Port > 65535 {
			p.value(at+".port", strconv.Itoa(sp.Port), "is outside 1 to 65535")
		} else {
			pair := strconv.Itoa(sp.Port) + "/" + sp.Protocol
			if sp.Protocol == "" {
				pair = strconv.Itoa(sp.Port) + "/TCP"
			}
			if j, ok := pairs[pair]; ok {
				p.rule(at+".port", "repeats the port and protocol of %s: a Service cannot have two ports with "+
					"the same number and protocol (an empty protocol is TCP); change the port or the protocol",
					index(key, j))
			} else {
				pairs[pair] = i
			}
		}
		if sp.TargetPort < 0 || sp.TargetPort > 65535 {
			p.value(at+".targetPort", strconv.Itoa(sp.TargetPort), "is outside 0 to 65535: write 0, or leave "+
				"it out, to target the port")
		}
		switch sp.Protocol {
		case "", "TCP", "UDP":
		default:
			p.rule(at+".protocol", "must be empty, TCP or UDP (the value is not shown)")
		}
		target := sp.TargetPort
		if target == 0 {
			target = sp.Port
		}
		out = append(out, kubernetes.ServicePort{Name: sp.Name, Port: sp.Port, TargetPort: target,
			Protocol: sp.Protocol})
	}
	return out
}
