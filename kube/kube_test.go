package kube

import (
	"errors"
	"strings"
	"testing"
)

// TestParseNamespace carries solace-util's TestCreateNamespace* read cases: exists,
// absent, and anything else unknown; the zero value is unknown.
func TestParseNamespace(t *testing.T) {
	for _, c := range []struct {
		out  string
		want NamespaceState
	}{
		{"namespace/solace\n", NamespaceExists},
		{"", NamespaceAbsent},
		{"  \n", NamespaceAbsent},
		{"namespace/other", NamespaceUnknown},
		{"Error from server", NamespaceUnknown},
	} {
		if got := ParseNamespace(c.out, "solace"); got != c.want {
			t.Errorf("ParseNamespace(%q) = %d, want %d", c.out, got, c.want)
		}
	}
	var zero NamespaceState
	if zero != NamespaceUnknown {
		t.Error("the zero NamespaceState must be unknown")
	}
}

// TestMissingNamespace carries solace-util's TestCreateNamespaceStopsOnPreflightFailure
// wording: what is missing, the refusal wrapped, and who can fix it with which
// command.
func TestMissingNamespace(t *testing.T) {
	cause := errors.New("not allowed to create namespaces in the cluster")
	err := missingNamespace("oc", "solace", cause)
	if !errors.Is(err, cause) {
		t.Errorf("the refusal must be wrapped: %v", err)
	}
	for _, want := range []string{`namespace "solace" does not exist`, "may not create it", "oc create namespace solace"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to name %q", err, want)
		}
	}
}

// TestForbidden tells an RBAC refusal from every other failure, so only a refused
// convenience step is turned into a warning.
func TestForbidden(t *testing.T) {
	for _, c := range []struct {
		out  string
		want bool
	}{
		{`Error from server (Forbidden): deployments.apps "c" is forbidden: User "u" cannot get resource`, true},
		{`error: deployments.apps "c" is forbidden: User "u" cannot watch resource "deployments"`, true},
		{`Error from server (NotFound): deployments.apps "c" not found`, false},
		{`error: timed out waiting for the condition`, false},
		{`The connection to the server localhost:8080 was refused`, false},
		{``, false},
	} {
		if got := Forbidden(c.out); got != c.want {
			t.Errorf("Forbidden(%q) = %v, want %v", c.out, got, c.want)
		}
	}
}

// TestValidKind: lower-case letters, digits, '.' and '-', starting with a letter.
func TestValidKind(t *testing.T) {
	for s, want := range map[string]bool{
		"deployment": true, "statefulset.apps": true, "pubsubpluseventbrokers.pubsubplus.solace.com": true,
		"a": true, "a-1": true, "": false, "Deployment": false, "1a": false, "-a": false, ".a": false,
		"a_b": false, "a b": false, "a/b": false, "a,b": false, "a;b": false, "a\n": false,
	} {
		if got := ValidKind(s); got != want {
			t.Errorf("ValidKind(%q) = %v, want %v", s, got, want)
		}
	}
}

// TestValidResource: a resource name as `api-resources -o name` prints it, with a letter or
// digit at each end and at most 253 characters.
func TestValidResource(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"pods", true}, {"deployments.apps", true}, {"events.events.k8s.io", true},
		{"pubsubpluseventbrokers.pubsubplus.solace.com", true}, {"a", true}, {"1a", true}, {"a-1", true},
		{strings.Repeat("a", 253), true},
		{"", false}, {"Pods", false}, {"-pods", false}, {"pods-", false}, {".pods", false}, {"pods.", false},
		{"po ds", false}, {"a,b", false}, {"pods/log", false}, {"a_b", false}, {"pods\n", false},
		{"-", false}, {".", false}, {strings.Repeat("a", 254), false},
	} {
		if got := ValidResource(c.s); got != c.want {
			t.Errorf("ValidResource(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

// TestValidContext: one word charset.CheckValue accepts, not starting with '-', so the cloud
// contexts with ':', '/', '@' and '_' pass.
func TestValidContext(t *testing.T) {
	for s, want := range map[string]bool{
		"prod": true, "arn:aws:eks:eu-west-1:1234:cluster/prod": true, "user@cluster": true, "gke_proj_zone_c": true,
		"": false, "-n": false, "--context=x": false, "a b": false, "a\nb": false, "a;b": false, "~x": false,
	} {
		if got := ValidContext(s); got != want {
			t.Errorf("ValidContext(%q) = %v, want %v", s, got, want)
		}
	}
}

// TestProtected: the cluster's own namespaces and an empty name.
func TestProtected(t *testing.T) {
	for ns, want := range map[string]bool{
		"default": true, "kube-system": true, "kube-public": true, "kube-node-lease": true, "": true,
		"solace": false, "prod": false, "kube-other": false, "Default": false,
	} {
		if got := Protected(ns); got != want {
			t.Errorf("Protected(%q) = %v, want %v", ns, got, want)
		}
	}
}
