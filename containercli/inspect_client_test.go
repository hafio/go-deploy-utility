package containercli_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// containersJSON is an inspect answer holding one container per name, spelled as docker
// does (a leading slash) when the name is.
func containersJSON(names ...string) string {
	var parts []string
	for _, n := range names {
		parts = append(parts, `{"Name": "`+n+`", "RestartCount": 3, "State": {"Status": "running", "Running": true}, `+
			`"Config": {"Image": "solace/x:1"}}`)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// TestInspectContainerArgv carries solace-util's test of the same name: the engine call
// is `container inspect <name>`, the subcommand that answers for containers alone, on
// both engines.
func TestInspectContainerArgv(t *testing.T) {
	for _, e := range []struct {
		engine containercli.Engine
		argv   func(...string) []string
	}{{containercli.Docker, dockerArgv}, {containercli.Podman, podmanArgv}} {
		r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: containersJSON("solace")}))
		cs, res, err := r.client.Inspect(context.Background(), "solace")
		if err != nil || len(cs) != 1 || cs[0].Name != "solace" {
			t.Fatalf("%s: Inspect = %+v, %v", e.engine, cs, err)
		}
		assertArgvs(t, r, res, e.argv("container", "inspect", "solace"))
		if r.stdout.Len() != 0 {
			t.Errorf("%s: Inspect wrote %q to stdout, want it kept as the answer", e.engine, r.stdout)
		}
	}
}

// TestEngineInspectJSONArgv carries solmq-conn-util's test of the same name: every target
// goes in one invocation, in the order asked.
func TestEngineInspectJSONArgv(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stdout: containersJSON("a", "b", "c")}))
	cs, res, err := r.client.Inspect(context.Background(), "a", "b", "c")
	if err != nil || len(cs) != 3 {
		t.Fatalf("Inspect = %+v, %v", cs, err)
	}
	assertArgvs(t, r, res, dockerArgv("container", "inspect", "a", "b", "c"))
}

// TestEngineInspectJSONNoNamesIsAnErrorAndRunsNothing carries solmq-conn-util's test of
// the same name, and adds the names the grammar refuses: nothing is asked of the engine
// and the name is not shown.
func TestEngineInspectJSONNoNamesIsAnErrorAndRunsNothing(t *testing.T) {
	for _, tt := range []struct {
		name  string
		names []string
	}{
		{"no name", nil},
		{"empty", []string{""}},
		{"leading dash", []string{"-" + marker}},
		{"space", []string{marker + " x"}},
		{"slash", []string{marker + "/x"}},
		{"control", []string{marker + "\x07"}},
		{"one of several", []string{"web", "-" + marker}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			cs, res, err := r.client.Inspect(context.Background(), tt.names...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if cs != nil {
				t.Errorf("containers = %+v, want none", cs)
			}
			if e := asError(t, err); e.Op != "docker container inspect" {
				t.Errorf("Op = %q, want docker container inspect", e.Op)
			}
		})
	}
}

// TestEngineInspectJSONFailureNamesTheTargets carries solmq-conn-util's test of the same
// name: when none of the targets exist the error is ErrNotFound, names them and keeps the
// engine's code and stderr; an engine that failed without printing a list is a plain
// failure and never "not found".
func TestEngineInspectJSONFailureNamesTheTargets(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stdout: "[]\n", Stderr: "Error: No such container: a\n", Code: 1}))
	cs, res, err := r.client.Inspect(context.Background(), "a", "b")
	if !errors.Is(err, runner.ErrNotFound) || cs != nil {
		t.Fatalf("Inspect = %+v, %v; want kind ErrNotFound and no containers", cs, err)
	}
	if !strings.Contains(err.Error(), "a, b") {
		t.Errorf("err = %q, want it to name the targets", err)
	}
	if e := asError(t, err); e.Code != 1 || !strings.Contains(e.Stderr, "No such container") || res.ExitCode != 1 {
		t.Errorf("Error = %+v, ExitCode = %d; want code 1 and the stderr kept", e, res.ExitCode)
	}
}

// TestInspectDecodesPartialOutput carries solace-util's test of the same name: an engine
// version that stops emitting a field leaves it unknown instead of failing the command.
func TestInspectDecodesPartialOutput(t *testing.T) {
	const partial = `[{"Name": "/b", "State": {"Status": "exited", "ExitCode": 137, "Error": "OOMKilled"}}]`
	r := dockerRig(t, always(runnertest.Reply{Stdout: partial}))
	cs, _, err := r.client.Inspect(context.Background(), "b")
	if err != nil || len(cs) != 1 {
		t.Fatalf("Inspect = %+v, %v", cs, err)
	}
	if s := cs[0]; s.Name != "b" || s.Image != "" || s.State.ExitCode != 137 || s.State.Error != "OOMKilled" {
		t.Errorf("container = %+v, want the name without its slash, no image, and the exit state", s)
	}
}

// TestInspectVerdicts: the verdict comes from the printed array, whatever the exit code.
func TestInspectVerdicts(t *testing.T) {
	type verdict struct {
		name      string
		asked     []string
		reply     runnertest.Reply
		kind      error
		plain     bool
		wantNames []string
		inText    string
	}
	for _, tt := range []verdict{
		{"one found", []string{"web"}, runnertest.Reply{Stdout: containersJSON("/web")}, nil, false,
			[]string{"web"}, ""},
		{"all found though the exit code says otherwise", []string{"a", "b"},
			runnertest.Reply{Stdout: containersJSON("a", "b"), Code: 1}, nil, false, []string{"a", "b"}, ""},
		{"the same name twice", []string{"a", "a"}, runnertest.Reply{Stdout: containersJSON("a")}, nil, false,
			[]string{"a"}, ""},
		{"one asked and missing", []string{"web"},
			runnertest.Reply{Stdout: "[]\n", Stderr: "Error: No such container: web\n", Code: 1},
			runner.ErrNotFound, false, nil, "no container is named web"},
		{"one asked, missing, exit 0", []string{"web"}, runnertest.Reply{Stdout: "[]"},
			runner.ErrNotFound, false, nil, "no container is named web"},
		{"an ID is not a name", []string{"3f4a9c"}, runnertest.Reply{Stdout: containersJSON("web")},
			runner.ErrNotFound, false, nil, "no container is named 3f4a9c"},
		{"none of several", []string{"a", "b", "a"}, runnertest.Reply{Stdout: "[]", Code: 1},
			runner.ErrNotFound, false, nil, "exist: a, b"},
		{"some of several", []string{"a", "b", "c"},
			runnertest.Reply{Stdout: containersJSON("b"), Stderr: "Error: No such container: a\n", Code: 1},
			runner.ErrPartial, false, []string{"b"}, "did not report a, c"},
		{"non-zero exit without a list", []string{"web"},
			runnertest.Reply{Stderr: "Cannot connect to the Docker daemon\n", Code: 1}, nil, true, nil, ""},
		{"non-zero exit with text that is no list", []string{"web"},
			runnertest.Reply{Stdout: "Error response\n", Code: 125}, nil, true, nil, ""},
		{"zero exit, empty answer", []string{"web"}, runnertest.Reply{}, runner.ErrUnanswered, false, nil,
			"answered nothing"},
		{"zero exit, not a list", []string{"web"}, runnertest.Reply{Stdout: `{"Name": "web"}`},
			runner.ErrUnanswered, false, nil, "not a list of containers"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, always(tt.reply))
			cs, res, err := r.client.Inspect(context.Background(), tt.asked...)
			assertArgvs(t, r, res, dockerArgv(append([]string{"container", "inspect"}, tt.asked...)...))
			var got []string
			for _, c := range cs {
				got = append(got, c.Name)
			}
			if !reflect.DeepEqual(got, tt.wantNames) {
				t.Errorf("containers = %v, want %v", got, tt.wantNames)
			}
			switch {
			case tt.kind == nil && !tt.plain:
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			case tt.plain:
				if e := asError(t, err); e.Kind != nil || e.Code != tt.reply.Code || res.ExitCode != tt.reply.Code {
					t.Errorf("Error = %+v, want a plain failure with code %d", e, tt.reply.Code)
				}
				for _, k := range []error{runner.ErrNotFound, runner.ErrPartial, runner.ErrUnanswered} {
					if errors.Is(err, k) {
						t.Errorf("err = %v, which is kind %v; an engine that failed is not an answer", err, k)
					}
				}
				return
			}
			if !errors.Is(err, tt.kind) {
				t.Fatalf("err = %v, want kind %v", err, tt.kind)
			}
			if !strings.Contains(err.Error(), tt.inText) {
				t.Errorf("err = %q, want it to contain %q", err, tt.inText)
			}
			e := asError(t, err)
			if e.Op != "docker container inspect" || e.Code != tt.reply.Code {
				t.Errorf("Error = %+v, want the op and the code %d", e, tt.reply.Code)
			}
			if tt.reply.Code != 0 && e.Stderr != tt.reply.Stderr {
				t.Errorf("Error.Stderr = %q, want the engine's %q kept", e.Stderr, tt.reply.Stderr)
			}
		})
	}
}

// TestInspectPartialListsMissing: several asked and some missing returns the containers
// found beside ErrPartial, whose text lists exactly the missing names, in the order asked.
func TestInspectPartialListsMissing(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Stdout: containersJSON("/solace-b"), Stderr: "Error: No such container: x\n", Code: 1}))
	cs, res, err := r.client.Inspect(context.Background(), "solace-c", "solace-b", "solace-a")
	if !errors.Is(err, runner.ErrPartial) {
		t.Fatalf("err = %v, want kind ErrPartial", err)
	}
	if len(cs) != 1 || cs[0].Name != "solace-b" {
		t.Errorf("containers = %+v, want the one found", cs)
	}
	if !strings.Contains(err.Error(), "solace-c, solace-a") || strings.Contains(err.Error(), "did not report solace-b") {
		t.Errorf("err = %q, want it to list solace-c and solace-a and not the one found", err)
	}
	if res.ExitCode != 1 || asError(t, err).Code != 1 {
		t.Errorf("ExitCode = %d, Error.Code = %d; want the engine's 1 kept", res.ExitCode, asError(t, err).Code)
	}
}

// TestInspectNotStartedAndCancelledKeepTheCoreError: a docker that is not on PATH and a
// cancelled run are neither "not found" nor "unanswered".
func TestInspectNotStartedAndCancelledKeepTheCoreError(t *testing.T) {
	r := dockerRig(t, always(runnertest.Reply{Err: errors.New("docker: executable file not found")}))
	cs, _, err := r.client.Inspect(context.Background(), "web")
	if !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) || cs != nil {
		t.Errorf("not on PATH: Inspect = %+v, %v; want kind ErrNotStarted only", cs, err)
	}
	r = dockerRig(t, always(runnertest.Reply{Err: context.Canceled}))
	_, _, err = r.client.Inspect(context.Background(), "web")
	if !errors.Is(err, context.Canceled) || errors.Is(err, runner.ErrNotFound) {
		t.Errorf("cancelled: err = %v, want the core's error", err)
	}
}

// TestEngineImageInspectJSONArgv carries solmq-conn-util's test of the same name: `image
// inspect <ref>`, on podman and on docker.
func TestEngineImageInspectJSONArgv(t *testing.T) {
	r := podmanRig(t, always(runnertest.Reply{Stdout: `[{"RepoDigests": []}]`}))
	_, res, err := r.client.InspectImage(context.Background(), "solace/x:2.14.1")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, podmanArgv("image", "inspect", "solace/x:2.14.1"))
	r = dockerRig(t, always(runnertest.Reply{Stdout: `[{"RepoDigests": []}]`}))
	_, res, err = r.client.InspectImage(context.Background(), "sha256:0123abcd")
	if err != nil {
		t.Fatal(err)
	}
	assertArgvs(t, r, res, dockerArgv("image", "inspect", "sha256:0123abcd"))
}

// TestInspectImageDecodes: the digests, entrypoint and command of the first image; an
// image the engine lists with a non-zero exit is still the answer.
func TestInspectImageDecodes(t *testing.T) {
	const answer = `[{"RepoDigests": ["solace/x@sha256:aa", "mirror/x@sha256:aa"],
	  "Config": {"Entrypoint": ["/entry.sh"], "Cmd": ["run", "--now"], "Env": ["TOKEN=` + marker + `"]}}, {"RepoDigests": []}]`
	for _, code := range []int{0, 1} {
		r := dockerRig(t, always(runnertest.Reply{Stdout: answer, Code: code}))
		img, res, err := r.client.InspectImage(context.Background(), "solace/x:1")
		if err != nil {
			t.Fatalf("code %d: InspectImage: %v", code, err)
		}
		if want := []string{"solace/x@sha256:aa", "mirror/x@sha256:aa"}; !reflect.DeepEqual(img.RepoDigests, want) {
			t.Errorf("RepoDigests = %v, want %v", img.RepoDigests, want)
		}
		if !reflect.DeepEqual(img.Entrypoint, []string{"/entry.sh"}) || !reflect.DeepEqual(img.Cmd, []string{"run", "--now"}) {
			t.Errorf("Entrypoint = %v, Cmd = %v", img.Entrypoint, img.Cmd)
		}
		if res.ExitCode != code {
			t.Errorf("ExitCode = %d, want %d", res.ExitCode, code)
		}
		if strings.Contains(fmt.Sprintf("%+v", img), marker) {
			t.Errorf("image = %+v, which holds a value from Config.Env", img)
		}
	}
}

// TestInspectImageVerdicts: an empty list is ErrNotFound on either exit code, a non-zero
// exit without a list is the plain failure, and a zero exit without one is ErrUnanswered.
func TestInspectImageVerdicts(t *testing.T) {
	ctx := context.Background()
	for _, code := range []int{0, 1, 125} {
		r := dockerRig(t, always(runnertest.Reply{Stdout: "[]\n", Stderr: "Error: No such image: x\n", Code: code}))
		_, res, err := r.client.InspectImage(ctx, "solace/x:1")
		if !errors.Is(err, runner.ErrNotFound) || asError(t, err).Code != code || res.ExitCode != code {
			t.Errorf("code %d: err = %v, want kind ErrNotFound keeping the code", code, err)
		}
	}
	r := dockerRig(t, always(runnertest.Reply{Stderr: "Cannot connect to the Docker daemon\n", Code: 1}))
	_, _, err := r.client.InspectImage(ctx, "solace/x:1")
	if e := asError(t, err); e.Kind != nil || e.Code != 1 {
		t.Errorf("a failed engine: Error = %+v, want a plain failure with code 1", e)
	}
	for stdout, want := range map[string]string{"": "answered nothing", "not json": "not a list of images"} {
		r = dockerRig(t, always(runnertest.Reply{Stdout: stdout}))
		_, _, err = r.client.InspectImage(ctx, "solace/x:1")
		if !errors.Is(err, runner.ErrUnanswered) || !strings.Contains(err.Error(), want) {
			t.Errorf("answer %q: err = %v, want kind ErrUnanswered saying %q", stdout, err, want)
		}
	}
	r = dockerRig(t, always(runnertest.Reply{Err: errors.New("docker: executable file not found")}))
	if _, _, err = r.client.InspectImage(ctx, "solace/x:1"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("not on PATH: err = %v, want kind ErrNotStarted", err)
	}
}

// TestInspectImageRefusesBeforeAnyRun: an empty reference, one with a control character,
// whitespace or a shell metacharacter, and one that starts with '-', are refused with
// nothing run and the reference not shown. A bare ID and a digest reference are not.
func TestInspectImageRefusesBeforeAnyRun(t *testing.T) {
	for _, tt := range []struct{ name, ref string }{
		{"empty", ""},
		{"control", marker + "\x07"},
		{"space", marker + " x"},
		{"metacharacter", marker + ";x"},
		{"leading dash", "-" + marker},
		{"leading tilde", "~" + marker},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			img, res, err := r.client.InspectImage(context.Background(), tt.ref)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if img.RepoDigests != nil || img.Entrypoint != nil || img.Cmd != nil {
				t.Errorf("image = %+v, want the zero Image", img)
			}
			if e := asError(t, err); e.Op != "docker image inspect" {
				t.Errorf("Op = %q, want docker image inspect", e.Op)
			}
		})
	}
	r := dockerRig(t, always(runnertest.Reply{Stdout: `[{}]`}))
	for _, ref := range []string{"0123456789ab", "solace/x@sha256:0123", "localhost:5000/solace/x"} {
		if _, _, err := r.client.InspectImage(context.Background(), ref); err != nil {
			t.Errorf("InspectImage(%q) = %v, want the reference accepted", ref, err)
		}
	}
}
