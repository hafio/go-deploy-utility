package kube_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// versionKubectl is `kubectl version -o json` as it prints.
const versionKubectl = `{"clientVersion":{"major":"1","minor":"30","gitVersion":"v1.30.2"},` +
	`"kustomizeVersion":"v5.0.4","serverVersion":{"major":"1","minor":"29","gitVersion":"v1.29.6"}}`

// TestReachable carries solace-util's (B) TestReachable: `version -o json` is the argv, with
// oc and the flags before it, and a good answer is both versions and a nil error.
func TestReachable(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: versionKubectl}))
	got, res, err := r.client.ServerVersion(ctx)
	if err != nil {
		t.Fatalf("ServerVersion: %v", err)
	}
	if want := (kube.Versions{Client: "v1.30.2", Server: "v1.29.6"}); got != want {
		t.Errorf("ServerVersion = %+v, want %+v", got, want)
	}
	assertArgvs(t, r, res, kc("version", "-o", "json"))

	r = newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, always(runnertest.Reply{Stdout: versionKubectl}))
	_, res, err = r.client.ServerVersion(ctx)
	if err != nil {
		t.Fatalf("ServerVersion: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "version", "-o", "json"})
}

// TestServerVersionAnswers: kubectl's shape, oc's shape with its extra fields, and the
// answers that are no version: no serverVersion, an empty one, and text that is not JSON.
func TestServerVersionAnswers(t *testing.T) {
	for _, tt := range []struct {
		name   string
		stdout string
		want   kube.Versions
		kind   error
	}{
		{"kubectl", versionKubectl, kube.Versions{Client: "v1.30.2", Server: "v1.29.6"}, nil},
		{"oc with extra fields", `{"clientVersion":{"gitVersion":"v4.15.0","platform":"linux/amd64"},` +
			`"openshiftVersion":"4.15.3","serverVersion":{"gitVersion":"v1.28.7+6e2789b","goVersion":"go1.20"}}`,
			kube.Versions{Client: "v4.15.0", Server: "v1.28.7+6e2789b"}, nil},
		{"no client version", `{"serverVersion":{"gitVersion":"v1.29.6"}}`, kube.Versions{Server: "v1.29.6"}, nil},
		{"no serverVersion", `{"clientVersion":{"gitVersion":"v1.30.2"}}`, kube.Versions{}, runner.ErrUnanswered},
		{"empty gitVersion", `{"serverVersion":{"gitVersion":""}}`, kube.Versions{}, runner.ErrUnanswered},
		{"not JSON", "Client Version: v1.30.2\n", kube.Versions{}, runner.ErrUnanswered},
		{"empty", "", kube.Versions{}, runner.ErrUnanswered},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: tt.stdout}))
			got, _, err := r.client.ServerVersion(context.Background())
			if tt.kind == nil && err != nil {
				t.Fatalf("ServerVersion: %v", err)
			}
			if tt.kind != nil && !errors.Is(err, tt.kind) {
				t.Errorf("err = %v, want kind %v", err, tt.kind)
			}
			if got != tt.want {
				t.Errorf("ServerVersion = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestServerVersionNoAnswer: kubectl prints its own version and exits 1 when the server is
// away; that is ErrUnanswered with the hint, the code and the stderr kept, and no versions.
func TestServerVersionNoAnswer(t *testing.T) {
	stderr := "Unable to connect to the server: dial tcp 10.0.0.1:6443: i/o timeout\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{
		Stdout: `{"clientVersion":{"gitVersion":"v1.30.2"}}`, Stderr: stderr, Code: 1}))
	got, res, err := r.client.ServerVersion(context.Background())
	if !errors.Is(err, runner.ErrUnanswered) {
		t.Fatalf("err = %v, want ErrUnanswered", err)
	}
	if got != (kube.Versions{}) {
		t.Errorf("ServerVersion = %+v, want none", got)
	}
	e := asError(t, err)
	if e.Code != 1 || e.Stderr != stderr {
		t.Errorf("Code = %d, Stderr = %q, want 1 and the stderr kept", e.Code, e.Stderr)
	}
	for _, want := range []string{"the API server did not answer (kubectl version -o json failed): ",
		"; check the kubeconfig and the context"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to contain %q", err, want)
		}
	}
	assertArgvs(t, r, res, kc("version", "-o", "json"))
}

// TestServerVersionKeepsOtherKinds: a refused read stays ErrRefused and a context that has
// ended starts nothing, so neither is blamed on the API server.
func TestServerVersionKeepsOtherKinds(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	_, _, err := r.client.ServerVersion(ctx)
	if !errors.Is(err, runner.ErrRefused) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want ErrRefused only", err)
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, _, err = r.client.ServerVersion(done)
	assertDoneContext(t, r, err)
	if errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want it not blamed on the API server", err)
	}
}
