package kube_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestLogsArgvPerPlatform carries solmq-conn-util's test of the same name for Kubernetes,
// and solace-util's TestLogsPassthrough: `logs <pod> [-n <ns>] [-c <c>] [-p] [-f]
// [--timestamps] [--tail <n>] [--since <n>s]`, the pod bare and then its namespace and
// container, then the flags in a fixed order, streamed to the writers. A zero Tail or Since
// leaves its flag out, and Since is whole seconds rounded up. Each row runs with the
// defaults and under oc with the kubeconfig and the context.
func TestLogsArgvPerPlatform(t *testing.T) {
	for _, cfg := range podCfgs {
		for _, tt := range []struct {
			name string
			pod  kube.Pod
			o    runner.LogOptions
			want []string
		}{
			{"every flag", kube.Pod{Namespace: "prod", Name: "pod-a", Container: "connector"},
				runner.LogOptions{Previous: true, Follow: true, Timestamps: true, Tail: 50, Since: 10 * time.Minute},
				[]string{"logs", "pod-a", "-n", "prod", "-c", "connector", "-p", "-f", "--timestamps", "--tail", "50",
					"--since", "600s"}},
			{"operator pod, follow and tail", kube.Pod{Namespace: "solace", Name: "dev-broker-pubsubplus-p-0"},
				runner.LogOptions{Follow: true, Tail: 100},
				[]string{"logs", "dev-broker-pubsubplus-p-0", "-n", "solace", "-f", "--tail", "100"}},
			{"no options", kube.Pod{Name: "pod-a"}, runner.LogOptions{}, []string{"logs", "pod-a"}},
			{"container only", kube.Pod{Name: "pod-a", Container: "c"}, runner.LogOptions{},
				[]string{"logs", "pod-a", "-c", "c"}},
			{"since whole seconds", kube.Pod{Name: "pod-a"}, runner.LogOptions{Since: 90 * time.Second},
				[]string{"logs", "pod-a", "--since", "90s"}},
			{"since rounded up", kube.Pod{Name: "pod-a"}, runner.LogOptions{Since: 1500 * time.Millisecond},
				[]string{"logs", "pod-a", "--since", "2s"}},
			{"since under a second", kube.Pod{Name: "pod-a"}, runner.LogOptions{Since: time.Nanosecond},
				[]string{"logs", "pod-a", "--since", "1s"}},
			{"timestamps", kube.Pod{Name: "pod-a"}, runner.LogOptions{Timestamps: true},
				[]string{"logs", "pod-a", "--timestamps"}},
		} {
			t.Run(cfg.name+" "+tt.name, func(t *testing.T) {
				r := newRig(t, cfg.cfg, always(runnertest.Reply{Stdout: "line\n", Stderr: "e\n"}))
				res, err := r.client.Logs(context.Background(), tt.pod, tt.o)
				if err != nil {
					t.Fatal(err)
				}
				assertArgvs(t, r, res, cfg.argv(tt.want...))
				if r.stdout.String() != "line\n" || r.stderr.String() != "e\n" {
					t.Errorf("writers hold %q and %q, want both streams", r.stdout, r.stderr)
				}
			})
		}
	}
}

// TestLogsFromNow: FromNow is `--tail 0` where `--tail <n>` stands, alone, with Follow and
// with Since, on a pod and on a workload; a zero Tail beside it is no conflict. With a
// Tail it is refused before anything runs, and the message names the two options and shows
// no value.
func TestLogsFromNow(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	for _, tt := range []struct {
		name     string
		o        runner.LogOptions
		pod      []string
		workload []string
	}{
		{"alone", runner.LogOptions{FromNow: true},
			[]string{"logs", "pod-0", "-n", "solace", "--tail", "0"},
			[]string{"logs", "deployment/web", "-n", "solace", "--tail", "0"}},
		{"with follow", runner.LogOptions{FromNow: true, Follow: true},
			[]string{"logs", "pod-0", "-n", "solace", "-f", "--tail", "0"},
			[]string{"logs", "deployment/web", "-n", "solace", "-f", "--tail", "0"}},
		{"with since and a zero tail", runner.LogOptions{FromNow: true, Since: time.Minute, Tail: 0},
			[]string{"logs", "pod-0", "-n", "solace", "--tail", "0", "--since", "60s"},
			[]string{"logs", "deployment/web", "-n", "solace", "--tail", "0", "--since", "60s"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Logs(ctx, p, tt.o)
			if err != nil {
				t.Fatalf("Logs: %v", err)
			}
			assertArgvs(t, r, res, kc(tt.pod...))
			r = newRig(t, kube.Config{}, nil)
			res, err = r.client.WorkloadLogs(ctx, "deployment", "web", "solace", tt.o)
			if err != nil {
				t.Fatalf("WorkloadLogs: %v", err)
			}
			assertArgvs(t, r, res, kc(tt.workload...))
		})
	}
	r := newRig(t, kube.Config{}, nil)
	o := runner.LogOptions{FromNow: true, Tail: 5}
	res, err := r.client.Logs(ctx, p, o)
	assertRefused(t, r, res, err)
	for _, w := range []string{"FromNow", "Tail"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("Logs: err = %q, want it to name %s", err, w)
		}
	}
	if strings.Contains(err.Error(), "5") {
		t.Errorf("Logs: err = %q, which shows the value", err)
	}
	res, err = r.client.WorkloadLogs(ctx, "deployment", "web", "solace", o)
	assertRefused(t, r, res, err)
}

// TestLogsRefusals: a negative Tail or Since and FromNow with a Tail are refused before
// anything runs, as ErrNotStarted, on a pod and on a workload.
func TestLogsRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		o    runner.LogOptions
		want string
	}{
		{"negative tail", runner.LogOptions{Tail: -1}, "tail line count is negative"},
		{"negative since", runner.LogOptions{Since: -time.Second}, "since duration is negative"},
		{"from now with a tail", runner.LogOptions{FromNow: true, Tail: 1}, "FromNow and Tail"},
		{"from now with a negative tail", runner.LogOptions{FromNow: true, Tail: -1}, "tail line count is negative"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Logs(ctx, kube.Pod{Name: "pod-0"}, tt.o)
			assertRefused(t, r, res, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Logs: err = %q, want it to say %q", err, tt.want)
			}
			res, err = r.client.WorkloadLogs(ctx, "deployment", "web", "solace", tt.o)
			assertRefused(t, r, res, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("WorkloadLogs: err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestWorkloadLogsArgv: `logs <kind>/<name> -n <ns>` with Logs' flags, for each of the five
// kinds kubectl resolves to a pod, with no container; the log goes to the writer and so
// does kubectl's note of which pod it chose, on stderr.
func TestWorkloadLogsArgv(t *testing.T) {
	ctx := context.Background()
	for _, cfg := range podCfgs {
		for _, kind := range []string{"deployment", "statefulset", "daemonset", "replicaset", "job"} {
			t.Run(cfg.name+" "+kind, func(t *testing.T) {
				r := newRig(t, cfg.cfg, always(runnertest.Reply{Stdout: "line\n", Stderr: "Found 2 pods, using pod/x\n"}))
				res, err := r.client.WorkloadLogs(ctx, kind, "dev-broker-operator", "solace", runner.LogOptions{})
				if err != nil {
					t.Fatal(err)
				}
				assertArgvs(t, r, res, cfg.argv("logs", kind+"/dev-broker-operator", "-n", "solace"))
				if r.stdout.String() != "line\n" || r.stderr.String() != "Found 2 pods, using pod/x\n" {
					t.Errorf("writers hold %q and %q, want both streams", r.stdout, r.stderr)
				}
			})
		}
	}
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.WorkloadLogs(ctx, "deployment", "web.v2", "solace", runner.LogOptions{Previous: true, Follow: true,
		Timestamps: true, Tail: 20, Since: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, kc("logs", "deployment/web.v2", "-n", "solace", "-p", "-f", "--timestamps", "--tail", "20",
		"--since", "3600s"))
}

// TestWorkloadLogsRefusals: each of the five kinds is accepted; any other word, a
// cronjob, a capital, an empty kind, a kind with a group and a bad name or namespace are
// refused with nothing run, and the value is never shown.
func TestWorkloadLogsRefusals(t *testing.T) {
	ctx := context.Background()
	for _, kind := range []string{"deployment", "statefulset", "daemonset", "replicaset", "job"} {
		r := newRig(t, kube.Config{}, nil)
		if _, err := r.client.WorkloadLogs(ctx, kind, "web", "solace", runner.LogOptions{}); err != nil {
			t.Errorf("kind %s: %v, want it accepted", kind, err)
		}
	}
	for _, tt := range []struct {
		name, kind, objName, ns string
		want                    string
	}{
		{"cronjob", "cronjob", "web", "solace", "deployment, statefulset, daemonset, replicaset"},
		{"capital", "Deployment", "web", "solace", "in lower case"},
		{"empty kind", "", "web", "solace", "deployment, statefulset, daemonset, replicaset"},
		{"kind with a group", "deployment.apps", "web", "solace", "deployment, statefulset, daemonset, replicaset"},
		{"kind with the marker", "deployment" + marker, "web", "solace", "deployment, statefulset, daemonset, replicaset"},
		{"pod", "pod", "web", "solace", "deployment, statefulset, daemonset, replicaset"},
		{"empty name", "deployment", "", "solace", "object name"},
		{"bad name", "deployment", "Bad" + marker, "solace", "object name"},
		{"name with a slash", "deployment", "a/" + marker, "solace", "object name"},
		{"empty namespace", "deployment", "web", "", "namespace"},
		{"bad namespace", "deployment", "web", "Bad" + marker, "namespace"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.WorkloadLogs(ctx, tt.kind, tt.objName, tt.ns, runner.LogOptions{})
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}
