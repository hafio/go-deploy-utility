package main

import (
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube/kubetest"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// kubeScript answers what a healthy cluster answers: a current context, and a server that
// reports its version. The rules come first.
func kubeScript(rules ...runnertest.Rule) runnertest.Script {
	rules = append(rules, answer("minikube\n", "config", "current-context"))
	return kubetest.Version(runnertest.Match(nil, rules...))
}

func TestDeployKubernetes(t *testing.T) {
	r := newRig(t, kubeScript(), false, "")
	stderr := r.code(r.run("deploy", "--platform", "kubernetes", "--env", r.sampleFile()), 0)
	r.ran([]string{"config", "current-context"}, []string{"version"}, []string{"apply"},
		[]string{"rollout", "status", "deployment/hello"})
	art, err := sample(t).kubeArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	apply := r.call("apply")
	if string(apply.Stdin) != string(art.Stream) {
		t.Errorf("apply read another manifest on stdin than the one rendered")
	}
	for _, a := range apply.Argv {
		if strings.Contains(a, "kind:") {
			t.Errorf("the manifest is on argv: %q", apply.Argv)
		}
	}
	if !r.call("rollout", "status").HasTokens("-n", "apps") {
		t.Errorf("the rollout wait does not name the namespace: %q", r.call("rollout", "status").Argv)
	}
	if !r.call("apply").HasToken("--context=minikube") {
		t.Errorf("a command is not pinned to the context read first: %q", r.call("apply").Argv)
	}
	mustHold(t, "stderr", stderr, "[info] kubernetes context: minikube", "[ ok ] the cluster answers",
		"[ ok ] deployment/hello is rolled out")
	r.secretNever()
}

func TestDeployKubernetesWithoutAContext(t *testing.T) {
	r := newRig(t, kubeScript(fail("error: current-context is not set", "config", "current-context")), false, "")
	stderr := r.code(r.run("deploy", "--platform", "kubernetes", "--env", r.sampleFile()), 0)
	mustHold(t, "stderr", stderr, "[info] no current kubeconfig context, so kubectl runs unpinned (in a pod that is its service account)")
	for _, a := range r.call("apply").Argv {
		if strings.HasPrefix(a, "--context") {
			t.Errorf("a command is pinned although there is no context: %q", r.call("apply").Argv)
		}
	}
}

func TestDeployKubernetesNamesAContext(t *testing.T) {
	r := newRig(t, kubeScript(), false, "")
	env := r.sampleFile("  contextFile: \"\"\n  context: \"\"", "  contextFile: \"\"\n  context: \"prod\"")
	r.code(r.run("deploy", "--platform", "kubernetes", "--env", env), 0)
	r.never("config", "current-context")
	if !r.call("apply").HasToken("--context=prod") {
		t.Errorf("apply is not pinned to the named context: %q", r.call("apply").Argv)
	}
}

func TestDeployKubernetesWaitRefusedIsAWarning(t *testing.T) {
	forbidden := fail(`Error from server (Forbidden): deployments.apps "hello" is forbidden: cannot get`, "rollout", "status")
	r := newRig(t, kubeScript(forbidden), false, "")
	stderr := r.code(r.run("deploy", "--platform", "kubernetes", "--env", r.sampleFile()), 0)
	mustHold(t, "stderr", stderr, "[warn] the wait for deployment/hello to roll out was refused")
	r.ran([]string{"apply"})
}

func TestDeployKubernetesFailures(t *testing.T) {
	cases := map[string]struct {
		rule   runnertest.Rule
		want   string
		noCall []string
	}{
		"the context is unreadable": {fail("error: invalid configuration", "config", "current-context"),
			"the kubeconfig context could not be read", []string{"apply"}},
		"the cluster does not answer": {fail("Unable to connect to the server", "version"), "cluster", []string{"apply"}},
		"apply fails":                 {fail("admission webhook denied the request", "apply"), "deploy kubernetes:", []string{"rollout"}},
		"the rollout does not finish": {fail("error: timed out waiting for the condition", "rollout", "status"),
			"deployment/hello did not finish rolling out", nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			script := runnertest.Match(kubeScript(), c.rule)
			r := newRig(t, script, false, "")
			stderr := r.code(r.run("deploy", "--platform", "kubernetes", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail] ", c.want)
			if c.noCall != nil {
				r.never(c.noCall...)
			}
			r.secretNever()
		})
	}
}

func TestDeployKubernetesRefusesBeforeAnyCall(t *testing.T) {
	r := newRig(t, kubeScript(), false, "")
	env := r.sampleFile(`extraHosts:
- ip: "10.0.0.5"`, `extraHosts:
- ip: "host-gateway"`)
	stderr := r.code(r.run("deploy", "--platform", "kubernetes", "--env", env), 2)
	mustHold(t, "stderr", stderr, "kubernetes: the env file cannot be applied:", "extraHosts")
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls ran for a file that cannot be applied:\n%s", n, r.fake.Dump())
	}
}

func TestRemoveKubernetes(t *testing.T) {
	r := newRig(t, kubeScript(), true, "yes\n")
	stderr := r.code(r.run("remove", "--platform", "kubernetes", "--env", r.sampleFile()), 0)
	r.ran([]string{"config", "current-context"}, []string{"version"}, []string{"delete"})
	del := r.call("delete")
	if !del.HasToken("--ignore-not-found") || !del.HasToken("-f") {
		t.Errorf("delete = %q, want the manifest's objects on stdin and --ignore-not-found", del.Argv)
	}
	if strings.Contains(string(del.Stdin), "aGVsbG8") || strings.Contains(string(del.Stdin), "\ndata:") {
		t.Errorf("the delete stream holds Secret data:\n%s", del.Stdin)
	}
	for _, kind := range []string{"kind: Secret", "kind: Deployment", "kind: Service"} {
		if !strings.Contains(string(del.Stdin), kind) {
			t.Errorf("the delete stream lacks %q:\n%s", kind, del.Stdin)
		}
	}
	if strings.Contains(string(del.Stdin), "kind: Namespace") {
		t.Error("the delete stream names the namespace, which a remove leaves alone")
	}
	mustHold(t, "stderr", stderr, "[ ok ] hello is removed; namespace apps is left as it was")
}

func TestRemoveKubernetesFailures(t *testing.T) {
	cases := map[string]struct {
		rule runnertest.Rule
		want string
	}{
		"the context is unreadable":   {fail("error: invalid configuration", "config", "current-context"), "the kubeconfig context could not be read"},
		"the cluster does not answer": {fail("Unable to connect to the server", "version"), "cluster"},
		"delete fails":                {fail("Error from server (Forbidden): is forbidden", "delete"), "remove kubernetes:"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Match(kubeScript(), c.rule), true, "yes\n")
			stderr := r.code(r.run("remove", "--platform", "kubernetes", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail] ", c.want)
		})
	}
}
