package containercli_test

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// composeFile is the rendered file a tool hands the Client.
var composeFile = []byte("name: solace-primary\nservices:\n  solace:\n    image: solace/pubsub:10.8.1\n")

// composeOptions are valid options: a project, a directory and a secret on the environment.
func composeOptions() containercli.ComposeOptions {
	return containercli.ComposeOptions{
		File: composeFile, Project: "solace-primary", Dir: "/opt/solace",
		Env: []string{"SOLACE_PASSWORD=" + marker, "SOLACE_DEPLOY_DIGEST=0123abcd"},
	}
}

// composeArgv is the argv of a compose call after the program and the compose words.
func composeArgv(verb ...string) []string {
	return append([]string{"-f", "-", "-p", "solace-primary", "--project-directory", "/opt/solace"}, verb...)
}

// TestComposeUpProjectFlag: both cores run `-f - -p <project> --project-directory <dir>
// up -d [--force-recreate]` with the file on stdin, and ComposeDown the same with `down`
// (Recreate ignored). The plugin follows the engine's context flag, the standalone binary
// is a program of its own with none.
func TestComposeUpProjectFlag(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name   string
		cfg    containercli.Config
		prefix []string
	}{
		{"plugin", containercli.Config{Engine: containercli.Docker}, dockerArgv("compose")},
		{"plugin with a context", containercli.Config{Engine: containercli.Docker, Context: "prod"},
			dockerArgv("--context=prod", "compose")},
		{"standalone", containercli.Config{Engine: containercli.Docker, Compose: "standalone"},
			[]string{"docker-compose"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, c := range []struct {
				verb     string
				recreate bool
				tail     []string
			}{
				{"up", false, []string{"up", "-d"}},
				{"up", true, []string{"up", "-d", "--force-recreate"}},
				{"down", false, []string{"down"}},
				{"down", true, []string{"down"}},
			} {
				r := newRig(t, tt.cfg, always(runnertest.Reply{Stdout: "done\n", Stderr: "note\n"}))
				o := composeOptions()
				o.Recreate = c.recreate
				call := r.client.ComposeUp
				if c.verb == "down" {
					call = r.client.ComposeDown
				}
				res, err := call(ctx, o)
				if err != nil {
					t.Fatalf("%s: %v", c.verb, err)
				}
				assertArgvs(t, r, res, append(slices.Clone(tt.prefix), composeArgv(c.tail...)...))
				if got := r.fake.Calls()[0].Stdin; !bytes.Equal(got, composeFile) {
					t.Errorf("%s: stdin = %q, want the file", c.verb, got)
				}
				if res.Stdin != len(composeFile) || res.ExitCode != 0 {
					t.Errorf("%s: Result = %+v, want the file's size on stdin and exit 0", c.verb, res)
				}
				if r.stdout.String() != "done\n" || r.stderr.String() != "note\n" {
					t.Errorf("%s: writers hold %q and %q, want the command's two streams", c.verb, r.stdout, r.stderr)
				}
			}
		})
	}
}

// TestManagerDeployDockerFeedsComposeOnStdin carries solace-util's test of the same name:
// the file goes to compose on stdin (`-f -`), anchored by --project-directory, and
// written nowhere; the values and the deploy digest ride the child's environment, and
// nothing but the file is on stdin.
func TestManagerDeployDockerFeedsComposeOnStdin(t *testing.T) {
	r := dockerRig(t, nil)
	o := composeOptions()
	digest, entry := containercli.ComposeDigestEntry(o.File, o.Env[:1], "SOLACE_DEPLOY_DIGEST")
	o.Env = []string{o.Env[0], entry}
	res, err := r.client.ComposeUp(context.Background(), o)
	if err != nil {
		t.Fatalf("ComposeUp: %v", err)
	}
	assertArgvs(t, r, res, dockerArgv(append([]string{"compose"}, composeArgv("up", "-d")...)...))
	call := r.fake.Calls()[0]
	if string(call.Stdin) != string(composeFile) {
		t.Errorf("compose stdin is not the rendered compose file:\n%s", call.Stdin)
	}
	if want := append(sessionEnv(), "SOLACE_PASSWORD="+marker, "SOLACE_DEPLOY_DIGEST="+digest); !slices.Equal(call.Env, want) {
		t.Errorf("env = %q, want the session, the secret and the digest entry", call.Env)
	}
	for _, a := range call.Argv {
		if strings.Contains(a, marker) || strings.Contains(a, digest) {
			t.Errorf("argv token %q carries an environment value", a)
		}
	}
}

// TestComposeUpEnvMaskedInResult: the environment reaches the child, the Result names its
// keys and no value, and neither the Result, nor the error of a failed call, nor the echo
// of a dry run shows a value.
func TestComposeUpEnvMaskedInResult(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stderr: "service solace failed\n", Code: 1}))
	res, err := r.client.ComposeUp(ctx, composeOptions())
	if err == nil {
		t.Fatal("a failed compose must be an error")
	}
	wantKeys := []string{"XDG_RUNTIME_DIR", "DOCKER_CONFIG", "SOLACE_PASSWORD", "SOLACE_DEPLOY_DIGEST"}
	if !slices.Equal(res.EnvKeys, wantKeys) {
		t.Errorf("EnvKeys = %q, want %q", res.EnvKeys, wantKeys)
	}
	if e := asError(t, err); e.Code != 1 || e.Stderr != "service solace failed\n" || e.Kind != nil {
		t.Errorf("Error = %+v, want a plain failure with its code and stderr", e)
	}
	if strings.Contains(res.String(), marker) || strings.Contains(err.Error(), marker) {
		t.Errorf("Result %q or error %q shows an env value", res, err)
	}

	var echo bytes.Buffer
	c, err := containercli.New(runner.Setup{Runner: runner.Echo{W: &echo}}, containercli.Config{Engine: containercli.Docker})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ComposeDown(ctx, composeOptions()); err != nil {
		t.Fatalf("ComposeDown over Echo: %v", err)
	}
	if out := echo.String(); strings.Contains(out, marker) || strings.Contains(out, "name: solace-primary") ||
		!strings.Contains(out, "bytes on stdin") || !strings.Contains(out, "SOLACE_PASSWORD=***") {
		t.Errorf("Echo printed %q, want the byte count and a masked value only", out)
	}
}

// TestComposeProjectAcceptsUnderscore: a project with '_' is a compose project name, so
// it runs as `-p <project>`; the DNS label rule refused it before.
func TestComposeProjectAcceptsUnderscore(t *testing.T) {
	r := newRig(t, containercli.Config{Engine: containercli.Docker}, always(runnertest.Reply{}))
	o := composeOptions()
	o.Project = "solace_primary-1"
	res, err := r.client.ComposeUp(context.Background(), o)
	if err != nil {
		t.Fatalf("ComposeUp: %v", err)
	}
	want := append(dockerArgv("compose"), "-f", "-", "-p", "solace_primary-1", "--project-directory", "/opt/solace", "up", "-d")
	assertArgvs(t, r, res, want)
}

// TestComposeRefusals: every refusal happens before anything runs, on both verbs and both
// cores, as ErrNotStarted that names the rule and shows none of the refused values.
func TestComposeRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		edit func(*containercli.ComposeOptions)
		want string
	}{
		{"empty file", func(o *containercli.ComposeOptions) { o.File = nil }, "compose file is empty"},
		{"zero-length file", func(o *containercli.ComposeOptions) { o.File = []byte{} }, "compose file is empty"},
		{"empty project", func(o *containercli.ComposeOptions) { o.Project = "" }, "compose project name"},
		{"project with capitals", func(o *containercli.ComposeOptions) { o.Project = "Solace" + marker }, "compose project name"},
		{"project with a dot", func(o *containercli.ComposeOptions) { o.Project = marker + ".x" }, "compose project name"},
		{"empty directory", func(o *containercli.ComposeOptions) { o.Dir = "" }, "directory is empty"},
		{"directory with a dash", func(o *containercli.ComposeOptions) { o.Dir = "-" + marker }, "starts with '-'"},
		{"directory with a control character", func(o *containercli.ComposeOptions) { o.Dir = "/opt/\x07" + marker },
			"control character"},
		{"directory with a space", func(o *containercli.ComposeOptions) { o.Dir = "/opt/a " + marker }, "whitespace"},
		{"directory with a tilde", func(o *containercli.ComposeOptions) { o.Dir = "~" + marker }, "starts with '~'"},
		{"env without an equals", func(o *containercli.ComposeOptions) { o.Env = []string{marker} }, "KEY=VALUE"},
		{"env with an empty key", func(o *containercli.ComposeOptions) { o.Env = []string{"=" + marker} }, "KEY=VALUE"},
		{"env with a dash in its key", func(o *containercli.ComposeOptions) { o.Env = []string{"A-B=" + marker} }, "KEY=VALUE"},
		{"env key with a leading digit", func(o *containercli.ComposeOptions) { o.Env = []string{"1A=" + marker} }, "KEY=VALUE"},
		{"second env entry bad", func(o *containercli.ComposeOptions) { o.Env = []string{"OK=1", marker} }, "entry 1"},
	} {
		for _, compose := range []string{"plugin", "standalone"} {
			t.Run(tt.name+" "+compose, func(t *testing.T) {
				r := newRig(t, containercli.Config{Engine: containercli.Docker, Compose: compose}, nil)
				o := composeOptions()
				tt.edit(&o)
				for verb, call := range map[string]func(context.Context, containercli.ComposeOptions) (runner.Result, error){
					"up": r.client.ComposeUp, "down": r.client.ComposeDown} {
					res, err := call(ctx, o)
					assertRefused(t, r, res, err)
					assertNoMarker(t, err)
					if !strings.Contains(err.Error(), tt.want) {
						t.Errorf("%s: err = %q, want it to say %q", verb, err, tt.want)
					}
					wantOp := map[string]string{"plugin": "docker compose ", "standalone": "docker-compose "}[compose] + verb
					if e := asError(t, err); e.Op != wantOp {
						t.Errorf("Op = %q, want %q", e.Op, wantOp)
					}
				}
			})
		}
	}
}

// TestComposePodmanIsUnsupportedBeforeAnyRun: on Podman all three compose methods are
// ErrUnsupported before any run, and before any argument check (the options here are
// empty, and that is not what is reported).
func TestComposePodmanIsUnsupportedBeforeAnyRun(t *testing.T) {
	ctx := context.Background()
	r := podmanRig(t, nil)
	for _, o := range []containercli.ComposeOptions{composeOptions(), {}} {
		for verb, call := range map[string]func(context.Context, containercli.ComposeOptions) (runner.Result, error){
			"up": r.client.ComposeUp, "down": r.client.ComposeDown} {
			res, err := call(ctx, o)
			if !errors.Is(err, runner.ErrUnsupported) || errors.Is(err, runner.ErrNotStarted) {
				t.Fatalf("%s: err = %v, want kind ErrUnsupported only", verb, err)
			}
			if e := asError(t, err); e.Code != -1 || e.Op != "podman compose "+verb {
				t.Errorf("Error = %+v, want code -1 and op podman compose %s", e, verb)
			}
			if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
				t.Errorf("Result = %+v, want the not-run one", res)
			}
		}
	}
	if _, err := r.client.ComposeVersion(ctx); !errors.Is(err, runner.ErrUnsupported) {
		t.Errorf("ComposeVersion: err = %v, want kind ErrUnsupported", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// TestComposeFailureIsPlain: a compose that ran and failed is the plain failure with its
// code and the engine's stderr, on either verb, and a context already done never starts it.
func TestComposeFailureIsPlain(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stderr: "no configuration file provided\n", Code: 14}))
	for verb, call := range map[string]func(context.Context, containercli.ComposeOptions) (runner.Result, error){
		"up": r.client.ComposeUp, "down": r.client.ComposeDown} {
		res, err := call(ctx, composeOptions())
		e := asError(t, err)
		if e.Kind != nil || e.Code != 14 || e.Stderr != "no configuration file provided\n" || res.ExitCode != 14 {
			t.Errorf("%s: Error = %+v, Result = %+v; want a plain failure with its code and stderr", verb, e, res)
		}
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	r = dockerRig(t, nil)
	if _, err := r.client.ComposeUp(done, composeOptions()); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("done context: err = %v, want kind ErrNotStarted", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran under a done context, want none", len(calls))
	}
}

// TestComposeDigestEntry: the digest is ComposeDigest's, 64 hex digits, the entry is
// `<var>=<digest>`, and the same inputs give the same pair while a changed value does not.
func TestComposeDigestEntry(t *testing.T) {
	env := []string{"B=2", "A=1"}
	digest, entry := containercli.ComposeDigestEntry(composeFile, env, "SOLACE_DEPLOY_DIGEST")
	if digest != containercli.ComposeDigest(composeFile, env) {
		t.Errorf("digest = %q, want ComposeDigest's", digest)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(digest) {
		t.Errorf("digest = %q, want 64 lower-case hex digits", digest)
	}
	if entry != "SOLACE_DEPLOY_DIGEST="+digest {
		t.Errorf("entry = %q, want the variable and the digest", entry)
	}
	if !slices.Equal(env, []string{"B=2", "A=1"}) {
		t.Errorf("env = %q, want it untouched", env)
	}
	if again, _ := containercli.ComposeDigestEntry(composeFile, []string{"A=1", "B=2"}, "X"); again != digest {
		t.Errorf("the digest depends on the order of env: %q != %q", again, digest)
	}
	if other, _ := containercli.ComposeDigestEntry(composeFile, []string{"A=1", "B=3"}, "X"); other == digest {
		t.Error("a changed value must change the digest")
	}
}
