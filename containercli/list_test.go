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

const listTemplate = "{{.Names}}\t{{.Image}}\t{{.Status}}"

// listArgv is the argv of the listing on an engine.
func listArgv(engine string, running bool) []string {
	argv := []string{engine, "ps", "--all", "--no-trunc"}
	if running {
		argv = append(argv, "--filter", "status=running")
	}
	return append(argv, "--format", listTemplate)
}

// TestListArgvAndRows: the shipped List argv on each engine, all or running only, the
// answer read by ParseList in listing order, nothing written to stdout and the Result
// naming the command.
func TestListArgvAndRows(t *testing.T) {
	const answer = "solace\tsolace/pubsub:10.10\tUp 3 hours\n\nsolace-edge\tsolace/edge:1\tExited (1) 2 minutes ago\nshort\tline\n"
	want := []containercli.Row{
		{Name: "solace", Image: "solace/pubsub:10.10", Status: "Up 3 hours"},
		{Name: "solace-edge", Image: "solace/edge:1", Status: "Exited (1) 2 minutes ago"},
	}
	for _, tt := range []struct {
		engine  containercli.Engine
		running bool
	}{
		{containercli.Docker, false}, {containercli.Docker, true},
		{containercli.Podman, false}, {containercli.Podman, true},
	} {
		t.Run(fmt.Sprintf("%s running=%v", tt.engine, tt.running), func(t *testing.T) {
			r := newRig(t, containercli.Config{Engine: tt.engine, Env: sessionEnv()},
				always(runnertest.Reply{Stdout: answer, Stderr: "warn\n"}))
			rows, res, err := r.client.List(context.Background(), containercli.ListOptions{RunningOnly: tt.running})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if !reflect.DeepEqual(rows, want) {
				t.Errorf("rows = %+v, want %+v", rows, want)
			}
			assertArgvs(t, r, res, listArgv(string(tt.engine), tt.running))
			if got := containercli.List([]string{string(tt.engine)}, tt.running).Argv; !reflect.DeepEqual(got, listArgv(string(tt.engine), tt.running)) {
				t.Errorf("the List builder argv = %q, want the client's", got)
			}
			if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
				t.Errorf("writers hold %q and %q, want nothing on stdout and the warning on stderr", r.stdout, r.stderr)
			}
		})
	}
}

// TestListNoContainersIsAnEmptyList: an engine that prints nothing and exits 0 has no
// containers, which is an answer.
func TestListNoContainersIsAnEmptyList(t *testing.T) {
	r := dockerRig(t, nil)
	rows, _, err := r.client.List(context.Background(), containercli.ListOptions{})
	if err != nil || len(rows) != 0 {
		t.Errorf("List = %+v, %v; want no rows and no error", rows, err)
	}
}

// TestListFailureIsUnanswered: a listing that ran and failed is ErrUnanswered, keeping the
// code and the stderr and pointing at Info; a docker that never started, or a run that
// was cancelled, keeps the core's error.
func TestListFailureIsUnanswered(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stderr: "Cannot connect to the Docker daemon\n", Code: 1}))
	rows, res, err := r.client.List(ctx, containercli.ListOptions{})
	if !errors.Is(err, runner.ErrUnanswered) || rows != nil {
		t.Fatalf("List = %+v, %v; want kind ErrUnanswered and no rows", rows, err)
	}
	if e := asError(t, err); e.Code != 1 || e.Stderr != "Cannot connect to the Docker daemon\n" || e.Op != "docker ps" {
		t.Errorf("Error = %+v, want op docker ps, code 1 and the stderr kept", e)
	}
	if !strings.Contains(err.Error(), "docker info says why not") || res.ExitCode != 1 {
		t.Errorf("err = %q, ExitCode = %d; want the pointer to Info and code 1", err, res.ExitCode)
	}

	r = dockerRig(t, always(runnertest.Reply{Err: errors.New("docker: executable file not found")}))
	if _, _, err = r.client.List(ctx, containercli.ListOptions{}); !errors.Is(err, runner.ErrNotStarted) || errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("not on PATH: err = %v, want kind ErrNotStarted only", err)
	}
}

// TestSafeNames: names that pass ValidName come back in listing order and the rows that do
// not are returned whole, so a tool can report them.
func TestSafeNames(t *testing.T) {
	rows := []containercli.Row{
		{Name: "solace", Image: "a"}, {Name: "-rf", Image: "b"}, {Name: "solace-edge", Image: "c"},
		{Name: "", Image: "d"}, {Name: "has space", Image: "e"},
	}
	names, unsafe := containercli.SafeNames(rows)
	if want := []string{"solace", "solace-edge"}; !reflect.DeepEqual(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
	if want := []containercli.Row{rows[1], rows[3], rows[4]}; !reflect.DeepEqual(unsafe, want) {
		t.Errorf("unsafe = %+v, want %+v", unsafe, want)
	}
	if names, unsafe = containercli.SafeNames(nil); names != nil || unsafe != nil {
		t.Errorf("SafeNames(nil) = %v, %v; want nothing", names, unsafe)
	}
}

// TestFindRow: the row named exactly name, never a sibling or a prefix, and never for an
// empty name.
func TestFindRow(t *testing.T) {
	rows := []containercli.Row{{Name: "solace-edge", Image: "a"}, {Name: "solace", Image: "b"}, {Name: "", Image: "c"}}
	if r, ok := containercli.FindRow(rows, "solace"); !ok || r.Image != "b" {
		t.Errorf("FindRow(solace) = %+v, %v; want the exact row", r, ok)
	}
	for _, name := range []string{"sol", "solace-", "Solace", ""} {
		if r, ok := containercli.FindRow(rows, name); ok || r != (containercli.Row{}) {
			t.Errorf("FindRow(%q) = %+v, %v; want no row", name, r, ok)
		}
	}
}
