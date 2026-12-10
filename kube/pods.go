package kube

import (
	"errors"
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// podMax is the longest name a pod can have, and podPrefixMax the longest prefix
// Kubernetes keeps in front of the five random characters of a generated name.
const (
	podMax       = 63
	podPrefixMax = podMax - 5
)

// podPatterns returns, for a generated kind, the shapes of a pod name after "<name>-":
// each shape lists the middle segments that come before the five random characters. It
// returns nil for the statefulset, whose names are not generated, and for an unknown kind.
func podPatterns(kind string) [][]func(string) bool {
	switch kind {
	case "deployment":
		return [][]func(string) bool{{isPodChars}}
	case "daemonset", "replicaset":
		return [][]func(string) bool{{}}
	case "job":
		return [][]func(string) bool{{}, {isPodDigits}}
	case "cronjob":
		return [][]func(string) bool{{isPodDigits}}
	}
	return nil
}

// PodsOf keeps the pod names that the workload name of kind gives its pods by the
// naming convention of Kubernetes, and returns them sorted. No command runs and no
// label or owner reference is read. kind is one of deployment, statefulset, daemonset,
// replicaset, job and cronjob; name must be a DNS-1123 subdomain. A pod name that fits
// nothing is left out, and an empty input or no fit returns no name and no error.
//
// A pod is named after "<name>-", with <5> five lower-case letters or digits, <hash>
// one or more lower-case letters or digits and <digits> one or more digits:
//
//	deployment   <name>-<hash>-<5>
//	statefulset  <name>-<digits>
//	daemonset    <name>-<5>
//	replicaset   <name>-<5>
//	job          <name>-<5>, or <name>-<digits>-<5> for an indexed Job
//	cronjob      <name>-<digits>-<5>
//
// A generated name is a prefix and five random characters, and Kubernetes cuts the
// prefix to 58 characters when it is longer, so no name is over 63. A pod name over 63
// characters never fits; one under 63 must fit its whole pattern; one of exactly 63
// fits the pattern, or has a valid <5> at the end and in front of it the first 58
// characters of a prefix the pattern allows: the cut fell inside the name, or inside or
// right after the middle segment. The statefulset is never cut.
//
// What a name cannot tell: another controller named "<name>-<word>" (the pods of a
// DaemonSet "myapp-web", "myapp-web-abcde", fit a Deployment "myapp" as hash "web"),
// two kinds that share a name, and a name so long that the cut removes the middle
// segment, so the pod fits the shape of another kind. A tool that must be sure reads
// the owner references itself.
func PodsOf(kind, name string, pods []string) ([]string, error) {
	if podPatterns(kind) == nil && kind != "statefulset" {
		return nil, errors.New("kube: the kind is not one of deployment, statefulset, daemonset, replicaset, job " +
			"and cronjob: use one of those words (the value is not shown)")
	}
	if !workload.ValidDNSSubdomain(name) {
		return nil, errors.New("kube: the workload name is not a DNS-1123 subdomain: use lower-case letters, digits " +
			"and '-' in labels of 1 to 63 characters joined by '.', 253 at most (the value is not shown)")
	}
	var out []string
	for _, pod := range pods {
		if podFits(kind, name, pod) {
			out = append(out, pod)
		}
	}
	slices.Sort(out)
	return out, nil
}

// podFits reports whether pod is a name that the workload name of kind gives a pod.
func podFits(kind, name, pod string) bool {
	prefix := name + "-"
	if kind == "statefulset" {
		return strings.HasPrefix(pod, prefix) && isPodDigits(pod[len(prefix):])
	}
	if len(pod) > podMax {
		return false
	}
	if strings.HasPrefix(pod, prefix) {
		for _, mids := range podPatterns(kind) {
			if podWhole(pod[len(prefix):], mids) {
				return true
			}
		}
	}
	if len(pod) != podMax || !isPodRandom(pod[podPrefixMax:]) {
		return false
	}
	return podCut(pod[:podPrefixMax], name, podPatterns(kind))
}

// podWhole reports whether rest, the pod name after "<name>-", is the middle segments
// and the five random characters, joined with '-'.
func podWhole(rest string, mids []func(string) bool) bool {
	parts := strings.Split(rest, "-")
	if len(parts) != len(mids)+1 || !isPodRandom(parts[len(mids)]) {
		return false
	}
	for i, ok := range mids {
		if !ok(parts[i]) {
			return false
		}
	}
	return true
}

// podCut reports whether head, the first 58 characters of a pod name of 63, is the cut
// of a prefix that one of the patterns allows: the name and its dash cut at or after
// the dash, or the name, its dash and the middle segment cut inside it or after it,
// optionally with the dash that follows the segment.
func podCut(head, name string, patterns [][]func(string) bool) bool {
	prefix := name + "-"
	if len(prefix) >= podPrefixMax {
		return head == prefix[:podPrefixMax]
	}
	if !strings.HasPrefix(head, prefix) {
		return false
	}
	mid := strings.TrimSuffix(head[len(prefix):], "-")
	for _, mids := range patterns {
		if len(mids) == 1 && mids[0](mid) {
			return true
		}
	}
	return false
}

// isPodRandom reports whether s is the five random characters of a generated name.
func isPodRandom(s string) bool { return len(s) == 5 && isPodChars(s) }

// isPodChars reports whether s is one or more lower-case letters or digits.
func isPodChars(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') })
}

// isPodDigits reports whether s is one or more digits.
func isPodDigits(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}
