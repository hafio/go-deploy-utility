package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/filetest"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// testVersion is the version the tests stamp into every artifact: a valid label value.
const testVersion = "1.2.3"

// testHome is the home directory the tests resolve '~' to.
func testHome() (string, error) { return "/home/tester", nil }

// sample loads testdata/env.yaml, which is valid on all three platforms.
func sample(t testing.TB) *Env {
	t.Helper()
	e, err := loadEnv(filepath.Join("testdata", "env.yaml"), testHome)
	if err != nil {
		t.Fatalf("the sample env file does not load: %v", err)
	}
	return e
}

// sampleWith is the sample with mutate applied: how a test breaks one key.
func sampleWith(t testing.TB, mutate func(*Env)) *Env {
	t.Helper()
	e := sample(t)
	mutate(e)
	return e
}

// rig is one run of the tool over a fake runner and in-memory streams.
type rig struct {
	t      testing.TB
	d      deps
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
	dir    string
}

// newRig builds a rig. Every client call goes to fake, scripted by script; the rig answers
// as a terminal when tty is set, with answers as what the operator types. The quadlet
// directory is under the test's own temp directory.
func newRig(t testing.TB, script runnertest.Script, tty bool, answers string) *rig {
	t.Helper()
	dir := t.TempDir()
	r := &rig{t: t, fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, dir: dir}
	r.d = deps{
		ctx:        context.Background(),
		stdin:      strings.NewReader(answers),
		stdout:     r.stdout,
		stderr:     r.stderr,
		runner:     r.fake,
		getenv:     func(k string) string { return map[string]string{"XDG_CONFIG_HOME": filepath.Join(dir, "config")}[k] },
		home:       testHome,
		isTerminal: func() bool { return tty },
		version:    testVersion,
	}
	return r
}

// envFile writes body as env.yaml in the rig's directory and returns its path.
func (r *rig) envFile(body string) string {
	r.t.Helper()
	return filetest.Write(r.t, r.dir, "env.yaml", body)
}

// sampleFile writes the sample env file, with each old text of replace swapped for its
// new one, and returns its path.
func (r *rig) sampleFile(replace ...string) string {
	r.t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "env.yaml"))
	if err != nil {
		r.t.Fatalf("reading the sample env file: %v", err)
	}
	body := string(b)
	for i := 0; i+1 < len(replace); i += 2 {
		if !strings.Contains(body, replace[i]) {
			r.t.Fatalf("the sample env file has no %q to replace", replace[i])
		}
		body = strings.Replace(body, replace[i], replace[i+1], 1)
	}
	return r.envFile(body)
}

// run runs the tool with args.
func (r *rig) run(args ...string) int { return run(args, r.d) }

// unitPath is where the rig's rootless podman writes the unit.
func (r *rig) unitPath(name string) string {
	return filepath.Join(r.dir, "config", "containers", "systemd", name)
}

// answer is a scripted reply: a call that holds tokens, in this order, prints stdout and
// succeeds.
func answer(stdout string, tokens ...string) runnertest.Rule {
	return runnertest.Rule{Tokens: tokens, Reply: runnertest.Reply{Stdout: stdout}}
}

// fail is a scripted reply: a call that holds tokens prints text on stderr and exits 1.
func fail(text string, tokens ...string) runnertest.Rule {
	return runnertest.Rule{Tokens: tokens, Reply: runnertest.Reply{Stderr: text, Code: 1}}
}

// at returns the index of the first call that holds tokens in this order, or -1.
func (r *rig) at(tokens ...string) int {
	for i, c := range r.fake.Calls() {
		if c.HasTokens(tokens...) {
			return i
		}
	}
	return -1
}

// call returns the first call that holds tokens, and fails the test when there is none.
func (r *rig) call(tokens ...string) runnertest.Call {
	r.t.Helper()
	i := r.at(tokens...)
	if i < 0 {
		r.t.Fatalf("no call holds %q; the calls were:\n%s", tokens, r.fake.Dump())
	}
	return r.fake.Calls()[i]
}

// ran asserts that every list of tokens is a call, in the order given.
func (r *rig) ran(steps ...[]string) {
	r.t.Helper()
	last := -1
	for _, s := range steps {
		i := r.at(s...)
		if i < 0 {
			r.t.Fatalf("no call holds %q; the calls were:\n%s", s, r.fake.Dump())
		}
		if i < last {
			r.t.Errorf("%q ran before an earlier step; the calls were:\n%s", s, r.fake.Dump())
		}
		last = i
	}
}

// never asserts that no call holds tokens.
func (r *rig) never(tokens ...string) {
	r.t.Helper()
	if r.at(tokens...) >= 0 {
		r.t.Errorf("a call holds %q, which must not run; the calls were:\n%s", tokens, r.fake.Dump())
	}
}

// code asserts the exit code and returns stderr, so a test reads the rows.
func (r *rig) code(got, want int) string {
	r.t.Helper()
	if got != want {
		r.t.Errorf("exit %d, want %d\nstderr:\n%s\ncalls:\n%s", got, want, r.stderr, r.fake.Dump())
	}
	return r.stderr.String()
}

// mustHold fails the test when text lacks any of wants.
func mustHold(t testing.TB, what, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, text)
		}
	}
}

// secretNever fails the test when the greeting reached a stream or an argv: the greeting
// travels on stdin and in an environment, and nowhere else.
func (r *rig) secretNever() {
	r.t.Helper()
	const greeting = "hello from minitool"
	for name, text := range map[string]string{"stdout": r.stdout.String(), "stderr": r.stderr.String(),
		"the call record": r.fake.Dump()} {
		if strings.Contains(text, greeting) {
			r.t.Errorf("the greeting is in %s:\n%s", name, text)
		}
	}
	for _, c := range r.fake.Calls() {
		for _, a := range c.Argv {
			if strings.Contains(a, greeting) {
				r.t.Errorf("the greeting is on an argv: %q", c.Argv)
			}
		}
	}
}

// mutated reports whether a command that changes something ran: a compose down, a stop, a
// secret removal or a kubectl delete. The reads that come before a question are no change.
func (r *rig) mutated() bool {
	for _, c := range r.fake.Calls() {
		if c.HasToken("down") || c.HasToken("stop") || c.HasTokens("secret", "rm") || c.HasToken("delete") {
			return true
		}
	}
	return false
}
