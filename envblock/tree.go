package envblock

import "strconv"

// Kind is the type of a key in Tree, as a tool's struct must declare it.
type Kind int

// The kinds of a key. A Go type is given for each; an optional key may also be a pointer to its
// type, except KindBoolOrUnset, which is the pointer itself.
const (
	// KindString is a string.
	KindString Kind = iota + 1

	// KindBool is a bool.
	KindBool

	// KindBoolOrUnset is a *bool: nil tells a key that was not written from a false.
	KindBoolOrUnset

	// KindInt is an int.
	KindInt

	// KindStrings is a []string.
	KindStrings

	// KindList is a slice of structs, each entry a mapping node of its own.
	KindList
)

// String returns the kind as the page docs/env-keys.md writes it.
func (k Kind) String() string {
	switch k {
	case KindString:
		return "string"
	case KindBool:
		return "bool"
	case KindBoolOrUnset:
		return "bool or unset"
	case KindInt:
		return "int"
	case KindStrings:
		return "list of strings"
	case KindList:
		return "list"
	}
	return "kind " + strconv.Itoa(int(k))
}

// Key is one key of the shared env file.
type Key struct {
	// Path is the dotted path from the top of the file, such as docker.network.ports. A key of a
	// list entry has [] after the list: kubernetes.service.ports[].name.
	Path string

	// Kind is the type the key must have in a tool's struct.
	Kind Kind

	// Optional is true for a key a tool may leave out. A common key is in every tool.
	Optional bool

	// Block is, for a key of an optional block, the path of the block, such as
	// docker.healthCheck or extraHosts[]. The keys of one block are all in a tool or none of
	// them is.
	Block string
}

// Tree returns every key of the shared env file, in file order, as a fresh slice: image,
// timezone, extraHosts, docker, podman, kubernetes. There are 52 common keys (48, and the four of
// a port entry) and 20 optional ones.
func Tree() []Key {
	t := []Key{
		str("image.registry"), str("image.name"), str("image.tag"), str("image.user"),
		str("image.userEnv"), str("image.pass"), str("image.passEnv"),
		str("timezone"),
		opt("extraHosts", KindList, ""), opt("extraHosts[].ip", KindString, "extraHosts[]"),
		opt("extraHosts[].hostnames", KindStrings, "extraHosts[]"),

		str("docker.cli"), str("docker.compose"), str("docker.context"), str("docker.projectName"),
		str("docker.name"), str("docker.restart"), str("docker.imagePullPolicy"), str("docker.runAs"),
		kind("docker.readOnlyRoot", KindBoolOrUnset),
	}
	t = append(t, engineKeys("docker")...)
	t = append(t,
		str("podman.cli"), kind("podman.rootful", KindBool), str("podman.name"), str("podman.restart"),
		str("podman.imagePullPolicy"), str("podman.runAs"), kind("podman.readOnlyRoot", KindBoolOrUnset),
	)
	t = append(t, engineKeys("podman")...)
	return append(t,
		str("kubernetes.cli"), str("kubernetes.contextFile"), str("kubernetes.context"),
		str("kubernetes.name"), str("kubernetes.namespace"), str("kubernetes.imagePullPolicy"),
		opt("kubernetes.replicas", KindInt, ""),
		str("kubernetes.resources.memory"), opt("kubernetes.resources.cpu", KindString, ""),
		str("kubernetes.secrets.credentials.existing"), str("kubernetes.secrets.imagePull.existing"),
		str("kubernetes.securityContext.runAsUser"), str("kubernetes.securityContext.fsGroup"),
		str("kubernetes.containerSecurity.runAsUser"), str("kubernetes.containerSecurity.runAsGroup"),
		opt("kubernetes.containerSecurity.readOnlyRootFilesystem", KindBoolOrUnset, ""),
		str("kubernetes.placement.spread"),
		str("kubernetes.service.type"), kind("kubernetes.service.ports", KindList),
		str("kubernetes.service.ports[].name"), kind("kubernetes.service.ports[].port", KindInt),
		kind("kubernetes.service.ports[].targetPort", KindInt), str("kubernetes.service.ports[].protocol"),
	)
}

// engineKeys returns the keys docker and podman share below their own node: the network, the
// resources (the optional cpu among them) and the optional healthCheck block.
func engineKeys(p string) []Key {
	hc := p + ".healthCheck"
	return []Key{
		str(p + ".network.mode"), kind(p+".network.ports", KindStrings),
		str(p + ".resources.memory"), opt(p+".resources.cpu", KindString, ""), str(p + ".resources.cpuset"),
		opt(hc+".enabled", KindBool, hc), opt(hc+".cmd", KindStrings, hc), opt(hc+".interval", KindString, hc),
		opt(hc+".timeout", KindString, hc), opt(hc+".startPeriod", KindString, hc),
		opt(hc+".retries", KindInt, hc),
	}
}

func str(path string) Key { return Key{Path: path, Kind: KindString} }

func kind(path string, k Kind) Key { return Key{Path: path, Kind: k} }

func opt(path string, k Kind, block string) Key {
	return Key{Path: path, Kind: k, Optional: true, Block: block}
}
