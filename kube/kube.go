// Package kube runs the kubectl (or oc) commands that solmq-conn-util and solace-util run
// the same way, and reads their answers: manifests on stdin, the namespace read, create
// and delete, scaling and rollouts, reads, exec, upload and logs.
//
// Client runs these operations one at a time, through the runner.Runner of a runner.Setup.
// It trusts no name it is given: a namespace or object name that fails
// workload.ValidDNSLabel, or a kind that fails ValidKind, is refused before anything runs,
// since a name starting with '-' would be read as a flag. A namespace goes after the
// subcommand's own arguments as -n <ns>; an empty one leaves the flag out, so the
// context's namespace applies. The flows that string commands together (create a
// namespace only when absent, wait for a rollout) stay in the tool.
//
// What stays exported besides Client is what a tool reads or checks without running
// anything: the validators, Protected, Forbidden and IsForbidden, ParseNamespace and
// GetOptions.
package kube

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/runner"
)

// nsArgs is -n <ns>, or nothing for the context's own namespace.
func nsArgs(ns string) []string {
	if ns == "" {
		return nil
	}
	return []string{"-n", ns}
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

// ParseNamespace reads GetNamespace's answer: exactly namespace/<ns> exists, nothing
// is absent, and anything else is unknown. A read that failed is unknown too, so do
// not call this with its output. Client.NamespaceState calls it.
func ParseNamespace(out, ns string) NamespaceState {
	switch strings.TrimSpace(out) {
	case "namespace/" + ns:
		return NamespaceExists
	case "":
		return NamespaceAbsent
	}
	return NamespaceUnknown
}

// missingNamespace is the error for a namespace known to be absent that this identity may
// not create (err is the refused create probe, wrapped). The namespace has to exist before
// anything is deployed into it, so it also says who can create it. program is the kubectl
// command with its flags as one string.
func missingNamespace(program, ns string, err error) error {
	return fmt.Errorf("namespace %q does not exist, and this identity may not create it (%w).\n"+
		"  Or have a cluster admin create it: %s create namespace %s", ns, err, program, ns)
}

// Forbidden reports whether kubectl's output is an RBAC refusal, as opposed to a
// missing object, a timeout or a connection failure. A tool uses it to turn a step it
// runs only for convenience into a warning when the identity may not take it. A Client method reports the same refusal as the error
// kind runner.ErrRefused, reading it from the kept stderr with this.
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
// and an empty name, which names nothing that could be checked. Client.DeleteNamespace
// refuses what it reports.
func Protected(ns string) bool {
	switch ns {
	case "", "default", "kube-system", "kube-public", "kube-node-lease":
		return true
	}
	return false
}
