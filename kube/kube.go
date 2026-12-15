// Package kube builds the kubectl (or oc) commands that solmq-conn-util and
// solace-util run the same way, and reads their answers: manifests on stdin, the
// namespace read, create and delete, scaling and rollouts, reads, exec, upload and
// logs.
//
// Every builder takes base, the kubectl argv the tool has already built and checked
// with execguard, including any --context or --kubeconfig the operator configured,
// and copies it. A namespace goes after the subcommand's own arguments as -n <ns>;
// an empty one leaves the flag out, so the context's namespace applies.
//
// Builders trust the names they are given: a tool checks every namespace and object
// name with ValidLabel when it loads its configuration, since a name starting with
// '-' would be read as a flag. The builders and parsers here execute nothing: a tool
// runs the returned Cmd through its Runner, or calls the Client, which runs it. The flows
// that string commands together (create a namespace only when absent, wait for a
// rollout) stay in the tool.
//
// Client runs the same operations one at a time, through the runner.Runner of a
// runner.Setup, and builds its argv through the helpers the builders share (argv.go),
// so the two cannot drift.
package kube

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/build"
	"github.com/hafio/go-deploy-utility/runner"
)

// nsArgs is -n <ns>, or nothing for the context's own namespace.
func nsArgs(ns string) []string {
	if ns == "" {
		return nil
	}
	return []string{"-n", ns}
}

// Apply creates or updates what manifest describes: `apply -f -`, the manifest on
// stdin, so it is never written to disk. Replaced by Client.Apply, which also holds each
// document to the size a stored object may have.
func Apply(base []string, manifest []byte) runner.Cmd {
	c := build.Cmd(base, applyArgs()...)
	c.Stdin = build.Stdin(manifest)
	return c
}

// Delete removes what manifest describes, and is not an error for what is already
// gone: `delete -f - --ignore-not-found`, the manifest on stdin. Replaced by Client.Delete,
// which adds a timeout and refuses a Namespace or a CustomResourceDefinition.
func Delete(base []string, manifest []byte) runner.Cmd {
	c := build.Cmd(base, deleteManifestArgs("")...)
	c.Stdin = build.Stdin(manifest)
	return c
}

// NamespaceManifest is the Namespace document both tools write. Apply it on its own,
// before anything that goes into it. ns must be a DNS-1123 label, since it is written
// into the YAML as it is. kubernetes.Namespace in containerart/kubernetes replaces it
// (it adds the ownership labels and annotations), and this function goes at the last
// adoption step.
func NamespaceManifest(ns string) ([]byte, error) {
	if !ValidLabel(ns) {
		return nil, fmt.Errorf("kube: the namespace %q is not a DNS-1123 label: use lower-case letters, digits "+
			"and '-', start and end with a letter or digit, at most 63 characters", ns)
	}
	return []byte("apiVersion: v1\nkind: Namespace\nmetadata:\n  name: " + ns + "\n"), nil
}

// NamespaceState is what GetNamespace found. The zero value is NamespaceUnknown, so a
// state nobody checked is never taken for an answer.
type NamespaceState int

const (
	// NamespaceUnknown: the read failed or answered something else, typically because
	// the identity may not get namespaces. Decide by the create probe instead.
	NamespaceUnknown NamespaceState = iota

	// NamespaceAbsent: the namespace does not exist.
	NamespaceAbsent

	// NamespaceExists: the namespace exists, so nothing needs creating and no
	// cluster-wide permission is asked for.
	NamespaceExists
)

// GetNamespace reads whether ns exists: `get namespace <ns> --ignore-not-found -o
// name`. Replaced by Client.NamespaceState, which also reads the answer.
func GetNamespace(base []string, ns string) runner.Cmd {
	return build.Cmd(base, getNamespaceArgs(ns)...)
}

// ParseNamespace reads GetNamespace's answer: exactly namespace/<ns> exists, nothing
// is absent, and anything else is unknown. A read that failed is unknown too, so do
// not call this with its output. Replaced by Client.NamespaceState, which calls it.
func ParseNamespace(out, ns string) NamespaceState {
	switch strings.TrimSpace(out) {
	case "namespace/" + ns:
		return NamespaceExists
	case "":
		return NamespaceAbsent
	}
	return NamespaceUnknown
}

// MissingNamespace is the error for a namespace known to be absent that this identity
// may not create (err is the refused create probe, wrapped). The namespace has to
// exist before anything is deployed into it, so it also says who can create it. Replaced by
// Client.MissingNamespace, which words the command with the Client's own flags.
func MissingNamespace(base []string, ns string, err error) error {
	return missingNamespace(strings.Join(base, " "), ns, err)
}

// missingNamespace is MissingNamespace with the program and its flags as one string.
func missingNamespace(program, ns string, err error) error {
	return fmt.Errorf("namespace %q does not exist, and this identity may not create it (%w).\n"+
		"  Or have a cluster admin create it: %s create namespace %s", ns, err, program, ns)
}

// DeleteNamespace deletes ns and everything left in it: `delete namespace <ns>
// --ignore-not-found`. Run it only through the gate in kube/nsgate. Replaced by
// Client.DeleteNamespace, which adds a timeout and refuses a protected namespace.
func DeleteNamespace(base []string, ns string) runner.Cmd {
	return build.Cmd(base, deleteNamespaceArgs(ns, "")...)
}

// Scale sets the replica count of kind/name: `scale <kind>/<name> -n <ns>
// --replicas=<n>`. Replaced by Client.Scale.
func Scale(base []string, kind, name, ns string, replicas int) runner.Cmd {
	return build.Cmd(base, scaleArgs(kind, name, ns, replicas)...)
}

// RolloutRestart restarts the pods of kind/name in a rolling fashion: `rollout restart
// <kind>/<name> -n <ns>`. Replaced by Client.RolloutRestart.
func RolloutRestart(base []string, kind, name, ns string) runner.Cmd {
	return build.Cmd(base, rolloutRestartArgs(kind, name, ns)...)
}

// RolloutTimeout is how long RolloutStatus waits when given no timeout.
const RolloutTimeout = "300s"

// RolloutStatus waits until kind/name has rolled out, or the timeout passes:
// `rollout status <kind>/<name> -n <ns> --timeout=<t>`, RolloutTimeout when timeout
// is "". The wait is a convenience: when it is refused (Forbidden), the change is
// still applied, so a tool warns rather than failing. A timeout is a real result.
// Replaced by Client.RolloutStatus, whose refused wait is runner.ErrRefused.
func RolloutStatus(base []string, kind, name, ns, timeout string) runner.Cmd {
	if timeout == "" {
		timeout = RolloutTimeout
	}
	return build.Cmd(base, rolloutStatusArgs(kind, name, ns, timeout)...)
}

// Forbidden reports whether kubectl's output is an RBAC refusal, as opposed to a
// missing object, a timeout or a connection failure. A tool uses it to turn a step it
// runs only for convenience into a warning when the identity may not take it. The error
// kind runner.ErrRefused on a Client method replaces it; the Client calls it on the kept
// stderr.
func Forbidden(out string) bool {
	return strings.Contains(out, "Error from server (Forbidden)") || strings.Contains(out, " is forbidden: ")
}

// IsForbidden reports whether err is a refused read: an error of kind runner.ErrRefused,
// or a *runner.Error whose kept stderr is an RBAC refusal (Forbidden). A tool uses it to
// fall back from a cluster-wide read to its own namespace.
func IsForbidden(err error) bool {
	var e *runner.Error
	if !errors.As(err, &e) {
		return false
	}
	return errors.Is(e, runner.ErrRefused) || Forbidden(e.Stderr)
}

// GetOptions are get's flags. AllNamespaces outranks Namespace.
type GetOptions struct {
	Namespace      string
	AllNamespaces  bool
	Selector       string // -l
	IgnoreNotFound bool   // a named object that is absent is no error; never use it on a list
	Output         string // -o: json, name, wide, jsonpath=...
}

// Get reads objects: `get <what...> [--all-namespaces | -n <ns>] [-l <selector>]
// [--ignore-not-found] [-o <output>]`. Replaced by Client.Get, which refuses a selector
// and a Secret read other than by name.
func Get(base []string, o GetOptions, what ...string) runner.Cmd {
	return build.Cmd(base, getArgs(o, what...)...)
}

// ExecOptions are exec's flags. Stdin keeps the child's stdin open (-i); TTY
// allocates a terminal (-t), which needs Stdin too. Container picks one container of
// a multi-container pod (-c). Replaced by Pod and the Client's Exec methods.
type ExecOptions struct {
	Namespace, Container string
	Stdin, TTY           bool
}

// Exec runs argv in pod: `exec [-i] [-t] <pod> [-n <ns>] [-c <container>] --
// <argv...>`. It refuses an empty pod, an empty argv, and a terminal without stdin.
// Replaced by Client.Exec, Client.ExecOutput and Client.Attach.
func Exec(base []string, pod string, o ExecOptions, argv ...string) (runner.Cmd, error) {
	switch {
	case pod == "":
		return runner.Cmd{}, errors.New("kube: exec needs a pod name")
	case len(argv) == 0:
		return runner.Cmd{}, fmt.Errorf("kube: exec in %s needs a command to run", pod)
	case o.TTY && !o.Stdin:
		return runner.Cmd{}, errors.New("kube: a tty needs stdin: ask for both or neither")
	}
	return build.Cmd(base, execArgs(o.Stdin, o.TTY, pod, o.Namespace, o.Container, argv)...), nil
}

// Upload writes body to dest inside pod, through Exec with stdin: `sh -c "cat >
// '<dest>'"`, with `mkdir -p '<dir>' && ` first when mkdir is set. dest is a POSIX
// path inside the container, quoted so it is one word. An empty pod or destination
// is refused. Replaced by Client.Upload, which also holds the pod and the destination to
// their rules.
func Upload(base []string, pod string, o ExecOptions, dest string, body []byte, mkdir bool) (runner.Cmd, error) {
	if dest == "" {
		return runner.Cmd{}, fmt.Errorf("kube: an upload to %q needs a destination path", pod)
	}
	o.Stdin, o.TTY = true, false
	c, err := Exec(base, pod, o, "sh", "-c", build.UploadScript(dest, mkdir))
	if err != nil {
		return runner.Cmd{}, err
	}
	c.Stdin = build.Stdin(body)
	return c, nil
}

// LogOptions are logs' flags. Tail and Since are passed as given, so the tool
// validates them first; "" leaves the flag out, and "0" is zero lines. Replaced by
// runner.LogOptions and the Client's Logs methods.
type LogOptions struct {
	Namespace, Container         string
	Previous, Follow, Timestamps bool
	Tail, Since                  string
}

// Logs reads target's log, a pod or kind/name: `logs <target> [-n <ns>] [-c
// <container>] [-p] [-f] [--timestamps] [--tail <t>] [--since <s>]`. Replaced by
// Client.Logs and Client.WorkloadLogs.
func Logs(base []string, target string, o LogOptions) runner.Cmd {
	return build.Cmd(base, logsArgs(target, o.Namespace, o.Container, o.Previous, o.Follow, o.Timestamps, o.Tail,
		o.Since)...)
}

// ValidLabel reports whether s is a DNS-1123 label: 1 to 63 lower-case letters,
// digits and '-', starting and ending with a letter or digit. Namespaces are labels,
// and both tools hold their object names to the same rule.
// It is workload.ValidDNSLabel, so both packages hold one rule.
func ValidLabel(s string) bool { return workload.ValidDNSLabel(s) }

// ValidKind reports whether s is a resource kind as kubectl takes it on the command
// line: lower-case letters, digits, '.' and '-', starting with a letter. That holds
// `deployment`, `statefulset.apps` and a custom resource with its group.
func ValidKind(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			return false
		}
	}
	return true
}

// ValidResource reports whether s is a resource name as `api-resources -o name` prints it
// and `auth can-i` takes it, such as `pods` or `deployments.apps`: 1 to 253 characters
// of lower-case ASCII letters, digits, '-' and '.', with a letter or digit at each end.
func ValidResource(s string) bool {
	if s == "" || len(s) > 253 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		alnum := c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
		if !alnum && !((c == '-' || c == '.') && i > 0 && i < len(s)-1) {
			return false
		}
	}
	return true
}

// ValidContext reports whether s is a kubeconfig context name that is safe to write
// as the one argv token --context=<s>: it passes charset.CheckValue (no control,
// whitespace or shell character; the ':', '/', '@' and '_' that cloud contexts carry
// pass) and does not start with '-'.
func ValidContext(s string) bool {
	return charset.CheckValue("context", s) == nil && !strings.HasPrefix(s, "-")
}

// Protected reports whether ns must never be deleted: the cluster's own namespaces,
// and an empty name, which names nothing that could be checked. nsgate.Protected is
// this function, and Client.DeleteNamespace refuses what it reports.
func Protected(ns string) bool {
	switch ns {
	case "", "default", "kube-system", "kube-public", "kube-node-lease":
		return true
	}
	return false
}
