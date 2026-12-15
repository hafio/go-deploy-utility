package envblock

// ImageRef is the three keys that name an image: the registry, the repository and the tag.
// A tag that starts with sha256: is read as a digest.
type ImageRef struct {
	// Registry is host[:port], or empty for Docker Hub.
	Registry string `yaml:"registry"`

	// Name is the repository path, without a registry host.
	Name string `yaml:"name"`

	// Tag is the image tag, or a sha256: digest.
	Tag string `yaml:"tag"`
}

// Image is the `image` node: the reference and the registry credentials. A credential is
// given as a literal or as the name of an environment variable, never both.
type Image struct {
	ImageRef `yaml:",inline"`

	// User is the registry user, as a literal.
	User string `yaml:"user"`

	// UserEnv names the environment variable that holds the registry user.
	UserEnv string `yaml:"userEnv"`

	// Pass is the registry password, as a literal.
	Pass string `yaml:"pass"`

	// PassEnv names the environment variable that holds the registry password.
	PassEnv string `yaml:"passEnv"`
}

// Docker holds the keys of the docker node that are not a node of their own. ReadOnlyRoot is a
// pointer so that a tool can tell a stated false from a forgotten key.
type Docker struct {
	// CLI is the engine program: empty for docker, or one program, a bare name or an
	// absolute path (containercli.Config.Check).
	CLI string `yaml:"cli"`

	// Compose is how compose runs: empty, plugin or standalone.
	Compose string `yaml:"compose"`

	// Context is the docker context every command runs against.
	Context string `yaml:"context"`

	// ProjectName is the compose project name.
	ProjectName string `yaml:"projectName"`

	// Name is the container name.
	Name string `yaml:"name"`

	// Restart is the compose restart word.
	Restart string `yaml:"restart"`

	// ImagePullPolicy is the compose pull policy.
	ImagePullPolicy string `yaml:"imagePullPolicy"`

	// RunAs is uid:gid, or the word default for the image's own user.
	RunAs string `yaml:"runAs"`

	// ReadOnlyRoot says the root file system is read-only. A nil value is refused.
	ReadOnlyRoot *bool `yaml:"readOnlyRoot"`
}

// Podman holds the keys of the podman node that are not a node of their own.
type Podman struct {
	// CLI is the podman program: empty for podman, or one program, a bare name or an
	// absolute path (containercli.Config.Check).
	CLI string `yaml:"cli"`

	// Rootful says the unit runs under the system manager, as root.
	Rootful bool `yaml:"rootful"`

	// Name is the container name.
	Name string `yaml:"name"`

	// Restart is the quadlet restart word.
	Restart string `yaml:"restart"`

	// ImagePullPolicy is the quadlet pull policy.
	ImagePullPolicy string `yaml:"imagePullPolicy"`

	// RunAs is uid:gid, or the word default for the image's own user.
	RunAs string `yaml:"runAs"`

	// ReadOnlyRoot says the root file system is read-only. A nil value is refused.
	ReadOnlyRoot *bool `yaml:"readOnlyRoot"`
}

// Network is the network node of docker and podman.
type Network struct {
	// Mode is the network word of the sink; empty means the sink's own default.
	Mode string `yaml:"mode"`

	// Ports are published ports, [ip:]host:container[/tcp|/udp], one string each. Check
	// refuses any under Mode host or none, which publish no port.
	Ports []string `yaml:"ports"`
}

// Resources is the resources node of docker and podman.
type Resources struct {
	// Memory is the memory limit, such as 512m.
	Memory string `yaml:"memory"`

	// CPUSet is the CPU list, such as 0-3,5.
	CPUSet string `yaml:"cpuset"`
}

// ExtraHost is one entry of the optional top-level extraHosts list: an address and the host
// names that resolve to it. A tool takes the key as a list of this block, whole.
type ExtraHost struct {
	// IP is an IPv4 or IPv6 literal with no zone, an IPv6 one without brackets, or the word
	// host-gateway on docker and podman.
	IP string `yaml:"ip"`

	// Hostnames are one or more DNS host names, such as mq1.internal; a name is listed once
	// across the whole list.
	Hostnames []string `yaml:"hostnames"`
}

// HealthCheck is the optional healthCheck node of docker and podman. It is held by a tool that
// takes the key, and it is whole or absent: a tool never takes part of it.
type HealthCheck struct {
	// Enabled switches the probe on. The other keys are required only when it is true.
	Enabled bool `yaml:"enabled"`

	// Cmd is the probe command as an argument list, run with no shell.
	Cmd []string `yaml:"cmd"`

	// Interval is the time between probes, a whole number of seconds such as 30s.
	Interval string `yaml:"interval"`

	// Timeout is how long one probe may take, such as 5s.
	Timeout string `yaml:"timeout"`

	// StartPeriod is the grace period before failures count, such as 10s.
	StartPeriod string `yaml:"startPeriod"`

	// Retries is the number of failures that make the container unhealthy.
	Retries int `yaml:"retries"`
}

// Kubernetes holds the keys of the kubernetes node that are not a node of their own.
type Kubernetes struct {
	// CLI is the program: empty for kubectl, or one program, a bare name or an absolute
	// path (kube.Config.Check).
	CLI string `yaml:"cli"`

	// ContextFile is the kubeconfig file, with any leading ~ already expanded.
	ContextFile string `yaml:"contextFile"`

	// Context is the kubeconfig context.
	Context string `yaml:"context"`

	// Name is the name of the workload.
	Name string `yaml:"name"`

	// Namespace is the namespace the workload lives in.
	Namespace string `yaml:"namespace"`

	// ImagePullPolicy is the Kubernetes pull policy: Always, IfNotPresent or Never.
	ImagePullPolicy string `yaml:"imagePullPolicy"`
}

// KubeResources is the resources node of kubernetes when a tool adds nothing to it.
type KubeResources struct {
	// Memory is a Kubernetes quantity such as 512Mi.
	Memory string `yaml:"memory"`
}

// Existing names a Secret the tool does not create.
type Existing struct {
	// Existing is the name of the Secret.
	Existing string `yaml:"existing"`
}

// Secrets is the secrets node of kubernetes.
type Secrets struct {
	// Credentials is the Secret that holds the workload's credentials.
	Credentials Existing `yaml:"credentials"`

	// ImagePull is the Secret that holds the registry login.
	ImagePull Existing `yaml:"imagePull"`
}

// SecurityContext is the securityContext node of kubernetes, the pod's. Both ids are strings so
// that a file can write 1000, "1000" or default, and an explicit 0 differs from unset.
type SecurityContext struct {
	// RunAsUser is the pod's uid.
	RunAsUser string `yaml:"runAsUser"`

	// FSGroup is the pod's file system group.
	FSGroup string `yaml:"fsGroup"`
}

// ContainerSecurity is the containerSecurity node of kubernetes, the container's.
type ContainerSecurity struct {
	// RunAsUser is the container's uid.
	RunAsUser string `yaml:"runAsUser"`

	// RunAsGroup is the container's gid.
	RunAsGroup string `yaml:"runAsGroup"`
}

// Placement is the placement node of kubernetes.
type Placement struct {
	// Spread is empty, none, preferred or required. A tool turns it into its own affinity.
	Spread string `yaml:"spread"`
}

// ServicePort is one entry of kubernetes.service.ports.
type ServicePort struct {
	// Name is a DNS label, required when a Service has several ports.
	Name string `yaml:"name"`

	// Port is the port the Service listens on.
	Port int `yaml:"port"`

	// TargetPort is the container port; 0 means Port.
	TargetPort int `yaml:"targetPort"`

	// Protocol is empty, TCP or UDP.
	Protocol string `yaml:"protocol"`
}

// Service is the service node of kubernetes.
type Service struct {
	// Type is ClusterIP, NodePort or LoadBalancer.
	Type string `yaml:"type"`

	// Ports are the Service's ports.
	Ports []ServicePort `yaml:"ports"`
}
