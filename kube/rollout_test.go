package kube_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// forbiddenRollout is kubectl's refusal of a rollout wait, as tool B's test prints it.
const forbiddenRollout = `Error from server (Forbidden): statefulsets.apps "dev-broker-pubsubplus-b" is forbidden: ` +
	`User "u" cannot get resource "statefulsets" in API group "apps" in the namespace "solace"` + "\n"

// TestScale: the argv has the kind and name as one word, -n only for a namespace, and the
// replica count; zero is a count.
func TestScale(t *testing.T) {
	for _, tt := range []struct {
		name     string
		kind, nm string
		ns       string
		replicas int
		want     []string
	}{
		{"with a namespace", "statefulset", "dev-broker-pubsubplus-p", "solace", 2,
			kc("scale", "statefulset/dev-broker-pubsubplus-p", "-n", "solace", "--replicas=2")},
		{"no namespace", "deployment", "web", "", 1, kc("scale", "deployment/web", "--replicas=1")},
		{"zero", "deployment.apps", "web", "n", 0, kc("scale", "deployment.apps/web", "-n", "n", "--replicas=0")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Scale(context.Background(), tt.kind, tt.nm, tt.ns, tt.replicas)
			if err != nil {
				t.Fatalf("Scale: %v", err)
			}
			assertArgvs(t, r, res, tt.want)
		})
	}
}

// TestScaleRefuses: a kind, name or namespace outside its rule and a negative count are
// refused with nothing run and the value never shown.
func TestScaleRefuses(t *testing.T) {
	bad := marker + "_"
	for _, tt := range []struct {
		name         string
		kind, nm, ns string
		replicas     int
	}{
		{"kind", bad, "web", "solace", 1},
		{"empty kind", "", "web", "solace", 1},
		{"name", "deployment", bad, "solace", 1},
		{"empty name", "deployment", "", "solace", 1},
		{"namespace", "deployment", "web", bad, 1},
		{"negative", "deployment", "web", "solace", -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Scale(context.Background(), tt.kind, tt.nm, tt.ns, tt.replicas)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestReplicasStop carries solace-util's TestReplicasStop: the three StatefulSets of a
// high-availability set are scaled to zero one after the other, the namespace after the
// target; a scale that fails stops at once with the plain failure.
func TestReplicasStop(t *testing.T) {
	roles := []string{"dev-broker-pubsubplus-p", "dev-broker-pubsubplus-b", "dev-broker-pubsubplus-m"}
	t.Run("scales all three to zero", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		var res runner.Result
		for _, name := range roles {
			var err error
			if res, err = r.client.Scale(context.Background(), "statefulset", name, "solace", 0); err != nil {
				t.Fatalf("Scale(%s): %v", name, err)
			}
		}
		assertArgvs(t, r, res,
			kc("scale", "statefulset/"+roles[0], "-n", "solace", "--replicas=0"),
			kc("scale", "statefulset/"+roles[1], "-n", "solace", "--replicas=0"),
			kc("scale", "statefulset/"+roles[2], "-n", "solace", "--replicas=0"))
	})
	t.Run("a failing scale is the plain failure", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "boom\n", Code: 1}))
		_, err := r.client.Scale(context.Background(), "statefulset", roles[0], "solace", 0)
		if e := asError(t, err); e.Kind != nil || e.Code != 1 || e.Stderr != "boom\n" {
			t.Errorf("err = %+v, want the plain failure with its stderr", e)
		}
	})
}

// TestRolloutRestart: the argv, and the refusals with nothing run.
func TestRolloutRestart(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.RolloutRestart(context.Background(), "statefulset", "web", "solace")
	if err != nil {
		t.Fatalf("RolloutRestart: %v", err)
	}
	assertArgvs(t, r, res, kc("rollout", "restart", "statefulset/web", "-n", "solace"))

	r = newRig(t, kube.Config{}, nil)
	if res, err = r.client.RolloutRestart(context.Background(), "deployment", "web", ""); err != nil {
		t.Fatalf("RolloutRestart: %v", err)
	}
	assertArgvs(t, r, res, kc("rollout", "restart", "deployment/web"))

	bad := marker + "_"
	for name, args := range map[string][3]string{
		"kind":      {bad, "web", "solace"},
		"name":      {"deployment", bad, "solace"},
		"namespace": {"deployment", "web", bad},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.RolloutRestart(context.Background(), args[0], args[1], args[2])
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestRolloutStatusZeroIsDefault: a zero timeout is the 300 seconds of DefaultRolloutTimeout
// (the string constant of the builders says the same), a given one is written in whole
// seconds rounded up, and a negative one is refused with nothing run.
func TestRolloutStatusZeroIsDefault(t *testing.T) {
	if kube.DefaultRolloutTimeout != 300*time.Second || kube.RolloutTimeout != "300s" {
		t.Errorf("DefaultRolloutTimeout = %v, RolloutTimeout = %q, want 300s for both",
			kube.DefaultRolloutTimeout, kube.RolloutTimeout)
	}
	for _, tt := range []struct {
		d    time.Duration
		want string
	}{
		{0, "300s"}, {time.Nanosecond, "1s"}, {1500 * time.Millisecond, "2s"}, {90 * time.Second, "90s"},
	} {
		t.Run(fmt.Sprint(tt.d), func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.RolloutStatus(context.Background(), "statefulset", "web", "solace", tt.d)
			if err != nil {
				t.Fatalf("RolloutStatus: %v", err)
			}
			assertArgvs(t, r, res, kc("rollout", "status", "statefulset/web", "-n", "solace", "--timeout="+tt.want))
		})
	}
	t.Run("no namespace", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.RolloutStatus(context.Background(), "deployment", "web", "", 0)
		if err != nil {
			t.Fatalf("RolloutStatus: %v", err)
		}
		assertArgvs(t, r, res, kc("rollout", "status", "deployment/web", "--timeout=300s"))
	})
	t.Run("negative", func(t *testing.T) {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.RolloutStatus(context.Background(), "deployment", "web", "solace", -time.Second)
		assertRefused(t, r, res, err)
	})
	bad := marker + "_"
	for name, args := range map[string][3]string{
		"kind":      {bad, "web", "solace"},
		"name":      {"deployment", bad, "solace"},
		"namespace": {"deployment", "web", bad},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.RolloutStatus(context.Background(), args[0], args[1], args[2], 0)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestRestartPodWarnsWhenTheRolloutWaitIsRefused carries solace-util's test of the same
// name: the policy (warn, and the step succeeds) stays in the tool, so here a refused wait
// is runner.ErrRefused with kubectl's stderr kept, and a wait that ran out is
// runner.ErrTimedOut and not a refusal, by kubectl's line or by the context.
func TestRestartPodWarnsWhenTheRolloutWaitIsRefused(t *testing.T) {
	ctx := context.Background()
	t.Run("refused", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbiddenRollout, Code: 1}))
		_, err := r.client.RolloutStatus(ctx, "statefulset", "dev-broker-pubsubplus-b", "solace", 0)
		if !errors.Is(err, runner.ErrRefused) || errors.Is(err, runner.ErrTimedOut) {
			t.Fatalf("err = %v, want ErrRefused alone", err)
		}
		if e := asError(t, err); e.Stderr != forbiddenRollout || e.Code != 1 {
			t.Errorf("Code = %d, Stderr = %q, want 1 and the stderr kept", e.Code, e.Stderr)
		}
	})
	t.Run("kubectl gave up", func(t *testing.T) {
		stderr := "error: timed out waiting for the condition\n"
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: stderr, Code: 1}))
		_, err := r.client.RolloutStatus(ctx, "statefulset", "web", "solace", 0)
		if !errors.Is(err, runner.ErrTimedOut) || errors.Is(err, runner.ErrRefused) || asError(t, err).Stderr != stderr {
			t.Errorf("err = %v, want ErrTimedOut with the stderr kept", err)
		}
	})
	t.Run("context ended", func(t *testing.T) {
		r := newRig(t, kube.Config{}, always(runnertest.Reply{Err: fmt.Errorf("kubectl: %w", context.DeadlineExceeded)}))
		_, err := r.client.RolloutStatus(ctx, "statefulset", "web", "solace", 0)
		if !errors.Is(err, runner.ErrTimedOut) || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want ErrTimedOut wrapping the context's error", err)
		}
	})
}

// TestRolloutAndScaleCarryTheFlags: oc, the kubeconfig and the context come before the
// method's own words on Scale, RolloutRestart and RolloutStatus.
func TestRolloutAndScaleCarryTheFlags(t *testing.T) {
	r := newRig(t, kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}, nil)
	ctx := context.Background()
	if _, err := r.client.Scale(ctx, "deployment", "web", "n", 3); err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if _, err := r.client.RolloutRestart(ctx, "deployment", "web", "n"); err != nil {
		t.Fatalf("RolloutRestart: %v", err)
	}
	res, err := r.client.RolloutStatus(ctx, "deployment", "web", "n", 0)
	if err != nil {
		t.Fatalf("RolloutStatus: %v", err)
	}
	pre := []string{"oc", "--kubeconfig=/k/c", "--context=prod"}
	assertArgvs(t, r, res,
		append(append([]string{}, pre...), "scale", "deployment/web", "-n", "n", "--replicas=3"),
		append(append([]string{}, pre...), "rollout", "restart", "deployment/web", "-n", "n"),
		append(append([]string{}, pre...), "rollout", "status", "deployment/web", "-n", "n", "--timeout=300s"))
}
