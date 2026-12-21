package containercli_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// psTail is the format words every listing ends with.
var psTail = []string{"--format", "{{.Names}}\t{{.Image}}\t{{.Status}}"}

func psArgv(engine func(...string) []string, filters ...string) []string {
	args := []string{"ps", "--all", "--no-trunc"}
	args = append(args, filters...)
	return engine(append(args, psTail...)...)
}

const listing = "solace-a\tdocker.io/solace/solace-pubsub-standard:10.8\tUp 1h\n" +
	"web\tnginx:1\tUp 2h\n" +
	"db-solace\tpostgres:16\tExited (0)\n" +
	"other\tlocalhost:5000/solace-pubsub-standard\tUp 3m\n"

// TestImageName: the exported name is the last path element without tag or digest.
func TestImageName(t *testing.T) {
	for _, tt := range [][2]string{
		{"docker.io/solace/solace-pubsub-standard:10.8@sha256:ab", "solace-pubsub-standard"},
		{"localhost:5000/x", "x"}, {"x:1", "x"}, {"x", "x"},
	} {
		if got := containercli.ImageName(tt[0]); got != tt[1] {
			t.Errorf("ImageName(%q) = %q, want %q", tt[0], got, tt[1])
		}
	}
}

// TestFindUnionAndDedup: the first listing matches on a part of the name and on image
// names, in listing order; the labelled listing adds the rows not there; no name repeats.
func TestFindUnionAndDedup(t *testing.T) {
	ctx := context.Background()
	for _, e := range []struct {
		name string
		rig  func(*testing.T, func(int, runnertest.Call) runnertest.Reply) rig
		argv func(...string) []string
	}{{"docker", dockerRig, dockerArgv}, {"podman", podmanRig, podmanArgv}} {
		t.Run(e.name, func(t *testing.T) {
			r := e.rig(t, runnertest.Seq(
				runnertest.Reply{Stdout: listing},
				runnertest.Reply{Stdout: "web\tnginx:1\tUp 2h\nsolace-a\tdocker.io/solace/solace-pubsub-standard:10.8\tUp 1h\n"},
			))
			rows, res, err := r.client.Find(ctx, containercli.Find{
				Label: "deploy.solace.com/tool", NameContains: "solace", ImageNames: []string{"solace-pubsub-standard"}})
			if err != nil {
				t.Fatalf("Find: %v", err)
			}
			var names []string
			for _, row := range rows {
				names = append(names, row.Name)
			}
			if want := []string{"solace-a", "db-solace", "other", "web"}; !slices.Equal(names, want) {
				t.Errorf("rows = %q, want %q", names, want)
			}
			assertArgvs(t, r, res, psArgv(e.argv), psArgv(e.argv, "--filter", "label=deploy.solace.com/tool"))
		})
	}
}

// TestFindSingleKeys: a name part or an image name alone runs one listing and matches in
// Go; a label alone runs only the filtered listing, with key=value passed as given; the
// image name is compared exactly and RunningOnly adds the status filter to each listing.
func TestFindSingleKeys(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: listing}))
	rows, res, err := r.client.Find(ctx, containercli.Find{ImageNames: []string{"solace-pubsub", ""}})
	if err != nil || len(rows) != 0 {
		t.Fatalf("Find (partial image name) = %v, %v; want no row (exact match)", rows, err)
	}
	assertArgvs(t, r, res, psArgv(dockerArgv))

	r = dockerRig(t, always(runnertest.Reply{Stdout: listing}))
	rows, _, err = r.client.Find(ctx, containercli.Find{ImageNames: []string{"nginx"}})
	if err != nil || len(rows) != 1 || rows[0].Name != "web" {
		t.Fatalf("Find (image) = %v, %v; want web", rows, err)
	}

	r = podmanRig(t, always(runnertest.Reply{Stdout: "web\tnginx:1\tUp 2h\n"}))
	rows, res, err = r.client.Find(ctx, containercli.Find{Label: "app=web", RunningOnly: true})
	if err != nil || len(rows) != 1 {
		t.Fatalf("Find (label) = %v, %v", rows, err)
	}
	assertArgvs(t, r, res, psArgv(podmanArgv, "--filter", "status=running", "--filter", "label=app=web"))
}

// TestFindRefusals: no key, a bad label and a cancelled context run nothing; the error
// never shows the label.
func TestFindRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		f    containercli.Find
	}{
		{"no key", containercli.Find{RunningOnly: true}},
		{"empty images", containercli.Find{ImageNames: []string{""}}},
		{"label key", containercli.Find{Label: "-" + marker}},
		{"label value", containercli.Find{Label: "k=" + marker + " x"}},
		{"label shell", containercli.Find{Label: "k=" + marker + ";x"}},
		{"label no value", containercli.Find{Label: marker + "="}},
		{"label bad start", containercli.Find{NameContains: "x", Label: "." + marker}},
	} {
		f := tt.f
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			rows, res, err := r.client.Find(ctx, f)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if rows != nil {
				t.Errorf("rows = %v, want none", rows)
			}
		})
	}
}

// TestFindFailures: a listing that ran and failed is runner.ErrUnanswered with the code and
// stderr, in either listing, and the rows are not returned.
func TestFindFailures(t *testing.T) {
	ctx := context.Background()
	bad := runnertest.Reply{Stderr: "daemon down\n", Code: 125}
	for name, script := range map[string]runnertest.Script{
		"first":  runnertest.Seq(bad),
		"second": runnertest.Seq(runnertest.Reply{Stdout: listing}, bad),
	} {
		r := dockerRig(t, script)
		rows, _, err := r.client.Find(ctx, containercli.Find{NameContains: "solace", Label: "k"})
		e := asError(t, err)
		if e.Kind != runner.ErrUnanswered || e.Code != 125 || e.Stderr != "daemon down\n" || rows != nil {
			t.Errorf("%s: Error = %+v, rows = %v; want ErrUnanswered with the code and stderr", name, e, rows)
		}
	}
}

// TestConfigNotice: empty and the engine's own name give no notice; any other program,
// a path included, gives the one sentence.
func TestConfigNotice(t *testing.T) {
	for _, tt := range []struct {
		cfg  containercli.Config
		want string
	}{
		{containercli.Config{Engine: containercli.Docker}, ""},
		{containercli.Config{Engine: containercli.Docker, CLI: "docker"}, ""},
		{containercli.Config{Engine: containercli.Docker, CLI: "nerdctl"}, "running nerdctl in place of docker"},
		{containercli.Config{Engine: containercli.Podman}, ""},
		{containercli.Config{Engine: containercli.Podman, CLI: "/opt/bin/podman"},
			"running /opt/bin/podman in place of podman"},
	} {
		if got := tt.cfg.Notice(); got != tt.want {
			t.Errorf("Notice(%+v) = %q, want %q", tt.cfg, got, tt.want)
		}
	}
}

// TestCLIRunsTheProgram: on both engines every command runs Config.CLI as Argv[0], a
// path with a space included, never through a shell; the compose plugin runs
// `<cli> compose`, standalone stays docker-compose, and ops name the base name.
func TestCLIRunsTheProgram(t *testing.T) {
	ctx := context.Background()
	const spaced = "/opt/Program Files/Docker/docker"
	for _, tt := range []struct {
		cfg  containercli.Config
		want []string
		op   string
	}{
		{containercli.Config{Engine: containercli.Docker, CLI: spaced}, []string{spaced, "ps"}, "docker info"},
		{containercli.Config{Engine: containercli.Docker, CLI: "nerdctl"}, []string{"nerdctl", "ps"}, "nerdctl info"},
		{containercli.Config{Engine: containercli.Podman, CLI: "/opt/bin/podman"}, []string{"/opt/bin/podman", "ps"},
			"podman info"},
	} {
		r := newRig(t, tt.cfg, always(runnertest.Reply{Code: 1}))
		res, err := r.client.Run(ctx, []string{"ps"}, containercli.RunOptions{})
		if !slices.Equal(res.Argv, tt.want) {
			t.Errorf("%+v: argv = %q, want %q", tt.cfg, res.Argv, tt.want)
		}
		_, err = r.client.Info(ctx)
		if e := asError(t, err); !strings.HasPrefix(e.Op, tt.op) {
			t.Errorf("%+v: Op = %q, want %q", tt.cfg, e.Op, tt.op)
		}
	}

	r := newRig(t, containercli.Config{Engine: containercli.Docker, CLI: spaced, Compose: "plugin"}, nil)
	res, err := r.client.ComposeVersion(ctx)
	if err != nil || !slices.Equal(res.Argv, []string{spaced, "compose", "version"}) {
		t.Errorf("plugin compose = %q, %v; want <cli> compose version", res.Argv, err)
	}
	r = newRig(t, containercli.Config{Engine: containercli.Docker, CLI: spaced, Compose: "standalone"}, nil)
	res, err = r.client.ComposeVersion(ctx)
	if err != nil || !slices.Equal(res.Argv, []string{"docker-compose", "version"}) {
		t.Errorf("standalone compose = %q, %v; want docker-compose version", res.Argv, err)
	}
}

// TestExecOutputKeepsStdoutOnFailure: a command that ran and exited non-zero returns its
// stdout beside the error, on the client and on the bound target; a refusal returns none.
func TestExecOutputKeepsStdoutOnFailure(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: "rejected chunk 3\n", Stderr: "bad\n", Code: 2}))
	for name, call := range map[string]func() ([]byte, runner.Result, error){
		"client": func() ([]byte, runner.Result, error) { return r.client.ExecOutput(ctx, "sol", nil, "import") },
		"target": func() ([]byte, runner.Result, error) {
			return r.client.Container("sol").ExecOutput(ctx, nil, "import")
		},
	} {
		out, res, err := call()
		if e := asError(t, err); e.Code != 2 || string(out) != "rejected chunk 3\n" || res.ExitCode != 2 {
			t.Errorf("%s: out = %q, Error = %+v; want the stdout and code 2", name, out, e)
		}
	}
	r = dockerRig(t, nil)
	out, res, err := r.client.ExecOutput(ctx, "bad name", nil, "import")
	assertRefused(t, r, res, err)
	if out != nil {
		t.Errorf("refused ExecOutput = %q, want nil", out)
	}
	if _, _, err := r.client.Container("bad name").ExecOutput(ctx, nil, "x"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("target refusal = %v, want ErrNotStarted", err)
	}
}
