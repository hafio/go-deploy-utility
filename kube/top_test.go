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

// TestKubernetesTopArgv carries solmq-conn-util's (A) TestKubernetesTopArgv: one `top pod
// -n <ns> --containers --no-headers` whatever the number of pod names, which are not on the
// argv; the rows come back as kubectl printed them; oc and the flags come before the words.
func TestKubernetesTopArgv(t *testing.T) {
	ctx := context.Background()
	stdout := "pod-a main 12m 34Mi\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	got, res, err := r.client.Top(ctx, "solace", "pod-a")
	if err != nil {
		t.Fatalf("Top: %v", err)
	}
	if want := []kube.TopRow{{Pod: "pod-a", Container: "main", CPU: "12m", Memory: "34Mi"}}; !slices.Equal(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
	assertArgvs(t, r, res, kc("top", "pod", "-n", "solace", "--containers", "--no-headers"))

	r = newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, always(runnertest.Reply{Stdout: stdout}))
	_, res, err = r.client.Top(ctx, "solace", "pod-a", "pod-b")
	if err != nil {
		t.Fatalf("Top: %v", err)
	}
	assertArgvs(t, r, res, []string{"oc", "--kubeconfig=/k/c", "--context=prod", "top", "pod", "-n", "solace",
		"--containers", "--no-headers"})
}

// TestKubernetesTopWithoutMetricsAPIWraps carries solmq-conn-util's (A)
// TestKubernetesTopWithoutMetricsAPIWraps: "Metrics API not available" on stderr is
// ErrUnsupported, with the stderr kept.
func TestKubernetesTopWithoutMetricsAPIWraps(t *testing.T) {
	stderr := "error: Metrics API not available\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: stderr, Code: 1}))
	got, _, err := r.client.Top(context.Background(), "solace", "pod-a")
	if !errors.Is(err, runner.ErrUnsupported) || got != nil || asError(t, err).Stderr != stderr {
		t.Errorf("Top = %v, %v, want ErrUnsupported with the stderr kept and no rows", got, err)
	}
}

// TestTopRows: a line with fewer than four fields is skipped, a row of a pod that was not
// asked for is dropped, a pod with no row has none, the two containers of a pod are two
// rows, the order printed is kept, and extra fields and blank lines are ignored.
func TestTopRows(t *testing.T) {
	stdout := "pod-b main 3m 4Mi\n" +
		"short 1m 2Mi\n" +
		"\n" +
		"other main 9m 9Mi\n" +
		"pod-a main 12m 34Mi\n" +
		"pod-a sidecar   1m\t5Mi  extra\n" +
		"pod-c main\n"
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: stdout}))
	got, _, err := r.client.Top(context.Background(), "solace", "pod-a", "pod-b", "pod-c", "pod-d", "short")
	if err != nil {
		t.Fatalf("Top: %v", err)
	}
	want := []kube.TopRow{
		{Pod: "pod-b", Container: "main", CPU: "3m", Memory: "4Mi"},
		{Pod: "pod-a", Container: "main", CPU: "12m", Memory: "34Mi"},
		{Pod: "pod-a", Container: "sidecar", CPU: "1m", Memory: "5Mi"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}

	r = newRig(t, kube.Config{}, nil)
	got, _, err = r.client.Top(context.Background(), "solace", "pod-a")
	if err != nil || got != nil {
		t.Errorf("Top = %v, %v, want no rows and a nil error", got, err)
	}
}

// TestTopKinds: a refused read is ErrRefused, the metrics text is ErrUnsupported only when
// it is on stderr, any other failure is plain, and a context that has ended starts nothing.
func TestTopKinds(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
	if got, _, err := r.client.Top(ctx, "solace", "pod-a"); !errors.Is(err, runner.ErrRefused) || got != nil {
		t.Errorf("Top = %v, %v, want ErrRefused and no rows", got, err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
	if _, _, err := r.client.Top(ctx, "solace", "pod-a"); asError(t, err).Kind != nil {
		t.Errorf("err = %v, want the plain failure", err)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "error: Metrics API not available\n"}))
	if got, _, err := r.client.Top(ctx, "solace", "pod-a"); err != nil || got != nil {
		t.Errorf("Top = %v, %v, want the metrics text on stdout to mean nothing", got, err)
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = newRig(t, kube.Config{}, nil)
	_, _, err := r.client.Top(done, "solace", "pod-a")
	assertDoneContext(t, r, err)
}

// TestTopRefusals: a namespace that is no label (or is empty), no pod name and a pod name
// that is no subdomain are refused with nothing run and no value shown.
func TestTopRefusals(t *testing.T) {
	bad := marker + ";x"
	for _, tt := range []struct {
		name string
		ns   string
		pods []string
	}{
		{"bad namespace", bad, []string{"pod-a"}},
		{"empty namespace", "", []string{"pod-a"}},
		{"no pod", "solace", nil},
		{"bad pod", "solace", []string{bad}},
		{"second pod bad", "solace", []string{"pod-a", marker + "_"}},
		{"empty pod", "solace", []string{""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			got, res, err := r.client.Top(context.Background(), tt.ns, tt.pods...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if got != nil {
				t.Errorf("Top = %v, want nil", got)
			}
		})
	}
}
