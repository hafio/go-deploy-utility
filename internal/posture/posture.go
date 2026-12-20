// Package posture holds the one copy of the container privilege posture and the
// deny lists of the renderers. It is internal, at the module root, so that
// containerart's renderers and the top-level artifacttest can read it and no tool
// can import it: a tool never hand-writes a service with these lines.
//
// The package holds data and two lookups. The posture lines are constants. The
// deny lists come from functions as fresh slices, and the lookups search them, so
// no package variable holds state. A lookup returns a fixed reason sentence for the
// group a key belongs to and never builds an error: the renderer names the key, a
// name that S8 lets it echo, and wraps the result in its own FieldError.
//
// The lists answer S1 of the 2026-11-15 surface review with the additions of its
// answer. A deny list is complete only for the versions it was checked against, so
// ComposeCheckedAgainst and QuadletCheckedAgainst name them; a key a later version
// adds passes until it is listed. The Kubernetes posture lines are relative text, and
// KubernetesCheckedAgainst names the release the pod and container lists were written
// against.
package posture

import "strings"

// ComposeLines is the compose service's privilege posture, stated rather than
// inherited: privileged off, every capability dropped, and no-new-privileges on, as
// five lines at service indent. the compose renderer writes this text.
//
// privileged is a bare boolean because the schema of compose v1 rejects a quoted
// one. no-new-privileges takes the '=' separator because dockerd logs a
// deprecation warning for ':' on every container create.
const ComposeLines = "    privileged: false\n" +
	"    cap_drop:\n" +
	"    - ALL\n" +
	"    security_opt:\n" +
	"    - no-new-privileges=true\n"

// QuadletLines is the quadlet container's privilege posture: no-new-privileges on
// and every capability dropped, as two lines that belong in [Container].
// the quadlet renderer writes this text. Quadlet has no Privileged= key, since a container
// is unprivileged unless asked, so there is nothing to state for it.
const QuadletLines = "NoNewPrivileges=true\n" +
	"DropCapability=all\n"

// ComposeCheckedAgainst names the compose release the deny list was written
// against. S1 recalls the lists from the compose specification; this is the
// release a hand check on a real engine confirms (docs/smoke.md).
const ComposeCheckedAgainst = "Docker Compose 2.40"

// QuadletCheckedAgainst names the podman release the deny list was written
// against. S1 recalls the lists from the podman 5 quadlet keys; this is the release
// a hand check on a real engine confirms (docs/smoke.md).
const QuadletCheckedAgainst = "Podman 5.6"

// KubernetesAutomountLine is the first line of every pod spec: the service account
// token is not mounted. Relative text: indent 0 is the indent of the line that holds
// the pod spec's first key, since the pod spec sits at a different depth in each kind.
const KubernetesAutomountLine = "automountServiceAccountToken: false\n"

// KubernetesContainerLines is the start of every container's securityContext, written
// relative to the line that holds `securityContext:`: privilege escalation off,
// privileged off and every capability dropped. The lines that vary (readOnlyRootFilesystem
// and the identity) follow it, so the block begins with these lines and goes on.
const KubernetesContainerLines = "securityContext:\n" +
	"  allowPrivilegeEscalation: false\n" +
	"  privileged: false\n" +
	"  capabilities:\n" +
	"    drop:\n" +
	"    - ALL\n"

// KubernetesSeccompLines ends the pod's securityContext, relative to the line of the
// seccompProfile key: the runtime's default profile is stated.
const KubernetesSeccompLines = "seccompProfile:\n" +
	"  type: RuntimeDefault\n"

// KubernetesCheckedAgainst names the Kubernetes release the pod and container deny
// lists were written against: the core/v1 PodSpec and Container fields of that release.
// A key a later release adds passes until it is listed.
const KubernetesCheckedAgainst = "Kubernetes 1.30"

// The reason sentences, one per group. A renderer prints the key and then the
// reason: `compose: extra key "cap_add" reaches the host or another container`.
const (
	reasonOwn   = "is a key M writes itself"
	reasonHost  = "reaches the host or another container"
	reasonFiles = "pulls in files or services"
	reasonText  = "puts the text of a file in the document, where a Config keeps it in a secret"
	reasonFlags = "carries any podman flag, including privilege"
	reasonAuto  = "makes podman replace the image outside the tool and its redeploy question"
	reasonName  = "renames the service quadlet generates, which the tool reads from the file it was given"
	reasonKey   = "is not a plain key: it is empty or holds '=', whitespace or a control character"
	reasonEmpty = "is an empty key"
)

// entry is one denied key with the reason of its group.
type entry struct{ key, reason string }

// composeEntries is the S1 deny list for compose service extras. Group one is the
// keys M writes, cpuset, shm_size and ulimits among them (S1, S2: R3b made the last
// two typed Spec fields), and cpus and extra_hosts since plan AG; entrypoint, command
// and tmpfs are not in it since P4 (2026-11-27): M no longer writes them, and a tool
// passes them as extras.
func composeEntries() []entry {
	var list []entry
	for _, k := range []string{
		"image", "pull_policy", "container_name", "hostname", "user", "restart", "privileged", "cap_drop",
		"security_opt", "read_only", "mem_limit", "cpus", "cpuset", "shm_size", "ulimits", "networks", "network_mode",
		"ports", "extra_hosts", "environment", "secrets", "volumes", "healthcheck", "labels",
	} {
		list = append(list, entry{k, reasonOwn})
	}
	list = append(list, entry{"configs", reasonText})
	for _, k := range []string{
		"cap_add", "devices", "device_cgroup_rules", "sysctls", "pid", "ipc", "uts", "userns_mode", "cgroup",
		"cgroup_parent", "group_add", "runtime", "gpus", "volumes_from", "use_api_socket", "storage_opt",
		"oom_kill_disable", "links", "external_links", "annotations", "logging", "oom_score_adj", "cpu_rt_runtime",
		"cpu_rt_period", "credential_spec",
	} {
		list = append(list, entry{k, reasonHost})
	}
	for _, k := range []string{
		"build", "extends", "env_file", "label_file", "depends_on", "post_start", "pre_stop", "deploy", "provider",
		"develop", "models", "profiles", "scale",
	} {
		list = append(list, entry{k, reasonFiles})
	}
	return list
}

// quadletEntries is the S1 deny list for [Container] extras, in lower case since
// quadlet keys are matched without regard to case. Group one is the keys M writes,
// shmsize and ulimit among them (S2, D1: R4 made both typed Spec fields). servicename
// is denied for its own reason: it renames the service quadlet generates, which a tool
// reads from quadlet.File.Service. memory is on the list although M writes PodmanArgs
// instead, so that an extra cannot add it beside that line; addhost is a key M writes
// itself, as AddHost= from Spec.ExtraHosts since plan AI.
func quadletEntries() []entry {
	var list []entry
	for _, k := range []string{"podmanargs", "globalargs", "containersconfmodule"} {
		list = append(list, entry{k, reasonFlags})
	}
	for _, k := range []string{
		"addcapability", "adddevice", "sysctl", "securitylabeldisable", "securitylabeltype", "securitylabellevel",
		"securitylabelfiletype", "securitylabelnested", "seccompprofile", "unmask", "userns", "uidmap", "gidmap",
		"subuidmap", "subgidmap", "groupadd", "mount", "environmenthost", "rootfs", "annotation", "cgroupsmode",
		"logdriver", "logopt", "healthlogdestination", "remapusers", "remapuid", "remapgid", "remapuidsize",
	} {
		list = append(list, entry{k, reasonHost})
	}
	for _, k := range []string{"environmentfile", "pod"} {
		list = append(list, entry{k, reasonFiles})
	}
	for _, k := range []string{
		"image", "pull", "containername", "hostname", "label", "user", "group", "nonewprivileges", "dropcapability",
		"readonly", "network", "publishport", "environment", "secret", "volume", "timezone", "memory", "addhost",
		"shmsize", "ulimit", "healthcmd", "healthinterval", "healthtimeout", "healthretries", "healthstartperiod",
	} {
		list = append(list, entry{k, reasonOwn})
	}
	list = append(list, entry{"servicename", reasonName})
	return append(list, entry{"autoupdate", reasonAuto})
}

// kubernetesPodEntries is the deny list for pod spec extras (draft 6.9, with nodeSelector
// and affinity added, and hostAliases since plan AG): the keys M writes, then the keys
// that reach the host, another workload or the cluster. Matched exactly, since
// Kubernetes keys are case sensitive.
func kubernetesPodEntries() []entry {
	var list []entry
	for _, k := range []string{
		"containers", "initContainers", "volumes", "securityContext", "automountServiceAccountToken", "restartPolicy",
		"imagePullSecrets", "nodeSelector", "affinity", "tolerations", "hostAliases",
	} {
		list = append(list, entry{k, reasonOwn})
	}
	for _, k := range []string{
		"hostNetwork", "hostPID", "hostIPC", "hostUsers", "shareProcessNamespace", "ephemeralContainers", "nodeName",
		"runtimeClassName", "priorityClassName", "serviceAccountName", "serviceAccount", "schedulerName",
		"resourceClaims", "resources", "os", "schedulingGates", "activeDeadlineSeconds", "priority",
	} {
		list = append(list, entry{k, reasonHost})
	}
	return list
}

// kubernetesContainerEntries is the deny list for container extras: the keys M writes
// (startupProbe with the other probes), envFrom for pulling in files and services, and
// the keys that reach a device, run a hook or turn the container into a sidecar.
func kubernetesContainerEntries() []entry {
	var list []entry
	for _, k := range []string{
		"name", "image", "imagePullPolicy", "command", "args", "resources", "securityContext", "ports", "env",
		"volumeMounts", "livenessProbe", "readinessProbe", "startupProbe",
	} {
		list = append(list, entry{k, reasonOwn})
	}
	list = append(list, entry{"envFrom", reasonFiles})
	for _, k := range []string{"volumeDevices", "lifecycle", "restartPolicy"} {
		list = append(list, entry{k, reasonHost})
	}
	return list
}

// kubernetesExtra looks key up in entries by exact match; an empty key is denied.
func kubernetesExtra(entries []entry, key string) (reason string, denied bool) {
	if key == "" {
		return reasonEmpty, true
	}
	for _, e := range entries {
		if e.key == key {
			return e.reason, true
		}
	}
	return "", false
}

// KubernetesPodExtra reports whether key may not be a pod spec extra, and why. The match
// is exact and case sensitive, as Kubernetes reads its keys. An empty key is denied. The
// reason is a fixed sentence for the key's group; the caller names the key.
func KubernetesPodExtra(key string) (reason string, denied bool) {
	return kubernetesExtra(kubernetesPodEntries(), key)
}

// KubernetesContainerExtra reports whether key may not be a container extra, and why. The
// match is exact and case sensitive. An empty key is denied.
func KubernetesContainerExtra(key string) (reason string, denied bool) {
	return kubernetesExtra(kubernetesContainerEntries(), key)
}

// KubernetesPodExtraKeys returns every denied pod spec key, as a fresh slice, for docs
// and tests.
func KubernetesPodExtraKeys() []string {
	var keys []string
	for _, e := range kubernetesPodEntries() {
		keys = append(keys, e.key)
	}
	return keys
}

// KubernetesContainerExtraKeys returns every denied container key, as a fresh slice, for
// docs and tests.
func KubernetesContainerExtraKeys() []string {
	var keys []string
	for _, e := range kubernetesContainerEntries() {
		keys = append(keys, e.key)
	}
	return keys
}

// ComposeExtra reports whether key may not be a compose service extra, and why. The
// match is exact and lower case, as compose reads its keys. The reason is a fixed
// sentence for the key's group; the caller names the key.
func ComposeExtra(key string) (reason string, denied bool) {
	for _, e := range composeEntries() {
		if e.key == key {
			return e.reason, true
		}
	}
	return "", false
}

// QuadletExtra reports whether key may not be a [Container] extra, and why. The
// match ignores case. A key that is empty or holds '=', whitespace or a control
// character is denied with its own reason, since it could start another assignment.
func QuadletExtra(key string) (reason string, denied bool) {
	if key == "" || strings.ContainsFunc(key, func(r rune) bool {
		return r == '=' || r == ' ' || r < 0x20 || r == 0x7f
	}) {
		return reasonKey, true
	}
	lower := strings.ToLower(key)
	for _, e := range quadletEntries() {
		if e.key == lower {
			return e.reason, true
		}
	}
	return "", false
}

// ComposeExtraKeys returns every denied compose key, as a fresh slice, for docs and
// tests.
func ComposeExtraKeys() []string {
	var keys []string
	for _, e := range composeEntries() {
		keys = append(keys, e.key)
	}
	return keys
}

// QuadletExtraKeys returns every denied quadlet key in lower case, as a fresh
// slice, for docs and tests.
func QuadletExtraKeys() []string {
	var keys []string
	for _, e := range quadletEntries() {
		keys = append(keys, e.key)
	}
	return keys
}
