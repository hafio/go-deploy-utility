package containercli_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const statsTemplate = "{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}"

// TestEngineStatsArgv carries solmq-conn-util's test of the same name: it pins the
// template as well as the argv, and --no-stream, whose absence would hang a status run.
func TestEngineStatsArgv(t *testing.T) {
	r := dockerRig(t, nil)
	_, res, err := r.client.Stats(context.Background(), "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, dockerArgv("stats", "--no-stream", "--format", statsTemplate, "a", "b"))
	r = podmanRig(t, nil)
	_, res, err = r.client.Stats(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, podmanArgv("stats", "--no-stream", "--format", statsTemplate, "a"))
}

// TestStatsParsing: the answer is read one line at a time, split on tabs and trimmed; a
// line with fewer than four fields, an empty name or no content is skipped, and the
// strings stay the engine's own.
func TestStatsParsing(t *testing.T) {
	const answer = "solace\t0.52%\t812.3MiB / 1.953GiB\t40.62%\r\n" +
		"short\t1%\t2MiB\n" +
		"\t3%\t4MiB / 1GiB\t0.4%\n" +
		"\n" +
		"  edge  \t 12.50% \t 1GiB / 2GiB \t 50.00% \n" +
		"extra\t1%\t2MiB / 1GiB\t0.2%\tmore\n"
	r := dockerRig(t, always(runnertest.Reply{Stdout: answer, Stderr: "warn\n"}))
	rows, _, err := r.client.Stats(context.Background(), "solace", "edge", "extra")
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	want := []containercli.StatRow{
		{Name: "solace", CPUPerc: "0.52%", MemUsage: "812.3MiB / 1.953GiB", MemPerc: "40.62%"},
		{Name: "edge", CPUPerc: "12.50%", MemUsage: "1GiB / 2GiB", MemPerc: "50.00%"},
		{Name: "extra", CPUPerc: "1%", MemUsage: "2MiB / 1GiB", MemPerc: "0.2%"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows = %+v, want %+v", rows, want)
	}
	if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
		t.Errorf("writers hold %q and %q, want nothing on stdout and the warning on stderr", r.stdout, r.stderr)
	}
	if rows, _, err = dockerRig(t, nil).client.Stats(context.Background(), "a"); err != nil || len(rows) != 0 {
		t.Errorf("an empty answer = %+v, %v; want no rows and no error", rows, err)
	}
}

// TestStatsRefusesBeforeAnyRun: no name, and a name that is not a container name, are
// refused with nothing run and the name not shown.
func TestStatsRefusesBeforeAnyRun(t *testing.T) {
	for _, tt := range []struct {
		name  string
		names []string
	}{
		{"no name", nil},
		{"empty", []string{""}},
		{"leading dash", []string{"-" + marker}},
		{"space", []string{marker + " x"}},
		{"control", []string{marker + "\x07"}},
		{"one of several", []string{"web", marker + "/x"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			rows, res, err := r.client.Stats(context.Background(), tt.names...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if rows != nil {
				t.Errorf("rows = %+v, want none", rows)
			}
			if e := asError(t, err); e.Op != "docker stats" {
				t.Errorf("Op = %q, want docker stats", e.Op)
			}
		})
	}
}

// TestStatsFailureIsPlain: a failed sample is the core's plain failure with the code and
// stderr, which a tool turns into a note; it is no kind of answer.
func TestStatsFailureIsPlain(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stderr: "No such container: web\n", Code: 1}))
	rows, res, err := r.client.Stats(context.Background(), "web")
	e := asError(t, err)
	if rows != nil || e.Kind != nil || e.Code != 1 || !strings.Contains(e.Stderr, "No such container") || res.ExitCode != 1 {
		t.Errorf("Stats = %+v, %v (%+v); want a plain failure with code 1 and the stderr", rows, err, res)
	}
	if errors.Is(err, runner.ErrNotFound) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("err = %v, want no kind", err)
	}
}
