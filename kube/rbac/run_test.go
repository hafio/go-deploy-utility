package rbac

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// marker stands for a value a refusal must not echo.
const marker = "hunter2"

// runRig is a kube.Client over a fake that answers every call with one reply, with two
// buffers as the client's writers.
type runRig struct {
	client *kube.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRunRig builds a Client over a fake that answers every call with reply.
func newRunRig(t *testing.T, reply runnertest.Reply) runRig {
	t.Helper()
	r := runRig{
		fake:   &runnertest.Fake{Script: func(int, runnertest.Call) runnertest.Reply { return reply }},
		stdout: &bytes.Buffer{},
		stderr: &bytes.Buffer{},
	}
	c, err := kube.New(r.fake.Setup(r.stdout, r.stderr), kube.Config{})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	r.client = c
	return r
}

// asRunnerError is err as the *runner.Error Run builds.
func asRunnerError(t *testing.T, err error) *runner.Error {
	t.Helper()
	var e *runner.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a *runner.Error", err)
	}
	return e
}

// TestRunArgv: each probe shape is asked as CanI asks it, after the program, with a named
// namespace asked in itself, and the Result names the command.
func TestRunArgv(t *testing.T) {
	for _, c := range []struct {
		name string
		p    Probe
		want []string
	}{
		{"namespaced", Probe{Verb: "create", Resource: "secrets", Namespace: "solace"},
			[]string{"auth", "can-i", "create", "secrets", "-n", "solace"}},
		{"current namespace", Probe{Verb: "create", Resource: "deployments"},
			[]string{"auth", "can-i", "create", "deployments"}},
		{"cluster-scoped", Probe{Verb: "create", Resource: "customresourcedefinitions"},
			[]string{"auth", "can-i", "create", "customresourcedefinitions", "--all-namespaces"}},
		{"cluster-wide", Probe{Verb: "list", Resource: "pubsubpluseventbrokers.pubsubplus.solace.com", AllNamespaces: true},
			[]string{"auth", "can-i", "list", "pubsubpluseventbrokers.pubsubplus.solace.com", "--all-namespaces"}},
		{"named object", Probe{Verb: "bind", Resource: "clusterroles", Name: "op-role"},
			[]string{"auth", "can-i", "bind", "clusterroles/op-role", "--all-namespaces"}},
		{"subresource", Probe{Verb: "get", Resource: "pods", Subresource: "log", Namespace: "prod"},
			[]string{"auth", "can-i", "get", "pods", "--subresource", "log", "-n", "prod"}},
		{"named namespace", Probe{Verb: "delete", Resource: "namespaces", Name: "demo"},
			[]string{"auth", "can-i", "delete", "namespaces/demo", "-n", "demo"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRunRig(t, runnertest.Reply{Stdout: "yes\n"})
			res, err := Run(context.Background(), r.client, c.p)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			want := append([]string{"kubectl"}, c.want...)
			if calls := r.fake.Calls(); len(calls) != 1 || !slices.Equal(calls[0].Argv, want) {
				t.Errorf("commands = %v, want one %q", calls, want)
			}
			runnertest.AssertResult(t, res, want)
		})
	}
}

// TestRunReadsTheVerdict: a yes passes, also under a warning printed above it; a warning
// above a refusal does not hide it.
func TestRunReadsTheVerdict(t *testing.T) {
	const warn = "Warning: resource 'namespaces' is not namespace scoped\n"
	p := Probe{Verb: "create", Resource: "secrets", Namespace: "solace"}
	for _, stdout := range []string{"yes\n", "yes\r\n", warn + "yes\n"} {
		r := newRunRig(t, runnertest.Reply{Stdout: stdout})
		if _, err := Run(context.Background(), r.client, p); err != nil {
			t.Errorf("stdout %q: Run = %v, want nil", stdout, err)
		}
	}
	r := newRunRig(t, runnertest.Reply{Stdout: warn + "no\n", Code: 1})
	_, err := Run(context.Background(), r.client, p)
	var refused *RefusedError
	if !errors.As(err, &refused) || refused.Answer != "no" || refused.Probe != p {
		t.Errorf("a warned no: err = %v, want a *RefusedError answering no", err)
	}
}

// TestRunDeniedIsRefusedBothWays: kubectl exits 1 on "no", which is still an answer: a
// *RefusedError that errors.As finds and errors.Is reads as runner.ErrRefused, in each of
// kubectl's spellings.
func TestRunDeniedIsRefusedBothWays(t *testing.T) {
	p := Probe{Verb: "delete", Resource: "pods", Namespace: "solace"}
	for _, answer := range []string{"no", "no - RBAC: access denied", "no (no RBAC policy matched)"} {
		t.Run(answer, func(t *testing.T) {
			r := newRunRig(t, runnertest.Reply{Stdout: answer + "\n", Code: 1})
			res, err := Run(context.Background(), r.client, p)
			var refused *RefusedError
			if !errors.As(err, &refused) || refused.Answer != answer || refused.Probe != p {
				t.Fatalf("err = %v, want a *RefusedError answering %q", err, answer)
			}
			if !errors.Is(err, runner.ErrRefused) {
				t.Errorf("errors.Is(err, runner.ErrRefused) = false for %v", err)
			}
			if errors.Is(err, runner.ErrUnanswered) {
				t.Errorf("a refusal is an answer, not ErrUnanswered: %v", err)
			}
			if res.ExitCode != 1 {
				t.Errorf("Result.ExitCode = %d, want 1", res.ExitCode)
			}
		})
	}
}

// TestPreflightRefusalIsARefusedError carries solmq-conn-util's (B) k8s
// TestPreflightRefusalIsARefusedError onto Run: a refusal -- in any of kubectl's
// spellings, and even though kubectl exits non-zero with it -- is a *RefusedError, which
// is what lets a caller degrade a guard only when the identity merely lacks a grant. A
// probe nobody could answer is not one and keeps its log-in advice. The advice names the
// binding that can actually grant the permission: a role binding for a namespaced kind, a
// cluster role binding for a cluster-scoped one, since a role binding cannot reach outside
// its namespace; a named namespace is asked in itself.
func TestPreflightRefusalIsARefusedError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		reply    runnertest.Reply
		p        Probe
		refusal  bool
		contains []string
		absent   string
	}{
		{"namespaced refusal", runnertest.Reply{Stdout: "no\n", Code: 1},
			Probe{Verb: "create", Resource: "secrets", Namespace: "solace"},
			true, []string{`not allowed to create secrets in namespace "solace"`, "a role binding granting"}, "cluster role binding"},
		{"reasoned refusal with kubectl's exit status", runnertest.Reply{Stdout: "no - RBAC: access denied\n", Code: 1},
			Probe{Verb: "create", Resource: "secrets", Namespace: "solace"},
			true, []string{"not allowed to create secrets"}, "log in or select"},
		{"cluster-scoped refusal", runnertest.Reply{Stdout: "no\n", Code: 1},
			Probe{Verb: "delete", Resource: "namespaces"},
			true, []string{"not allowed to delete namespaces in the cluster", "a cluster role binding granting"}, ""},
		{"named namespace refusal", runnertest.Reply{Stdout: "no\n", Code: 1},
			Probe{Verb: "delete", Resource: "namespaces", Name: "demo"},
			true, []string{`not allowed to delete namespaces/demo in namespace "demo"`, "a role binding granting delete"}, "cluster role binding"},
		{"cluster-wide question about a namespaced kind", runnertest.Reply{Stdout: "no\n", Code: 1},
			Probe{Verb: "list", Resource: "pubsubpluseventbrokers.pubsubplus.solace.com", AllNamespaces: true},
			true, []string{"in the cluster", "a cluster role binding granting list"}, ""},
		{"no answer at all", runnertest.Reply{Stderr: "error: connection refused\n", Code: 1},
			Probe{Verb: "create", Resource: "secrets", Namespace: "solace"},
			false, []string{"cannot check permission", "log in or select a working context first"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRunRig(t, tc.reply)
			_, err := Run(context.Background(), r.client, tc.p)
			if err == nil {
				t.Fatal("the probe must fail")
			}
			var refused *RefusedError
			if got := errors.As(err, &refused); got != tc.refusal {
				t.Errorf("errors.As(err, *RefusedError) = %v, want %v (err: %v)", got, tc.refusal, err)
			}
			if got := errors.Is(err, runner.ErrRefused); got != tc.refusal {
				t.Errorf("errors.Is(err, runner.ErrRefused) = %v, want %v (err: %v)", got, tc.refusal, err)
			}
			for _, w := range tc.contains {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error = %v, want it to contain %q", err, w)
				}
			}
			if tc.absent != "" && strings.Contains(err.Error(), tc.absent) {
				t.Errorf("error = %v, must not contain %q", err, tc.absent)
			}
		})
	}
}

// TestRunRefusesBeforeRunning: each argument outside its rule is refused as ErrNotStarted
// with code -1 and the not-run Result, nothing runs, and the value is not shown.
func TestRunRefusesBeforeRunning(t *testing.T) {
	ok := Probe{Verb: "get", Resource: "pods", Namespace: "solace"}
	with := func(f func(*Probe)) Probe { p := ok; f(&p); return p }
	for _, tc := range []struct {
		name string
		nilC bool
		p    Probe
		want string
	}{
		{name: "nil client", nilC: true, p: ok, want: "no kube.Client"},
		{name: "empty verb", p: with(func(p *Probe) { p.Verb = "" }), want: "Probe.Verb"},
		{name: "verb with a digit", p: with(func(p *Probe) { p.Verb = marker }), want: "Probe.Verb"},
		{name: "upper-case verb", p: with(func(p *Probe) { p.Verb = "Get" }), want: "Probe.Verb"},
		{name: "verb that adds a flag", p: with(func(p *Probe) { p.Verb = "get;" + marker }), want: "Probe.Verb"},
		{name: "empty resource", p: with(func(p *Probe) { p.Resource = "" }), want: "Probe.Resource"},
		{name: "upper-case resource", p: with(func(p *Probe) { p.Resource = "Pods" + marker }), want: "Probe.Resource"},
		{name: "resource with a slash", p: with(func(p *Probe) { p.Resource = "pods/" + marker }), want: "Probe.Resource"},
		{name: "resource that starts with a dash", p: with(func(p *Probe) { p.Resource = "-" + marker }), want: "Probe.Resource"},
		{name: "name with a slash", p: with(func(p *Probe) { p.Name = marker + "/log" }), want: "Probe.Name"},
		{name: "name that starts with a dash", p: with(func(p *Probe) { p.Name = "-" + marker }), want: "Probe.Name"},
		{name: "name with a space", p: with(func(p *Probe) { p.Name = marker + " x" }), want: "Probe.Name"},
		{name: "name with a shell character", p: with(func(p *Probe) { p.Name = marker + ";x" }), want: "Probe.Name"},
		{name: "subresource with a digit", p: with(func(p *Probe) { p.Subresource = marker }), want: "Probe.Subresource"},
		{name: "upper-case subresource", p: with(func(p *Probe) { p.Subresource = "Log" }), want: "Probe.Subresource"},
		{name: "namespace that is no label", p: with(func(p *Probe) { p.Namespace = marker + "_x" }), want: "Probe.Namespace"},
		{name: "upper-case namespace", p: with(func(p *Probe) { p.Namespace = "Solace" }), want: "Probe.Namespace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRunRig(t, runnertest.Reply{Stdout: "yes\n"})
			c := r.client
			if tc.nilC {
				c = nil
			}
			res, err := Run(context.Background(), c, tc.p)
			if !errors.Is(err, runner.ErrNotStarted) {
				t.Fatalf("err = %v, want kind ErrNotStarted", err)
			}
			if e := asRunnerError(t, err); e.Code != -1 || e.Op != "auth can-i" {
				t.Errorf("Code = %d, Op = %q, want -1 and \"auth can-i\"", e.Code, e.Op)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %q, want it to name %q", err, tc.want)
			}
			if strings.Contains(err.Error(), marker) {
				t.Errorf("err = %q, which shows the refused value", err)
			}
			if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
				t.Errorf("Result = %+v, want the not-run one", res)
			}
			if calls := r.fake.Calls(); len(calls) != 0 {
				t.Errorf("%d commands ran, want none: %v", len(calls), calls)
			}
		})
	}
}

// TestRunNoVerdictIsUnanswered: a command that exited non-zero with no verdict (an expired
// login) is ErrUnanswered with the code and stderr kept, the login hint, and kubectl's own
// words once, whatever kind the client gave the failure (a Forbidden line is ErrRefused
// there).
func TestRunNoVerdictIsUnanswered(t *testing.T) {
	p := Probe{Verb: "create", Resource: "secrets", Namespace: "solace"}
	for _, tc := range []struct {
		name, stderr, words string
	}{
		{"expired login", "error: You must be logged in to the server (Unauthorized)\n", "Unauthorized"},
		{"forbidden read of the review", "Error from server (Forbidden): selfsubjectaccessreviews is forbidden\n", "selfsubjectaccessreviews is forbidden"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRunRig(t, runnertest.Reply{Stderr: tc.stderr, Code: 1})
			res, err := Run(context.Background(), r.client, p)
			if !errors.Is(err, runner.ErrUnanswered) || errors.Is(err, runner.ErrRefused) {
				t.Fatalf("err = %v, want ErrUnanswered only", err)
			}
			var refused *RefusedError
			if errors.As(err, &refused) {
				t.Errorf("no verdict is not a refusal: %v", err)
			}
			e := asRunnerError(t, err)
			if e.Op != "auth can-i" || e.Code != 1 || e.Stderr != tc.stderr {
				t.Errorf("Op = %q, Code = %d, Stderr = %q, want \"auth can-i\", 1 and the stderr kept", e.Op, e.Code, e.Stderr)
			}
			for _, w := range []string{`cannot check permission to create secrets in namespace "solace"`,
				"log in or select a working context first", "oc login", "configured command"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, want it to contain %q", err, w)
				}
			}
			if n := strings.Count(err.Error(), tc.words); n != 1 {
				t.Errorf("kubectl's words %q appear %d times in %q, want once", tc.words, n, err)
			}
			if res.ExitCode != 1 {
				t.Errorf("Result.ExitCode = %d, want 1", res.ExitCode)
			}
		})
	}
}

// TestRunExitZeroWithoutAYesIsUnanswered: a wrapper changed the output, so the answer is
// not trusted as a permission.
func TestRunExitZeroWithoutAYesIsUnanswered(t *testing.T) {
	for _, stdout := range []string{"maybe\n", "", "Warning: only\n"} {
		r := newRunRig(t, runnertest.Reply{Stdout: stdout})
		_, err := Run(context.Background(), r.client, Probe{Verb: "get", Resource: "pods"})
		if !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("stdout %q: err = %v, want ErrUnanswered", stdout, err)
			continue
		}
		if want := "could not read the answer to `auth can-i get pods` (got " + fmt.Sprintf("%q", Answer(stdout)) + ")"; !strings.Contains(err.Error(), want) {
			t.Errorf("stdout %q: err = %q, want it to contain %q", stdout, err, want)
		}
		if e := asRunnerError(t, err); e.Op != "auth can-i" {
			t.Errorf("Op = %q, want \"auth can-i\"", e.Op)
		}
	}
}

// TestRunEchoIsReturnedUnchanged: under runner.Echo nothing runs and there is no answer,
// which the client reports as ErrUnanswered; Run returns that as it is, with no login hint.
func TestRunEchoIsReturnedUnchanged(t *testing.T) {
	var echoed bytes.Buffer
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &echoed}, Stdout: io.Discard, Stderr: io.Discard}, kube.Config{})
	if err != nil {
		t.Fatalf("kube.New: %v", err)
	}
	_, err = Run(context.Background(), c, Probe{Verb: "get", Resource: "pods"})
	if !errors.Is(err, runner.ErrUnanswered) {
		t.Fatalf("err = %v, want ErrUnanswered", err)
	}
	for _, bad := range []string{"cannot check permission", "log in or select"} {
		if strings.Contains(err.Error(), bad) {
			t.Errorf("err = %q, which carries the login hint %q for a command that never ran", err, bad)
		}
	}
	if !strings.Contains(echoed.String(), "kubectl auth can-i get pods") {
		t.Errorf("echoed %q, want the command", echoed.String())
	}
}

// TestRunCancelledContextIsReturnedUnchanged: a context that has ended starts nothing, and
// the client's error is not blamed on the login.
func TestRunCancelledContextIsReturnedUnchanged(t *testing.T) {
	done, cancel := context.WithCancel(context.Background())
	cancel()
	r := newRunRig(t, runnertest.Reply{Stdout: "yes\n"})
	res, err := Run(done, r.client, Probe{Verb: "get", Resource: "pods"})
	if !errors.Is(err, runner.ErrNotStarted) || !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want ErrNotStarted wrapping context.Canceled", err)
	}
	if strings.Contains(err.Error(), "log in or select") {
		t.Errorf("err = %q, which carries the login hint", err)
	}
	if res.ExitCode > 0 {
		t.Errorf("Result.ExitCode = %d, want none", res.ExitCode)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran under a done context, want none: %v", len(calls), calls)
	}
}

// TestRunKeepsBothStreamsOffTheWriters: the verdict is read, never printed, and kubectl's
// warning (it says the namespace resource is not namespace scoped each time) does not
// reach the terminal; the client's own writers are untouched.
func TestRunKeepsBothStreamsOffTheWriters(t *testing.T) {
	const warn = "resource 'namespaces' is not namespace scoped\n"
	for _, reply := range []runnertest.Reply{
		{Stdout: "yes\n", Stderr: warn},
		{Stdout: "no\n", Stderr: warn, Code: 1},
		{Stderr: warn, Code: 1},
	} {
		r := newRunRig(t, reply)
		_, _ = Run(context.Background(), r.client, Probe{Verb: "delete", Resource: "namespaces", Name: "demo"})
		if r.stdout.Len() != 0 || r.stderr.Len() != 0 {
			t.Errorf("reply %+v: the writers got stdout %q and stderr %q, want neither", reply, r.stdout, r.stderr)
		}
		if calls := r.fake.Calls(); len(calls) != 1 || calls[0].Stdout == nil || calls[0].Stderr == nil {
			t.Errorf("reply %+v: calls = %v, want one with both streams captured", reply, calls)
		}
	}
}

// TestRefusedErrorIs: a *RefusedError is runner.ErrRefused, also wrapped, and no other
// kind.
func TestRefusedErrorIs(t *testing.T) {
	err := error(&RefusedError{Probe: Probe{Verb: "get", Resource: "pods"}, Answer: "no"})
	if !errors.Is(err, runner.ErrRefused) || !errors.Is(fmt.Errorf("preflight: %w", err), runner.ErrRefused) {
		t.Errorf("errors.Is(%v, runner.ErrRefused) = false", err)
	}
	for _, other := range []error{runner.ErrNotFound, runner.ErrUnanswered, runner.ErrNotStarted, io.EOF} {
		if errors.Is(err, other) {
			t.Errorf("errors.Is(%v, %v) = true", err, other)
		}
	}
}
