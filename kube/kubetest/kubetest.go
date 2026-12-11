// Package kubetest is the script a kubectl test needs for the permission probe. CanI
// answers every `auth can-i` call the way a cluster that allows everything would, and
// refuses the probes a test names, so a tool's tests can exercise both paths of
// rbac.Run without writing the reply twice.
//
// It reads the shape rbac writes: `auth can-i <verb> <resource>[/<name>] ...`, the verb
// and the resource being the two tokens after `auth can-i`.
//
// The package imports runner/runnertest and the standard library only. It does not
// answer any other call (those go to the script the caller passes), and it adds no rule
// of its own for `get namespace <name>`: a tool adds that with runnertest.Match.
package kubetest

import (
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
	for i := 0; i+3 < len(argv); i++ {
		if argv[i] == "auth" && argv[i+1] == "can-i" {
			resource, _, _ = strings.Cut(argv[i+3], "/")
			return argv[i+2], resource, true
		}
	}
	return "", "", false
}
