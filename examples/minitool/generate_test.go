package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/filetest"
)

// failingWriter is a stdout that refuses every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("the pipe is closed") }

func TestGeneratePrintsTheArtifact(t *testing.T) {
	for _, p := range platforms() {
		t.Run(p, func(t *testing.T) {
			r := newRig(t, nil, false, "")
			env := r.sampleFile()
			if code := r.run("generate", "--platform", p, "--env", env); code != 0 {
				t.Fatalf("exit %d; stderr:\n%s", code, r.stderr)
			}
			want, err := sample(t).render(p, testVersion)
			if err != nil {
				t.Fatal(err)
			}
			if r.stdout.String() != string(want) {
				t.Errorf("stdout is not the artifact:\n%s", r.stdout)
			}
			for _, line := range []string{"[ ok ] " + p + " artifact rendered", "--- summary", "[ ok ] generate " + p + ": 1 ok, 0 warn, 0 skip, 0 fail"} {
				if !strings.Contains(r.stderr.String(), line) {
					t.Errorf("stderr lacks %q:\n%s", line, r.stderr)
				}
			}
			if len(r.fake.Calls()) != 0 {
				t.Errorf("generate ran a client:\n%s", r.fake.Dump())
			}
			// Compose and the unit hold no greeting at all; the manifest holds it only as the
			// base64 of a Secret. Plain text is on no platform's stdout.
			r.secretNever()
			if got := strings.Contains(r.stdout.String(), "aGVsbG8gZnJvbSBtaW5pdG9vbA=="); got != (p == platformKubernetes) {
				t.Errorf("stdout holds the greeting as base64 = %v, want %v", got, p == platformKubernetes)
			}
		})
	}
}

func TestGenerateWritesAFile(t *testing.T) {
	for _, p := range platforms() {
		t.Run(p, func(t *testing.T) {
			r := newRig(t, nil, false, "")
			out := filepath.Join(r.dir, "artifact")
			code := r.run("generate", "--platform", p, "--env", r.sampleFile(), "--output", out)
			if code != 0 {
				t.Fatalf("exit %d; stderr:\n%s", code, r.stderr)
			}
			got, err := os.ReadFile(out)
			want, _ := sample(t).render(p, testVersion)
			if err != nil || string(got) != string(want) {
				t.Errorf("file = %q, %v", got, err)
			}
			// The manifest carries the greeting in a Secret, so its file is the owner's alone;
			// compose and the unit hold no greeting and take the umask mode.
			mode := filetest.UmaskMode(t)
			if p == platformKubernetes {
				mode = 0o600
			}
			filetest.AssertMode(t, out, mode)
			if r.stdout.Len() != 0 || !strings.Contains(r.stderr.String(), "written to "+out) {
				t.Errorf("stdout %q, stderr %q: want the artifact in the file only, and a row that says so", r.stdout, r.stderr)
			}
		})
	}
}

func TestGenerateAsksBeforeOverwriting(t *testing.T) {
	cases := []struct {
		name    string
		tty     bool
		answer  string
		args    []string
		code    int
		written bool
		stderr  string
	}{
		{"yes", true, "y\n", nil, 0, true, "written to"},
		{"no", true, "n\n", nil, 0, false, "[skip]"},
		{"no prompt", false, "", []string{"--no-prompt"}, 0, true, "written to"},
		{"not a terminal", false, "", nil, 1, false, "--no-prompt"},
		{"no answer", true, "", nil, 1, false, "--no-prompt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, nil, c.tty, c.answer)
			out := filetest.Write(t, r.dir, "out.yml", "old\n")
			args := append([]string{"generate", "--platform", "docker", "--env", r.sampleFile(), "--output", out}, c.args...)
			if code := r.run(args...); code != c.code {
				t.Errorf("exit %d, want %d; stderr:\n%s", code, c.code, r.stderr)
			}
			got, _ := os.ReadFile(out)
			if replaced := string(got) != "old\n"; replaced != c.written {
				t.Errorf("file replaced = %v, want %v", replaced, c.written)
			}
			if !strings.Contains(r.stderr.String(), c.stderr) {
				t.Errorf("stderr lacks %q:\n%s", c.stderr, r.stderr)
			}
		})
	}
}

func TestGenerateFailures(t *testing.T) {
	r := newRig(t, nil, false, "")
	env := r.sampleFile()
	cases := map[string]struct {
		args []string
		code int
		want string
	}{
		"output is a directory":      {[]string{"--output", r.dir}, 1, "is a directory"},
		"output directory is absent": {[]string{"--output", filepath.Join(r.dir, "no", "such", "out.yml")}, 1, "writing the docker artifact"},
		"output path is unsafe":      {[]string{"--output", "out;rm.yml"}, 2, "--output"},
		"env path is unsafe":         {[]string{"--env", "a b.yaml"}, 2, "--env"},
		"env path is empty":          {[]string{"--env", ""}, 2, "--env is empty"},
		"env file is absent":         {[]string{"--env", filepath.Join(r.dir, "absent.yaml")}, 2, "--env"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"generate", "--platform", "docker", "--env", env}, c.args...)
			rr := newRig(t, nil, false, "")
			if code := rr.run(args...); code != c.code {
				t.Errorf("exit %d, want %d; stderr:\n%s", code, c.code, rr.stderr)
			}
			if !strings.Contains(rr.stderr.String(), c.want) {
				t.Errorf("stderr lacks %q:\n%s", c.want, rr.stderr)
			}
			if rr.stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing for a command that failed", rr.stdout)
			}
		})
	}
}

func TestGenerateRefusesABrokenFileBeforeWriting(t *testing.T) {
	r := newRig(t, nil, false, "")
	env := r.sampleFile(`greeting: "hello from minitool"`, `greeting: ""`)
	out := filepath.Join(r.dir, "never.yml")
	if code := r.run("generate", "--platform", "podman", "--env", env, "--output", out); code != 2 {
		t.Errorf("exit %d, want 2; stderr:\n%s", code, r.stderr)
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the output file exists after a refusal: %v", err)
	}
	if !strings.Contains(r.stderr.String(), "greeting: is empty") {
		t.Errorf("stderr does not name the key:\n%s", r.stderr)
	}
}

func TestGenerateExpandsTilde(t *testing.T) {
	r := newRig(t, nil, false, "")
	if code := r.run("generate", "--platform", "docker", "--env", "~/absent/env.yaml"); code != 2 ||
		!strings.Contains(r.stderr.String(), "/home/tester/absent/env.yaml") {
		t.Errorf("exit %d; the path was not expanded:\n%s", code, r.stderr)
	}
	r.d.home = func() (string, error) { return "", errors.New("no home") }
	if code := r.run("generate", "--platform", "docker", "--env", "~/env.yaml"); code != 2 {
		t.Errorf("exit %d, want 2 when the home directory cannot be resolved", code)
	}
}

func TestGenerateStdoutFailure(t *testing.T) {
	r := newRig(t, nil, false, "")
	r.d.stdout = failingWriter{}
	if code := r.run("generate", "--platform", "docker", "--env", r.sampleFile()); code != 1 ||
		!strings.Contains(r.stderr.String(), "the pipe is closed") {
		t.Errorf("exit %d; stderr:\n%s", code, r.stderr)
	}
}
