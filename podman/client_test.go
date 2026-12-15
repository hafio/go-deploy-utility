package podman_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/podman"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

const secretName = "mq-conn-1-password"

// v47 and v46 are the replies of `podman version`: a podman that has `secret create
// --replace` and one that has not.
var (
	v47 = runnertest.Reply{Stdout: "5.8.2\n"}
	v46 = runnertest.Reply{Stdout: "4.6.2\n"}
)

// sessionEnv is the environment a rootless Client carries.
func sessionEnv() []string {
	return []string{"XDG_RUNTIME_DIR=/run/user/1000", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus"}
}

// fullID is an identity with all five labels, and minID one with the three that are
// required.
func fullID() workload.Identity {
	return workload.Identity{Tool: "solmq-conn-util", Instance: "primary", Solution: "messaging",
		DevelopedBy: "professional-services", Version: "1.2.3"}
}

func minID() workload.Identity { return workload.Identity{Tool: "solace-util", Instance: "edge"} }

// badNames are names workload.CheckSecretName refuses, one per rule, each carrying the
// marker so a test can see it echoed.
func badNames() map[string]string {
	return map[string]string{
		"empty":        "",
		"leading dash": "-hunter2",
		"space":        "hunter2 x",
		"slash":        "hunter2/x",
		"control":      "hunter2\x07",
		"over 253":     strings.Repeat("a", 254),
	}
}

// rig is a Client over a fake with two buffers as its writers.
type rig struct {
	client *podman.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Client carrying the session environment over a fake that answers from
// script (nil answers every call with exit 0 and no output).
func newRig(t *testing.T, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := podman.New(r.fake.Setup(r.stdout, r.stderr), podman.Config{Env: sessionEnv()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.client = c
	return r
}

// asError is err as the *runner.Error every failure of the Client is.
func asError(t *testing.T, err error) *runner.Error {
	t.Helper()
	var e *runner.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a *runner.Error", err)
	}
	return e
}

// podmanArgv is the argv of a podman call.
func podmanArgv(tail ...string) []string { return append([]string{"podman"}, tail...) }

// versionArgv is the argv of the version read.
func versionArgv() []string { return podmanArgv("version", "--format", "{{.Client.Version}}") }

// assertArgvs fails t unless the fake saw exactly the commands want, in order, and res
// describes the last of them.
func assertArgvs(t *testing.T, r rig, res runner.Result, want ...[]string) {
	t.Helper()
	calls := r.fake.Calls()
	if len(calls) != len(want) {
		t.Fatalf("%d commands ran, want %d: %v", len(calls), len(want), calls)
	}
	for i, c := range calls {
		if !slices.Equal(c.Argv, want[i]) {
			t.Errorf("command %d argv = %q, want %q", i, c.Argv, want[i])
		}
	}
	runnertest.AssertResult(t, res, want[len(want)-1])
}

// assertRefused fails t unless err is a refusal: kind ErrNotStarted, code -1, no command
// ran, and res says so.
func assertRefused(t *testing.T, r rig, res runner.Result, err error) {
	t.Helper()
	if !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("err = %v, want kind ErrNotStarted", err)
	} else if e := asError(t, err); e.Code != -1 {
		t.Errorf("Error.Code = %d, want -1", e.Code)
	}
	if res.ExitCode != -1 || res.Stdin != -1 || res.Argv != nil {
		t.Errorf("Result = %+v, want the not-run one", res)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// exerciseAll calls every method once, so a test can look at every command the Client runs.
func exerciseAll(c *podman.Client) {
	ctx := context.Background()
	_, _ = c.CreateSecret(ctx, secretName, []byte("v"), fullID())
	_, _ = c.RemoveSecrets(ctx, secretName)
	_, _, _ = c.SecretMatches(ctx, secretName, []byte("v"))
	_, _, _ = c.SecretLabels(ctx)
	_, _, _ = c.SecretIDs(ctx, secretName)
	_, _, _ = c.IDMap(ctx)
	_, _ = c.Unshare(ctx, "test", "-w", "/srv/data")
	_, _ = c.Run(ctx, []string{"ps"}, podman.RunOptions{})
	_, _, _ = c.Output(ctx, []string{"ps"}, podman.RunOptions{})
}

// TestNewChecksEnv: an entry that is not KEY=VALUE is refused with the plain error, and
// the entry is not shown.
func TestNewChecksEnv(t *testing.T) {
	fake := &runnertest.Fake{}
	c, err := podman.New(fake.Setup(nil, nil), podman.Config{Env: []string{"hunter2"}})
	if err == nil || c != nil {
		t.Fatalf("New = %v, %v; want a refusal and no Client", c, err)
	}
	if !strings.Contains(err.Error(), "is not KEY=VALUE") {
		t.Errorf("err = %q, want it to say the entry is not KEY=VALUE", err)
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("err = %q, which shows the env entry", err)
	}
	var re *runner.Error
	if errors.As(err, &re) {
		t.Errorf("New returned a %T; the plain check's error must stay unmarked", re)
	}
}

// TestNewNilRunner: a Setup with no Runner is refused, and nothing is built.
func TestNewNilRunner(t *testing.T) {
	c, err := podman.New(runner.Setup{}, podman.Config{})
	if err == nil || c != nil || !strings.Contains(err.Error(), "Setup.Runner is nil") {
		t.Errorf("New = %v, %v; want a refusal naming Setup.Runner", c, err)
	}
}

// TestEnvOnEveryCommand: the Config's environment reaches every command, and the Result
// names its keys and no value.
func TestEnvOnEveryCommand(t *testing.T) {
	r := newRig(t, runnertest.Seq(v47))
	exerciseAll(r.client)
	calls := r.fake.Calls()
	if len(calls) < 9 {
		t.Fatalf("%d commands ran, want at least one per method", len(calls))
	}
	for _, c := range calls {
		if !slices.Equal(c.Env, sessionEnv()) {
			t.Errorf("%v ran with env %q, want %q", c, c.Env, sessionEnv())
		}
	}
	res, _ := newRig(t, nil).client.RemoveSecrets(context.Background(), secretName)
	if want := []string{"XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"}; !slices.Equal(res.EnvKeys, want) {
		t.Errorf("Result.EnvKeys = %q, want %q", res.EnvKeys, want)
	}
}

// TestRunOutputProgram: the arguments follow podman, stdin is fed, Output returns stdout
// without writing it, and none or a control character is refused with no command run.
func TestRunOutputProgram(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "ok\n"}))
	res, err := r.client.Run(ctx, []string{"ps", "--all"}, podman.RunOptions{Stdin: []byte("in")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	assertArgvs(t, r, res, podmanArgv("ps", "--all"))
	if got := r.fake.Calls()[0].Stdin; string(got) != "in" {
		t.Errorf("stdin = %q, want it fed", got)
	}
	if r.stdout.String() != "ok\n" {
		t.Errorf("Run wrote %q to stdout, want the command's output", r.stdout)
	}

	r = newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "ok\n"}))
	out, res, err := r.client.Output(ctx, []string{"info"}, podman.RunOptions{})
	if err != nil || string(out) != "ok\n" {
		t.Fatalf("Output = %q, %v; want the stdout", out, err)
	}
	assertArgvs(t, r, res, podmanArgv("info"))
	if r.stdout.Len() != 0 {
		t.Errorf("Output wrote %q to the stdout writer, want nothing", r.stdout)
	}

	for name, args := range map[string][]string{"none": nil, "control character": {"ps", "a\x1bb"}} {
		r = newRig(t, nil)
		res, err = r.client.Run(ctx, args, podman.RunOptions{})
		assertRefused(t, r, res, err)
		if e := asError(t, err); e.Op != "podman (Run)" {
			t.Errorf("%s: Op = %q, want podman (Run)", name, e.Op)
		}
		_, res, err = r.client.Output(ctx, args, podman.RunOptions{})
		assertRefused(t, r, res, err)
		if e := asError(t, err); e.Op != "podman (Output)" || strings.Contains(err.Error(), "\x1b") {
			t.Errorf("%s: err = %q, want op podman (Output) and no argument shown", name, err)
		}
	}
}

// TestWithMovesWritersAndLeavesTheOriginal: With sends stderr and stdout of an Act and a
// read to the new writers and leaves the original Client's alone.
func TestWithMovesWritersAndLeavesTheOriginal(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, func(int, runnertest.Call) runnertest.Reply {
		return runnertest.Reply{Stdout: "|\n", Stderr: "warn\n"}
	})
	var out, errBuf bytes.Buffer
	c := r.client.With(&out, &errBuf)
	if _, err := c.RemoveSecrets(ctx, secretName); err != nil {
		t.Fatalf("RemoveSecrets: %v", err)
	}
	if _, _, err := c.IDMap(ctx); err != nil {
		t.Fatalf("IDMap: %v", err)
	}
	if errBuf.String() != "warn\nwarn\n" || out.String() != "|\n" {
		t.Errorf("new writers hold %q and %q, want two warnings and the Act's output", errBuf.String(), out.String())
	}
	if r.stdout.Len() != 0 || r.stderr.Len() != 0 {
		t.Errorf("the original writers hold %q and %q, want nothing", r.stdout, r.stderr)
	}
}

// TestNeverEscalates: every command runs podman directly, and no argv token is one of the
// escalation wrappers execguard refuses ("unshare" is podman's own subcommand, and
// follows podman).
func TestNeverEscalates(t *testing.T) {
	escalators := []string{"sudo", "sudoedit", "doas", "su", "pkexec", "run0", "runuser", "sg",
		"systemd-run", "machinectl", "setpriv", "capsh", "nsenter", "chroot",
		"gosu", "su-exec", "setuidgid", "s6-setuidgid", "chpst", "runas", "gsudo"}
	r := newRig(t, runnertest.Seq(v47))
	exerciseAll(r.client)
	for _, c := range r.fake.Calls() {
		if c.Argv[0] != "podman" {
			t.Errorf("%v runs %q, want podman", c, c.Argv[0])
		}
		for i, tok := range c.Argv {
			if slices.Contains(escalators, strings.ToLower(tok)) || tok == "unshare" && i != 1 {
				t.Errorf("%v has the escalation wrapper %q", c, tok)
			}
		}
	}
}

// TestErrorsNameOpAndNoValue: a failure and a refusal name the method's op, and no error
// text, stderr or Result shows an env value or the stdin bytes.
func TestErrorsNameOpAndNoValue(t *testing.T) {
	const secret = "hunter2"
	ctx := context.Background()
	calls := []struct {
		op   string
		call func(*podman.Client) (runner.Result, error)
	}{
		{"podman secret create", func(c *podman.Client) (runner.Result, error) {
			return c.CreateSecret(ctx, secretName, []byte(secret), fullID())
		}},
		{"podman secret rm", func(c *podman.Client) (runner.Result, error) { return c.RemoveSecrets(ctx, secretName) }},
		{"podman secret ls", func(c *podman.Client) (runner.Result, error) {
			_, res, err := c.SecretLabels(ctx)
			return res, err
		}},
		{"podman secret inspect", func(c *podman.Client) (runner.Result, error) {
			_, res, err := c.SecretIDs(ctx, secretName)
			return res, err
		}},
		{"podman info", func(c *podman.Client) (runner.Result, error) {
			_, res, err := c.IDMap(ctx)
			return res, err
		}},
		{"podman unshare", func(c *podman.Client) (runner.Result, error) { return c.Unshare(ctx, "test", "-w", "/srv") }},
		{"podman (Run)", func(c *podman.Client) (runner.Result, error) {
			return c.Run(ctx, []string{"ps"}, podman.RunOptions{Stdin: []byte(secret)})
		}},
		{"podman (Output)", func(c *podman.Client) (runner.Result, error) {
			_, res, err := c.Output(ctx, []string{"ps"}, podman.RunOptions{Stdin: []byte(secret)})
			return res, err
		}},
	}
	for _, tt := range calls {
		t.Run(tt.op, func(t *testing.T) {
			fake := &runnertest.Fake{Script: func(_ int, c runnertest.Call) runnertest.Reply {
				if c.Argv[1] == "version" {
					return v47
				}
				return runnertest.Reply{Stderr: "denied\n", Code: 1}
			}}
			c, err := podman.New(fake.Setup(nil, nil), podman.Config{Env: []string{"TOKEN=" + secret}})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			res, err := tt.call(c)
			e := asError(t, err)
			if e.Op != tt.op || e.Code != 1 || e.Stderr != "denied\n" {
				t.Errorf("Error = %+v, want op %q, code 1 and the stderr kept", e, tt.op)
			}
			for _, s := range []string{err.Error(), e.Stderr, res.String()} {
				if strings.Contains(s, secret) {
					t.Errorf("%q shows a secret value", s)
				}
			}
		})
	}

	r := newRig(t, nil)
	for _, bad := range []func() error{
		func() error { _, err := r.client.CreateSecret(ctx, "-hunter2", nil, fullID()); return err },
		func() error { _, err := r.client.RemoveSecrets(ctx, "-hunter2"); return err },
		func() error { _, _, err := r.client.SecretMatches(ctx, "-hunter2", nil); return err },
		func() error { _, _, err := r.client.SecretIDs(ctx, "-hunter2"); return err },
		func() error { _, err := r.client.Unshare(ctx); return err },
	} {
		if e := asError(t, bad()); e.Op == "" || strings.Contains(e.Error(), "hunter2") {
			t.Errorf("refusal %+v must name its op and not show the value", e)
		}
	}
}

// TestCLIRunsTheProgram: Config.CLI is Argv[0] of every command, a Windows path with a
// space included, and Notice is empty only for an empty CLI or `podman`.
func TestCLIRunsTheProgram(t *testing.T) {
	const win = `C:\Program Files\RedHat\Podman\podman.exe`
	for _, cli := range []string{win, "/opt/bin/podman", "podman-remote"} {
		fake := &runnertest.Fake{}
		c, err := podman.New(fake.Setup(nil, nil), podman.Config{CLI: cli})
		if err != nil {
			t.Fatalf("New(%q): %v", cli, err)
		}
		res, err := c.Run(context.Background(), []string{"ps"}, podman.RunOptions{})
		if err != nil || !slices.Equal(res.Argv, []string{cli, "ps"}) {
			t.Errorf("Run = %q, %v; want %q first", res.Argv, err, cli)
		}
		if got, want := (podman.Config{CLI: cli}).Notice(), "running "+cli+" in place of podman"; got != want {
			t.Errorf("Notice = %q, want %q", got, want)
		}
	}
	for _, cli := range []string{"", "podman"} {
		if got := (podman.Config{CLI: cli}).Notice(); got != "" {
			t.Errorf("Notice(%q) = %q, want none", cli, got)
		}
	}
}

// TestCLIRefusals: a leading dash, a relative path, two words and an escalation wrapper are
// refused by New and Config.Check, with no command run and the value never shown.
func TestCLIRefusals(t *testing.T) {
	for _, cli := range []string{"-hunter2", "bin/hunter2", "hunter2 x", "sudo", "/usr/bin/doas"} {
		name := "cli"
		fake := &runnertest.Fake{}
		c, err := podman.New(fake.Setup(nil, nil), podman.Config{CLI: cli})
		if err == nil || c != nil || !strings.Contains(err.Error(), "Config.CLI") || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: New = %v, %v; want a refusal naming Config.CLI and not the value", name, c, err)
		}
		if err := (podman.Config{CLI: cli}).Check(); err == nil {
			t.Errorf("%s: Check = nil, want a refusal", name)
		}
		if calls := fake.Calls(); len(calls) != 0 {
			t.Errorf("%s: %d commands ran, want none", name, len(calls))
		}
	}
}
