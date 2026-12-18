package kubetest_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/kube/kubetest"
	"github.com/hafio/go-deploy-utility/kube/rbac"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

var (
	yes = runnertest.Reply{Stdout: "yes\n"}
	no  = runnertest.Reply{Stdout: "no\n", Code: 1}
)

// probe is the call kubectl gets for `auth can-i <verb> <resource>`.
func probe(verb, resource string) runnertest.Call {
	return runnertest.Call{Argv: []string{"kubectl", "auth", "can-i", verb, resource}}
}

// TestCanI: a probe is answered yes unless an entry refuses it; an entry matches on its
// verb, its resource, both, or neither when a field is empty, and a resource is compared up
// to a slash.
func TestCanI(t *testing.T) {
	refuse := []kubetest.Probe{
		{Verb: "delete"},
		{Resource: "secrets"},
		{Verb: "create", Resource: "namespaces"},
	}
	s := kubetest.CanI(nil, refuse...)
	for _, c := range []struct {
		name     string
		verb     string
		resource string
		want     runnertest.Reply
	}{
		{"allowed", "get", "pods", yes},
		{"refused verb", "delete", "pods", no},
		{"refused resource", "get", "secrets", no},
		{"refused resource with a name", "get", "secrets/db", no},
		{"refused verb and resource", "create", "namespaces", no},
		{"a namespaces/<name> probe is compared as namespaces", "create", "namespaces/prod", no},
		{"the verb alone does not match a pair", "get", "namespaces/prod", yes},
		{"the resource alone does not match a pair", "create", "pods", yes},
	} {
		if got := s(0, probe(c.verb, c.resource)); got != c.want {
			t.Errorf("%s: %s %s answered %+v, want %+v", c.name, c.verb, c.resource, got, c.want)
		}
	}
}

// TestCanINoRefusalsAndFlags: with nothing to refuse every probe is yes, and the probe is
// found after the program and ahead of flags.
func TestCanINoRefusalsAndFlags(t *testing.T) {
	c := runnertest.Call{Argv: []string{"oc", "--context=x", "auth", "can-i", "get", "pods/log", "-n", "prod"}}
	if got := kubetest.CanI(nil)(0, c); got != yes {
		t.Errorf("answered %+v, want yes", got)
	}
}

// TestCanIPassesOtherCallsToRest: a call that is no probe goes to rest (or gets the zero
// Reply with a nil rest), including `auth can-i` with too few tokens after it.
func TestCanIPassesOtherCallsToRest(t *testing.T) {
	rest := func(n int, c runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: c.String(), Code: n} }
	s := kubetest.CanI(rest, kubetest.Probe{})
	for _, argv := range [][]string{
		{"kubectl", "get", "pods"},
		{"kubectl", "auth", "can-i"},
		{"kubectl", "auth", "can-i", "get"},
		{"kubectl", "auth", "whoami", "get", "pods"},
		{"auth"},
		nil,
	} {
		c := runnertest.Call{Argv: argv}
		if got := s(4, c); got != (runnertest.Reply{Stdout: c.String(), Code: 4}) {
			t.Errorf("%q answered %+v, want rest's answer", argv, got)
		}
	}
	if got := kubetest.CanI(nil)(0, runnertest.Call{Argv: []string{"kubectl", "get"}}); got != (runnertest.Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", got)
	}
}

// TestCanICopiesRefuse: editing the slice after the call does not change the script.
func TestCanICopiesRefuse(t *testing.T) {
	refuse := []kubetest.Probe{{Verb: "delete"}}
	s := kubetest.CanI(nil, refuse...)
	refuse[0].Verb = "get"
	if got := s(0, probe("delete", "pods")); got != no {
		t.Errorf("answered %+v, want the refusal as first given", got)
	}
}

// client builds a kube.Client over a Fake that runs the script.
func client(t *testing.T, s runnertest.Script) *kube.Client {
	t.Helper()
	f := &runnertest.Fake{Script: s}
	c, err := kube.New(f.Setup(io.Discard, io.Discard), kube.Config{})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	return c
}

// TestCanIThroughRbacRun: the answers are the ones rbac.Run reads, an allowed probe as nil
// and a refused one as a refusal that answers runner.ErrRefused.
func TestCanIThroughRbacRun(t *testing.T) {
	c := client(t, kubetest.CanI(nil, kubetest.Probe{Verb: "delete", Resource: "namespaces"}))
	ctx := context.Background()
	if _, err := rbac.Run(ctx, c, rbac.Probe{Verb: "get", Resource: "pods", Namespace: "prod"}); err != nil {
		t.Errorf("allowed probe = %v, want nil", err)
	}
	_, err := rbac.Run(ctx, c, rbac.Probe{Verb: "delete", Resource: "namespaces", Name: "prod"})
	if !errors.Is(err, runner.ErrRefused) {
		t.Errorf("refused probe = %v, want an error for which errors.Is(err, runner.ErrRefused) holds", err)
	}
	var re *rbac.RefusedError
	if !errors.As(err, &re) || re.Answer != "no" {
		t.Errorf("refused probe = %v, want a *rbac.RefusedError with the answer no", err)
	}
}

// TestVersionThroughServerVersion: the answer is the one kube.Client.ServerVersion reads,
// with and without the flags the client puts in front of the command.
func TestVersionThroughServerVersion(t *testing.T) {
	for _, cfg := range []kube.Config{{}, {Context: "prod"}} {
		c, err := kube.New((&runnertest.Fake{Script: kubetest.Version(nil)}).Setup(io.Discard, io.Discard), cfg)
		if err != nil {
			t.Fatalf("kube.New(%+v): %v", cfg, err)
		}
		v, _, err := c.ServerVersion(context.Background())
		if err != nil || v != (kube.Versions{Client: "v1.30.0", Server: "v1.30.0"}) {
			t.Errorf("ServerVersion with %+v = %+v, %v, want v1.30.0 on both sides", cfg, v, err)
		}
	}
}

// TestVersionPassesOtherCallsToRest: a call that is no `version -o json` goes to rest, or
// gets the zero Reply with a nil rest, `version` with other words included.
func TestVersionPassesOtherCallsToRest(t *testing.T) {
	rest := func(n int, c runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: c.String(), Code: n} }
	s := kubetest.Version(rest)
	for _, argv := range [][]string{
		{"kubectl", "get", "pods"},
		{"kubectl", "version"},
		{"kubectl", "version", "-o", "yaml"},
		{"kubectl", "version", "--client", "-o"},
		{"kubectl", "-o", "json", "version"},
		nil,
	} {
		c := runnertest.Call{Argv: argv}
		if got := s(3, c); got != (runnertest.Reply{Stdout: c.String(), Code: 3}) {
			t.Errorf("%q answered %+v, want rest's answer", argv, got)
		}
	}
	if got := kubetest.Version(nil)(0, runnertest.Call{Argv: []string{"kubectl", "get"}}); got != (runnertest.Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", got)
	}
}

// TestNamespacesThroughNamespaceState: the answer is the one kube.Client.NamespaceState
// reads as an existing namespace, with and without the flags the client puts in front.
func TestNamespacesThroughNamespaceState(t *testing.T) {
	for _, cfg := range []kube.Config{{}, {Context: "prod"}} {
		c, err := kube.New((&runnertest.Fake{Script: kubetest.Namespaces(nil)}).Setup(io.Discard, io.Discard), cfg)
		if err != nil {
			t.Fatalf("kube.New(%+v): %v", cfg, err)
		}
		state, _, err := c.NamespaceState(context.Background(), "team-a")
		if err != nil || state != kube.NamespaceExists {
			t.Errorf("NamespaceState with %+v = %v, %v, want NamespaceExists", cfg, state, err)
		}
	}
}

// TestNamespacesPassesOtherCallsToRest: a call that is no namespace read goes to rest, or
// gets the zero Reply with a nil rest: another kind, another output, no ignore flag, no
// name.
func TestNamespacesPassesOtherCallsToRest(t *testing.T) {
	rest := func(n int, c runnertest.Call) runnertest.Reply { return runnertest.Reply{Stdout: c.String(), Code: n} }
	s := kubetest.Namespaces(rest)
	for _, argv := range [][]string{
		{"kubectl", "get", "pods"},
		{"kubectl", "get", "namespaces", "--ignore-not-found", "-o", "name"},
		{"kubectl", "get", "namespace", "prod", "-o", "name"},
		{"kubectl", "get", "namespace", "prod", "--ignore-not-found", "-o", "yaml"},
		{"kubectl", "get", "namespace", "prod", "--ignore-not-found"},
		{"kubectl", "get", "namespace", "--ignore-not-found", "-o", "name"},
		{"kubectl", "get", "namespace"},
		{"kubectl", "delete", "namespace", "prod", "--ignore-not-found"},
		nil,
	} {
		c := runnertest.Call{Argv: argv}
		if got := s(2, c); got != (runnertest.Reply{Stdout: c.String(), Code: 2}) {
			t.Errorf("%q answered %+v, want rest's answer", argv, got)
		}
	}
	if got := kubetest.Namespaces(nil)(0, runnertest.Call{Argv: []string{"kubectl", "get"}}); got != (runnertest.Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", got)
	}
}

// TestScriptsChain: CanI, Namespaces and Version chained answer each of their commands and
// leave every other call to the last rest.
func TestScriptsChain(t *testing.T) {
	last := runnertest.Reply{Stdout: "last"}
	s := kubetest.CanI(kubetest.Namespaces(kubetest.Version(runnertest.Seq(last))))
	f := &runnertest.Fake{Script: s}
	c, err := kube.New(f.Setup(io.Discard, io.Discard), kube.Config{})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	ctx := context.Background()
	if _, err := rbac.Run(ctx, c, rbac.Probe{Verb: "get", Resource: "pods", Namespace: "prod"}); err != nil {
		t.Errorf("chained CanI = %v, want nil", err)
	}
	if state, _, err := c.NamespaceState(ctx, "prod"); err != nil || state != kube.NamespaceExists {
		t.Errorf("chained Namespaces = %v, %v, want NamespaceExists", state, err)
	}
	if v, _, err := c.ServerVersion(ctx); err != nil || v.Server != "v1.30.0" {
		t.Errorf("chained Version = %+v, %v, want server v1.30.0", v, err)
	}
	if got := s(0, runnertest.Call{Argv: []string{"kubectl", "get", "pods"}}); got != last {
		t.Errorf("another call answered %+v, want the last rest's reply", got)
	}
}

// runProbes makes each probe through rbac.Run on a client over a Fake and returns the calls
// the Fake recorded.
func runProbes(t *testing.T, probes ...rbac.Probe) []runnertest.Call {
	t.Helper()
	f := &runnertest.Fake{Script: kubetest.CanI(nil)}
	c, err := kube.New(f.Setup(io.Discard, io.Discard), kube.Config{Context: "prod"})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	for _, p := range probes {
		if _, err := rbac.Run(context.Background(), c, p); err != nil {
			t.Fatalf("rbac.Run(%v): %v", p, err)
		}
	}
	return f.Calls()
}

// TestAskedByThroughRbacRun: the probes rbac.Run sends are read back in the order made, with
// the verb, the resource before a slash, the name after it (empty when none), the namespace
// of `-n` and the cluster-wide flag.
func TestAskedByThroughRbacRun(t *testing.T) {
	calls := runProbes(t,
		rbac.Probe{Verb: "get", Resource: "pods", Namespace: "prod"},
		rbac.Probe{Verb: "create", Resource: "namespaces"},
		rbac.Probe{Verb: "get", Resource: "pods", Subresource: "log", Name: "web-0", Namespace: "prod"},
		rbac.Probe{Verb: "list", Resource: "pods", AllNamespaces: true},
		rbac.Probe{Verb: "delete", Resource: "namespaces", Name: "team-a"},
		rbac.Probe{Verb: "get", Resource: "pods"},
	)
	want := []kubetest.Asked{
		{Verb: "get", Resource: "pods", Namespace: "prod"},
		{Verb: "create", Resource: "namespaces", AllNamespaces: true},
		{Verb: "get", Resource: "pods", Name: "web-0", Namespace: "prod"},
		{Verb: "list", Resource: "pods", AllNamespaces: true},
		{Verb: "delete", Resource: "namespaces", Name: "team-a", Namespace: "team-a"},
		{Verb: "get", Resource: "pods"},
	}
	if got := kubetest.AskedBy(calls); !slices.Equal(got, want) {
		t.Errorf("AskedBy = %+v, want %+v", got, want)
	}
}

// TestAskedBySkipsOtherCalls: a call that is no probe is skipped wherever it stands, a
// trailing `-n` with no name gives no namespace, and no probes give nil.
func TestAskedBySkipsOtherCalls(t *testing.T) {
	calls := []runnertest.Call{
		{Argv: []string{"kubectl", "get", "pods"}},
		{Argv: []string{"kubectl", "auth", "can-i", "get", "pods", "-n"}},
		{Argv: []string{"kubectl", "apply", "-f", "-"}},
		{Argv: []string{"kubectl", "auth", "can-i", "get"}},
		{Argv: []string{"kubectl", "auth", "can-i", "list", "secrets/db", "-n", "a", "--all-namespaces"}},
	}
	want := []kubetest.Asked{
		{Verb: "get", Resource: "pods"},
		{Verb: "list", Resource: "secrets", Name: "db", Namespace: "a", AllNamespaces: true},
	}
	if got := kubetest.AskedBy(calls); !slices.Equal(got, want) {
		t.Errorf("AskedBy = %+v, want %+v", got, want)
	}
	if got := kubetest.AskedBy(calls[:1]); got != nil {
		t.Errorf("AskedBy of no probes = %+v, want nil", got)
	}
	if got := kubetest.AskedBy(nil); got != nil {
		t.Errorf("AskedBy(nil) = %+v, want nil", got)
	}
}

// TestAfterThroughRbacRun: the calls after the leading probes rbac.Run made are the ones
// that came next, a probe after another call stays, and the result is a copy.
func TestAfterThroughRbacRun(t *testing.T) {
	f := &runnertest.Fake{Script: kubetest.CanI(kubetest.Namespaces(nil))}
	c, err := kube.New(f.Setup(io.Discard, io.Discard), kube.Config{})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	ctx := context.Background()
	for _, p := range []rbac.Probe{{Verb: "get", Resource: "pods"}, {Verb: "create", Resource: "pods"}} {
		if _, err := rbac.Run(ctx, c, p); err != nil {
			t.Fatalf("rbac.Run: %v", err)
		}
	}
	if _, _, err := c.NamespaceState(ctx, "prod"); err != nil {
		t.Fatalf("NamespaceState: %v", err)
	}
	if _, err := rbac.Run(ctx, c, rbac.Probe{Verb: "delete", Resource: "pods"}); err != nil {
		t.Fatalf("rbac.Run: %v", err)
	}
	after := kubetest.After(f.Calls())
	if len(after) != 2 || !after[0].HasTokens("get", "namespace", "prod") || !after[1].HasTokens("auth", "can-i", "delete") {
		t.Errorf("After = %v, want the namespace read and the late probe", after)
	}
	after[0].Argv[0] = "changed"
	if f.Calls()[2].Argv[0] != "kubectl" {
		t.Error("editing a returned call changed the record")
	}
}

// TestAfterEdges: only probes give none, no probes at the start give every call, and no
// calls give none.
func TestAfterEdges(t *testing.T) {
	probe := runnertest.Call{Argv: []string{"kubectl", "auth", "can-i", "get", "pods"}}
	other := runnertest.Call{Argv: []string{"kubectl", "get", "pods"}}
	if got := kubetest.After([]runnertest.Call{probe, probe}); len(got) != 0 {
		t.Errorf("After of only probes = %v, want none", got)
	}
	if got := kubetest.After([]runnertest.Call{other, probe}); len(got) != 2 {
		t.Errorf("After with no leading probe = %v, want every call", got)
	}
	if got := kubetest.After(nil); len(got) != 0 {
		t.Errorf("After(nil) = %v, want none", got)
	}
}

// TestFailThroughClient: a Fail reply is a command that ran and failed to the kube client:
// the server version read answers ErrUnanswered and keeps the exit code and the text.
func TestFailThroughClient(t *testing.T) {
	c := client(t, runnertest.Seq(runnertest.Fail("Unable to connect to the server\n", runnertest.Exit("exit status 1", 7))))
	_, _, err := c.ServerVersion(context.Background())
	var e *runner.Error
	if !errors.Is(err, runner.ErrUnanswered) || !errors.As(err, &e) || e.Code != 7 ||
		!strings.Contains(e.Stderr, "Unable to connect") {
		t.Errorf("ServerVersion = %v, want ErrUnanswered with code 7 and the text", err)
	}
}
