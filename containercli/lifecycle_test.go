package containercli_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// bothEngines are the two engines a method is run on, each with its argv helper.
var bothEngines = []struct {
	engine containercli.Engine
	argv   func(...string) []string
}{{containercli.Docker, dockerArgv}, {containercli.Podman, podmanArgv}}

// lifecycleVerbs are the three verbs of a Client, each picked from a Client.
var lifecycleVerbs = map[string]func(*containercli.Client) func(context.Context, string) (runner.Result, error){
	"start":   func(c *containercli.Client) func(context.Context, string) (runner.Result, error) { return c.Start },
	"stop":    func(c *containercli.Client) func(context.Context, string) (runner.Result, error) { return c.Stop },
	"restart": func(c *containercli.Client) func(context.Context, string) (runner.Result, error) { return c.Restart },
}

// TestStartStopRestartArgv: each verb is `<engine> <verb> <name>` on the engine core, with
// both streams on the writers and the Result naming the command.
func TestStartStopRestartArgv(t *testing.T) {
	for _, e := range bothEngines {
		for verb, pick := range lifecycleVerbs {
			r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "solace\n", Stderr: "w\n"}))
			res, err := pick(r.client)(context.Background(), "solace-primary")
			if err != nil {
				t.Fatalf("%s %s: %v", e.engine, verb, err)
			}
			assertArgvs(t, r, res, e.argv(verb, "solace-primary"))
			if r.stdout.String() != "solace\n" || r.stderr.String() != "w\n" || res.ExitCode != 0 {
				t.Errorf("%s %s: writers hold %q and %q, exit %d; want both streams and 0", e.engine, verb,
					r.stdout, r.stderr, res.ExitCode)
			}
		}
	}
	r := newRig(t, containercli.Config{Engine: containercli.Docker, Context: "prod"}, nil)
	res, err := r.client.Restart(context.Background(), "solace")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, dockerArgv("--context=prod", "restart", "solace"))
}

// TestStartStopRestartFailureIsPlain: a verb that ran and failed is the plain failure
// (no kind) with its code, the op and the engine's stderr; a context already done never
// starts it.
func TestStartStopRestartFailureIsPlain(t *testing.T) {
	for verb, pick := range lifecycleVerbs {
		r := dockerRig(t, always(runnertest.Reply{Stderr: "Error: No such container: solace\n", Code: 1}))
		res, err := pick(r.client)(context.Background(), "solace")
		e := asError(t, err)
		if e.Kind != nil || e.Code != 1 || e.Op != "docker "+verb || e.Stderr != "Error: No such container: solace\n" {
			t.Errorf("%s: Error = %+v, want a plain failure with its code and stderr", verb, e)
		}
		if res.ExitCode != 1 {
			t.Errorf("%s: ExitCode = %d, want 1", verb, res.ExitCode)
		}

		r = dockerRig(t, nil)
		done, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := pick(r.client)(done, "solace"); !errors.Is(err, runner.ErrNotStarted) || len(r.fake.Calls()) != 0 {
			t.Errorf("%s: done context: err = %v, calls = %v; want ErrNotStarted and nothing run", verb, err, r.fake.Calls())
		}
	}
}

// TestStartStopRestartRefuseABadName: a name that fails ValidName is refused before
// anything runs, and the error does not show it.
func TestStartStopRestartRefuseABadName(t *testing.T) {
	for _, name := range []string{"", "-" + marker, "a b" + marker, "a\x1b" + marker, "web/" + marker, "_" + marker} {
		for verb, pick := range lifecycleVerbs {
			r := dockerRig(t, nil)
			res, err := pick(r.client)(context.Background(), name)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if e := asError(t, err); e.Op != "docker "+verb || !strings.Contains(err.Error(), "container name") {
				t.Errorf("%s: err = %q, want op docker %s naming the container-name rule", verb, err, verb)
			}
		}
	}
}

// TestLogsArgv: `logs [-f] [--timestamps] [--tail <n>] [--since <n>s] <name>`, in that
// order, on both engines, streamed to the writers. A zero Tail or Since leaves its flag
// out, and Since is whole seconds rounded up. FromNow is `--tail 0`, alone or with -f.
func TestLogsArgv(t *testing.T) {
	for _, e := range bothEngines {
		for _, tt := range []struct {
			name string
			o    runner.LogOptions
			tail []string
		}{
			{"no options", runner.LogOptions{}, nil},
			{"follow", runner.LogOptions{Follow: true}, []string{"-f"}},
			{"timestamps", runner.LogOptions{Timestamps: true}, []string{"--timestamps"}},
			{"tail", runner.LogOptions{Tail: 50}, []string{"--tail", "50"}},
			{"from now", runner.LogOptions{FromNow: true}, []string{"--tail", "0"}},
			{"from now with follow", runner.LogOptions{FromNow: true, Follow: true}, []string{"-f", "--tail", "0"}},
			{"since whole seconds", runner.LogOptions{Since: 90 * time.Second}, []string{"--since", "90s"}},
			{"since rounded up", runner.LogOptions{Since: 1500 * time.Millisecond}, []string{"--since", "2s"}},
			{"since under a second", runner.LogOptions{Since: time.Nanosecond}, []string{"--since", "1s"}},
			{"since an hour", runner.LogOptions{Since: time.Hour}, []string{"--since", "3600s"}},
			{"all of them", runner.LogOptions{Follow: true, Timestamps: true, Tail: 20, Since: time.Minute},
				[]string{"-f", "--timestamps", "--tail", "20", "--since", "60s"}},
		} {
			t.Run(string(e.engine)+" "+tt.name, func(t *testing.T) {
				r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "line\n", Stderr: "e\n"}))
				res, err := r.client.Logs(context.Background(), "solmq-connector", tt.o)
				if err != nil {
					t.Fatal(err)
				}
				assertArgvs(t, r, res, e.argv(append(append([]string{"logs"}, tt.tail...), "solmq-connector")...))
				if r.stdout.String() != "line\n" || r.stderr.String() != "e\n" {
					t.Errorf("writers hold %q and %q, want both streams", r.stdout, r.stderr)
				}
			})
		}
	}
}

// TestLogsPreviousRefusedBeforeAnyRun: Previous is ErrUnsupported on both engines before
// anything runs, in the words of the --previous refusal.
func TestLogsPreviousRefusedBeforeAnyRun(t *testing.T) {
	for _, e := range bothEngines {
		r := newRig(t, containercli.Config{Engine: e.engine}, nil)
		res, err := r.client.Logs(context.Background(), "solace", runner.LogOptions{Previous: true, Follow: true})
		if !errors.Is(err, runner.ErrUnsupported) || errors.Is(err, runner.ErrNotStarted) {
			t.Fatalf("%s: err = %v, want kind ErrUnsupported only", e.engine, err)
		}
		if x := asError(t, err); x.Code != -1 || x.Op != string(e.engine)+" logs" {
			t.Errorf("%s: Error = %+v, want code -1 and op %s logs", e.engine, x, e.engine)
		}
		for _, w := range []string{"--previous is a kubernetes option", e.engine.Title(),
			"nothing to read", "leave it off"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: err = %q, want it to contain %q", e.engine, err, w)
			}
		}
		want := "--previous is a kubernetes option: " + e.engine.Title() +
			" keeps no previous container's log, so there is nothing to read; leave it off"
		if !strings.HasSuffix(err.Error(), want) {
			t.Errorf("%s: err = %q, want it to end with %q", e.engine, err, want)
		}
		if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil || len(r.fake.Calls()) != 0 {
			t.Errorf("%s: Result = %+v, calls = %v; want the not-run Result and no command", e.engine, res, r.fake.Calls())
		}
	}
}

// TestLogsRefusals: a bad name, a negative Tail or Since and FromNow with a Tail are refused before anything
// runs, as ErrNotStarted that never shows the name.
func TestLogsRefusals(t *testing.T) {
	for _, tt := range []struct {
		name string
		cn   string
		o    runner.LogOptions
		want string
	}{
		{"bad name", "-" + marker, runner.LogOptions{}, "container name"},
		{"negative tail", "solace", runner.LogOptions{Tail: -1}, "tail line count is negative"},
		{"negative since", "solace", runner.LogOptions{Since: -time.Second}, "since duration is negative"},
		{"from now with a tail", "solace", runner.LogOptions{FromNow: true, Tail: 5}, "FromNow and Tail are both set"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			res, err := r.client.Logs(context.Background(), tt.cn, tt.o)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestLogsFailureIsPlain: a logs command that failed is the plain failure with its code;
// the log was streamed, so no stderr is kept.
func TestLogsFailureIsPlain(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stderr: "no such container\n", Code: 1}))
	res, err := r.client.Logs(context.Background(), "solace", runner.LogOptions{})
	e := asError(t, err)
	if e.Kind != nil || e.Code != 1 || e.Stderr != "" || res.ExitCode != 1 {
		t.Errorf("Error = %+v, Result = %+v; want a plain failure with no kept stderr", e, res)
	}
	if r.stderr.String() != "no such container\n" {
		t.Errorf("stderr writer holds %q, want the engine's text", r.stderr)
	}
}
