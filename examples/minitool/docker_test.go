package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/filetest"
	"github.com/hafio/go-deploy-utility/kube/kubetest"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

func TestDeployDocker(t *testing.T) {
	r := newRig(t, nil, false, "")
	env := r.sampleFile()
	stderr := r.code(r.run("deploy", "--platform", "docker", "--env", env), 0)
	r.ran([]string{"info"}, []string{"compose", "up"})
	up := r.call("compose", "up")
	art, err := sample(t).composeArtifact(testVersion)
	if err != nil {
		t.Fatal(err)
	}
	if string(up.Stdin) != string(art.File) {
		t.Errorf("compose read another file on stdin than the one rendered:\n%s", up.Stdin)
	}
	if len(up.Env) != 2 || up.Env[0] != "MINITOOL_GREETING=hello from minitool" {
		t.Errorf("compose environment = %d entries; want the greeting and the digest", len(up.Env))
	}
	if !up.HasTokens("-p", "hello") || !up.HasTokens("--project-directory", r.dir) || !up.HasToken("-d") {
		t.Errorf("compose argv = %q, want the project, the env file's directory and -d", up.Argv)
	}
	mustHold(t, "stderr", stderr, "[ ok ] the docker engine answers", "[ ok ] hello is deployed",
		"[ ok ] deploy docker: 3 ok, 0 warn, 0 skip, 0 fail")
	r.secretNever()
}

func TestDeployDockerFailures(t *testing.T) {
	cases := map[string]struct {
		rule   runnertest.Rule
		want   string
		noCall []string
	}{
		"the engine does not answer": {fail("cannot connect to the Docker daemon", "info"), "cannot talk to the Docker engine",
			[]string{"compose", "up"}},
		"compose fails": {fail("pull access denied", "compose", "up"), "deploy docker:", nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Match(nil, c.rule), false, "")
			stderr := r.code(r.run("deploy", "--platform", "docker", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail] ", c.want)
			if c.noCall != nil {
				r.never(c.noCall...)
			}
			r.secretNever()
		})
	}
}

func TestDeployDockerNamesAnotherProgram(t *testing.T) {
	r := newRig(t, nil, false, "")
	env := r.sampleFile(`  cli: ""
  compose: ""`, `  cli: "/opt/bin/docker"
  compose: ""`)
	stderr := r.code(r.run("deploy", "--platform", "docker", "--env", env), 0)
	mustHold(t, "stderr", stderr, "[info] docker.cli: running /opt/bin/docker in place of docker")
	if r.call("info").Name() != "/opt/bin/docker" {
		t.Errorf("the engine ran %q, want the program the env file names", r.call("info").Name())
	}
}

func TestDeployDockerRefusesBeforeAnyCall(t *testing.T) {
	r := newRig(t, nil, false, "")
	env := r.sampleFile(`  restart: "unless-stopped"`, `  restart: "sometimes"`)
	stderr := r.code(r.run("deploy", "--platform", "docker", "--env", env), 2)
	mustHold(t, "stderr", stderr, "docker: the env file cannot be applied:", "docker.restart")
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls ran for a file that cannot be applied:\n%s", n, r.fake.Dump())
	}
}

func TestClientsRefuseASetupWithNoRunner(t *testing.T) {
	for _, p := range platforms() {
		for _, cmd := range []string{"deploy", "remove"} {
			t.Run(cmd+" "+p, func(t *testing.T) {
				r := newRig(t, nil, true, "yes\n")
				r.d.runner = nil
				stderr := r.code(r.run(cmd, "--platform", p, "--env", r.sampleFile()), 2)
				mustHold(t, "stderr", stderr, "Setup.Runner is nil")
			})
		}
	}
}

func TestRemoveDocker(t *testing.T) {
	r := newRig(t, nil, true, "yes\n")
	env := r.sampleFile()
	stderr := r.code(r.run("remove", "--platform", "docker", "--env", env), 0)
	r.ran([]string{"info"}, []string{"compose", "down"})
	down := r.call("compose", "down")
	if !strings.Contains(string(down.Stdin), "scratch") || !down.HasTokens("-p", "hello") {
		t.Errorf("compose down = %q with stdin %q, want the teardown file of the project", down.Argv, down.Stdin)
	}
	if len(down.Env) != 0 {
		t.Errorf("compose down carries %d environment entries; it needs none", len(down.Env))
	}
	mustHold(t, "stderr", stderr, "type yes to continue", "[ ok ] hello is removed")
	r.secretNever()
}

// removeQuestions is what each platform's remove asks: only podman and Kubernetes keep a
// secret, so only they name one.
var removeQuestions = map[string]string{
	platformDocker:     "remove docker hello? type yes",
	platformPodman:     "remove podman hello.service and the podman secret that holds its greeting? type yes",
	platformKubernetes: "remove deployment/hello in apps and the Secret that holds its greeting? type yes",
}

func TestRemoveAsks(t *testing.T) {
	for _, p := range platforms() {
		cases := []struct {
			name    string
			tty     bool
			answers string
			args    []string
			code    int
			ran     bool
			want    string
		}{
			{"yes", true, "yes\n", nil, 0, true, "is removed"},
			{"y is not enough", true, "y\n", nil, 0, false, "[skip] remove declined: nothing was changed"},
			{"no", true, "no\n", nil, 0, false, "remove declined"},
			{"no prompt", false, "", []string{"--no-prompt"}, 0, true, "is removed"},
			{"not a terminal", false, "", nil, 1, false, "pass --no-prompt instead"},
			{"no answer", true, "", nil, 1, false, "pass --no-prompt instead"},
		}
		for _, c := range cases {
			t.Run(p+" "+c.name, func(t *testing.T) {
				script := kubetest.Version(runnertest.Match(nil, answer("LoadState=not-found\n", "show"),
					answer("[]\n", "container", "inspect"), answer("minikube\n", "config", "current-context")))
				r := newRig(t, script, c.tty, c.answers)
				unit := r.unitPath("hello.container")
				if p == platformPodman {
					// os.Remove is no call to a client, so the unit file is watched itself.
					if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
						t.Fatal(err)
					}
					filetest.WriteFile(t, unit, "[Container]\n", 0o600)
				}
				args := append([]string{"remove", "--platform", p, "--env", r.sampleFile()}, c.args...)
				stderr := r.code(r.run(args...), c.code)
				mustHold(t, "stderr", stderr, c.want)
				if p == platformPodman {
					if _, err := os.Stat(unit); (err == nil) == c.ran {
						t.Errorf("unit file present = %v after a remove that ran = %v", err == nil, c.ran)
					}
				}
				if c.tty && c.answers != "" {
					mustHold(t, "stderr", stderr, removeQuestions[p])
				}
				if got := r.mutated(); got != c.ran {
					t.Errorf("a command that changes something ran = %v, want %v:\n%s", got, c.ran, r.fake.Dump())
				}
			})
		}
	}
}

func TestRemoveDockerFailures(t *testing.T) {
	cases := map[string]struct {
		rule runnertest.Rule
		want string
	}{
		"the engine does not answer": {fail("cannot connect", "info"), "cannot talk to the Docker engine"},
		"compose down fails":         {fail("network in use", "compose", "down"), "remove docker:"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Match(nil, c.rule), true, "yes\n")
			stderr := r.code(r.run("remove", "--platform", "docker", "--env", r.sampleFile()), 1)
			mustHold(t, "stderr", stderr, "[fail]", c.want)
		})
	}
}
