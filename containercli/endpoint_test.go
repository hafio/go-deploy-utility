package containercli_test

import (
	"context"
	"errors"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const endpointTemplate = "{{.Endpoints.docker.Host}}"

// TestEndpointDocker: the current context without a Context, the named one with it, the
// answer trimmed, stdout kept off the writer.
func TestEndpointDocker(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: " unix:///var/run/docker.sock\n"}))
	got, res, err := r.client.Endpoint(ctx)
	if err != nil || got != "unix:///var/run/docker.sock" {
		t.Fatalf("Endpoint = %q, %v; want the trimmed endpoint", got, err)
	}
	assertArgvs(t, r, res, dockerArgv("context", "inspect", "--format", endpointTemplate))
	if r.stdout.Len() != 0 {
		t.Errorf("Endpoint wrote %q to stdout, want nothing", r.stdout)
	}

	r = newRig(t, containercli.Config{Engine: containercli.Docker, Context: "prod"},
		always(runnertest.Reply{Stdout: "ssh://deploy@build.example.com\n"}))
	got, res, err = r.client.Endpoint(ctx)
	if err != nil || got != "ssh://deploy@build.example.com" {
		t.Fatalf("Endpoint = %q, %v; want the endpoint of the named context", got, err)
	}
	assertArgvs(t, r, res, dockerArgv("--context=prod", "context", "inspect", "prod", "--format", endpointTemplate))
}

// TestEndpointDockerFailures: an empty answer is ErrUnanswered, a failed command the
// core's plain failure.
func TestEndpointDockerFailures(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: " \n"}))
	got, _, err := r.client.Endpoint(ctx)
	if got != "" || !errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("Endpoint = %q, %v; want no endpoint and kind ErrUnanswered", got, err)
	}
	r = dockerRig(t, always(runnertest.Reply{Stderr: "context \"x\": context not found\n", Code: 1}))
	got, res, err := r.client.Endpoint(ctx)
	if e := asError(t, err); got != "" || e.Kind != nil || e.Code != 1 || res.ExitCode != 1 {
		t.Errorf("Endpoint = %q, %+v; want no endpoint and a plain failure with code 1", got, e)
	}
}

// TestEndpointPodmanRunsNothing: podman is local only, so the endpoint is empty, there is
// no error, and no command runs.
func TestEndpointPodmanRunsNothing(t *testing.T) {
	r := podmanRig(t, nil)
	got, res, err := r.client.Endpoint(context.Background())
	if got != "" || err != nil {
		t.Errorf("Endpoint = %q, %v; want empty and no error", got, err)
	}
	if res.ExitCode != -1 || res.Argv != nil {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none", len(calls))
	}
}

// TestRemote: an endpoint is another host's unless it is empty or a local socket or pipe.
func TestRemote(t *testing.T) {
	for _, local := range []string{"", "unix:///var/run/docker.sock", "unix:///run/user/1000/podman.sock",
		"npipe:////./pipe/docker_engine"} {
		if containercli.Remote(local) {
			t.Errorf("Remote(%q) = true, want false", local)
		}
	}
	for _, remote := range []string{"ssh://deploy@build.example.com", "tcp://10.0.0.5:2376", "fd://",
		"/var/run/docker.sock"} {
		if !containercli.Remote(remote) {
			t.Errorf("Remote(%q) = false, want true", remote)
		}
	}
}
