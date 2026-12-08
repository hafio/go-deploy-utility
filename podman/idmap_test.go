package podman_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// idMapArgv is the argv of the one-call read: the two templates of the shipped builder
// joined by '|'.
func idMapArgv() []string {
	tmpl := func(gid bool) string {
		argv := podman.IDMap([]string{"podman"}, gid).Argv
		return argv[len(argv)-1]
	}
	return podmanArgv("info", "--format", tmpl(false)+"|"+tmpl(true))
}

// PodmanIDMap reads the mapping from stdout alone, the uid map and the gid map in one
// call.
func TestPodmanIDMap(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "0:1 1:65536 |0:1 1:65537 \n", Stderr: "WARN[0000] a warning\n"}))
	got, res, err := r.client.IDMap(context.Background())
	if err != nil || got != (podman.IDMaps{UID: "0:1 1:65536 ", GID: "0:1 1:65537 "}) {
		t.Fatalf("IDMap = %+v, %v; want both halves as printed, trailing space included", got, err)
	}
	assertArgvs(t, r, res, idMapArgv())
	if want := "{{range .Host.IDMappings.UIDMap}}"; !strings.Contains(strings.Join(res.Argv, " "), want) {
		t.Errorf("argv = %q, want the UIDMap template %q", res.Argv, want)
	}
	if want := "{{range .Host.IDMappings.GIDMap}}"; !strings.Contains(strings.Join(res.Argv, " "), want) {
		t.Errorf("argv = %q, want the GIDMap template %q", res.Argv, want)
	}
	for _, a := range res.Argv {
		if strings.ContainsAny(a, "\n\t") {
			t.Errorf("argument %q holds a newline or tab", a)
		}
	}
	if r.stderr.String() != "WARN[0000] a warning\n" || r.stdout.Len() != 0 {
		t.Errorf("writers hold %q and %q, want the warning on stderr and nothing on stdout", r.stderr, r.stdout)
	}

	failing := newRig(t, runnertest.Seq(runnertest.Reply{Err: errors.New("boom")}))
	if _, _, err := failing.client.IDMap(context.Background()); !errors.Is(err, runner.ErrNotStarted) ||
		!strings.Contains(err.Error(), "boom") {
		t.Errorf("a failed query is an error carrying the cause, got %v", err)
	}
}

// TestIDMapEmptyIsAnAnswer: rootful podman reports no mappings, so empty halves are an
// answer; so is one with no final newline, and only one newline is dropped.
func TestIDMapEmptyIsAnAnswer(t *testing.T) {
	for name, tt := range map[string]struct {
		out  string
		want podman.IDMaps
	}{
		"both empty":       {"|\n", podman.IDMaps{}},
		"uid only":         {"0:1 |\n", podman.IDMaps{UID: "0:1 "}},
		"gid only":         {"|0:1 \n", podman.IDMaps{GID: "0:1 "}},
		"no final newline": {"0:1 |0:2 ", podman.IDMaps{UID: "0:1 ", GID: "0:2 "}},
		"only one newline": {"0:1 |0:2 \n\n", podman.IDMaps{UID: "0:1 ", GID: "0:2 \n"}},
	} {
		r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: tt.out}))
		got, _, err := r.client.IDMap(context.Background())
		if err != nil || got != tt.want {
			t.Errorf("%s: IDMap = %+v, %v; want %+v and a nil error", name, got, err, tt.want)
		}
	}
}

// TestIDMapUnanswered: no '|' or several, and a read that ran and failed, are ErrUnanswered
// keeping the code, the stderr and the cause; a program that never started stays
// ErrNotStarted and a cancel passes through.
func TestIDMapUnanswered(t *testing.T) {
	for name, tt := range map[string]struct {
		reply runnertest.Reply
		code  int
		cause string
	}{
		"nothing printed":   {runnertest.Reply{}, 0, ""},
		"no separator":      {runnertest.Reply{Stdout: "0:1 1:65536 \n"}, 0, ""},
		"two separators":    {runnertest.Reply{Stdout: "0:1 |0:2 |0:3 \n"}, 0, ""},
		"exit 125":          {runnertest.Reply{Stderr: "cannot read\n", Code: 125}, 125, "exit status 125"},
		"failed with a map": {runnertest.Reply{Stdout: "0:1 |0:2 \n", Stderr: "cannot read\n", Code: 1}, 1, "exit status 1"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(tt.reply))
			got, res, err := r.client.IDMap(context.Background())
			if got != (podman.IDMaps{}) || !errors.Is(err, runner.ErrUnanswered) {
				t.Fatalf("IDMap = %+v, %v; want no maps and ErrUnanswered", got, err)
			}
			e := asError(t, err)
			if e.Code != tt.code || res.ExitCode != tt.code || e.Stderr != tt.reply.Stderr || e.Op != "podman info" {
				t.Errorf("Error = %+v, Result code %d; want op podman info, code %d and stderr %q", e, res.ExitCode,
					tt.code, tt.reply.Stderr)
			}
			if tt.cause != "" && !strings.Contains(e.Err.Error(), tt.cause) {
				t.Errorf("cause = %q, want it to keep %q", e.Err, tt.cause)
			}
			if !strings.Contains(err.Error(), "subuid") {
				t.Errorf("err = %q, want a hint on what to check", err)
			}
		})
	}

	notStarted := newRig(t, runnertest.Seq(runnertest.Reply{Err: errors.New("exec failed")}))
	if _, _, err := notStarted.client.IDMap(context.Background()); !errors.Is(err, runner.ErrNotStarted) ||
		errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("never started: err = %v, want ErrNotStarted", err)
	}
	cancelled := newRig(t, runnertest.Seq(runnertest.Reply{Err: context.Canceled}))
	if _, _, err := cancelled.client.IDMap(context.Background()); !errors.Is(err, context.Canceled) ||
		errors.Is(err, runner.ErrUnanswered) {
		t.Errorf("cancelled: err = %v, want the cancel passed through", err)
	}
}
