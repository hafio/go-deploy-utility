package containercli_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const (
	hubImage      = "solace/pubsub-standard:10.8.1"
	registryImage = "registry.example.com/solace/pubsub:10.8.1"
)

// byVerb answers `image inspect` with inspect and every other command with pull.
func byVerb(inspect, pull runnertest.Reply) func(int, runnertest.Call) runnertest.Reply {
	return func(_ int, c runnertest.Call) runnertest.Reply {
		if c.Has("inspect") {
			return inspect
		}
		return pull
	}
}

var (
	// imagePresent and imageAbsent are what `image inspect` prints for an image the host
	// has and one it lacks (a list, empty, with a non-zero exit as docker 24+ gives).
	imagePresent = runnertest.Reply{Stdout: `[{"RepoDigests": ["solace/x@sha256:aa"]}]`}
	imageAbsent  = runnertest.Reply{Stdout: "[]\n", Stderr: "Error: No such image: x\n", Code: 1}

	// pullDone is a pull that worked.
	pullDone = runnertest.Reply{Stdout: "pulled\n"}
)

// pullKinds are the kinds a failed pull can have beyond the plain failure.
var pullKinds = []error{runner.ErrNotFound, runner.ErrUnanswered, runner.ErrRefused}

// TestPullAlways: `always` runs `<engine> pull <ref>` and nothing else, with both streams
// on the writers, on both engines.
func TestPullAlways(t *testing.T) {
	for _, e := range bothEngines {
		r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "pulled\n", Stderr: "w\n"}))
		res, err := r.client.Pull(context.Background(), registryImage, "always")
		if err != nil {
			t.Fatalf("%s: %v", e.engine, err)
		}
		assertArgvs(t, r, res, e.argv("pull", registryImage))
		if r.stdout.String() != "pulled\n" || r.stderr.String() != "w\n" {
			t.Errorf("%s: writers hold %q and %q, want both streams", e.engine, r.stdout, r.stderr)
		}
	}
}

// TestPullMissingInspectsFirst: the empty word, `missing` and compose's `if_not_present`
// inspect the image first and pull only when it is absent; any other inspect failure is
// returned and nothing is pulled.
func TestPullMissingInspectsFirst(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		e     int
		words []string
	}{{0, []string{"", "missing", "if_not_present"}}, {1, []string{"", "missing"}}} {
		e := bothEngines[tt.e]
		inspectArgv := e.argv("image", "inspect", hubImage)
		for _, word := range tt.words {
			name := fmt.Sprintf("%s %q", e.engine, word)

			r := newRig(t, containercli.Config{Engine: e.engine}, byVerb(imagePresent, pullDone))
			res, err := r.client.Pull(ctx, hubImage, word)
			if err != nil {
				t.Fatalf("%s present: %v", name, err)
			}
			assertArgvs(t, r, res, inspectArgv)

			r = newRig(t, containercli.Config{Engine: e.engine}, byVerb(imageAbsent, pullDone))
			res, err = r.client.Pull(ctx, hubImage, word)
			if err != nil {
				t.Fatalf("%s absent: %v", name, err)
			}
			assertArgvs(t, r, res, inspectArgv, e.argv("pull", hubImage))
			if r.stdout.String() != "pulled\n" {
				t.Errorf("%s absent: stdout holds %q, want the pull's output", name, r.stdout)
			}

			r = newRig(t, containercli.Config{Engine: e.engine},
				byVerb(runnertest.Reply{Stderr: "Cannot connect to the Docker daemon\n", Code: 1}, pullDone))
			res, err = r.client.Pull(ctx, hubImage, word)
			if err == nil || errors.Is(err, runner.ErrNotFound) {
				t.Fatalf("%s inspect failure: err = %v, want the plain failure", name, err)
			}
			assertArgvs(t, r, res, inspectArgv)
			if res.ExitCode != 1 {
				t.Errorf("%s inspect failure: ExitCode = %d, want 1", name, res.ExitCode)
			}
		}
	}
}

// TestPullNeverStopsWhenAbsent: `never` inspects and pulls nothing. An image that is
// present is a nil error; one that is absent is ErrNotFound saying the policy is never;
// any other inspect failure is returned.
func TestPullNeverStopsWhenAbsent(t *testing.T) {
	ctx := context.Background()
	for _, e := range bothEngines {
		inspectArgv := e.argv("image", "inspect", hubImage)
		r := newRig(t, containercli.Config{Engine: e.engine}, byVerb(imagePresent, pullDone))
		res, err := r.client.Pull(ctx, hubImage, "never")
		if err != nil {
			t.Fatalf("%s present: %v", e.engine, err)
		}
		assertArgvs(t, r, res, inspectArgv)

		r = newRig(t, containercli.Config{Engine: e.engine}, byVerb(imageAbsent, pullDone))
		res, err = r.client.Pull(ctx, hubImage, "never")
		if !errors.Is(err, runner.ErrNotFound) {
			t.Fatalf("%s absent: err = %v, want kind ErrNotFound", e.engine, err)
		}
		assertArgvs(t, r, res, inspectArgv)
		if x := asError(t, err); x.Op != string(e.engine)+" pull" || x.Code != 1 || x.Stderr != imageAbsent.Stderr ||
			!strings.Contains(err.Error(), "the image is not on this host and the policy is never") {
			t.Errorf("%s absent: Error = %+v (%q), want op, the inspect's code and stderr, and the policy named", e.engine, x, err)
		}

		r = newRig(t, containercli.Config{Engine: e.engine}, byVerb(runnertest.Reply{Stderr: "down\n", Code: 1}, pullDone))
		res, err = r.client.Pull(ctx, hubImage, "never")
		if err == nil || errors.Is(err, runner.ErrNotFound) {
			t.Fatalf("%s inspect failure: err = %v, want the plain failure", e.engine, err)
		}
		assertArgvs(t, r, res, inspectArgv)
	}
}

// TestPullLeavesTheEngineToDecide: newer, daily, weekly and every_<d> run nothing and
// return the not-run Result with a nil error.
func TestPullLeavesTheEngineToDecide(t *testing.T) {
	for _, tt := range []struct {
		engine containercli.Engine
		word   string
	}{
		{containercli.Docker, "daily"}, {containercli.Docker, "weekly"}, {containercli.Docker, "every_1d12h"},
		{containercli.Docker, "every_30m"}, {containercli.Podman, "newer"},
	} {
		r := newRig(t, containercli.Config{Engine: tt.engine}, nil)
		res, err := r.client.Pull(context.Background(), hubImage, tt.word)
		if err != nil {
			t.Errorf("%s %s: err = %v, want nil", tt.engine, tt.word, err)
		}
		if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
			t.Errorf("%s %s: Result = %+v, want the not-run one", tt.engine, tt.word, res)
		}
		if calls := r.fake.Calls(); len(calls) != 0 {
			t.Errorf("%s %s: %d commands ran, want none: %v", tt.engine, tt.word, len(calls), calls)
		}
	}
}

// TestPullRefusals: an image reference that is not one, and a policy word the engine's
// sink does not take (compose words on Docker, quadlet words on Podman), are refused
// before anything runs, and the error shows neither value.
func TestPullRefusals(t *testing.T) {
	for _, tt := range []struct {
		name   string
		engine containercli.Engine
		ref    string
		policy string
	}{
		{"empty ref", containercli.Docker, "", "always"},
		{"ref without a tag", containercli.Docker, "solace/" + marker, "always"},
		{"ref with capitals", containercli.Docker, "Solace/" + marker + ":1", "always"},
		{"ref with a control character", containercli.Podman, "solace/x:1\x1b" + marker, "always"},
		{"ref with a flag", containercli.Docker, "--" + marker + ":1", "always"},
		{"unknown word", containercli.Docker, hubImage, marker},
		{"build", containercli.Docker, hubImage, "build"},
		{"kubernetes word", containercli.Docker, hubImage, "IfNotPresent"},
		{"newer on docker", containercli.Docker, hubImage, "newer"},
		{"daily on podman", containercli.Podman, hubImage, "daily"},
		{"if_not_present on podman", containercli.Podman, hubImage, "if_not_present"},
		{"every on podman", containercli.Podman, hubImage, "every_1d"},
		{"bad every", containercli.Docker, hubImage, "every_" + marker},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, containercli.Config{Engine: tt.engine}, nil)
			res, err := r.client.Pull(context.Background(), tt.ref, tt.policy)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if e := asError(t, err); e.Op != string(tt.engine)+" pull" {
				t.Errorf("Op = %q, want %s pull", e.Op, tt.engine)
			}
		})
	}
}

// pullFailures are captured engine messages of a failed pull and the kind each is read as
// (nil for the plain failure).
var pullFailures = []struct {
	name   string
	stderr string
	kind   error
}{
	{"docker manifest unknown",
		"Error response from daemon: manifest for registry.example.com/solace/pubsub:10.8.1 not found: " +
			"manifest unknown: manifest unknown\n", runner.ErrNotFound},
	{"docker manifest for not found", "Error response from daemon: manifest for solace/x:9 not found\n",
		runner.ErrNotFound},
	{"podman manifest unknown",
		"Error: initializing source docker://registry.example.com/solace/pubsub:10.8.1: reading manifest " +
			"10.8.1 in registry.example.com/solace/pubsub: manifest unknown\n", runner.ErrNotFound},
	{"registry name unknown", "Error response from daemon: name unknown: repository name not known to registry\n",
		runner.ErrNotFound},
	{"image bucket beats login", "unauthorized: manifest unknown\n", runner.ErrNotFound},
	{"no such host",
		"Error response from daemon: Get \"https://registry.example.com/v2/\": dial tcp: lookup " +
			"registry.example.com on 10.0.0.2:53: no such host\n", runner.ErrUnanswered},
	{"connection refused", "Error: dial tcp 10.0.0.9:443: connect: connection refused\n", runner.ErrUnanswered},
	{"i/o timeout", "Error response from daemon: Get \"https://r/v2/\": dial tcp 10.0.0.9:443: i/o timeout\n",
		runner.ErrUnanswered},
	{"network unreachable", "Error: dial tcp 10.0.0.9:443: connect: network is unreachable\n", runner.ErrUnanswered},
	{"unauthorized",
		"Error response from daemon: Head \"https://registry.example.com/v2/solace/pubsub/manifests/10.8.1\": " +
			"unauthorized: authentication required\n", runner.ErrRefused},
	{"authentication required", "Error: authentication required\n", runner.ErrRefused},
	{"denied",
		"Error response from daemon: pull access denied for solace/pubsub, repository does not exist or may " +
			"require 'docker login': denied: requested access to the resource is denied\n", runner.ErrRefused},
	{"upper case wording", "ERROR: UNAUTHORIZED\n", runner.ErrRefused},
	{"rate limit", "Error response from daemon: toomanyrequests: You have reached your pull rate limit\n", nil},
	{"nothing kept", "", nil},
}

// TestPullClassifiesLoginImageUnreachable: a failed pull is read from the kept stderr
// into image (ErrNotFound), unreachable (ErrUnanswered) and login (ErrRefused), and
// anything else, including no kept text at all, is the plain failure. Each keeps the exit
// code and the stderr as the engine wrote them, on both engines.
func TestPullClassifiesLoginImageUnreachable(t *testing.T) {
	for _, e := range bothEngines {
		for _, tt := range pullFailures {
			t.Run(string(e.engine)+" "+tt.name, func(t *testing.T) {
				r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stderr: tt.stderr, Code: 1}))
				res, err := r.client.Pull(context.Background(), registryImage, "always")
				if err == nil {
					t.Fatal("a failed pull must be an error")
				}
				for _, k := range pullKinds {
					if errors.Is(err, k) != (k == tt.kind) {
						t.Errorf("errors.Is(err, %v) = %v for %q, want %v", k, !(k == tt.kind), err, k == tt.kind)
					}
				}
				x := asError(t, err)
				if x.Code != 1 || x.Stderr != tt.stderr || res.ExitCode != 1 || x.Op != string(e.engine)+" pull" {
					t.Errorf("Error = %+v, Result = %+v; want op, code 1 and the stderr kept", x, res)
				}
				if tt.kind == nil && x.Kind != nil {
					t.Errorf("Kind = %v, want the plain failure", x.Kind)
				}
			})
		}
	}
}

// TestPullClassifierLeavesOtherFailuresAlone: a pull that never started, and one the
// context cancelled, keep the core's error even when stderr says "unauthorized".
func TestPullClassifierLeavesOtherFailuresAlone(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Err: errors.New("docker: executable file not found in $PATH")}))
	if _, err := r.client.Pull(context.Background(), hubImage, "always"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("not on PATH: err = %v, want kind ErrNotStarted", err)
	}
	r = dockerRig(t, always(runnertest.Reply{Err: fmt.Errorf("run: %w", context.Canceled), Stderr: "unauthorized\n"}))
	_, err := r.client.Pull(context.Background(), hubImage, "always")
	if !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrRefused) {
		t.Errorf("cancelled: err = %v, want the core's error, not ErrRefused", err)
	}
}

// TestPullNoLoginEver: no failure of a pull runs a login, retries, escalates or names a
// config file: exactly one command runs (two when the policy inspects first), and no argv
// token is a login. The login failure only names the command for the user to run.
func TestPullNoLoginEver(t *testing.T) {
	for _, e := range bothEngines {
		for _, tt := range pullFailures {
			for _, policy := range []string{"always", "missing"} {
				r := newRig(t, containercli.Config{Engine: e.engine}, byVerb(imageAbsent, runnertest.Reply{Stderr: tt.stderr, Code: 1}))
				_, err := r.client.Pull(context.Background(), registryImage, policy)
				if err == nil {
					t.Fatalf("%s %s %s: want an error", e.engine, tt.name, policy)
				}
				calls := r.fake.Calls()
				want := 1
				if policy == "missing" {
					want = 2
				}
				if len(calls) != want {
					t.Errorf("%s %s %s: %d commands ran, want %d (no retry): %v", e.engine, tt.name, policy, len(calls), want, calls)
				}
				for _, c := range calls {
					for _, tok := range c.Argv {
						if tok == "login" || tok == "sudo" || strings.HasPrefix(tok, "--config") {
							t.Errorf("%s %s %s: %v holds %q", e.engine, tt.name, policy, c, tok)
						}
					}
				}
				if !slices.Equal(calls[len(calls)-1].Argv, e.argv("pull", registryImage)) {
					t.Errorf("%s %s %s: last command = %v, want the pull", e.engine, tt.name, policy, calls[len(calls)-1])
				}
			}
		}
	}
}

// TestPullHubDeniedNamesBothCauses: a login failure names `<cli> login <registry>` with the
// registry of the reference (`docker login` for Docker Hub, which has none; for a podman
// short name, `podman login <registry>` and the registry it resolves to), and when the
// engine said "denied" it also says a registry answers so for a repository that does not
// exist. "unauthorized" alone names the login only.
func TestPullHubDeniedNamesBothCauses(t *testing.T) {
	const denied = "Error response from daemon: pull access denied for solace/pubsub-standard, repository " +
		"does not exist or may require 'docker login': denied: requested access to the resource is denied\n"
	const unauthorized = "Error response from daemon: Head \"https://r/v2/x\": unauthorized: authentication required\n"
	const bothCauses = "either the registry wants a login or the repository does not exist"
	for _, tt := range []struct {
		name    string
		engine  containercli.Engine
		ref     string
		stderr  string
		want    []string
		notWant []string
	}{
		{"hub denied", containercli.Docker, hubImage, denied,
			[]string{"`docker login`", bothCauses, `"denied"`}, []string{"docker login <registry>", "docker login registry"}},
		{"registry denied", containercli.Docker, registryImage, denied,
			[]string{"`docker login registry.example.com`", bothCauses}, nil},
		{"registry unauthorized", containercli.Docker, registryImage, unauthorized,
			[]string{"`docker login registry.example.com`", "no login is run here"}, []string{"does not exist", bothCauses}},
		{"hub unauthorized", containercli.Docker, hubImage, unauthorized,
			[]string{"`docker login`"}, []string{"does not exist"}},
		{"podman short name denied", containercli.Podman, hubImage, denied,
			[]string{"`podman login <registry>`", "short image name resolves to", bothCauses}, nil},
		{"podman registry unauthorized", containercli.Podman, registryImage, unauthorized,
			[]string{"`podman login registry.example.com`"}, []string{"short image name", "does not exist"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, containercli.Config{Engine: tt.engine}, always(runnertest.Reply{Stderr: tt.stderr, Code: 1}))
			_, err := r.client.Pull(context.Background(), tt.ref, "always")
			if !errors.Is(err, runner.ErrRefused) {
				t.Fatalf("err = %v, want kind ErrRefused", err)
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, want it to contain %q", err, w)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(err.Error(), w) {
					t.Errorf("err = %q, which must not contain %q", err, w)
				}
			}
		})
	}
}
