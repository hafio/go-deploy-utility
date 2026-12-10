package kube_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestPodTargetIsATarget: the value of Pod satisfies runner.Target (checked at compile
// time here and in the package), and each of its seven methods runs the command of the
// client's own method with the pod bound, namespace and container included.
func TestPodTargetIsATarget(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "sol-0", Container: "broker"}
	r := newRig(t, podOC(), always(runnertest.Reply{Stdout: "out\n"}))
	own := newRig(t, podOC(), always(runnertest.Reply{Stdout: "out\n"}))
	var target runner.Target = r.client.Pod(p)

	files, ownFiles := podSession(t), podSession(t)
	files.Stdin, files.TTY, ownFiles.Stdin, ownFiles.TTY = true, true, true, true
	steps := []struct {
		name   string
		viaTgt func() (runner.Result, error)
		viaOwn func() (runner.Result, error)
		want   []string
	}{
		{"Exec", func() (runner.Result, error) { return target.Exec(ctx, "id", "-u") },
			func() (runner.Result, error) { return own.client.Exec(ctx, p, "id", "-u") },
			podOCArgv("exec", "sol-0", "-n", "solace", "-c", "broker", "--", "id", "-u")},
		{"ExecOutput", func() (runner.Result, error) {
			out, res, err := target.ExecOutput(ctx, []byte("in"), "cat")
			if string(out) != "out\n" {
				t.Errorf("ExecOutput returned %q, want the stdout", out)
			}
			return res, err
		}, func() (runner.Result, error) {
			_, res, err := own.client.ExecOutput(ctx, p, []byte("in"), "cat")
			return res, err
		}, podOCArgv("exec", "-i", "sol-0", "-n", "solace", "-c", "broker", "--", "cat")},
		{"Attach", func() (runner.Result, error) { return target.Attach(files, "sh") },
			func() (runner.Result, error) { return own.client.Attach(p, ownFiles, "sh") },
			podOCArgv("exec", "-i", "-t", "sol-0", "-n", "solace", "-c", "broker", "--", "sh")},
		{"Upload", func() (runner.Result, error) { return target.Upload(ctx, "/tmp/x", []byte("b"), false) },
			func() (runner.Result, error) { return own.client.Upload(ctx, p, "/tmp/x", []byte("b"), false) },
			podOCArgv("exec", "-i", "sol-0", "-n", "solace", "-c", "broker", "--", "sh", "-c", "cat > '/tmp/x'")},
		{"CopyTo", func() (runner.Result, error) { return target.CopyTo(ctx, "l.txt", "/tmp/l.txt") },
			func() (runner.Result, error) { return own.client.CopyTo(ctx, p, "l.txt", "/tmp/l.txt") },
			podOCArgv("cp", "-n", "solace", "-c", "broker", "l.txt", "sol-0:/tmp/l.txt")},
		{"CopyFrom", func() (runner.Result, error) { return target.CopyFrom(ctx, "/tmp/r", "r") },
			func() (runner.Result, error) { return own.client.CopyFrom(ctx, p, "/tmp/r", "r") },
			podOCArgv("cp", "-n", "solace", "-c", "broker", "sol-0:/tmp/r", "r")},
		{"Logs", func() (runner.Result, error) { return target.Logs(ctx, runner.LogOptions{Tail: 5}) },
			func() (runner.Result, error) { return own.client.Logs(ctx, p, runner.LogOptions{Tail: 5}) },
			podOCArgv("logs", "sol-0", "-n", "solace", "-c", "broker", "--tail", "5")},
	}
	for i, s := range steps {
		res, err := s.viaTgt()
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if _, err := s.viaOwn(); err != nil {
			t.Fatalf("%s (client): %v", s.name, err)
		}
		calls, ownCalls := r.fake.Calls(), own.fake.Calls()
		if len(calls) != i+1 || !slices.Equal(calls[i].Argv, s.want) || !slices.Equal(res.Argv, s.want) ||
			!slices.Equal(ownCalls[i].Argv, calls[i].Argv) {
			t.Errorf("%s: commands = %v, Result.Argv = %q, the client's own = %q; want %q", s.name, calls, res.Argv,
				ownCalls[i].Argv, s.want)
		}
	}
}

// TestPodTargetChecksThePodWhenItRuns: Pod takes any value and returns no error; each
// method refuses a bad pod as ErrNotStarted before anything runs, and the error does not
// show it.
func TestPodTargetChecksThePodWhenItRuns(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, kube.Config{}, nil)
	target := r.client.Pod(kube.Pod{Name: "-" + marker})
	files := podSession(t)
	files.Stdin = true
	var errs []error
	_, err := target.Exec(ctx, "id")
	errs = append(errs, err)
	_, _, err = target.ExecOutput(ctx, nil, "id")
	errs = append(errs, err)
	_, err = target.Attach(files, "id")
	errs = append(errs, err)
	_, err = target.Upload(ctx, "/tmp/x", nil, false)
	errs = append(errs, err)
	_, err = target.CopyTo(ctx, "a", "/b")
	errs = append(errs, err)
	_, err = target.CopyFrom(ctx, "/b", "a")
	errs = append(errs, err)
	_, err = target.Logs(ctx, runner.LogOptions{})
	errs = append(errs, err)
	for i, err := range errs {
		if !errors.Is(err, runner.ErrNotStarted) || !strings.Contains(err.Error(), "pod name") {
			t.Errorf("method %d: err = %v, want a refusal naming the pod-name rule", i, err)
		}
		assertNoMarker(t, err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// TestPodTargetFollowsWith: a target of the client With returns writes to the new writers,
// and the original's stay empty.
func TestPodTargetFollowsWith(t *testing.T) {
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "line\n"}))
	var out, errBuf bytes.Buffer
	if _, err := r.client.With(&out, &errBuf).Pod(kube.Pod{Name: "sol-0"}).Logs(context.Background(), runner.LogOptions{}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "line\n" || r.stdout.Len() != 0 {
		t.Errorf("new writer holds %q, original %q; want the log on the new one only", out.String(), r.stdout)
	}
}
