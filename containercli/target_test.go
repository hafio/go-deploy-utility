package containercli_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestContainerTargetIsATarget: the value of Container satisfies runner.Target (checked at
// compile time here and in the package), and each of its seven methods runs the command
// of the client's own method with the name bound.
func TestContainerTargetIsATarget(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: "out\n"}))
	var target runner.Target = r.client.Container("sol-pod")

	files := sessionFiles(t)
	files.Stdin, files.TTY = true, true
	steps := []struct {
		name string
		run  func() (runner.Result, error)
		want []string
	}{
		{"Exec", func() (runner.Result, error) { return target.Exec(ctx, "id", "-u") },
			dockerArgv("exec", "sol-pod", "id", "-u")},
		{"ExecOutput", func() (runner.Result, error) {
			out, res, err := target.ExecOutput(ctx, []byte("in"), "cat")
			if string(out) != "out\n" {
				t.Errorf("ExecOutput returned %q, want the stdout", out)
			}
			return res, err
		}, dockerArgv("exec", "-i", "sol-pod", "cat")},
		{"Attach", func() (runner.Result, error) { return target.Attach(files, "sh") },
			dockerArgv("exec", "-i", "-t", "sol-pod", "sh")},
		{"Upload", func() (runner.Result, error) { return target.Upload(ctx, "/tmp/x", []byte("b"), false) },
			dockerArgv("exec", "-i", "sol-pod", "sh", "-c", "cat > '/tmp/x'")},
		{"CopyTo", func() (runner.Result, error) { return target.CopyTo(ctx, "l.txt", "/tmp/l.txt") },
			dockerArgv("cp", "l.txt", "sol-pod:/tmp/l.txt")},
		{"CopyFrom", func() (runner.Result, error) { return target.CopyFrom(ctx, "/tmp/r", "./r") },
			dockerArgv("cp", "sol-pod:/tmp/r", "./r")},
		{"Logs", func() (runner.Result, error) { return target.Logs(ctx, runner.LogOptions{Tail: 5}) },
			dockerArgv("logs", "--tail", "5", "sol-pod")},
	}
	for i, s := range steps {
		res, err := s.run()
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		calls := r.fake.Calls()
		if len(calls) != i+1 || !slices.Equal(calls[i].Argv, s.want) || !slices.Equal(res.Argv, s.want) {
			t.Errorf("%s: commands = %v, Result.Argv = %q; want %q", s.name, calls, res.Argv, s.want)
		}
	}
}

// TestContainerTargetChecksTheNameWhenItRuns: Container takes any name and returns no
// error; each method refuses a bad name as ErrNotStarted before anything runs, and the
// error does not show it.
func TestContainerTargetChecksTheNameWhenItRuns(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, nil)
	target := r.client.Container("-" + marker)
	files := sessionFiles(t)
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
		if !errors.Is(err, runner.ErrNotStarted) || !strings.Contains(err.Error(), "container name") {
			t.Errorf("method %d: err = %v, want a refusal naming the container-name rule", i, err)
		}
		assertNoMarker(t, err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// TestContainerTargetFollowsWith: a target of the client With returns writes to the new
// writers, and the original's stay empty.
func TestContainerTargetFollowsWith(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stdout: "line\n"}))
	var out, errBuf bytes.Buffer
	if _, err := r.client.With(&out, &errBuf).Container("sol").Logs(context.Background(), runner.LogOptions{}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "line\n" || r.stdout.Len() != 0 {
		t.Errorf("new writer holds %q, original %q; want the log on the new one only", out.String(), r.stdout)
	}
}
