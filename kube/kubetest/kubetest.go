// Package kubetest holds the scripts a kubectl test needs for the commands the kube
// clients send on their own. CanI answers every `auth can-i` call the way a cluster that
// allows everything would, and refuses the probes a test names, so a tool's tests can
// exercise both paths of rbac.Run without writing the reply twice. Version answers
// `version -o json` as a healthy cluster, and Namespaces answers the namespace read as a
// namespace that exists.
//
// Each script reads the command by whole tokens and ignores the flags the client puts in
// front of it (a kubeconfig, a context). CanI reads the shape rbac writes: `auth can-i
// <verb> <resource>[/<name>] ...`, the verb and the resource being the two tokens after
// `auth can-i`.
//
// AskedBy and After read a Fake's record back: the probes a command made, and the calls
// that came after them.
//
// The package imports runner/runnertest and the standard library only. A script does not
// answer any other call: those go to the script the caller passes as rest. A tool chains
// the scripts it needs, for example CanI(Namespaces(Version(nil))).
package kubetest

import (
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// Probe is one probe CanI refuses. An empty Verb or Resource matches any.
type Probe struct{ Verb, Resource string }

// CanI answers a call whose argv holds the adjacent tokens `auth can-i` followed by a
// verb and a resource as a probe: `no` with exit 1, as kubectl answers a refusal, when it
// matches an entry of refuse, and `yes` with exit 0 otherwise. The resource is compared
// up to a `/`, so an entry for namespaces matches namespaces/prod. A call that is no
// probe goes to rest, and with a nil rest gets the zero Reply. refuse is copied.
func CanI(rest runnertest.Script, refuse ...Probe) runnertest.Script {
	refuse = append([]Probe{}, refuse...)
	return func(n int, c runnertest.Call) runnertest.Reply {
		verb, resource, ok := probeOf(c.Argv)
		if !ok {
			if rest == nil {
				return runnertest.Reply{}
			}
			return rest(n, c)
		}
		for _, p := range refuse {
			if (p.Verb == "" || p.Verb == verb) && (p.Resource == "" || p.Resource == resource) {
				return runnertest.Reply{Stdout: "no\n", Code: 1}
			}
		}
		return runnertest.Reply{Stdout: "yes\n"}
	}
}

// probeOf finds `auth can-i <verb> <resource>` in argv and returns the verb and the
// resource up to a `/`; ok is false when argv holds no such probe.
func probeOf(argv []string) (verb, resource string, ok bool) {
	verb, target, _, ok := probeAt(argv)
	resource, _, _ = strings.Cut(target, "/")
	return verb, resource, ok
}

// probeAt finds `auth can-i <verb> <target>` in argv and returns the verb, the target as
// written (`<resource>[/<name>]`) and the index of the token after it, where the probe's
// flags start.
func probeAt(argv []string) (verb, target string, flags int, ok bool) {
	for i := 0; i+3 < len(argv); i++ {
		if argv[i] == "auth" && argv[i+1] == "can-i" {
			return argv[i+2], argv[i+3], i + 4, true
		}
	}
	return "", "", 0, false
}

// Asked is one permission probe a command made, as AskedBy reads it back. Resource is the
// part of the target before a `/`, as CanI compares it, and Name the part after it ("" when
// there is none). The subresource is not kept.
type Asked struct {
	Verb, Resource, Name, Namespace string
	AllNamespaces                   bool
}

// AskedBy returns the probes among calls in the order they were made: for each call that
// holds `auth can-i <verb> <resource>[/<name>]`, the verb, the resource, the name, the
// namespace of a `-n <ns>` after it and whether `--all-namespaces` follows. A call that is no probe
// is skipped. No probes give nil. (The type is Asked, so the function cannot be.)
func AskedBy(calls []runnertest.Call) []Asked {
	var out []Asked
	for _, c := range calls {
		verb, target, flags, ok := probeAt(c.Argv)
		if !ok {
			continue
		}
		a := Asked{Verb: verb}
		a.Resource, a.Name, _ = strings.Cut(target, "/")
		for i := flags; i < len(c.Argv); i++ {
			switch {
			case c.Argv[i] == "--all-namespaces":
				a.AllNamespaces = true
			case c.Argv[i] == "-n" && i+1 < len(c.Argv):
				a.Namespace = c.Argv[i+1]
				i++
			}
		}
		out = append(out, a)
	}
	return out
}

// After returns a copy of the calls after the leading run of probes: the calls from the
// first one that is no `auth can-i` probe. Calls that are all probes give none, and a
// probe after the first other call stays in the result.
func After(calls []runnertest.Call) []runnertest.Call {
	i := 0
	for i < len(calls) {
		if _, _, _, ok := probeAt(calls[i].Argv); !ok {
			break
		}
		i++
	}
	return append([]runnertest.Call{}, calls[i:]...)
}

// serverVersion is the answer of a healthy cluster to `version -o json`, in the shape
// kube.Client.ServerVersion reads.
const serverVersion = `{"clientVersion":{"gitVersion":"v1.30.0"},"serverVersion":{"gitVersion":"v1.30.0"}}` + "\n"

// Version answers a call whose argv holds the adjacent tokens `version -o json` with a
// healthy cluster: exit 0 and a JSON answer with the client and server gitVersion
// v1.30.0, which kube.Client.ServerVersion accepts. Every other call goes to rest, and
// with a nil rest gets the zero Reply.
func Version(rest runnertest.Script) runnertest.Script {
	return func(n int, c runnertest.Call) runnertest.Reply {
		if hasRun(c.Argv, "version", "-o", "json") {
			return runnertest.Reply{Stdout: serverVersion}
		}
		return other(rest, n, c)
	}
}

// Namespaces answers the namespace read, a call whose argv holds the adjacent tokens `get
// namespace <ns>` and, after the name, `--ignore-not-found` and the adjacent `-o name`,
// with `namespace/<ns>` and exit 0, so the namespace exists. Every other call, a read of
// anything else included, goes to rest, and with a nil rest gets the zero Reply.
func Namespaces(rest runnertest.Script) runnertest.Script {
	return func(n int, c runnertest.Call) runnertest.Reply {
		if ns, ok := namespaceRead(c.Argv); ok {
			return runnertest.Reply{Stdout: "namespace/" + ns + "\n"}
		}
		return other(rest, n, c)
	}
}

// namespaceRead finds `get namespace <ns> ... --ignore-not-found ... -o name` in argv and
// returns the name; ok is false when argv holds no such read.
func namespaceRead(argv []string) (ns string, ok bool) {
	for i := 0; i+2 < len(argv); i++ {
		if argv[i] == "get" && argv[i+1] == "namespace" {
			tail := argv[i+3:]
			if hasRun(tail, "--ignore-not-found") && hasRun(tail, "-o", "name") {
				return argv[i+2], true
			}
		}
	}
	return "", false
}

// other hands a call a script does not answer to rest.
func other(rest runnertest.Script, n int, c runnertest.Call) runnertest.Reply {
	if rest == nil {
		return runnertest.Reply{}
	}
	return rest(n, c)
}

// hasRun reports whether argv holds words as adjacent tokens, in order.
func hasRun(argv []string, words ...string) bool {
	for i := 0; i+len(words) <= len(argv); i++ {
		if slices.Equal(argv[i:i+len(words)], words) {
			return true
		}
	}
	return false
}
