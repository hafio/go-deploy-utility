package kube

import "strconv"

// The argv helpers below are the one place each command's words are written: the
// builders in kube.go and the Client's methods both call them, so the two cannot
// drift. Each returns a new slice, and none holds the program or its flags.

// applyArgs is `apply -f -`.
func applyArgs() []string { return []string{"apply", "-f", "-"} }

// withTimeout is args with --timeout=<timeout> added, or args as they are for "".
func withTimeout(args []string, timeout string) []string {
	if timeout == "" {
		return args
	}
	return append(args, "--timeout="+timeout)
}

// deleteManifestArgs is `delete -f - --ignore-not-found [--timeout=<t>]`.
func deleteManifestArgs(timeout string) []string {
	return withTimeout([]string{"delete", "-f", "-", "--ignore-not-found"}, timeout)
}

// getArgs is `get <what...> [--all-namespaces | -n <ns>] [-l <selector>]
// [--ignore-not-found] [-o <output>]`.
func getArgs(o GetOptions, what ...string) []string {
	args := append([]string{"get"}, what...)
	if o.AllNamespaces {
		args = append(args, "--all-namespaces")
	} else {
		args = append(args, nsArgs(o.Namespace)...)
	}
	if o.Selector != "" {
		args = append(args, "-l", o.Selector)
	}
	if o.IgnoreNotFound {
		args = append(args, "--ignore-not-found")
	}
	if o.Output != "" {
		args = append(args, "-o", o.Output)
	}
	return args
}

// getNamespaceArgs is `get namespace <ns> --ignore-not-found -o name`.
func getNamespaceArgs(ns string) []string {
	return getArgs(GetOptions{IgnoreNotFound: true, Output: "name"}, "namespace", ns)
}

// deleteNamespaceArgs is `delete namespace <ns> --ignore-not-found [--timeout=<t>]`.
func deleteNamespaceArgs(ns, timeout string) []string {
	return withTimeout([]string{"delete", "namespace", ns, "--ignore-not-found"}, timeout)
}

// deleteNamedArgs is `delete <kind> <names...> [-n <ns>] --ignore-not-found
// [--timeout=<t>]`.
func deleteNamedArgs(kind string, names []string, ns, timeout string) []string {
	args := append([]string{"delete", kind}, names...)
	args = append(args, nsArgs(ns)...)
	return withTimeout(append(args, "--ignore-not-found"), timeout)
}

// scaleArgs is `scale <kind>/<name> [-n <ns>] --replicas=<n>`.
func scaleArgs(kind, name, ns string, replicas int) []string {
	args := append([]string{"scale", kind + "/" + name}, nsArgs(ns)...)
	return append(args, "--replicas="+strconv.Itoa(replicas))
}

// rolloutRestartArgs is `rollout restart <kind>/<name> [-n <ns>]`.
func rolloutRestartArgs(kind, name, ns string) []string {
	return append([]string{"rollout", "restart", kind + "/" + name}, nsArgs(ns)...)
}

// rolloutStatusArgs is `rollout status <kind>/<name> [-n <ns>] --timeout=<t>`; the
// caller has already chosen the timeout.
func rolloutStatusArgs(kind, name, ns, timeout string) []string {
	args := append([]string{"rollout", "status", kind + "/" + name}, nsArgs(ns)...)
	return append(args, "--timeout="+timeout)
}

// containerArgs is -c <container>, or nothing for the pod's default container.
func containerArgs(container string) []string {
	if container == "" {
		return nil
	}
	return []string{"-c", container}
}

// execArgs is `exec [-i] [-t] <pod> [-n <ns>] [-c <c>] -- <argv...>`.
func execArgs(stdin, tty bool, pod, ns, container string, argv []string) []string {
	args := []string{"exec"}
	if stdin {
		args = append(args, "-i")
	}
	if tty {
		args = append(args, "-t")
	}
	args = append(append(args, pod), nsArgs(ns)...)
	args = append(args, containerArgs(container)...)
	return append(append(args, "--"), argv...)
}

// logsArgs is `logs <target> [-n <ns>] [-c <c>] [-p] [-f] [--timestamps] [--tail <t>]
// [--since <s>]`; "" leaves --tail or --since out.
func logsArgs(target, ns, container string, previous, follow, timestamps bool, tail, since string) []string {
	args := append([]string{"logs", target}, nsArgs(ns)...)
	args = append(args, containerArgs(container)...)
	for _, f := range []struct {
		on   bool
		flag string
	}{{previous, "-p"}, {follow, "-f"}, {timestamps, "--timestamps"}} {
		if f.on {
			args = append(args, f.flag)
		}
	}
	if tail != "" {
		args = append(args, "--tail", tail)
	}
	if since != "" {
		args = append(args, "--since", since)
	}
	return args
}

// copyArgs is `cp [-n <ns>] [-c <c>] <src> <dst>`.
func copyArgs(ns, container, src, dst string) []string {
	args := append([]string{"cp"}, nsArgs(ns)...)
	return append(append(args, containerArgs(container)...), src, dst)
}
