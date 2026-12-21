package kube_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// marker stands for a value a refusal must not echo: a context, a path, a name, a
// manifest's data.
const marker = "hunter2"

// forbidden is kubectl's RBAC refusal as it prints it.
const forbidden = "Error from server (Forbidden): namespaces is forbidden: User \"u\" cannot get resource\n"

// rig is a Client over a fake with two buffers as its writers.
type rig struct {
	client *kube.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Client from cfg over a fake that answers from script (nil answers
// every call with exit 0 and no output).
func newRig(t *testing.T, cfg kube.Config, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := kube.New(r.fake.Setup(r.stdout, r.stderr), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.client = c
	return r
}

// always answers every call with r.
func always(r runnertest.Reply) func(int, runnertest.Call) runnertest.Reply {
	return func(int, runnertest.Call) runnertest.Reply { return r }
}

// asError is err as the *runner.Error every failure of the Client is.
func asError(t *testing.T, err error) *runner.Error {
	t.Helper()
	var e *runner.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a *runner.Error", err)
	}
	return e
}

// kc is the argv of a kubectl call.
func kc(tail ...string) []string { return append([]string{"kubectl"}, tail...) }

// assertArgvs fails t unless the fake saw exactly the commands want, in order, and res
// describes the last of them.
func assertArgvs(t *testing.T, r rig, res runner.Result, want ...[]string) {
	t.Helper()
	calls := r.fake.Calls()
	if len(calls) != len(want) {
		t.Fatalf("%d commands ran, want %d: %v", len(calls), len(want), calls)
	}
	for i, c := range calls {
		if !slices.Equal(c.Argv, want[i]) {
			t.Errorf("command %d argv = %q, want %q", i, c.Argv, want[i])
		}
	}
	runnertest.AssertResult(t, res, want[len(want)-1])
}

// assertRefused fails t unless err is a refusal: kind ErrNotStarted, code -1, no command
// ran, and res says so.
func assertRefused(t *testing.T, r rig, res runner.Result, err error) {
	t.Helper()
	if !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("err = %v, want kind ErrNotStarted", err)
	} else if e := asError(t, err); e.Code != -1 {
		t.Errorf("Error.Code = %d, want -1", e.Code)
	}
	if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// assertDoneContext fails t unless a context that had already ended stopped the command
// before it started: kind ErrNotStarted and no command run. The Result names the command
// that did not start, so it is not the one assertRefused wants.
func assertDoneContext(t *testing.T, r rig, err error) {
	t.Helper()
	if !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrTimedOut) {
		t.Errorf("done context: err = %v, want kind ErrNotStarted only", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran under a done context, want none: %v", len(calls), calls)
	}
}

// assertNoMarker fails t when the error text shows the refused value.
func assertNoMarker(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), marker) {
		t.Errorf("err = %q, which shows the refused value", err)
	}
}

// configMap is a small document of the given name in the given namespace.
func configMap(name, ns string) string {
	return "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: " + name + "\n  namespace: " + ns +
		"\ndata:\n  a: b\n"
}

// bigMap is a ConfigMap document of exactly size bytes, final newline counted.
func bigMap(name string, size int) string {
	head := "kind: ConfigMap\nmetadata:\n  name: " + name + "\ndata:\n  k: "
	return head + strings.Repeat("a", size-len(head)-1) + "\n"
}

// TestNewRefusesBadConfig: each Config field outside its rule is refused with the plain
// error, no Client, and no value shown.
func TestNewRefusesBadConfig(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  kube.Config
		want string
	}{
		{"cli leading dash", kube.Config{CLI: "-" + marker}, "Config.CLI"},
		{"cli wrapper", kube.Config{CLI: "sudo"}, "Config.CLI"},
		{"cli relative path", kube.Config{CLI: "bin/" + marker}, "Config.CLI"},
		{"kubeconfig with a leading tilde", kube.Config{ContextFile: "~/" + marker}, "Config.ContextFile"},
		{"kubeconfig with a leading dash", kube.Config{ContextFile: "-" + marker}, "Config.ContextFile"},
		{"kubeconfig with a control character", kube.Config{ContextFile: "/k/" + marker + "\x07"}, "Config.ContextFile"},
		{"kubeconfig with whitespace", kube.Config{ContextFile: "/k/" + marker + " x"}, "Config.ContextFile"},
		{"context with a leading dash", kube.Config{Context: "-" + marker}, "Config.Context"},
		{"context with whitespace", kube.Config{Context: marker + " x"}, "Config.Context"},
		{"context with a shell character", kube.Config{Context: marker + ";x"}, "Config.Context"},
		{"context with a control character", kube.Config{Context: marker + "\n"}, "Config.Context"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{}
			c, err := kube.New(fake.Setup(nil, nil), tt.cfg)
			if err == nil || c != nil {
				t.Fatalf("New = %v, %v, want a refusal and no Client", c, err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to name %s", err, tt.want)
			}
			assertNoMarker(t, err)
			var re *runner.Error
			if errors.As(err, &re) {
				t.Errorf("err = %v, want the plain error and not a *runner.Error", err)
			}
		})
	}
}

// TestConfigCheck: each row of Config.Check. The CLI, a ContextFile with a leading dash and
// the Context are a *clientcore.ConfigError with the field and the whole text of what New
// returns; a ContextFile that charset.CheckHostPath refuses stays that check's plain
// error; an accepted Config is nil; no value is shown.
func TestConfigCheck(t *testing.T) {
	const (
		dash    = "Config.ContextFile starts with '-', which kubectl would read as a flag (the value is not shown)"
		ctxRule = "Config.Context is not a context name: one word with no whitespace, control or shell " +
			"character, not starting with '-' (the value is not shown)"
	)
	for _, tt := range []struct {
		name  string
		cfg   kube.Config
		field string // the ConfigError's Field; empty for a plain error or none
		want  string // the whole text; empty when the Config is accepted
		part  string // part of a plain error's text, when want is empty and the Config is refused
	}{
		{"empty", kube.Config{}, "", "", ""},
		{"kubectl", kube.Config{CLI: "kubectl"}, "", "", ""},
		{"oc", kube.Config{CLI: "oc"}, "", "", ""},
		{"cli other program", kube.Config{CLI: "microk8s.kubectl"}, "", "", ""},
		{"cli absolute", kube.Config{CLI: "/opt/bin/kubectl"}, "", "", ""},
		{"cli with a space", kube.Config{CLI: "/opt/Program Files/kubectl"}, "", "", ""},
		{"cli drive letter", kube.Config{CLI: `C:\Program Files\Kubernetes\kubectl.exe`}, "CLI",
			"Config.CLI is a drive-letter or UNC path, which is not supported; give an absolute path that starts " +
				"with '/', or a bare program name (the value is not shown)", ""},
		{"cli leading dash", kube.Config{CLI: "-" + marker}, "CLI",
			"Config.CLI starts with '-', which would be read as a flag (the value is not shown)", ""},
		{"cli two words", kube.Config{CLI: marker + " x"}, "CLI",
			"Config.CLI is not one word: no whitespace, control, invisible or shell character, and no leading " +
				"'~' (the value is not shown)", ""},
		{"cli wrapper", kube.Config{CLI: "Doas"}, "CLI",
			"Config.CLI is a privilege-escalation wrapper, which is never run in front of a tool's commands; " +
				"run the tool itself under it instead (the value is not shown)", ""},
		{"kubeconfig", kube.Config{ContextFile: "/k/config"}, "", "", ""},
		{"kubeconfig with a leading tilde", kube.Config{ContextFile: "~/" + marker}, "", "", "Config.ContextFile"},
		{"kubeconfig with a control character", kube.Config{ContextFile: "/k/" + marker + "\x07"}, "", "", "Config.ContextFile"},
		{"kubeconfig with a leading dash", kube.Config{ContextFile: "-" + marker}, "ContextFile", dash, ""},
		{"context", kube.Config{Context: "prod"}, "", "", ""},
		{"context with a leading dash", kube.Config{Context: "-" + marker}, "Context", ctxRule, ""},
		{"context with whitespace", kube.Config{Context: marker + " x"}, "Context", ctxRule, ""},
		{"context with a shell character", kube.Config{Context: marker + ";x"}, "Context", ctxRule, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Check()
			var ce *clientcore.ConfigError
			switch {
			case tt.want == "" && tt.part == "":
				if err != nil {
					t.Errorf("Check = %v, want nil", err)
				}
				return
			case tt.want == "":
				if err == nil || !strings.Contains(err.Error(), tt.part) {
					t.Fatalf("Check = %v, want it to name %s", err, tt.part)
				}
				if errors.As(err, &ce) {
					t.Errorf("Check returned a %T for another package's check", ce)
				}
			default:
				if err == nil || err.Error() != tt.want {
					t.Fatalf("Check = %v, want %q", err, tt.want)
				}
				if !errors.As(err, &ce) || ce.Field != tt.field {
					t.Errorf("Check = %#v, want a *clientcore.ConfigError for %s", err, tt.field)
				}
			}
			assertNoMarker(t, err)
			if _, nerr := kube.New((&runnertest.Fake{}).Setup(nil, nil), tt.cfg); nerr == nil || nerr.Error() != err.Error() {
				t.Errorf("New = %v, want the error of Check, %v", nerr, err)
			}
		})
	}
}

// TestNewRefusesABadSetup: a Setup with no Runner is refused with the plain check's error.
func TestNewRefusesABadSetup(t *testing.T) {
	if c, err := kube.New(runner.Setup{}, kube.Config{}); err == nil || c != nil {
		t.Errorf("New = %v, %v, want a refusal and no Client", c, err)
	}
}

// TestNewRefusesNamespaceFlagInContext: a context cannot carry a namespace flag, or
// any second token, into the argv.
func TestNewRefusesNamespaceFlagInContext(t *testing.T) {
	for _, ctxName := range []string{"--namespace=other", "-n", "prod -n other", "prod\n--namespace=x",
		"prod --namespace=x"} {
		fake := &runnertest.Fake{}
		c, err := kube.New(fake.Setup(nil, nil), kube.Config{Context: ctxName})
		if err == nil || c != nil {
			t.Errorf("New(Context %q) = %v, %v, want a refusal", ctxName, c, err)
		}
		if calls := fake.Calls(); len(calls) != 0 {
			t.Errorf("%d commands ran, want none", len(calls))
		}
	}
}

// TestNewFlagsAreOneTokenEach: the program, the kubeconfig and the context are written
// as single argv tokens, before the method's own arguments.
func TestNewFlagsAreOneTokenEach(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  kube.Config
		want []string
	}{
		{"defaults", kube.Config{}, kc("get", "pods")},
		{"kubectl named", kube.Config{CLI: "kubectl"}, kc("get", "pods")},
		{"oc", kube.Config{CLI: "oc"}, []string{"oc", "get", "pods"}},
		{"kubeconfig", kube.Config{ContextFile: "/home/solace/.kube/config"},
			kc("--kubeconfig=/home/solace/.kube/config", "get", "pods")},
		{"context from a cloud", kube.Config{Context: "arn:aws:eks:eu-west-1/prod@c_1"},
			kc("--context=arn:aws:eks:eu-west-1/prod@c_1", "get", "pods")},
		{"all", kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"},
			[]string{"oc", "--kubeconfig=/k/c", "--context=prod", "get", "pods"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.cfg, nil)
			res, err := r.client.Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{})
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			assertArgvs(t, r, res, tt.want)
		})
	}
}

// TestContextAccessor: Context is the configured name, or empty.
func TestContextAccessor(t *testing.T) {
	if got := newRig(t, kube.Config{Context: "prod"}, nil).client.Context(); got != "prod" {
		t.Errorf("Context() = %q, want prod", got)
	}
	if got := newRig(t, kube.Config{}, nil).client.Context(); got != "" {
		t.Errorf("Context() = %q, want empty", got)
	}
}

// TestPinWins: with Config.Context set, Pin returns the receiver and runs nothing.
func TestPinWins(t *testing.T) {
	r := newRig(t, kube.Config{Context: "prod"}, nil)
	pinned, res, err := r.client.Pin(context.Background())
	if err != nil || pinned != r.client {
		t.Fatalf("Pin = %p, %v, want the receiver %p and no error", pinned, err, r.client)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
	if res.ExitCode != -1 || res.Argv != nil {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
}

// TestPinCurrentContext: without a configured context Pin reads current-context, and the
// client it returns carries --context on every command while the receiver carries none
// and nothing is shared.
func TestPinCurrentContext(t *testing.T) {
	r := newRig(t, kube.Config{ContextFile: "/k/c"}, runnertest.Seq(runnertest.Reply{Stdout: " prod-eu\n"}))
	pinned, res, err := r.client.Pin(context.Background())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	assertArgvs(t, r, res, kc("--kubeconfig=/k/c", "config", "current-context"))
	if pinned == r.client || pinned.Context() != "prod-eu" || r.client.Context() != "" {
		t.Fatalf("pinned %p (%q) and receiver %p (%q), want a new client that pins and a receiver that does not",
			pinned, pinned.Context(), r.client, r.client.Context())
	}
	if _, err := pinned.Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{}); err != nil {
		t.Fatalf("pinned Run: %v", err)
	}
	if _, err := r.client.Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{}); err != nil {
		t.Fatalf("receiver Run: %v", err)
	}
	calls := r.fake.Calls()
	if want := kc("--kubeconfig=/k/c", "--context=prod-eu", "get", "pods"); !slices.Equal(calls[1].Argv, want) {
		t.Errorf("pinned argv = %q, want %q", calls[1].Argv, want)
	}
	if want := kc("--kubeconfig=/k/c", "get", "pods"); !slices.Equal(calls[2].Argv, want) {
		t.Errorf("receiver argv = %q, want %q", calls[2].Argv, want)
	}
	// A pinned client is already pinned: Pin runs nothing more.
	again, _, err := pinned.Pin(context.Background())
	if err != nil || again != pinned || len(r.fake.Calls()) != 3 {
		t.Errorf("Pin on a pinned client = %p, %v with %d commands, want itself and nothing run", again, err,
			len(r.fake.Calls()))
	}
}

// TestPinKeepsTheWriters: a client made by With and then pinned writes where With said.
func TestPinKeepsTheWriters(t *testing.T) {
	r := newRig(t, kube.Config{}, runnertest.Seq(runnertest.Reply{Stdout: "prod\n"}, runnertest.Reply{Stdout: "pods\n"}))
	var out bytes.Buffer
	pinned, _, err := r.client.With(&out, nil).Pin(context.Background())
	if err != nil {
		t.Fatalf("Pin: %v", err)
	}
	if _, err := pinned.Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if out.String() != "pods\n" || r.stdout.Len() != 0 {
		t.Errorf("stdout = %q and the rig's = %q, want the With writer to have it", out.String(), r.stdout.String())
	}
}

// TestPinNoContextReturnsReceiver: kubectl inside a pod has no current context; that is
// ErrNoContext with the receiver returned, so the tool carries on unpinned.
func TestPinNoContextReturnsReceiver(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "error: current-context is not set\n", Code: 1}))
	pinned, res, err := r.client.Pin(context.Background())
	if !errors.Is(err, runner.ErrNoContext) || pinned != r.client {
		t.Fatalf("Pin = %p, %v, want the receiver %p and ErrNoContext", pinned, err, r.client)
	}
	if res.ExitCode != 1 {
		t.Errorf("Result.ExitCode = %d, want 1", res.ExitCode)
	}
	if got := asError(t, err).Stderr; !strings.Contains(got, "current-context is not set") {
		t.Errorf("Error.Stderr = %q, want kubectl's line kept", got)
	}
}

// TestPinRefusesBadContextName: an answer that is empty or is no context name is
// ErrUnanswered with the receiver, and the name is never shown; any other failure is the
// plain one, also with the receiver.
func TestPinRefusesBadContextName(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		kind  error
	}{
		{"empty answer", runnertest.Reply{Stdout: "\n"}, runner.ErrUnanswered},
		{"leading dash", runnertest.Reply{Stdout: "-" + marker + "\n"}, runner.ErrUnanswered},
		{"two words", runnertest.Reply{Stdout: marker + " --namespace=x\n"}, runner.ErrUnanswered},
		{"a shell character", runnertest.Reply{Stdout: marker + ";x\n"}, runner.ErrUnanswered},
		{"plain failure", runnertest.Reply{Stderr: "error: boom\n", Code: 1}, nil},
		{"refused", runnertest.Reply{Stderr: forbidden, Code: 1}, runner.ErrRefused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(tt.reply))
			pinned, _, err := r.client.Pin(context.Background())
			if err == nil || pinned != r.client {
				t.Fatalf("Pin = %p, %v, want the receiver %p and an error", pinned, err, r.client)
			}
			if tt.kind != nil && !errors.Is(err, tt.kind) {
				t.Errorf("err = %v, want kind %v", err, tt.kind)
			}
			if tt.kind == nil && asError(t, err).Kind != nil {
				t.Errorf("err = %v, want a plain failure", err)
			}
			assertNoMarker(t, err)
		})
	}
}

// TestPinUnderEchoIsUnanswered: a runner that only echoes has no current context to
// give, so Pin is ErrUnanswered and the receiver is returned.
func TestPinUnderEchoIsUnanswered(t *testing.T) {
	var echoed bytes.Buffer
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &echoed}}, kube.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	pinned, _, err := c.Pin(context.Background())
	if !errors.Is(err, runner.ErrUnanswered) || pinned != c {
		t.Errorf("Pin = %p, %v, want the receiver and ErrUnanswered", pinned, err)
	}
}

// TestKubernetesDeployApplyOnStdin (from solmq-conn-util's test of the same name): a
// deploy is one call, `kubectl --context prod apply -f -`, with the manifest on stdin and
// nowhere else.
func TestKubernetesDeployApplyOnStdin(t *testing.T) {
	r := newRig(t, kube.Config{Context: "prod"}, nil)
	manifest := []byte(configMap("cm", "solace") + "---\n" + configMap("cm2", "solace") + "\n# " + marker + "\n")
	res, err := r.client.Apply(context.Background(), manifest)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	assertArgvs(t, r, res, kc("--context=prod", "apply", "-f", "-"))
	calls := r.fake.Calls()
	if !bytes.Equal(calls[0].Stdin, manifest) {
		t.Errorf("stdin = %q, want the manifest", calls[0].Stdin)
	}
	for _, a := range calls[0].Argv {
		if strings.Contains(a, marker) {
			t.Errorf("argv token %q carries the manifest", a)
		}
	}
	if res.Stdin != len(manifest) || res.ExitCode != 0 {
		t.Errorf("Result = %+v, want Stdin %d and exit 0", res, len(manifest))
	}
}

// TestApplyOnStdin (from solace-util's test of the same name): apply is `apply -f -`
// with the manifest on stdin.
func TestApplyOnStdin(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	manifest := []byte("kind: Namespace\nmetadata:\n  name: solace\n")
	res, err := r.client.Apply(context.Background(), manifest)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	assertArgvs(t, r, res, kc("apply", "-f", "-"))
	if got := r.fake.Calls()[0].Stdin; !bytes.Equal(got, manifest) {
		t.Errorf("stdin = %q, want %q", got, manifest)
	}
}

// TestDeployBrokerApply (from solace-util's test of the same name): the rendered custom
// resource is applied in one call with the broker's name in the stdin.
func TestDeployBrokerApply(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	cr := "apiVersion: pubsubplus.solace.com/v1beta1\nkind: PubSubPlusEventBroker\nmetadata:\n  name: dev-broker\n" +
		"  namespace: solace\nspec:\n  redundancy: false\n"
	res, err := r.client.Apply(context.Background(), []byte(cr))
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	assertArgvs(t, r, res, kc("apply", "-f", "-"))
	if got := string(r.fake.Calls()[0].Stdin); !strings.Contains(got, "dev-broker") {
		t.Errorf("stdin = %q, want the broker's name in it", got)
	}
}

// TestApplyNoNamespaceFlag: the documents carry their namespaces, so apply never adds -n.
func TestApplyNoNamespaceFlag(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	if _, err := r.client.Apply(context.Background(), []byte(configMap("cm", "solace"))); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	for _, a := range r.fake.Calls()[0].Argv {
		if a == "-n" || strings.HasPrefix(a, "--namespace") {
			t.Errorf("argv = %q, want no namespace flag", r.fake.Calls()[0].Argv)
		}
	}
}

// TestApplyRefusesAnEmptyManifest: a manifest with no document is refused, and nothing
// runs.
func TestApplyRefusesAnEmptyManifest(t *testing.T) {
	for name, m := range map[string][]byte{"nil": nil, "empty": {}, "blank": []byte(" \n\n"),
		"comment": []byte("# " + marker + "\n")} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Apply(context.Background(), m)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestApplySizeRefusalNamesObjectAndSize: a document over kubernetes.ObjectLimit is
// refused before anything runs, naming the object and its size and never its content;
// one of exactly the limit is applied, and an object the scan cannot name is named by
// its position.
func TestApplySizeRefusalNamesObjectAndSize(t *testing.T) {
	over := kubernetes.ObjectLimit + 1
	t.Run("named", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		big := strings.Replace(bigMap("bigmap", over), "k: ", "k: "+marker, 1)
		res, err := r.client.Apply(context.Background(), []byte(configMap("small", "solace")+"---\n"+big))
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
		for _, want := range []string{"ConfigMap/bigmap", fmt.Sprint(len(big)), "document 2"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("err = %q, want it to name %q", err, want)
			}
		}
	})
	t.Run("named by position", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		anon := "# no kind or name\nx: " + strings.Repeat("a", over) + "\n"
		res, err := r.client.Apply(context.Background(), []byte(configMap("small", "solace")+"---\n"+anon))
		assertRefused(t, r, res, err)
		if !strings.Contains(err.Error(), "document 2") || !strings.Contains(err.Error(), fmt.Sprint(len(anon))) {
			t.Errorf("err = %q, want the position and the size", err)
		}
	})
	t.Run("at the limit", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		if _, err := r.client.Apply(context.Background(), []byte(bigMap("edge", kubernetes.ObjectLimit))); err != nil {
			t.Errorf("Apply at the limit: %v", err)
		}
		if calls := r.fake.Calls(); len(calls) != 1 {
			t.Errorf("%d commands ran, want 1", len(calls))
		}
	})
}

// TestApplyCancelIsNotTimedOut: apply waits on no deadline, so a context that ended while
// it ran is the plain failure wrapping the context's error; a context done before it
// started is ErrNotStarted and nothing runs.
func TestApplyCancelIsNotTimedOut(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Err: fmt.Errorf("kubectl: %w", context.Canceled)}))
	_, err := r.client.Apply(context.Background(), []byte(configMap("cm", "solace")))
	if !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrTimedOut) {
		t.Errorf("err = %v, want context.Canceled and not ErrTimedOut", err)
	}
	done, cancel := context.WithCancel(context.Background())
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, err = r.client.Apply(done, []byte(configMap("cm", "solace")))
	assertDoneContext(t, r, err)
}

// TestRefusedKindFromForbidden: a Forbidden on the kept stderr is ErrRefused from every
// method of this half, with the stderr kept and the exit code; a failure that says
// anything else, NotFound included, is the plain failure.
func TestRefusedKindFromForbidden(t *testing.T) {
	ctx := context.Background()
	manifest := []byte(configMap("cm", "solace"))
	calls := []struct {
		name string
		call func(c *kube.Client) error
	}{
		{"apply", func(c *kube.Client) error { _, err := c.Apply(ctx, manifest); return err }},
		{"delete", func(c *kube.Client) error { _, err := c.Delete(ctx, manifest, kube.DeleteOptions{}); return err }},
		{"state", func(c *kube.Client) error { _, _, err := c.NamespaceState(ctx, "solace"); return err }},
		{"delete namespace", func(c *kube.Client) error { _, err := c.DeleteNamespace(ctx, "solace", 0); return err }},
		{"delete named", func(c *kube.Client) error {
			_, err := c.DeleteNamed(ctx, "pod", []string{"p"}, "solace", 0)
			return err
		}},
		{"run", func(c *kube.Client) error {
			_, err := c.Run(ctx, []string{"get", "pods"}, kube.RunOptions{})
			return err
		}},
		{"output", func(c *kube.Client) error {
			_, _, err := c.Output(ctx, []string{"get", "pods"}, kube.RunOptions{})
			return err
		}},
	}
	for _, cl := range calls {
		for _, tt := range []struct {
			stderr  string
			refused bool
		}{
			{forbidden, true},
			{"Error from server (Forbidden): pods is forbidden\n", true},
			{"namespaces \"x\" is forbidden: User cannot get\n", true},
			{"Error from server (NotFound): pods \"x\" not found\n", false},
			{"Unable to connect to the server: dial tcp: connection refused\n", false},
		} {
			t.Run(cl.name, func(t *testing.T) {
				r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: tt.stderr, Code: 1}))
				err := cl.call(r.client)
				e := asError(t, err)
				if got := errors.Is(err, runner.ErrRefused); got != tt.refused {
					t.Errorf("errors.Is(ErrRefused) = %v, want %v for %q", got, tt.refused, tt.stderr)
				}
				if !tt.refused && e.Kind != nil {
					t.Errorf("Kind = %v, want a plain failure", e.Kind)
				}
				if e.Code != 1 || e.Stderr != tt.stderr {
					t.Errorf("Code = %d, Stderr = %q, want 1 and the stderr kept", e.Code, e.Stderr)
				}
			})
		}
	}
}

// TestDeleteTimeout: the timeout is written in whole seconds, rounded up, zero is the
// default and a negative one is refused with nothing run; a wait that ran out, by
// kubectl's line or by the context, is ErrTimedOut with the stderr kept.
func TestDeleteTimeout(t *testing.T) {
	manifest := []byte(configMap("cm", "solace"))
	for _, tt := range []struct {
		d    time.Duration
		want string
	}{
		{0, "300s"}, {time.Nanosecond, "1s"}, {time.Second, "1s"}, {1500 * time.Millisecond, "2s"},
		{90 * time.Second, "90s"}, {2 * time.Minute, "120s"},
	} {
		t.Run(fmt.Sprint(tt.d), func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Delete(context.Background(), manifest, kube.DeleteOptions{Timeout: tt.d})
			if err != nil {
				t.Fatalf("Delete: %v", err)
			}
			assertArgvs(t, r, res, kc("delete", "-f", "-", "--ignore-not-found", "--timeout="+tt.want))
			if got := r.fake.Calls()[0].Stdin; !bytes.Equal(got, manifest) {
				t.Errorf("stdin = %q, want the manifest", got)
			}
		})
	}
	if kube.DefaultDeleteTimeout != 300*time.Second {
		t.Errorf("DefaultDeleteTimeout = %v, want 300s", kube.DefaultDeleteTimeout)
	}
	t.Run("negative", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.Delete(context.Background(), manifest, kube.DeleteOptions{Timeout: -time.Second})
		assertRefused(t, r, res, err)
	})
	t.Run("kubectl gave up", func(t *testing.T) {
		stderr := "error: timed out waiting for the condition on deployments/web\n"
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: stderr, Code: 1}))
		_, err := r.client.Delete(context.Background(), manifest, kube.DeleteOptions{})
		if !errors.Is(err, runner.ErrTimedOut) || asError(t, err).Stderr != stderr {
			t.Errorf("err = %v, want ErrTimedOut with the stderr kept", err)
		}
	})
	t.Run("context ended", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Err: fmt.Errorf("kubectl: %w", context.DeadlineExceeded)}))
		_, err := r.client.Delete(context.Background(), manifest, kube.DeleteOptions{})
		if !errors.Is(err, runner.ErrTimedOut) || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want ErrTimedOut wrapping the context's error", err)
		}
	})
	t.Run("a context that ended before it started", func(t *testing.T) {
		done, cancel := context.WithCancel(context.Background())
		cancel()
		r := newRig(t, kube.Config{}, nil)
		_, err := r.client.Delete(done, manifest, kube.DeleteOptions{})
		assertDoneContext(t, r, err)
	})
}

// TestDeleteRefusesCRDAndNamespace: a Namespace document is always refused, a
// CustomResourceDefinition unless CRDs is set, and so are a List, a document whose kind
// cannot be read and a manifest with no document; the refusal names the position and
// never a value, and nothing runs.
func TestDeleteRefusesCRDAndNamespace(t *testing.T) {
	cm := configMap("cm", "solace")
	ns := "kind: Namespace\nmetadata:\n  name: " + marker + "\n"
	crd := "kind: CustomResourceDefinition\nmetadata:\n  name: " + marker + ".example.com\n"
	for _, tt := range []struct {
		name   string
		stream string
		o      kube.DeleteOptions
		want   string // empty: the delete runs
	}{
		{"namespace", ns, kube.DeleteOptions{}, "document 1"},
		{"namespace with CRDs", ns, kube.DeleteOptions{CRDs: true}, "document 1"},
		{"namespace after others", cm + "---\n" + cm + "---\n" + ns, kube.DeleteOptions{}, "document 3"},
		{"namespace lower case", "kind: namespace\nmetadata:\n  name: x\n", kube.DeleteOptions{}, "document 1"},
		{"namespace quoted", "kind: \"Namespace\"\nmetadata:\n  name: x\n", kube.DeleteOptions{}, "document 1"},
		{"crd", crd, kube.DeleteOptions{}, "document 1"},
		{"crd after others", cm + "---\n" + crd, kube.DeleteOptions{}, "document 2"},
		{"crd allowed", crd, kube.DeleteOptions{CRDs: true}, ""},
		{"crd allowed with others", cm + "---\n" + crd, kube.DeleteOptions{CRDs: true}, ""},
		{"list", "kind: List\nitems:\n- kind: ConfigMap\n", kube.DeleteOptions{}, "document 1"},
		{"list with CRDs", "kind: List\nitems:\n- kind: ConfigMap\n", kube.DeleteOptions{CRDs: true}, "document 1"},
		{"kind unreadable", cm + "---\n# " + marker + "\nmetadata:\n  name: x\n", kube.DeleteOptions{}, "document 2"},
		{"no document", "# " + marker + "\n", kube.DeleteOptions{}, "no document"},
		{"empty", "", kube.DeleteOptions{}, "no document"},
		{"plain", cm, kube.DeleteOptions{}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Delete(context.Background(), []byte(tt.stream), tt.o)
			if tt.want == "" {
				if err != nil || len(r.fake.Calls()) != 1 {
					t.Errorf("Delete = %v with %d commands, want it to run", err, len(r.fake.Calls()))
				}
				return
			}
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestNamespaceState: exists and absent have a nil error; every other outcome is
// NamespaceUnknown with the kind that says why, and nothing runs for a bad name.
func TestNamespaceState(t *testing.T) {
	for _, tt := range []struct {
		name  string
		reply runnertest.Reply
		want  kube.NamespaceState
		kind  error
		plain bool
	}{
		{"exists", runnertest.Reply{Stdout: "namespace/solace\n"}, kube.NamespaceExists, nil, false},
		{"absent", runnertest.Reply{Stdout: "  \n"}, kube.NamespaceAbsent, nil, false},
		{"another answer", runnertest.Reply{Stdout: "namespace/other\n"}, kube.NamespaceUnknown, runner.ErrUnanswered, false},
		{"refused", runnertest.Reply{Stderr: forbidden, Code: 1}, kube.NamespaceUnknown, runner.ErrRefused, false},
		{"plain failure", runnertest.Reply{Stderr: "boom\n", Code: 1}, kube.NamespaceUnknown, nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{Context: "prod"}, always(tt.reply))
			got, res, err := r.client.NamespaceState(context.Background(), "solace")
			if got != tt.want {
				t.Errorf("state = %v, want %v", got, tt.want)
			}
			assertArgvs(t, r, res, kc("--context=prod", "get", "namespace", "solace", "--ignore-not-found", "-o", "name"))
			switch {
			case tt.kind != nil && !errors.Is(err, tt.kind):
				t.Errorf("err = %v, want kind %v", err, tt.kind)
			case tt.plain && (err == nil || asError(t, err).Kind != nil):
				t.Errorf("err = %v, want a plain failure", err)
			case tt.kind == nil && !tt.plain && err != nil:
				t.Errorf("err = %v, want nil", err)
			}
		})
	}
	for _, bad := range []string{"", "Solace", "-x", marker + "_", strings.Repeat("a", 64)} {
		r := newRig(t, kube.Config{}, nil)
		got, res, err := r.client.NamespaceState(context.Background(), bad)
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
		if got != kube.NamespaceUnknown {
			t.Errorf("state = %v, want NamespaceUnknown for a refused name", got)
		}
	}
}

// TestNamespaceStateUnknownWithTypedError: the zero value NamespaceUnknown comes back with
// a typed error, so a tool that forgets to read the error still never sees an answer.
func TestNamespaceStateUnknownWithTypedError(t *testing.T) {
	var zero kube.NamespaceState
	if zero != kube.NamespaceUnknown {
		t.Fatalf("zero NamespaceState = %v, want NamespaceUnknown", zero)
	}
	for name, reply := range map[string]runnertest.Reply{
		"neither":   {Stdout: "pod/x\n"},
		"refused":   {Stderr: forbidden, Code: 1},
		"failed":    {Stderr: "boom\n", Code: 1},
		"unstarted": {Err: errors.New("kubectl: executable file not found in $PATH")},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(reply))
			got, _, err := r.client.NamespaceState(context.Background(), "solace")
			if got != kube.NamespaceUnknown || err == nil {
				t.Errorf("NamespaceState = %v, %v, want NamespaceUnknown with an error", got, err)
			}
			_ = asError(t, err)
		})
	}
}

// TestEmptyAnswerIsAbsent: an empty answer with exit 0 is a namespace that does not
// exist, with a nil error.
func TestEmptyAnswerIsAbsent(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	got, _, err := r.client.NamespaceState(context.Background(), "solace")
	if got != kube.NamespaceAbsent || err != nil {
		t.Errorf("NamespaceState = %v, %v, want NamespaceAbsent and nil", got, err)
	}
}

// TestNamespaceStateUnderEchoIsUnanswered: a runner that only echoes has no answer.
func TestNamespaceStateUnderEchoIsUnanswered(t *testing.T) {
	var echoed bytes.Buffer
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &echoed}}, kube.Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, _, err := c.NamespaceState(context.Background(), "solace")
	if got != kube.NamespaceUnknown || !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("NamespaceState = %v, %v, want NamespaceUnknown and ErrUnanswered", got, err)
	}
}

// TestDeleteNamespaceProtected: the cluster's own namespaces and an empty name, and a name
// that is no DNS label, are refused before anything runs, with the name never shown; any
// other is deleted with the timeout.
func TestDeleteNamespaceProtected(t *testing.T) {
	for _, ns := range []string{"", "default", "kube-system", "kube-public", "kube-node-lease", "Bad" + marker,
		"-" + marker, strings.Repeat("a", 64)} {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.DeleteNamespace(context.Background(), ns, 0)
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
	}
	t.Run("negative timeout", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.DeleteNamespace(context.Background(), "solace", -1)
		assertRefused(t, r, res, err)
	})
	for _, tt := range []struct {
		d    time.Duration
		want string
	}{{0, "300s"}, {2500 * time.Millisecond, "3s"}} {
		r := newRig(t, kube.Config{Context: "prod"}, nil)
		res, err := r.client.DeleteNamespace(context.Background(), "solace", tt.d)
		if err != nil {
			t.Fatalf("DeleteNamespace: %v", err)
		}
		assertArgvs(t, r, res, kc("--context=prod", "delete", "namespace", "solace", "--ignore-not-found",
			"--timeout="+tt.want))
	}
	t.Run("timed out", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "error: timed out waiting for the condition\n", Code: 1}))
		_, err := r.client.DeleteNamespace(context.Background(), "solace", 0)
		if !errors.Is(err, runner.ErrTimedOut) {
			t.Errorf("err = %v, want ErrTimedOut", err)
		}
	})
}

// TestDeleteNamedRefusesNamespaceAndCRD: a namespace or a CustomResourceDefinition kind, in
// every spelling and with or without a group, is refused with nothing run; so are a kind
// outside the grammar, no name, a bad name or namespace and a negative timeout.
func TestDeleteNamedRefusesNamespaceAndCRD(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"namespace", "namespaces", "ns", "customresourcedefinition",
		"customresourcedefinitions", "crd", "crds", "ns.core", "namespaces.v1", "crd.apiextensions.k8s.io",
		"customresourcedefinitions.apiextensions.k8s.io"} {
		t.Run(kind, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.DeleteNamed(ctx, kind, []string{"x"}, "", 0)
			assertRefused(t, r, res, err)
		})
	}
	for name, tt := range map[string]struct {
		kind  string
		names []string
		ns    string
		d     time.Duration
	}{
		"empty kind":      {"", []string{"x"}, "solace", 0},
		"upper-case kind": {"Pod", []string{"x"}, "solace", 0},
		"kind with comma": {"pod," + marker, []string{"x"}, "solace", 0},
		"kind with dash":  {"-" + marker, []string{"x"}, "solace", 0},
		"no name":         {"pod", nil, "solace", 0},
		"empty name list": {"pod", []string{}, "solace", 0},
		"name upper case": {"pod", []string{"ok", "Bad" + marker}, "solace", 0},
		"name with flag":  {"pod", []string{"--all"}, "solace", 0},
		"empty name":      {"pod", []string{""}, "solace", 0},
		"bad namespace":   {"pod", []string{"x"}, "Bad" + marker, 0},
		"negative":        {"pod", []string{"x"}, "solace", -time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.DeleteNamed(ctx, tt.kind, tt.names, tt.ns, tt.d)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestDeleteNamed: the argv, with the names in order, -n only for a namespaced kind, the
// timeout in whole seconds and ErrTimedOut for a wait that ran out.
func TestDeleteNamed(t *testing.T) {
	for _, tt := range []struct {
		name  string
		kind  string
		names []string
		ns    string
		d     time.Duration
		want  []string
	}{
		{"pods", "pod", []string{"a", "b.c"}, "solace", 0,
			kc("delete", "pod", "a", "b.c", "-n", "solace", "--ignore-not-found", "--timeout=300s")},
		{"cluster-wide kind", "persistentvolume", []string{"pv-1"}, "", 10 * time.Second,
			kc("delete", "persistentvolume", "pv-1", "--ignore-not-found", "--timeout=10s")},
		{"kind with a group", "statefulset.apps", []string{"x"}, "n", time.Millisecond,
			kc("delete", "statefulset.apps", "x", "-n", "n", "--ignore-not-found", "--timeout=1s")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.DeleteNamed(context.Background(), tt.kind, tt.names, tt.ns, tt.d)
			if err != nil {
				t.Fatalf("DeleteNamed: %v", err)
			}
			assertArgvs(t, r, res, tt.want)
		})
	}
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "error: timed out waiting for the condition on pods/a\n", Code: 1}))
	if _, err := r.client.DeleteNamed(context.Background(), "pod", []string{"a"}, "solace", 0); !errors.Is(err, runner.ErrTimedOut) {
		t.Errorf("err = %v, want ErrTimedOut", err)
	}
}

// TestRunAndOutput: the arguments follow the program and flags, stdin is fed, Run writes both
// streams to the writers and Output returns stdout and writes stderr to the writer; none, or a
// control character, in the arguments is refused with nothing run.
func TestRunAndOutput(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{Context: "prod"}, always(runnertest.Reply{Stdout: "out\n", Stderr: "warn\n"}))
	res, err := r.client.Run(ctx, []string{"describe", "pod", "p"}, kube.RunOptions{Stdin: []byte("in")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	assertArgvs(t, r, res, kc("--context=prod", "describe", "pod", "p"))
	if string(r.fake.Calls()[0].Stdin) != "in" || r.stdout.String() != "out\n" || r.stderr.String() != "warn\n" {
		t.Errorf("stdin %q, stdout %q, stderr %q, want the stdin fed and both streams written",
			r.fake.Calls()[0].Stdin, r.stdout.String(), r.stderr.String())
	}
	r.stdout.Reset()
	out, res, err := r.client.Output(ctx, []string{"get", "pods"}, kube.RunOptions{})
	if err != nil || string(out) != "out\n" || r.stdout.Len() != 0 {
		t.Fatalf("Output = %q, %v with stdout %q, want the answer and nothing on the writer", out, err, r.stdout.String())
	}
	assertArgvs(t, r, res, kc("--context=prod", "describe", "pod", "p"), kc("--context=prod", "get", "pods"))
	for _, args := range [][]string{nil, {}, {"get", "po\nds"}, {"get", marker + "\x00"}} {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.Run(ctx, args, kube.RunOptions{})
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
		_, res, err = r.client.Output(ctx, args, kube.RunOptions{})
		assertRefused(t, r, res, err)
	}
}

// TestWithRedirectsOutput: With returns a copy that writes to its own writers and leaves the
// original's alone; nil discards a stream.
func TestWithRedirectsOutput(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "out\n", Stderr: "warn\n"}))
	var o, e bytes.Buffer
	cp := r.client.With(&o, &e)
	if _, err := cp.Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if o.String() != "out\n" || e.String() != "warn\n" || r.stdout.Len() != 0 || r.stderr.Len() != 0 {
		t.Errorf("copy wrote %q/%q and the original %q/%q, want only the copy", o.String(), e.String(),
			r.stdout.String(), r.stderr.String())
	}
	if _, err := r.client.With(nil, nil).Run(context.Background(), []string{"get", "pods"}, kube.RunOptions{}); err != nil {
		t.Fatalf("Run with nil writers: %v", err)
	}
	if r.stdout.Len() != 0 {
		t.Errorf("a nil writer wrote %q to the original's", r.stdout.String())
	}
}

// TestOutputAnyExitKeepsStdoutOnANonZeroExit: `auth can-i` prints "no" and exits 1, so with
// AnyExit Output returns the stdout together with the error (code and stderr kept); without
// it the bytes are dropped, and Run ignores the option.
func TestOutputAnyExitKeepsStdoutOnANonZeroExit(t *testing.T) {
	ctx := context.Background()
	args := []string{"auth", "can-i", "delete", "pods"}
	reply := runnertest.Reply{Stdout: "no\n", Stderr: "Warning: x\n", Code: 1}

	r := newRig(t, kube.Config{}, always(reply))
	out, res, err := r.client.Output(ctx, args, kube.RunOptions{AnyExit: true})
	if string(out) != "no\n" {
		t.Errorf("Output with AnyExit = %q, want the stdout %q", out, "no\n")
	}
	if e := asError(t, err); e.Code != 1 || e.Stderr != "Warning: x\n" {
		t.Errorf("Code = %d, Stderr = %q, want 1 and the stderr kept", e.Code, e.Stderr)
	}
	assertArgvs(t, r, res, kc(args...))

	r = newRig(t, kube.Config{}, always(reply))
	out, _, err = r.client.Output(ctx, args, kube.RunOptions{})
	if out != nil || err == nil {
		t.Errorf("Output without AnyExit = %q, %v, want nil bytes and the error", out, err)
	}

	r = newRig(t, kube.Config{}, always(reply))
	_, err = r.client.Run(ctx, args, kube.RunOptions{AnyExit: true})
	if err == nil || r.stdout.String() != "no\n" {
		t.Errorf("Run with AnyExit: err = %v, stdout = %q, want the error and the stdout on the writer", err, r.stdout)
	}
}

// TestOutputAnyExitReturnsNothingWhenNotRun: a command that never started or was cancelled
// has no answer, whatever AnyExit says.
func TestOutputAnyExitReturnsNothingWhenNotRun(t *testing.T) {
	done, cancel := context.WithCancel(context.Background())
	cancel()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "no\n", Code: 1}))
	out, _, err := r.client.Output(done, []string{"auth", "can-i", "get", "pods"}, kube.RunOptions{AnyExit: true})
	if out != nil {
		t.Errorf("Output = %q, want nil", out)
	}
	assertDoneContext(t, r, err)
}
