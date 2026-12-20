package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/filetest"
	"github.com/hafio/go-deploy-utility/podman/podmantest"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// podmanScript answers what a host with podman at version answers, with the rules first, and
// an active unit.
func podmanScript(version string, rules ...runnertest.Rule) runnertest.Script {
	rules = append(rules, answer("active\n", "is-active"))
	return podmantest.Version(runnertest.Match(nil, rules...), version)
}

// podmanDeployScript is podmanScript on podman 5.8.2, which meets every floor.
func podmanDeployScript(rules ...runnertest.Rule) runnertest.Script {
	return podmanScript("5.8.2", rules...)
}

func TestDeployPodman(t *testing.T) {
	r := newRig(t, podmanDeployScript(), false, "")
	stderr := r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 0)
	r.ran([]string{"info"}, []string{"version"}, []string{"daemon-reload"}, []string{"secret", "create"},
		[]string{"restart", "hello.service"}, []string{"is-active", "hello.service"})
	want, err := sample(t).unitArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := os.ReadFile(r.unitPath("hello.container"))
	if err != nil || string(unit) != string(want.Unit.Content) {
		t.Errorf("the unit on disk = %q, %v; want the rendered unit", unit, err)
	}
	filetest.AssertMode(t, r.unitPath("hello.container"), 0o600)
	secret := r.call("secret", "create")
	if string(secret.Stdin) != "hello from minitool" || !secret.HasToken("--replace") || !secret.HasToken("hello-greeting") {
		t.Errorf("secret create = %q with stdin %q, want the greeting on stdin only", secret.Argv, secret.Stdin)
	}
	if !secret.HasTokens("--label", "app.kubernetes.io/managed-by=minitool") {
		t.Errorf("the secret carries no ownership label: %q", secret.Argv)
	}
	if !r.call("daemon-reload").HasToken("--user") {
		t.Error("rootless podman reloads the system manager, not the user's")
	}
	mustHold(t, "stderr", stderr, "[ ok ] the podman engine answers", "[ ok ] hello.service is active",
		"[ ok ] deploy podman: 3 ok, 0 warn, 0 skip, 0 fail")
	if strings.Contains(stderr, "[warn]") {
		t.Errorf("podman 5.8.2 meets the floor, yet a warning was printed:\n%s", stderr)
	}
	r.secretNever()
}

func TestDeployPodmanHoldsExtraHostsToTheFloor(t *testing.T) {
	cases := map[string]struct {
		script runnertest.Script
		hosts  bool
		warn   string
	}{
		"below the floor": {podmanScript("4.9.4"), true, "extraHosts needs podman 5.3"},
		"version unreadable": {runnertest.Match(podmanDeployScript(), fail("no podman", "version")), true,
			"podman's version could not be read"},
		"version not a release": {runnertest.Match(podmanDeployScript(), answer("dev\n", "version")), true,
			"extraHosts needs podman 5.3"},
		"no extra host":     {podmanScript("4.9.4"), false, ""},
		"exactly the floor": {podmanScript("5.3.0"), true, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, c.script, false, "")
			env := r.sampleFile()
			if !c.hosts {
				env = r.sampleFile("extraHosts:\n- ip: \"10.0.0.5\"\n  hostnames:\n  - \"db.internal\"\n", "")
			}
			stderr := r.code(r.run("deploy", "--platform", "podman", "--env", env), 0)
			if c.warn == "" && strings.Contains(stderr, "[warn]") {
				t.Errorf("an unexpected warning:\n%s", stderr)
			}
			if c.warn != "" {
				mustHold(t, "stderr", stderr, "[warn] "+c.warn)
			}
			r.ran([]string{"secret", "create"}, []string{"restart"})
			// The preflight reads the version, before any change, to hold extraHosts to the
			// floor, and only then; the secret create reads it again later for its own sake.
			asked := 0
			for _, c := range r.fake.Calls() {
				if c.HasToken("daemon-reload") {
					break
				}
				if c.HasToken("version") {
					asked++
				}
			}
			want := 0
			if c.hosts {
				want = 1
			}
			if asked != want {
				t.Errorf("the preflight asked for the podman version %d times, want %d:\n%s", asked, want, r.fake.Dump())
			}
		})
	}
}

func TestDeployPodmanFailures(t *testing.T) {
	cases := map[string]struct {
		rule   runnertest.Rule
		want   string
		noCall []string
	}{
		"the engine does not answer": {fail("cannot connect to podman", "info"), "cannot talk to the Podman engine",
			[]string{"daemon-reload"}},
		"daemon-reload fails": {fail("Failed to connect to bus", "daemon-reload"), "daemon-reload", []string{"secret", "create"}},
		"the secret fails":    {fail("storage is full", "secret", "create"), "secret create", []string{"restart"}},
		"the restart fails":   {fail("Job failed", "restart"), "deploy podman:", []string{"is-active"}},
		"the unit failed":     {answer("failed\n", "is-active"), "hello.service is failed after the restart", nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, podmanDeployScript(c.rule), false, "")
			stderr := r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail] ", c.want)
			if c.noCall != nil {
				r.never(c.noCall...)
			}
			r.secretNever()
		})
	}
}

func TestDeployPodmanWaitIsAConvenience(t *testing.T) {
	cases := map[string]struct {
		rule runnertest.Rule
		want string
	}{
		"still activating": {answer("activating\n", "is-active"), "[warn] hello.service is still activating"},
		"state unreadable": {fail("no bus", "is-active"), "[warn] the state of hello.service could not be read"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, podmanDeployScript(c.rule), false, "")
			stderr := r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 0)
			mustHold(t, "stderr", stderr, c.want)
		})
	}
}

func TestDeployPodmanWritesNothingBeforeThePreflight(t *testing.T) {
	r := newRig(t, podmanDeployScript(fail("cannot connect", "info")), false, "")
	r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 1)
	if _, err := os.Stat(r.unitPath("hello.container")); !os.IsNotExist(err) {
		t.Errorf("the unit was written although the engine does not answer: %v", err)
	}
}

func TestDeployPodmanCannotWriteTheUnit(t *testing.T) {
	r := newRig(t, podmanDeployScript(), false, "")
	blocker := filetest.Write(t, r.dir, "file", "not a directory")
	r.d.getenv = func(k string) string { return map[string]string{"XDG_CONFIG_HOME": blocker}[k] }
	stderr := r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 1)
	mustHold(t, "stderr", stderr, "writing the quadlet unit")
	r.never("daemon-reload")
}

func TestDeployPodmanNeedsAnAbsoluteConfigDirectory(t *testing.T) {
	r := newRig(t, podmanDeployScript(), false, "")
	r.d.getenv = func(k string) string { return map[string]string{"XDG_CONFIG_HOME": "relative/dir"}[k] }
	stderr := r.code(r.run("deploy", "--platform", "podman", "--env", r.sampleFile()), 1)
	mustHold(t, "stderr", stderr, "XDG_CONFIG_HOME", "not an absolute path")
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls ran before the unit directory was known:\n%s", n, r.fake.Dump())
	}
}

func TestDeployPodmanNamesAnotherProgram(t *testing.T) {
	r := newRig(t, podmanDeployScript(), false, "")
	env := r.sampleFile(`  cli: ""
  rootful: false`, `  cli: "/opt/bin/podman"
  rootful: false`)
	stderr := r.code(r.run("deploy", "--platform", "podman", "--env", env), 0)
	mustHold(t, "stderr", stderr, "[info] podman.cli: running /opt/bin/podman in place of podman")
}

// removeScript answers the reads of a remove: the unit's load state and the engine's view of
// the container.
func removeScript(load, inspect string, rules ...runnertest.Rule) runnertest.Script {
	rules = append(rules, answer("LoadState="+load+"\n", "show"), answer(inspect, "container", "inspect"))
	return runnertest.Match(nil, rules...)
}

func TestRemovePodman(t *testing.T) {
	r := newRig(t, removeScript("loaded", "[]\n"), true, "yes\n")
	unitPath := r.unitPath("hello.container")
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		t.Fatal(err)
	}
	filetest.WriteFile(t, unitPath, "[Container]\n", 0o600)
	stderr := r.code(r.run("remove", "--platform", "podman", "--env", r.sampleFile()), 0)
	r.ran([]string{"info"}, []string{"show", "hello.service"}, []string{"stop", "hello.service"},
		[]string{"daemon-reload"}, []string{"container", "inspect"}, []string{"secret", "rm", "--ignore", "hello-greeting"})
	if _, err := os.Stat(unitPath); !os.IsNotExist(err) {
		t.Errorf("the unit is still on disk: %v", err)
	}
	mustHold(t, "stderr", stderr, "[ ok ] hello.service is removed", "remove podman: 2 ok, 0 warn, 0 skip, 0 fail")
}

func TestRemovePodmanCanBeRepeated(t *testing.T) {
	cases := map[string]struct {
		load       string
		unitOnDisk bool
		stop       bool
		reload     bool
		row        string
	}{
		"loaded, file gone":      {"loaded", false, true, true, ""},
		"unknown, file on disk":  {"not-found", true, false, true, "[info] hello.service is not loaded: nothing to stop"},
		"unknown, nothing there": {"not-found", false, false, false, "[info] hello.service is not loaded: nothing to stop"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, removeScript(c.load, "[]\n"), true, "yes\n")
			if c.unitOnDisk {
				p := r.unitPath("hello.container")
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				filetest.WriteFile(t, p, "[Container]\n", 0o600)
			}
			stderr := r.code(r.run("remove", "--platform", "podman", "--env", r.sampleFile()), 0)
			if got := r.at("stop") >= 0; got != c.stop {
				t.Errorf("stopped = %v, want %v:\n%s", got, c.stop, r.fake.Dump())
			}
			if got := r.at("daemon-reload") >= 0; got != c.reload {
				t.Errorf("reloaded = %v, want %v:\n%s", got, c.reload, r.fake.Dump())
			}
			r.ran([]string{"secret", "rm"})
			if c.row != "" {
				mustHold(t, "stderr", stderr, c.row)
			}
		})
	}
}

func TestRemovePodmanFailures(t *testing.T) {
	cases := map[string]struct {
		script   runnertest.Script
		want     string
		noSecret bool
	}{
		"the engine does not answer": {removeScript("loaded", "[]\n", fail("cannot connect", "info")),
			"cannot talk to the Podman engine", true},
		"the load state is unreadable": {runnertest.Match(nil, answer("", "show")), "systemctl show", true},
		"stop fails":                   {removeScript("loaded", "[]\n", fail("Job failed", "stop")), "remove podman:", true},
		"reload fails":                 {removeScript("loaded", "[]\n", fail("no bus", "daemon-reload")), "daemon-reload", true},
		"the container is still there": {removeScript("loaded", "[{\"Name\":\"/hello\"}]\n"),
			"container hello is still there after the remove", true},
		"the engine cannot say": {removeScript("loaded", "", fail("engine is away", "container", "inspect")),
			"could not check that container hello is gone", true},
		"the secret removal fails": {removeScript("loaded", "[]\n", fail("storage locked", "secret", "rm")),
			"secret rm", false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, c.script, true, "yes\n")
			stderr := r.code(r.run("remove", "--platform", "podman", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail] ", c.want)
			if c.noSecret {
				r.never("secret", "rm")
			}
		})
	}
}

func TestRemovePodmanCannotRemoveTheUnit(t *testing.T) {
	r := newRig(t, removeScript("loaded", "[]\n"), true, "yes\n")
	// A directory with a file in it cannot be removed as a unit file.
	stuck := r.unitPath("hello.container")
	if err := os.MkdirAll(stuck, 0o755); err != nil {
		t.Fatal(err)
	}
	filetest.WriteFile(t, filepath.Join(stuck, "keep"), "x", 0o600)
	stderr := r.code(r.run("remove", "--platform", "podman", "--env", r.sampleFile()), 1)
	mustHold(t, "stderr", stderr, "removing the quadlet unit")
	r.never("secret", "rm")
}

func TestRemovePodmanNeedsAnAbsoluteConfigDirectory(t *testing.T) {
	r := newRig(t, removeScript("loaded", "[]\n"), true, "yes\n")
	r.d.getenv = func(k string) string { return map[string]string{"XDG_CONFIG_HOME": "relative"}[k] }
	stderr := r.code(r.run("remove", "--platform", "podman", "--env", r.sampleFile()), 1)
	mustHold(t, "stderr", stderr, "XDG_CONFIG_HOME", "not an absolute path")
	if r.mutated() {
		t.Errorf("a command that changes something ran:\n%s", r.fake.Dump())
	}
}
