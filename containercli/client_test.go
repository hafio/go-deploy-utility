package containercli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// marker stands for a value a refusal must not echo: a context, a name, a reference.
const marker = "hunter2"

// sessionEnv is the environment a Client in these tests carries.
func sessionEnv() []string {
	return []string{"XDG_RUNTIME_DIR=/run/user/1000", "DOCKER_CONFIG=/home/solace/.docker"}
}

// rig is a Client over a fake with two buffers as its writers.
type rig struct {
	client *containercli.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Client from cfg over a fake that answers from script (nil answers every
// call with exit 0 and no output).
func newRig(t *testing.T, cfg containercli.Config, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := containercli.New(r.fake.Setup(r.stdout, r.stderr), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.client = c
	return r
}

// dockerRig and podmanRig are a rig with the session environment on each engine.
func dockerRig(t *testing.T, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	return newRig(t, containercli.Config{Engine: containercli.Docker, Env: sessionEnv()}, script)
}

func podmanRig(t *testing.T, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	return newRig(t, containercli.Config{Engine: containercli.Podman, Env: sessionEnv()}, script)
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

// dockerArgv and podmanArgv are the argv of a call on each engine.
func dockerArgv(tail ...string) []string { return append([]string{"docker"}, tail...) }
func podmanArgv(tail ...string) []string { return append([]string{"podman"}, tail...) }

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

// assertNoMarker fails t when the error text shows the refused value.
func assertNoMarker(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), marker) {
		t.Errorf("err = %q, which shows the refused value", err)
	}
}

// exerciseAll calls every method of this half once, so a test can look at every command
// the Client runs.
func exerciseAll(c *containercli.Client) {
	ctx := context.Background()
	_, _ = c.Info(ctx)
	_, _ = c.ComposeVersion(ctx)
	_, _, _ = c.List(ctx, containercli.ListOptions{})
	_, _, _ = c.Inspect(ctx, "web")
	_, _, _ = c.InspectImage(ctx, "solace/x:1")
	_, _, _ = c.Stats(ctx, "web")
	_, _, _ = c.Endpoint(ctx)
	_, _ = c.Run(ctx, []string{"ps"}, containercli.RunOptions{})
	_, _, _ = c.Output(ctx, []string{"ps"}, containercli.RunOptions{})
}

// TestNewRefusesWordsOutsideTheirList: each Config word outside its list, and each Docker
// word on Podman, is refused with the plain error, no Client, and no value shown.
func TestNewRefusesWordsOutsideTheirList(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  containercli.Config
		want string
	}{
		{"engine empty", containercli.Config{}, "Config.Engine"},
		{"engine unknown", containercli.Config{Engine: "nerdctl"}, "Config.Engine"},
		{"cli leading dash", containercli.Config{Engine: containercli.Docker, CLI: "-" + marker}, "Config.CLI"},
		{"cli relative path", containercli.Config{Engine: containercli.Docker, CLI: "bin/" + marker}, "Config.CLI"},
		{"cli with a space", containercli.Config{Engine: containercli.Docker, CLI: marker + " x"}, "Config.CLI"},
		{"cli wrapper", containercli.Config{Engine: containercli.Docker, CLI: "sudo"}, "Config.CLI"},
		{"podman cli wrapper", containercli.Config{Engine: containercli.Podman, CLI: "/usr/bin/" + marker + "/doas"},
			"Config.CLI"},
		{"podman cli leading dash", containercli.Config{Engine: containercli.Podman, CLI: "-" + marker}, "Config.CLI"},
		{"compose word", containercli.Config{Engine: containercli.Docker, Compose: marker}, "Config.Compose"},
		{"context control character", containercli.Config{Engine: containercli.Docker, Context: "a\x07" + marker},
			"control character"},
		{"context leading dash", containercli.Config{Engine: containercli.Docker, Context: "-" + marker},
			"starts with '-'"},
		{"standalone with a context", containercli.Config{Engine: containercli.Docker, Compose: "standalone",
			Context: marker}, "standalone compose"},
		{"podman with compose", containercli.Config{Engine: containercli.Podman, Compose: "plugin"}, "Docker words"},
		{"podman with a context", containercli.Config{Engine: containercli.Podman, Context: marker}, "Docker words"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{}
			c, err := containercli.New(fake.Setup(nil, nil), tt.cfg)
			if err == nil || c != nil {
				t.Fatalf("New = %v, %v; want a refusal and no Client", c, err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
			assertNoMarker(t, err)
			var re *runner.Error
			if errors.As(err, &re) {
				t.Errorf("New returned a %T; the plain error must stay unmarked", re)
			}
			if calls := fake.Calls(); len(calls) != 0 {
				t.Errorf("%d commands ran, want none", len(calls))
			}
		})
	}
}

// TestConfigCheck: each row of Config.Check, per engine. A refusal of one field is a
// *clientcore.ConfigError with the field and the whole text of what New returns for it;
// the Podman words are one plain error; an accepted Config is nil; no value is shown.
func TestConfigCheck(t *testing.T) {
	const podman = "Config.Compose and Config.Context are Docker words and would be " +
		"ignored for Podman; leave them empty"
	const wrapper = "Config.CLI is a privilege-escalation wrapper, which is never run in front of a tool's " +
		"commands; run the tool itself under it instead (the value is not shown)"
	dk := containercli.Docker
	for _, tt := range []struct {
		name  string
		cfg   containercli.Config
		field string // the ConfigError's Field; empty for a plain error or none
		want  string // the whole text; empty when the Config is accepted
	}{
		{"engine empty", containercli.Config{}, "Engine", "Config.Engine must be docker or podman"},
		{"engine unknown", containercli.Config{Engine: "nerdctl"}, "Engine", "Config.Engine must be docker or podman"},
		{"docker plain", containercli.Config{Engine: dk}, "", ""},
		{"docker cli word", containercli.Config{Engine: dk, CLI: "docker"}, "", ""},
		{"docker cli other program", containercli.Config{Engine: dk, CLI: "nerdctl"}, "", ""},
		{"docker cli absolute", containercli.Config{Engine: dk, CLI: "/opt/bin/docker"}, "", ""},
		{"docker cli path with a space", containercli.Config{Engine: dk, CLI: "/opt/Program Files/docker"}, "", ""},
		{"docker cli drive letter", containercli.Config{Engine: dk, CLI: `C:\Program Files\Docker\docker.exe`}, "CLI",
			"Config.CLI is a drive-letter or UNC path, which is not supported; give an absolute path that starts " +
				"with '/', or a bare program name (the value is not shown)"},
		{"docker cli UNC", containercli.Config{Engine: dk, CLI: `\\host\share\docker.exe`}, "CLI",
			"Config.CLI is a drive-letter or UNC path, which is not supported; give an absolute path that starts " +
				"with '/', or a bare program name (the value is not shown)"},
		{"docker cli leading dash", containercli.Config{Engine: dk, CLI: "-" + marker}, "CLI",
			"Config.CLI starts with '-', which would be read as a flag (the value is not shown)"},
		{"docker cli relative path", containercli.Config{Engine: dk, CLI: "./" + marker}, "CLI",
			"Config.CLI is a relative path; give a bare program name, or an absolute path (the value is not shown)"},
		{"docker cli drive relative", containercli.Config{Engine: dk, CLI: "C:" + marker}, "CLI",
			"Config.CLI holds a ':', which a bare program name may not; give a bare program name, " +
				"or an absolute path (the value is not shown)"},
		{"docker cli two words", containercli.Config{Engine: dk, CLI: marker + " x"}, "CLI",
			"Config.CLI is not one word: no whitespace, control, invisible or shell character, and no leading " +
				"'~' (the value is not shown)"},
		{"docker cli shell character", containercli.Config{Engine: dk, CLI: marker + ";x"}, "CLI",
			"Config.CLI is not one word: no whitespace, control, invisible or shell character, and no leading " +
				"'~' (the value is not shown)"},
		{"docker cli path with a shell character", containercli.Config{Engine: dk, CLI: "/opt/" + marker + "$x/docker"},
			"CLI", "Config.CLI holds a shell character (the value is not shown)"},
		{"docker cli path with a tab", containercli.Config{Engine: dk, CLI: "/opt/" + marker + "\tx/docker"}, "CLI",
			"Config.CLI holds a control character (the value is not shown)"},
		{"docker cli sudo", containercli.Config{Engine: dk, CLI: "SUDO.exe"}, "CLI", wrapper},
		{"docker cli path to doas", containercli.Config{Engine: dk, CLI: "/opt/tools/doas.EXE"}, "CLI", wrapper},
		{"compose plugin", containercli.Config{Engine: dk, Compose: "plugin"}, "", ""},
		{"compose standalone", containercli.Config{Engine: dk, Compose: "standalone"}, "", ""},
		{"compose other", containercli.Config{Engine: dk, Compose: marker}, "Compose",
			"Config.Compose must be empty, plugin or standalone"},
		{"context", containercli.Config{Engine: dk, Context: "prod"}, "", ""},
		{"context with plugin", containercli.Config{Engine: dk, Compose: "plugin", Context: "prod"}, "", ""},
		{"context with standalone", containercli.Config{Engine: dk, Compose: "standalone", Context: marker}, "Context",
			"Config.Context cannot be used with standalone compose, which has no context flag; " +
				"use the compose plugin or leave the context out"},
		{"context control character", containercli.Config{Engine: dk, Context: "a\x07" + marker}, "Context",
			"Config.Context contains a control character at offset 1 (the value is not shown)"},
		{"context leading dash", containercli.Config{Engine: dk, Context: "-" + marker}, "Context",
			"Config.Context starts with '-', which the engine would read as a flag (the value is not shown)"},
		{"podman plain", containercli.Config{Engine: containercli.Podman, Rootless: true}, "", ""},
		{"podman with a cli", containercli.Config{Engine: containercli.Podman, CLI: "/usr/local/bin/podman"}, "", ""},
		{"podman cli sudo", containercli.Config{Engine: containercli.Podman, CLI: "sudo"}, "CLI", wrapper},
		{"podman with compose", containercli.Config{Engine: containercli.Podman, Compose: "plugin"}, "", podman},
		{"podman with a context", containercli.Config{Engine: containercli.Podman, Context: marker}, "", podman},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Check()
			if tt.want == "" {
				if err != nil {
					t.Errorf("Check = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Check = %v, want %q", err, tt.want)
			}
			assertNoMarker(t, err)
			var ce *clientcore.ConfigError
			switch {
			case tt.field == "" && errors.As(err, &ce):
				t.Errorf("Check returned a %T for a message that names several fields", ce)
			case tt.field != "" && (!errors.As(err, &ce) || ce.Field != tt.field):
				t.Errorf("Check = %#v, want a *clientcore.ConfigError for %s", err, tt.field)
			}
			if _, nerr := containercli.New((&runnertest.Fake{}).Setup(nil, nil), tt.cfg); nerr == nil || nerr.Error() != tt.want {
				t.Errorf("New = %v, want the text of Check, %q", nerr, tt.want)
			}
		})
	}
}

// TestNewChecksEnv: an entry that is not KEY=VALUE is refused with the plain error, on
// both engines, and the entry is not shown.
func TestNewChecksEnv(t *testing.T) {
	for _, e := range []containercli.Engine{containercli.Docker, containercli.Podman} {
		c, err := containercli.New((&runnertest.Fake{}).Setup(nil, nil),
			containercli.Config{Engine: e, Env: []string{marker}})
		if err == nil || c != nil {
			t.Fatalf("%s: New = %v, %v; want a refusal and no Client", e, c, err)
		}
		if !strings.Contains(err.Error(), "is not KEY=VALUE") {
			t.Errorf("%s: err = %q, want it to say the entry is not KEY=VALUE", e, err)
		}
		assertNoMarker(t, err)
	}
}

// TestNewNilRunner: a Setup with no Runner is refused, and nothing is built.
func TestNewNilRunner(t *testing.T) {
	c, err := containercli.New(runner.Setup{}, containercli.Config{Engine: containercli.Docker})
	if err == nil || c != nil || !strings.Contains(err.Error(), "Setup.Runner is nil") {
		t.Errorf("New = %v, %v; want a refusal naming Setup.Runner", c, err)
	}
}

// TestNewAcceptsEachWord: docker, its CLI word, and both compose words build a Client.
func TestNewAcceptsEachWord(t *testing.T) {
	for _, cfg := range []containercli.Config{
		{Engine: containercli.Docker},
		{Engine: containercli.Docker, CLI: "docker", Compose: "plugin"},
		{Engine: containercli.Docker, CLI: "docker", Compose: "standalone"},
		{Engine: containercli.Docker, Context: "prod"},
		{Engine: containercli.Podman, Rootless: true},
		{Engine: containercli.Docker, CLI: "nerdctl"},
		{Engine: containercli.Podman, CLI: "/usr/bin/podman"},
	} {
		if c, err := containercli.New((&runnertest.Fake{}).Setup(nil, nil), cfg); err != nil || c == nil {
			t.Errorf("New(%+v) = %v, %v; want a Client", cfg, c, err)
		}
	}
}

// TestComposeCores: the two cores of a Docker Client. The plugin is the engine core with
// compose first (and the context flag before it), the standalone binary a core of its own
// with no flags; both carry the Config's environment.
func TestComposeCores(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  containercli.Config
		want []string
	}{
		{"default is the plugin", containercli.Config{Engine: containercli.Docker},
			dockerArgv("compose", "version")},
		{"plugin", containercli.Config{Engine: containercli.Docker, Compose: "plugin"},
			dockerArgv("compose", "version")},
		{"plugin with a context", containercli.Config{Engine: containercli.Docker, Context: "prod"},
			dockerArgv("--context=prod", "compose", "version")},
		{"standalone", containercli.Config{Engine: containercli.Docker, Compose: "standalone"},
			[]string{"docker-compose", "version"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.Env = sessionEnv()
			r := newRig(t, tt.cfg, nil)
			res, err := r.client.ComposeVersion(context.Background())
			if err != nil {
				t.Fatalf("ComposeVersion: %v", err)
			}
			assertArgvs(t, r, res, tt.want)
			if got := r.fake.Calls()[0].Env; !slices.Equal(got, sessionEnv()) {
				t.Errorf("env = %q, want %q", got, sessionEnv())
			}
			if res.ExitCode != 0 {
				t.Errorf("ExitCode = %d, want 0", res.ExitCode)
			}
		})
	}
}

// TestContextFlagOnEveryEngineCommand: a Context is written --context=<name> after the
// program on every engine command, and the engine core's other commands keep it.
func TestContextFlagOnEveryEngineCommand(t *testing.T) {
	r := newRig(t, containercli.Config{Engine: containercli.Docker, Context: "prod"}, nil)
	exerciseAll(r.client)
	calls := r.fake.Calls()
	if len(calls) != 9 {
		t.Fatalf("%d commands ran, want 9: %v", len(calls), calls)
	}
	for _, c := range calls {
		if c.Argv[0] != "docker" || c.Argv[1] != "--context=prod" {
			t.Errorf("%v does not start `docker --context=prod`", c)
		}
	}
}

// TestComposeVersionOnPodmanIsUnsupportedBeforeAnyRun: podman has no compose, so the call
// is refused with kind ErrUnsupported and nothing runs.
func TestComposeVersionOnPodmanIsUnsupportedBeforeAnyRun(t *testing.T) {
	r := podmanRig(t, nil)
	res, err := r.client.ComposeVersion(context.Background())
	if !errors.Is(err, runner.ErrUnsupported) {
		t.Fatalf("err = %v, want kind ErrUnsupported", err)
	}
	if e := asError(t, err); e.Code != -1 || e.Op != "podman compose version" {
		t.Errorf("Error = %+v, want code -1 and op podman compose version", e)
	}
	if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// TestComposeVersionFailureIsUnsupported: a compose command that ran and failed is
// ErrUnsupported with the command, the cause and the install hint, no config key, and the
// code and stderr kept; one that never started or was cancelled keeps the core's error.
func TestComposeVersionFailureIsUnsupported(t *testing.T) {
	ctx := context.Background()
	for _, compose := range []string{"plugin", "standalone"} {
		t.Run(compose, func(t *testing.T) {
			cfg := containercli.Config{Engine: containercli.Docker, Compose: compose}
			r := newRig(t, cfg, always(runnertest.Reply{Stderr: "unknown command: docker compose\n", Code: 125}))
			res, err := r.client.ComposeVersion(ctx)
			if !errors.Is(err, runner.ErrUnsupported) {
				t.Fatalf("err = %v, want kind ErrUnsupported", err)
			}
			e := asError(t, err)
			if e.Code != 125 || e.Stderr != "unknown command: docker compose\n" {
				t.Errorf("Error = %+v, want code 125 and the stderr kept", e)
			}
			for _, w := range []string{"the compose command did not answer (", " version failed)",
				"install the docker compose plugin, or use the standalone docker-compose binary"} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, want it to contain %q", err, w)
				}
			}
			if strings.Contains(err.Error(), "docker.compose") {
				t.Errorf("err = %q, which names a config key", err)
			}
			if res.ExitCode != 125 {
				t.Errorf("ExitCode = %d, want 125", res.ExitCode)
			}
		})
	}

	r := newRig(t, containercli.Config{Engine: containercli.Docker, Compose: "standalone"},
		always(runnertest.Reply{Err: errors.New("docker-compose: executable file not found in $PATH")}))
	if _, err := r.client.ComposeVersion(ctx); !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnsupported) {
		t.Errorf("a binary that is not on PATH: err = %v, want kind ErrNotStarted only", err)
	}
	r = dockerRig(t, always(runnertest.Reply{Err: fmt.Errorf("run: %w", context.Canceled)}))
	if _, err := r.client.ComposeVersion(ctx); !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrUnsupported) {
		t.Errorf("a cancelled run: err = %v, want the core's error, not ErrUnsupported", err)
	}
}

// TestEnvOnEveryCommand: the Config's environment reaches every command of both cores,
// and the Result names its keys and no value.
func TestEnvOnEveryCommand(t *testing.T) {
	r := dockerRig(t, nil)
	exerciseAll(r.client)
	calls := r.fake.Calls()
	if len(calls) != 9 {
		t.Fatalf("%d commands ran, want one per method: %v", len(calls), calls)
	}
	for _, c := range calls {
		if !slices.Equal(c.Env, sessionEnv()) {
			t.Errorf("%v ran with env %q, want %q", c, c.Env, sessionEnv())
		}
	}
	res, _ := dockerRig(t, nil).client.Info(context.Background())
	if want := []string{"XDG_RUNTIME_DIR", "DOCKER_CONFIG"}; !slices.Equal(res.EnvKeys, want) {
		t.Errorf("Result.EnvKeys = %q, want %q", res.EnvKeys, want)
	}
}

// TestRunOutputProgram: the arguments follow the engine's program, stdin is fed, Output
// returns stdout without writing it, and none or a control character is refused with no
// command run.
func TestRunOutputProgram(t *testing.T) {
	ctx := context.Background()
	for _, e := range []struct {
		engine containercli.Engine
		argv   func(...string) []string
	}{{containercli.Docker, dockerArgv}, {containercli.Podman, podmanArgv}} {
		t.Run(string(e.engine), func(t *testing.T) {
			r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "ok\n"}))
			res, err := r.client.Run(ctx, []string{"ps", "--all"}, containercli.RunOptions{Stdin: []byte("in")})
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			assertArgvs(t, r, res, e.argv("ps", "--all"))
			if got := r.fake.Calls()[0].Stdin; string(got) != "in" {
				t.Errorf("stdin = %q, want it fed", got)
			}
			if r.stdout.String() != "ok\n" {
				t.Errorf("Run wrote %q to stdout, want the command's output", r.stdout)
			}

			r = newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "ok\n"}))
			out, res, err := r.client.Output(ctx, []string{"info"}, containercli.RunOptions{})
			if err != nil || string(out) != "ok\n" {
				t.Fatalf("Output = %q, %v; want the stdout", out, err)
			}
			assertArgvs(t, r, res, e.argv("info"))
			if r.stdout.Len() != 0 {
				t.Errorf("Output wrote %q to the stdout writer, want nothing", r.stdout)
			}

			for name, args := range map[string][]string{"none": nil, "control character": {"ps", "a\x1bb"}} {
				r = newRig(t, containercli.Config{Engine: e.engine}, nil)
				res, err = r.client.Run(ctx, args, containercli.RunOptions{})
				assertRefused(t, r, res, err)
				if x := asError(t, err); x.Op != string(e.engine)+" (Run)" {
					t.Errorf("%s: Op = %q, want %s (Run)", name, x.Op, e.engine)
				}
				_, res, err = r.client.Output(ctx, args, containercli.RunOptions{})
				assertRefused(t, r, res, err)
				if x := asError(t, err); x.Op != string(e.engine)+" (Output)" || strings.Contains(err.Error(), "\x1b") {
					t.Errorf("%s: err = %q, want op %s (Output) and no argument shown", name, err, e.engine)
				}
			}
		})
	}
}

// TestWithMovesWritersOfBothCores: With sends the streams of an engine command and of a
// compose command, on the plugin and the standalone binary, to the new writers and
// leaves the original Client's alone.
func TestWithMovesWritersOfBothCores(t *testing.T) {
	ctx := context.Background()
	for _, compose := range []string{"plugin", "standalone"} {
		t.Run(compose, func(t *testing.T) {
			r := newRig(t, containercli.Config{Engine: containercli.Docker, Compose: compose},
				always(runnertest.Reply{Stdout: "|\n", Stderr: "warn\n"}))
			var out, errBuf bytes.Buffer
			c := r.client.With(&out, &errBuf)
			if _, err := c.Info(ctx); err != nil {
				t.Fatalf("Info: %v", err)
			}
			if _, err := c.ComposeVersion(ctx); err != nil {
				t.Fatalf("ComposeVersion: %v", err)
			}
			if _, err := c.Run(ctx, []string{"ps"}, containercli.RunOptions{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if errBuf.String() != "warn\nwarn\nwarn\n" || out.String() != "|\n" {
				t.Errorf("new writers hold %q and %q, want three warnings and the Run's output", errBuf.String(), out.String())
			}
			if r.stdout.Len() != 0 || r.stderr.Len() != 0 {
				t.Errorf("the original writers hold %q and %q, want nothing", r.stdout, r.stderr)
			}
			if _, err := r.client.ComposeVersion(ctx); err != nil || r.stderr.String() != "warn\n" {
				t.Errorf("the original Client's compose core wrote %q (err %v), want its own writer", r.stderr, err)
			}
		})
	}
}

// TestPreflightDockerArgvIsInfo carries solmq-conn-util's test of the same name: the
// preflight is `docker info`, behind the context flag when there is a context.
func TestPreflightDockerArgvIsInfo(t *testing.T) {
	r := newRig(t, containercli.Config{Engine: containercli.Docker, Context: "foo"}, nil)
	res, err := r.client.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, dockerArgv("--context=foo", "info"))
	if r.stdout.Len() != 0 {
		t.Errorf("Info wrote %q to stdout, want it dropped", r.stdout)
	}
}

// TestPreflightPodmanArgvIsInfo carries solmq-conn-util's test of the same name.
func TestPreflightPodmanArgvIsInfo(t *testing.T) {
	r := podmanRig(t, nil)
	res, err := r.client.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, podmanArgv("info"))
}

// TestPreflightFailureWrapsPlatformHint carries solmq-conn-util's test of the same name:
// a failed info is ErrUnanswered naming the engine, keeping the cause, the code and the
// stderr, and ending in the engine's hint.
func TestPreflightFailureWrapsPlatformHint(t *testing.T) {
	const stderr = "dial unix /run/podman.sock: connection refused\n"
	for _, tt := range []struct {
		name string
		cfg  containercli.Config
		hint string
	}{
		{"docker", containercli.Config{Engine: containercli.Docker}, "sudo systemctl start docker"},
		{"rootless podman", containercli.Config{Engine: containercli.Podman, Rootless: true},
			"systemctl --user start podman.socket"},
		{"rootful podman", containercli.Config{Engine: containercli.Podman}, "sudo systemctl start podman.socket"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{Script: always(runnertest.Reply{Stderr: stderr, Code: 1})}
			c, err := containercli.New(fake.Setup(nil, nil), tt.cfg)
			if err != nil {
				t.Fatal(err)
			}
			res, err := c.Info(context.Background())
			if !errors.Is(err, runner.ErrUnanswered) {
				t.Fatalf("err = %v, want kind ErrUnanswered", err)
			}
			e := asError(t, err)
			if e.Code != 1 || e.Stderr != stderr || res.ExitCode != 1 {
				t.Errorf("Error = %+v, Result = %+v; want code 1 and the stderr kept", e, res)
			}
			for _, w := range []string{"cannot talk to the " + tt.cfg.Engine.Title() + " engine: ",
				"connection refused", tt.hint, string(tt.cfg.Engine) + " info: "} {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, want it to contain %q", err, w)
				}
			}
		})
	}
}

// TestPreflightFailureDropsControlCharactersFromEngineOutput carries solmq-conn-util's
// test of the same name: the engine's line that reaches the message has its escape
// dropped, so a terminal never acts on it.
func TestPreflightFailureDropsControlCharactersFromEngineOutput(t *testing.T) {
	fake := &runnertest.Fake{Script: always(runnertest.Reply{Stderr: "first\nbad\x1b[2Jnews\n", Code: 1})}
	c, err := containercli.New(fake.Setup(nil, nil), containercli.Config{Engine: containercli.Docker})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Info(context.Background())
	if err == nil || strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("want an error without the escape, got %q", err)
	}
	if !strings.Contains(err.Error(), "bad[2Jnews") {
		t.Errorf("the engine's line should survive without its escape, got %q", err)
	}
}

// TestInfoNeverStartedAndCancelledKeepTheCoreError: a docker that is not on PATH, a done
// context and a run cancelled midway are not "cannot talk to the engine".
func TestInfoNeverStartedAndCancelledKeepTheCoreError(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Err: errors.New("docker: executable file not found in $PATH")}))
	if _, err := r.client.Info(context.Background()); !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("not on PATH: err = %v, want kind ErrNotStarted only", err)
	}
	r = dockerRig(t, nil)
	done, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.client.Info(done); !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("done context: err = %v, want kind ErrNotStarted only", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran under a done context, want none", len(calls))
	}
	r = dockerRig(t, always(runnertest.Reply{Err: fmt.Errorf("run: %w", context.Canceled)}))
	if _, err := r.client.Info(context.Background()); !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("cancelled run: err = %v, want the core's error, not ErrUnanswered", err)
	}
}

// TestCheckName: a DNS label passes; anything else is refused by workload.CheckName's
// rule, with the name not shown.
func TestCheckName(t *testing.T) {
	for _, ok := range []string{"solace-primary", "a", "web1"} {
		if err := containercli.CheckName(ok); err != nil {
			t.Errorf("CheckName(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"", "-" + marker, "Solace" + marker, marker + "_x", marker + ".x", strings.Repeat("a", 64)} {
		err := containercli.CheckName(bad)
		if err == nil || !strings.Contains(err.Error(), "DNS label") {
			t.Errorf("CheckName(%q) = %v, want a refusal naming the DNS label rule", bad, err)
		}
		assertNoMarker(t, err)
	}
}

// TestNeverEscalates: every command runs docker, docker-compose or podman directly, and
// no argv token is one of the escalation wrappers Escalator names.
func TestNeverEscalates(t *testing.T) {
	escalators := []string{"sudo", "sudoedit", "doas", "su", "pkexec", "run0", "runuser", "sg",
		"systemd-run", "machinectl", "setpriv", "capsh", "nsenter", "chroot",
		"gosu", "su-exec", "setuidgid", "s6-setuidgid", "chpst", "runas", "gsudo"}
	for _, cfg := range []containercli.Config{
		{Engine: containercli.Docker}, {Engine: containercli.Docker, Compose: "standalone"}, {Engine: containercli.Podman},
	} {
		r := newRig(t, cfg, nil)
		exerciseAll(r.client)
		for _, c := range r.fake.Calls() {
			if !slices.Contains([]string{"docker", "docker-compose", "podman"}, c.Argv[0]) {
				t.Errorf("%v runs %q", c, c.Argv[0])
			}
			for _, tok := range c.Argv {
				if slices.Contains(escalators, strings.ToLower(tok)) {
					t.Errorf("%v has the escalation wrapper %q", c, tok)
				}
			}
		}
	}
}

// TestErrorsShowNoEnvValue: a failure's error text, stderr and Result show no env value.
func TestErrorsShowNoEnvValue(t *testing.T) {
	fake := &runnertest.Fake{Script: always(runnertest.Reply{Stderr: "denied\n", Code: 1})}
	c, err := containercli.New(fake.Setup(nil, nil),
		containercli.Config{Engine: containercli.Docker, Env: []string{"TOKEN=" + marker}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Info(context.Background())
	for _, s := range []string{err.Error(), asError(t, err).Stderr, res.String()} {
		if strings.Contains(s, marker) {
			t.Errorf("%q shows an env value", s)
		}
	}
}

// TestEngineTitle: Title is the engine's name as a message spells it.
func TestEngineTitle(t *testing.T) {
	for e, want := range map[containercli.Engine]string{
		containercli.Docker: "Docker", containercli.Podman: "Podman", "": "container", "nerdctl": "nerdctl",
	} {
		if got := e.Title(); got != want {
			t.Errorf("%q.Title() = %q, want %q", e, got, want)
		}
	}
}
