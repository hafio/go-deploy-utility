package systemd_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/rootless"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
	"github.com/hafio/go-deploy-utility/systemd"
)

const unit = "solmq-connector.service"

// sessionEnv is the environment a rootless Client carries, as rootless.Session derives it.
func sessionEnv() []string {
	return rootless.Session{RuntimeDir: "/run/user/1000", RuntimeDirDerived: true,
		Bus: "unix:path=/run/user/1000/bus", BusDerived: true}.Env()
}

// badUnits are names ValidUnit refuses, one per rule.
func badUnits() map[string]string {
	return map[string]string{
		"leading dash":  "-x.service",
		"control":       "a\x07b.service",
		"whitespace":    "a b.service",
		"empty":         "",
		"over 255 byte": strings.Repeat("a", 256),
	}
}

// rig is a Client over a fake with two buffers as its writers.
type rig struct {
	client *systemd.Client
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Client for the user or system manager, carrying the session
// environment, over a fake that answers from script (nil answers every call with exit 0
// and no output).
func newRig(t *testing.T, user bool, script func(int, runnertest.Call) runnertest.Reply) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := systemd.New(r.fake.Setup(r.stdout, r.stderr), systemd.Config{User: user, Env: sessionEnv()})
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

// systemctlArgv is the argv of a systemctl call on the user or the system manager.
func systemctlArgv(user bool, tail ...string) []string {
	argv := []string{"systemctl"}
	if user {
		argv = append(argv, "--user")
	}
	return append(argv, tail...)
}

// assertCall fails t unless exactly one command ran, with argv want, and res describes it.
func assertCall(t *testing.T, r rig, res runner.Result, want []string) {
	t.Helper()
	calls := r.fake.Calls()
	if len(calls) != 1 {
		t.Fatalf("%d commands ran, want 1", len(calls))
	}
	if !slices.Equal(calls[0].Argv, want) {
		t.Errorf("argv = %q, want %q", calls[0].Argv, want)
	}
	runnertest.AssertResult(t, res, want)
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
	if res.ExitCode != -1 {
		t.Errorf("Result.ExitCode = %d, want -1", res.ExitCode)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none: %v", len(calls), calls)
	}
}

// exerciseAll calls every method once, so a test can look at every command the Client runs.
func exerciseAll(c *systemd.Client) {
	ctx := context.Background()
	_, _ = c.DaemonReload(ctx)
	_, _ = c.Start(ctx, unit)
	_, _ = c.Stop(ctx, unit)
	_, _ = c.Restart(ctx, unit)
	_, _, _ = c.State(ctx, unit)
	_, _, _ = c.LoadState(ctx, unit)
	_, _, _ = c.NRestarts(ctx, unit)
	_, _, _ = c.Show(ctx, unit, systemd.ShowOptions{}, "Id")
	_, _, _ = c.Show(ctx, "", systemd.ShowOptions{System: true}, "Version")
	_, _, _ = c.Linger(ctx, 1000)
	_, _ = c.EnableLinger(ctx)
	_, _ = c.Run(ctx, []string{"cat", unit}, systemd.RunOptions{})
	_, _, _ = c.Output(ctx, []string{"cat", unit}, systemd.RunOptions{})
}

// TestNewChecksEnv: an entry that is not KEY=VALUE is refused with the plain error, and
// the entry is not shown.
func TestNewChecksEnv(t *testing.T) {
	fake := &runnertest.Fake{}
	c, err := systemd.New(fake.Setup(nil, nil), systemd.Config{User: true, Env: []string{"hunter2"}})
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
	c, err := systemd.New(runner.Setup{}, systemd.Config{})
	if err == nil || c != nil || !strings.Contains(err.Error(), "Setup.Runner is nil") {
		t.Errorf("New = %v, %v; want a refusal naming Setup.Runner", c, err)
	}
}

// TestDaemonReloadUserAndSystem: --user follows systemctl for the user manager, and the
// system manager gets none.
func TestDaemonReloadUserAndSystem(t *testing.T) {
	for _, user := range []bool{true, false} {
		r := newRig(t, user, nil)
		res, err := r.client.DaemonReload(context.Background())
		if err != nil {
			t.Fatalf("DaemonReload(user %v): %v", user, err)
		}
		assertCall(t, r, res, systemctlArgv(user, "daemon-reload"))
	}
}

// TestStartStopRestartArgv: the verb, then the unit last, behind --user for the user manager.
func TestStartStopRestartArgv(t *testing.T) {
	verbs := map[string]func(*systemd.Client, context.Context, string) (runner.Result, error){
		"start":   (*systemd.Client).Start,
		"stop":    (*systemd.Client).Stop,
		"restart": (*systemd.Client).Restart,
	}
	for verb, call := range verbs {
		for _, user := range []bool{true, false} {
			r := newRig(t, user, nil)
			res, err := call(r.client, context.Background(), unit)
			if err != nil {
				t.Fatalf("%s(user %v): %v", verb, user, err)
			}
			assertCall(t, r, res, systemctlArgv(user, verb, unit))
		}
	}
}

// TestStartRefusesBadUnit: a leading dash, a control character, whitespace, an empty or
// an over-long name is ErrNotStarted for each verb, and no command runs.
func TestStartRefusesBadUnit(t *testing.T) {
	verbs := map[string]func(*systemd.Client, context.Context, string) (runner.Result, error){
		"Start":   (*systemd.Client).Start,
		"Stop":    (*systemd.Client).Stop,
		"Restart": (*systemd.Client).Restart,
	}
	for verb, call := range verbs {
		for name, bad := range badUnits() {
			t.Run(verb+" "+name, func(t *testing.T) {
				r := newRig(t, true, nil)
				res, err := call(r.client, context.Background(), bad)
				assertRefused(t, r, res, err)
			})
		}
	}
}

// TestRunOutput: the arguments follow the program and --user, stdin is fed, Output returns
// stdout, and no arguments or a control character is refused with no command run.
func TestRunOutput(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: "ok\n"}))
	res, err := r.client.Run(ctx, []string{"cat", unit}, systemd.RunOptions{Stdin: []byte("in")})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	assertCall(t, r, res, systemctlArgv(true, "cat", unit))
	if got := r.fake.Calls()[0].Stdin; string(got) != "in" {
		t.Errorf("stdin = %q, want it fed", got)
	}
	if r.stdout.String() != "ok\n" {
		t.Errorf("Run wrote %q to stdout, want the command's output", r.stdout)
	}

	r = newRig(t, false, runnertest.Seq(runnertest.Reply{Stdout: "ok\n"}))
	out, res, err := r.client.Output(ctx, []string{"list-units"}, systemd.RunOptions{})
	if err != nil || string(out) != "ok\n" {
		t.Fatalf("Output = %q, %v; want the stdout", out, err)
	}
	assertCall(t, r, res, systemctlArgv(false, "list-units"))
	if r.stdout.Len() != 0 {
		t.Errorf("Output wrote %q to the stdout writer, want nothing", r.stdout)
	}

	for name, args := range map[string][]string{"none": nil, "control character": {"cat", "a\x1bb"}} {
		r = newRig(t, true, nil)
		res, err = r.client.Run(ctx, args, systemd.RunOptions{})
		assertRefused(t, r, res, err)
		_, res, err = r.client.Output(ctx, args, systemd.RunOptions{})
		assertRefused(t, r, res, err)
		if strings.Contains(err.Error(), "\x1b") {
			t.Errorf("%s: err = %q, which shows the argument", name, err)
		}
	}
}

// TestSessionEnvOnEveryCommand: the Config's environment reaches every command, in both
// managers and loginctl, and the Result names its keys.
func TestSessionEnvOnEveryCommand(t *testing.T) {
	for _, user := range []bool{true, false} {
		r := newRig(t, user, nil)
		exerciseAll(r.client)
		calls := r.fake.Calls()
		if len(calls) != 13 {
			t.Fatalf("%d commands ran, want 13", len(calls))
		}
		for _, c := range calls {
			if !slices.Equal(c.Env, sessionEnv()) {
				t.Errorf("%v ran with env %q, want %q", c, c.Env, sessionEnv())
			}
		}
	}
	r := newRig(t, true, nil)
	res, _ := r.client.DaemonReload(context.Background())
	if want := []string{"XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"}; !slices.Equal(res.EnvKeys, want) {
		t.Errorf("Result.EnvKeys = %q, want %q", res.EnvKeys, want)
	}
}

// TestNeverEscalates: every command runs systemctl or loginctl directly, and no argv
// token is one of the escalation wrappers execguard refuses.
func TestNeverEscalates(t *testing.T) {
	escalators := []string{"sudo", "sudoedit", "doas", "su", "pkexec", "run0", "runuser", "sg",
		"systemd-run", "machinectl", "setpriv", "capsh", "unshare", "nsenter", "chroot",
		"gosu", "su-exec", "setuidgid", "s6-setuidgid", "chpst", "runas", "gsudo"}
	for _, user := range []bool{true, false} {
		r := newRig(t, user, nil)
		exerciseAll(r.client)
		for _, c := range r.fake.Calls() {
			if p := c.Argv[0]; p != "systemctl" && p != "loginctl" {
				t.Errorf("%v runs %q, want systemctl or loginctl", c, p)
			}
			for _, tok := range c.Argv {
				if slices.Contains(escalators, strings.ToLower(tok)) {
					t.Errorf("%v has the escalation wrapper %q", c, tok)
				}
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
		call func(*systemd.Client) (runner.Result, error)
	}{
		{"systemctl daemon-reload", func(c *systemd.Client) (runner.Result, error) { return c.DaemonReload(ctx) }},
		{"systemctl start", func(c *systemd.Client) (runner.Result, error) { return c.Start(ctx, unit) }},
		{"systemctl stop", func(c *systemd.Client) (runner.Result, error) { return c.Stop(ctx, unit) }},
		{"systemctl restart", func(c *systemd.Client) (runner.Result, error) { return c.Restart(ctx, unit) }},
		{"systemctl is-active", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.State(ctx, unit)
			return res, err
		}},
		{"systemctl show", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.LoadState(ctx, unit)
			return res, err
		}},
		{"systemctl show", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.NRestarts(ctx, unit)
			return res, err
		}},
		{"systemctl show", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.Show(ctx, unit, systemd.ShowOptions{}, "Id")
			return res, err
		}},
		{"loginctl show-user", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.Linger(ctx, 1000)
			return res, err
		}},
		{"loginctl enable-linger", func(c *systemd.Client) (runner.Result, error) { return c.EnableLinger(ctx) }},
		{"systemctl run", func(c *systemd.Client) (runner.Result, error) {
			return c.Run(ctx, []string{"cat", unit}, systemd.RunOptions{Stdin: []byte(secret)})
		}},
		{"systemctl output", func(c *systemd.Client) (runner.Result, error) {
			_, res, err := c.Output(ctx, []string{"cat", unit}, systemd.RunOptions{Stdin: []byte(secret)})
			return res, err
		}},
	}
	for _, tt := range calls {
		t.Run(tt.op, func(t *testing.T) {
			fake := &runnertest.Fake{Script: func(int, runnertest.Call) runnertest.Reply {
				return runnertest.Reply{Stderr: "denied\n", Code: 1}
			}}
			c, err := systemd.New(fake.Setup(nil, nil), systemd.Config{User: true, Env: []string{"TOKEN=" + secret}})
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

	r := newRig(t, true, nil)
	for _, bad := range []func() error{
		func() error { _, err := r.client.Start(ctx, "-x"); return err },
		func() error { _, _, err := r.client.State(ctx, "-x"); return err },
		func() error { _, _, err := r.client.Show(ctx, unit, systemd.ShowOptions{}, "a b"); return err },
		func() error { _, _, err := r.client.Linger(ctx, -1); return err },
	} {
		if e := asError(t, bad()); e.Op == "" || strings.Contains(e.Error(), "-x") {
			t.Errorf("refusal %+v must name its op and not show the value", e)
		}
	}
}

// TestWithCopiesAllThreeCores: With moves stderr of the configured manager, the system
// manager and loginctl to the new writer, and leaves the original Client alone.
func TestWithCopiesAllThreeCores(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, true, func(int, runnertest.Call) runnertest.Reply {
		return runnertest.Reply{Stdout: "A=b\n", Stderr: "warn\n"}
	})
	var out, errBuf bytes.Buffer
	c := r.client.With(&out, &errBuf)
	if _, _, err := c.Show(ctx, unit, systemd.ShowOptions{}, "A"); err != nil {
		t.Fatalf("Show: %v", err)
	}
	if _, _, err := c.Show(ctx, unit, systemd.ShowOptions{System: true}, "A"); err != nil {
		t.Fatalf("Show System: %v", err)
	}
	if _, _, err := c.Linger(ctx, 1000); err != nil {
		t.Fatalf("Linger: %v", err)
	}
	if _, err := c.Start(ctx, unit); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if got := errBuf.String(); got != strings.Repeat("warn\n", 4) {
		t.Errorf("new stderr = %q, want four warnings", got)
	}
	if out.String() != "A=b\n" {
		t.Errorf("new stdout = %q, want only the Act's output", out.String())
	}
	if r.stdout.Len() != 0 || r.stderr.Len() != 0 {
		t.Errorf("the original writers hold %q and %q, want nothing", r.stdout, r.stderr)
	}
}
