package main

import (
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/exitcode/exitcodetest"
	"github.com/hafio/go-deploy-utility/notice/noticetest"
)

func TestExitCodes(t *testing.T) {
	r := newRig(t, nil, false, "")
	absent := r.dir + "/absent.yaml"
	exitcodetest.Assert(t, func(args []string) int {
		return newRig(t, nil, false, "").run(args...)
	}, exitcodetest.Cases{
		exitcodetest.NoCommand:          {{}},
		exitcodetest.UnknownCommand:     {{"depoy"}},
		exitcodetest.UnknownFlag:        {{"generate", "--platform", "docker", "--zz"}, {"deploy", "--platform", "docker", "--no-prompt"}},
		exitcodetest.UnknownValue:       {{"generate", "--platform", "bogus"}, {"generate"}},
		exitcodetest.WrongArgCount:      {{"version", "extra"}, {"generate", "--platform", "docker", "extra"}},
		exitcodetest.HelpUnknownCommand: {{"help", "bogus"}, {"help", "generate", "deploy"}},
		exitcodetest.Help:               {{"-h"}, {"--help"}, {"help"}, {"help", "deploy"}, {"generate", "-h"}},
		exitcodetest.EnvFileMissing:     {{"generate", "--platform", "docker", "--env", absent}},
	})
}

func TestVersionPrintsTheVersionBlock(t *testing.T) {
	r := newRig(t, nil, false, "")
	if code := r.run("version"); code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", code, r.stderr)
	}
	out := strings.TrimRight(r.stdout.String(), "\n")
	lines := strings.Split(out, "\n")
	noticetest.AssertASCII(t, "version", lines)
	if !strings.Contains(out, "minitool "+testVersion) || !strings.Contains(out, "Supported by Solace Professional Services only") {
		t.Errorf("version output lacks the version or the support line:\n%s", out)
	}
	if r.stderr.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", r.stderr)
	}
}

func TestHelpGoesToStdout(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"help"}, {"help", "remove"}, {"deploy", "-h"}} {
		r := newRig(t, nil, false, "")
		if code := r.run(args...); code != 0 || r.stdout.String() != usage || r.stderr.Len() != 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, r.stdout, r.stderr)
		}
	}
	noticetest.AssertASCII(t, "usage", strings.Split(usage, "\n"))
}

func TestUsageErrorsPointAtHelp(t *testing.T) {
	cases := map[string][]string{
		"no command":      {},
		"unknown command": {"depoy"},
		"unknown help":    {"help", "bogus"},
		"too much help":   {"help", "a", "b"},
		"version extra":   {"version", "now"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, nil, false, "")
			stderr := r.code(r.run(args...), 2)
			mustHold(t, "stderr", stderr, "[fail] ", "[info] run minitool help for the usage")
			if r.stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing for a usage error", r.stdout)
			}
		})
	}
}

func TestParseFlags(t *testing.T) {
	o, err := parseFlags("generate", []string{"--platform", "podman", "--env", "x.yaml", "--output", "o", "--no-prompt"})
	if err != nil || o != (options{platform: "podman", env: "x.yaml", output: "o", noPrompt: true}) {
		t.Errorf("generate: %+v, %v", o, err)
	}
	if o, err = parseFlags("deploy", []string{"--platform", "docker"}); err != nil || o.env != defaultEnvFile {
		t.Errorf("deploy: env = %q, %v; want the default env file", o.env, err)
	}
	if _, err = parseFlags("remove", []string{"-h"}); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: %v, want flag.ErrHelp", err)
	}
	for name, c := range map[string]struct {
		cmd  string
		args []string
	}{
		"unknown flag":        {"remove", []string{"--platform", "docker", "--zz"}},
		"output off generate": {"remove", []string{"--platform", "docker", "--output", "x"}},
		"no-prompt on deploy": {"deploy", []string{"--platform", "docker", "--no-prompt"}},
		"stray argument":      {"deploy", []string{"--platform", "docker", "x"}},
		"no platform":         {"deploy", nil},
		"bad platform":        {"deploy", []string{"--platform", "nomad"}},
	} {
		if _, err := parseFlags(c.cmd, c.args); !exitcode.IsUsage(err) {
			t.Errorf("%s: err = %v, want a usage error", name, err)
		}
	}
}

func TestResolvePath(t *testing.T) {
	got, err := resolvePath("--env", "~/e.yaml", testHome)
	if err != nil || got != "/home/tester/e.yaml" {
		t.Errorf("tilde: %q, %v", got, err)
	}
	for name, p := range map[string]string{"empty": "", "metacharacter": "a;b", "space": "a b", "control": "a\x01b"} {
		_, err := resolvePath("--env", p, testHome)
		if !exitcode.IsUsage(err) || !strings.Contains(err.Error(), "--env") {
			t.Errorf("%s: err = %v, want a usage error naming --env", name, err)
		}
		if p != "" && strings.Contains(err.Error(), p) {
			t.Errorf("%s: the error shows the path: %v", name, err)
		}
	}
}

func TestEndCountsAFailedRowEvenWithoutAnError(t *testing.T) {
	r := newRig(t, nil, false, "")
	a := newApp(r.d)
	a.prog.Fail("a row that failed")
	if code := a.end("probe", nil); code != 1 {
		t.Errorf("exit %d, want 1: a failed row fails the command", code)
	}
	if code := newApp(r.d).end("probe", nil); code != 0 {
		t.Errorf("exit %d, want 0 for a command that did work", code)
	}
}

func TestRealDeps(t *testing.T) {
	d := realDeps(t.Context())
	if d.runner == nil || d.getenv == nil || d.home == nil || d.stdout == nil || d.stderr == nil || d.stdin == nil {
		t.Errorf("realDeps = %+v, want the process's streams, environment and a runner", d)
	}
	if d.version != version || version != "devel" {
		t.Errorf("version = %q and %q, want the unstamped %q", d.version, version, "devel")
	}
}
