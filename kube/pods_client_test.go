package kube_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestPods: one `get pods -n <ns> -o name`, and only the pods the workload's name gives its
// pods come back, sorted, out of a namespace that holds other workloads' pods too.
func TestPods(t *testing.T) {
	stdout := "pod/other-7d9f8c6b5-abcde\npod/myapp-7d9f8c6b5-x2k4q\n\n  pod/myapp-7d9f8c6b5-abcde  \n" +
		"pod/myapp-0\npod/myapp-db-0\npod/myapp-web-7d9f8c6b5-x2k4q\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	got, res, err := r.client.Pods(context.Background(), "deployment", "myapp", "solace")
	if err != nil {
		t.Fatalf("Pods: %v", err)
	}
	if want := []string{"myapp-7d9f8c6b5-abcde", "myapp-7d9f8c6b5-x2k4q"}; !slices.Equal(got, want) {
		t.Errorf("Pods = %q, want %q", got, want)
	}
	assertArgvs(t, r, res, kc("get", "pods", "-n", "solace", "-o", "name"))

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	if got, _, err = r.client.Pods(context.Background(), "statefulset", "myapp", "solace"); err != nil ||
		!slices.Equal(got, []string{"myapp-0"}) {
		t.Errorf("Pods(statefulset) = %q, %v, want myapp-0", got, err)
	}
}

// TestPodsCarriesTheFlags: oc, the kubeconfig and the context come first.
func TestPodsCarriesTheFlags(t *testing.T) {
	r := newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, nil)
	_, res, err := r.client.Pods(context.Background(), "deployment", "web", "n")
	if err != nil {
		t.Fatalf("Pods: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "get", "pods", "-n", "n", "-o", "name"})
}

// TestPodsEmptyAnswer: no output, or only blank lines, or no pod that fits, is an empty list
// and a nil error.
func TestPodsEmptyAnswer(t *testing.T) {
	for _, stdout := range []string{"", "\n\n  \n", "pod/other-7d9f8c6b5-abcde\n"} {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
		got, _, err := r.client.Pods(context.Background(), "deployment", "myapp", "solace")
		if err != nil || len(got) != 0 {
			t.Errorf("Pods(%q) = %q, %v, want an empty list and a nil error", stdout, got, err)
		}
	}
}

// TestPodsUnanswered: a line that is not pod/<name> with a subdomain name is ErrUnanswered,
// the line is not shown, and no list comes back.
func TestPodsUnanswered(t *testing.T) {
	for name, stdout := range map[string]string{
		"another kind":      "pod/myapp-7d9f8c6b5-abcde\nnode/" + marker + "\n",
		"no prefix":         marker + "\n",
		"upper case name":   "pod/" + marker + "_X\n",
		"empty name":        "pod/\n",
		"a message":         "No resources found in " + marker + " namespace.\n",
		"a name with a dot": "pod/a..b\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
			got, _, err := r.client.Pods(context.Background(), "deployment", "myapp", "solace")
			if !errors.Is(err, runner.ErrUnanswered) || got != nil {
				t.Errorf("Pods = %q, %v, want ErrUnanswered and no list", got, err)
			}
			assertNoMarker(t, err)
		})
	}
}

// TestPodsReadFailures: a refused read is ErrRefused and any other failure is plain.
func TestPodsReadFailures(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	got, _, err := r.client.Pods(context.Background(), "deployment", "myapp", "solace")
	if !errors.Is(err, runner.ErrRefused) || got != nil {
		t.Errorf("Pods = %q, %v, want ErrRefused and no list", got, err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	if _, _, err = r.client.Pods(context.Background(), "deployment", "myapp", "solace"); asError(t, err).Kind != nil {
		t.Errorf("err = %v, want the plain failure", err)
	}
}

// TestPodsRefuses: a kind PodsOf does not list, a name that is no subdomain and a namespace
// that is no label (or is empty) are refused with nothing run and no value shown.
func TestPodsRefuses(t *testing.T) {
	bad := marker + "_"
	for _, tt := range []struct {
		name         string
		kind, nm, ns string
	}{
		{"kind not listed", "pod", "myapp", "solace"},
		{"kind outside the grammar", bad, "myapp", "solace"},
		{"empty kind", "", "myapp", "solace"},
		{"name", "deployment", bad, "solace"},
		{"empty name", "deployment", "", "solace"},
		{"namespace", "deployment", "myapp", bad},
		{"empty namespace", "deployment", "myapp", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			got, res, err := r.client.Pods(context.Background(), tt.kind, tt.nm, tt.ns)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if got != nil {
				t.Errorf("Pods = %q, want no list", got)
			}
		})
	}
}
