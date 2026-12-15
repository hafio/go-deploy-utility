package kube_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/kube"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// podSession is three open files that are no terminal, for an attached session.
func podSession(t *testing.T) runner.AttachOptions {
	t.Helper()
	open := func() *os.File {
		f, err := os.CreateTemp(t.TempDir(), "session")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	return runner.AttachOptions{In: open(), Out: open(), Err: open()}
}

// podOC is a Config whose commands run oc and carry both flags, and podOCArgv the argv of
// one such command.
func podOC() kube.Config {
	return kube.Config{CLI: "oc", ContextFile: "/k/c", Context: "prod"}
}

func podOCArgv(tail ...string) []string {
	return append([]string{"oc", "--kubeconfig=/k/c", "--context=prod"}, tail...)
}

// podCfgs are the two ways a command is prefixed: the defaults, and oc with both flags.
var podCfgs = []struct {
	name string
	cfg  kube.Config
	argv func(...string) []string
}{
	{"kubectl", kube.Config{}, kc},
	{"oc with flags", podOC(), podOCArgv},
}

// TestExecArgvPerPlatform carries solmq-conn-util's test of the same name for Kubernetes:
// `exec [-i] [-t] <pod> [-n <ns>] [-c <c>] -- <argv...>`, with the pod first, then its
// namespace and container, then `--`. Exec and a plain ExecOutput have no flag; stdin adds
// -i; a session adds -i and -t as it says. Each row runs with the defaults and under oc
// with the kubeconfig and the context.
func TestExecArgvPerPlatform(t *testing.T) {
	ctx := context.Background()
	full := kube.Pod{Namespace: "prod", Name: "pod-0", Container: "connector"}
	for _, cfg := range podCfgs {
		for _, tt := range []struct {
			name string
			pod  kube.Pod
			run  func(*kube.Client, kube.Pod, runner.AttachOptions) (runner.Result, error)
			want []string
		}{
			{"exec", full, func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
				return c.Exec(ctx, p, "id", "-u")
			}, []string{"exec", "pod-0", "-n", "prod", "-c", "connector", "--", "id", "-u"}},
			{"exec with a namespace", kube.Pod{Namespace: "solace", Name: "pod-0"},
				func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
					return c.Exec(ctx, p, "id")
				}, []string{"exec", "pod-0", "-n", "solace", "--", "id"}},
			{"exec with neither", kube.Pod{Name: "pod-0"},
				func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
					return c.Exec(ctx, p, "id")
				}, []string{"exec", "pod-0", "--", "id"}},
			{"exec with a container only", kube.Pod{Name: "pod-0", Container: "connector"},
				func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
					return c.Exec(ctx, p, "id")
				}, []string{"exec", "pod-0", "-c", "connector", "--", "id"}},
			{"output without stdin", full, func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
				_, res, err := c.ExecOutput(ctx, p, nil, "id")
				return res, err
			}, []string{"exec", "pod-0", "-n", "prod", "-c", "connector", "--", "id"}},
			{"output with stdin", full, func(c *kube.Client, p kube.Pod, _ runner.AttachOptions) (runner.Result, error) {
				_, res, err := c.ExecOutput(ctx, p, []byte("x"), "id")
				return res, err
			}, []string{"exec", "-i", "pod-0", "-n", "prod", "-c", "connector", "--", "id"}},
			{"session with stdin", full, func(c *kube.Client, p kube.Pod, o runner.AttachOptions) (runner.Result, error) {
				o.Stdin = true
				return c.Attach(p, o, "id")
			}, []string{"exec", "-i", "pod-0", "-n", "prod", "-c", "connector", "--", "id"}},
			{"session with a terminal", full, func(c *kube.Client, p kube.Pod, o runner.AttachOptions) (runner.Result, error) {
				o.Stdin, o.TTY = true, true
				return c.Attach(p, o, "id")
			}, []string{"exec", "-i", "-t", "pod-0", "-n", "prod", "-c", "connector", "--", "id"}},
			{"session with neither", full, func(c *kube.Client, p kube.Pod, o runner.AttachOptions) (runner.Result, error) {
				return c.Attach(p, o, "id")
			}, []string{"exec", "pod-0", "-n", "prod", "-c", "connector", "--", "id"}},
		} {
			t.Run(cfg.name+" "+tt.name, func(t *testing.T) {
				r := newRig(t, cfg.cfg, nil)
				res, err := tt.run(r.client, tt.pod, podSession(t))
				if err != nil {
					t.Fatal(err)
				}
				assertArgvs(t, r, res, cfg.argv(tt.want...))
			})
		}
	}
}

// TestExecArgvRefusesAnEmptyCommand carries solmq-conn-util's test of the same name: an
// exec with nothing to run is a caller mistake on every method, refused before anything
// runs.
func TestExecArgvRefusesAnEmptyCommand(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.Exec(ctx, p)
	assertRefused(t, r, res, err)
	_, res, err = r.client.ExecOutput(ctx, p, []byte("x"))
	assertRefused(t, r, res, err)
	res, err = r.client.Attach(p, podSession(t))
	assertRefused(t, r, res, err)
	if !strings.Contains(err.Error(), "no command to run") {
		t.Errorf("err = %q, want it to say what is missing", err)
	}
}

// TestExecArgvRefusesATTYWithoutStdin carries solmq-conn-util's test of the same name: a
// terminal the child cannot read from is a caller mistake, refused and not run.
func TestExecArgvRefusesATTYWithoutStdin(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	o := podSession(t)
	o.TTY = true
	_, err := r.client.Attach(kube.Pod{Name: "pod-0"}, o, "sh")
	if !errors.Is(err, runner.ErrNotStarted) {
		t.Fatalf("err = %v, want kind ErrNotStarted", err)
	}
	if !strings.Contains(err.Error(), "Stdin") {
		t.Errorf("err = %q, want it to say what is missing", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran, want none", len(calls))
	}
}

// TestExecRefusals: an argument that holds a NUL byte is refused on Exec, ExecOutput and
// Attach before anything runs, and the error shows none of it. A control character that is
// not a NUL is no refusal (see the next test).
func TestExecRefusals(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	for name, argv := range map[string][]string{
		"nul in the command": {"sh", "-c", "echo a\x00" + marker},
		"nul in the program": {marker + "\x00"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Exec(ctx, p, argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), "NUL byte") {
				t.Errorf("err = %q, want it to name the NUL byte", err)
			}
			out, res, err := r.client.ExecOutput(ctx, p, nil, argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if out != nil {
				t.Errorf("ExecOutput = %q, want no output", out)
			}
			res, err = r.client.Attach(p, podSession(t), argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestExecPassesAMultiLineScriptAsOneArgument: a script of several lines, with tabs and a
// carriage return, reaches `sh -c` as a single argument after `--`, untouched, on every
// method.
func TestExecPassesAMultiLineScriptAsOneArgument(t *testing.T) {
	const script = "set -e\n\tcd /usr/sw\r\nexec cli -Apes <<'EOF'\nshow version\nEOF\n"
	ctx := context.Background()
	p := kube.Pod{Name: "sol-0"}
	r := newRig(t, kube.Config{}, nil)
	if _, err := r.client.Exec(ctx, p, "sh", "-c", script); err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if _, _, err := r.client.ExecOutput(ctx, p, nil, "sh", "-c", script); err != nil {
		t.Fatalf("ExecOutput: %v", err)
	}
	o := podSession(t)
	o.Stdin = true
	if _, err := r.client.Attach(p, o, "sh", "-c", script); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	calls := r.fake.Calls()
	if len(calls) != 3 {
		t.Fatalf("%d commands ran, want 3: %v", len(calls), calls)
	}
	for _, c := range calls {
		n := len(c.Argv)
		if c.Argv[n-1] != script || c.Argv[n-2] != "-c" || c.Argv[n-3] != "sh" || c.Argv[n-4] != "--" {
			t.Errorf("%q does not end `-- sh -c <script>` with the script untouched", c.Argv)
		}
	}
}

// TestExecWritersAndFailures: Exec streams both streams to the writers and keeps the
// stderr of a failure; ExecOutput returns stdout without writing it and keeps what it wrote on a
// failure.
func TestExecWritersAndFailures(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "sol-0"}
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "uid=1000\n", Stderr: "warn\n"}))
	if _, err := r.client.Exec(ctx, p, "id"); err != nil {
		t.Fatal(err)
	}
	if r.stdout.String() != "uid=1000\n" || r.stderr.String() != "warn\n" {
		t.Errorf("Exec: writers hold %q and %q, want both streams", r.stdout, r.stderr)
	}
	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "uid=1000\n", Stderr: "warn\n"}))
	out, res, err := r.client.ExecOutput(ctx, p, nil, "id")
	if err != nil || string(out) != "uid=1000\n" || res.ExitCode != 0 {
		t.Fatalf("ExecOutput = %q, %+v, %v; want the stdout", out, res, err)
	}
	if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
		t.Errorf("ExecOutput: writers hold %q and %q, want stderr only", r.stdout, r.stderr)
	}

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stdout: "partial\n", Stderr: "cli: bad\n", Code: 3}))
	res, err = r.client.Exec(ctx, p, "id")
	if e := asError(t, err); e.Kind != nil || e.Code != 3 || e.Stderr != "cli: bad\n" || res.ExitCode != 3 {
		t.Errorf("Exec: Error = %+v, Result = %+v; want a plain failure with code and stderr", e, res)
	}
	out, res, err = r.client.ExecOutput(ctx, p, nil, "id")
	if e := asError(t, err); e.Kind != nil || e.Code != 3 || string(out) != "partial\n" || res.ExitCode != 3 {
		t.Errorf("ExecOutput: Error = %+v, out = %q; want a plain failure and the stdout it wrote", e, out)
	}
}

// TestExecNoRuleNamesARefusal: kubectl's stderr and that of the command in the pod are one
// stream, so no method of the pod target carries a rule: an RBAC line on stderr is the
// plain failure with its code, never runner.ErrRefused, on every method that runs a
// command.
func TestExecNoRuleNamesARefusal(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	for _, tt := range []struct {
		name string
		call func(c *kube.Client) error
	}{
		{"exec", func(c *kube.Client) error { _, err := c.Exec(ctx, p, "id"); return err }},
		{"exec output", func(c *kube.Client) error { _, _, err := c.ExecOutput(ctx, p, nil, "id"); return err }},
		{"upload", func(c *kube.Client) error { _, err := c.Upload(ctx, p, "/tmp/x", nil, false); return err }},
		{"copy to", func(c *kube.Client) error { _, err := c.CopyTo(ctx, p, "a", "/b"); return err }},
		{"copy from", func(c *kube.Client) error { _, err := c.CopyFrom(ctx, p, "/b", "a"); return err }},
		{"logs", func(c *kube.Client) error { _, err := c.Logs(ctx, p, runner.LogOptions{}); return err }},
		{"workload logs", func(c *kube.Client) error {
			_, err := c.WorkloadLogs(ctx, "deployment", "web", "solace", runner.LogOptions{})
			return err
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: forbidden, Code: 1}))
			err := tt.call(r.client)
			e := asError(t, err)
			if errors.Is(err, runner.ErrRefused) || e.Kind != nil || e.Code != 1 {
				t.Errorf("Error = %+v, want a plain failure with code 1 and not ErrRefused", e)
			}
		})
	}
}

// TestExecOutputFeedsStdin: stdin is fed and adds -i when non-nil, an empty slice
// included; nil feeds nothing and adds no flag. The Result keeps the count and nothing
// more.
func TestExecOutputFeedsStdin(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name  string
		stdin []byte
		flag  bool
	}{{"nil", nil, false}, {"empty", []byte{}, true}, {"bytes", []byte("user = \"a:b\"\n"), true}} {
		r := newRig(t, kube.Config{}, nil)
		_, res, err := r.client.ExecOutput(ctx, kube.Pod{Name: "sol-0"}, tt.stdin, "curl", "-K", "-")
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		c := r.fake.Calls()[0]
		if slices.Contains(c.Argv, "-i") != tt.flag || (c.Stdin != nil) != (tt.stdin != nil) || string(c.Stdin) != string(tt.stdin) {
			t.Errorf("%s: argv = %q, stdin = %q; want -i %v and the bytes fed", tt.name, c.Argv, c.Stdin, tt.flag)
		}
		if want := len(tt.stdin); tt.stdin != nil && res.Stdin != want || tt.stdin == nil && res.Stdin != -1 {
			t.Errorf("%s: Result.Stdin = %d, want %d", tt.name, res.Stdin, want)
		}
	}
}

// TestTransportExecArgs carries solace-util's test of the same name: the pod exec is
// `exec [-i] <pod> -n <ns> -- argv...`, stdin rides on the command and not on argv, and
// both writers see what the command printed.
func TestTransportExecArgs(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Namespace: "solace", Name: "dev-broker-pubsubplus-p-0"}
	r := newRig(t, kube.Config{}, nil)
	if _, err := r.client.Exec(ctx, p, "show", "version"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.client.ExecOutput(ctx, p, nil, "hostname"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.client.ExecOutput(ctx, p, []byte("user = \"a:b\"\n"), "curl", "-K", "-"); err != nil {
		t.Fatal(err)
	}
	calls := r.fake.Calls()
	for i, want := range [][]string{
		kc("exec", "dev-broker-pubsubplus-p-0", "-n", "solace", "--", "show", "version"),
		kc("exec", "dev-broker-pubsubplus-p-0", "-n", "solace", "--", "hostname"),
		kc("exec", "-i", "dev-broker-pubsubplus-p-0", "-n", "solace", "--", "curl", "-K", "-"),
	} {
		if !slices.Equal(calls[i].Argv, want) {
			t.Errorf("call %d argv = %q, want %q", i, calls[i].Argv, want)
		}
	}
	if string(calls[2].Stdin) != "user = \"a:b\"\n" || calls[0].Stdin != nil {
		t.Errorf("stdin = %q and %q, want the credentials on the third call only", calls[2].Stdin, calls[0].Stdin)
	}
}

// TestCLIAndShellAreInteractive carries solace-util's test of the same name: the broker CLI
// and a shell are sessions with stdin and a terminal, `exec -i -t <pod> -n <ns> -- cli -A`
// and `-- bash`, run on the operator's files.
func TestCLIAndShellAreInteractive(t *testing.T) {
	p := kube.Pod{Namespace: "solace", Name: "dev-broker-pubsubplus-p-0"}
	for _, argv := range [][]string{{"cli", "-A"}, {"bash"}} {
		t.Run(argv[0], func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			o := podSession(t)
			o.Stdin, o.TTY = true, true
			res, err := r.client.Attach(p, o, argv...)
			if err != nil {
				t.Fatal(err)
			}
			want := append(kc("exec", "-i", "-t", "dev-broker-pubsubplus-p-0", "-n", "solace", "--"), argv...)
			assertArgvs(t, r, res, want)
			if !r.fake.Calls()[0].Attach {
				t.Error("the session did not go through the runner's Attach")
			}
		})
	}
}

// TestAttachRunsASessionOnTheFiles: a session that ran is a nil error whatever its exit
// code, which is the Result's; the runner is asked to attach, with no stdin bytes; one that
// never ran is ErrNotStarted.
func TestAttachRunsASessionOnTheFiles(t *testing.T) {
	p := kube.Pod{Name: "sol-0"}
	o := podSession(t)
	o.Stdin, o.TTY = true, true
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Code: 5}))
	res, err := r.client.Attach(p, o, "sh")
	if err != nil || res.ExitCode != 5 {
		t.Fatalf("Attach = %+v, %v; want exit code 5 and a nil error", res, err)
	}
	assertArgvs(t, r, res, kc("exec", "-i", "-t", "sol-0", "--", "sh"))
	if c := r.fake.Calls()[0]; !c.Attach || c.Stdin != nil {
		t.Errorf("call = %+v, want an attach with no stdin bytes", c)
	}

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Err: errors.New("exec: no such file")}))
	if _, err := r.client.Attach(p, o, "sh"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("a session that never ran: err = %v, want kind ErrNotStarted", err)
	}
	r = newRig(t, kube.Config{}, nil)
	if _, err := r.client.Attach(p, runner.AttachOptions{Stdin: true}, "sh"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("no files: err = %v, want kind ErrNotStarted", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran with no files, want none", len(calls))
	}
}

// TestInstallScriptArgv carries solmq-conn-util's test of the same name for Kubernetes: the
// status script goes to the connector container of pod-0 as `exec -i <pod> -n <ns> -c <c>
// -- sh -c <script>`, with the parent directory made first.
func TestInstallScriptArgv(t *testing.T) {
	for _, cfg := range podCfgs {
		t.Run(cfg.name, func(t *testing.T) {
			r := newRig(t, cfg.cfg, nil)
			p := kube.Pod{Namespace: "solace", Name: "pod-0", Container: "connector"}
			res, err := r.client.Upload(context.Background(), p, "/tmp/solmq-status.sh", []byte("echo hi\n"), true)
			if err != nil {
				t.Fatalf("Upload: %v", err)
			}
			assertArgvs(t, r, res, cfg.argv("exec", "-i", "pod-0", "-n", "solace", "-c", "connector", "--", "sh", "-c",
				"mkdir -p '/tmp' && cat > '/tmp/solmq-status.sh'"))
		})
	}
}

// TestInstallScriptPassesScriptOnStdinNotArgv carries solmq-conn-util's test of the same
// name: the script body is stdin, never an argument, a Result or an error.
func TestInstallScriptPassesScriptOnStdinNotArgv(t *testing.T) {
	const body = "echo " + marker + "\nexit 0\n"
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.Upload(context.Background(), kube.Pod{Name: "pod-0"}, "/tmp/s.sh", []byte(body), false)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	c := r.fake.Calls()[0]
	if string(c.Stdin) != body || res.Stdin != len(body) {
		t.Errorf("stdin = %q, Result.Stdin = %d, want the script on stdin and its size", c.Stdin, res.Stdin)
	}
	if strings.Contains(strings.Join(c.Argv, " "), marker) || strings.Contains(res.String(), marker) {
		t.Errorf("the script leaked into argv %q or the Result %q", c.Argv, res)
	}
}

// TestTransportUpload carries solace-util's test of the same name: the body goes on stdin
// through `sh -c 'cat > <dest>'` and never into argv, a Result or an error.
func TestTransportUpload(t *testing.T) {
	const secret = "PRIVATE-KEY-MATERIAL"
	const dest = "/usr/sw/jail/certs/tls-2026-08-03.crt.key"
	p := kube.Pod{Namespace: "solace", Name: "sol-0"}
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.Upload(context.Background(), p, dest, []byte(secret), false)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertArgvs(t, r, res, kc("exec", "-i", "sol-0", "-n", "solace", "--", "sh", "-c", "cat > '"+dest+"'"))
	if got := r.fake.Calls()[0].Stdin; string(got) != secret {
		t.Errorf("stdin = %q, want the body", got)
	}
	if res.Stdin != len(secret) || strings.Contains(res.String(), secret) {
		t.Errorf("Result = %q (stdin %d), want the byte count and no body", res, res.Stdin)
	}
	if strings.Contains(strings.Join(r.fake.Calls()[0].Argv, " "), secret) {
		t.Error("secret body leaked into the Upload argv")
	}

	r = newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "cat: read-only\n", Code: 1}))
	res, err = r.client.Upload(context.Background(), p, dest, []byte(secret), false)
	if e := asError(t, err); e.Kind != nil || e.Code != 1 || strings.Contains(err.Error(), secret) || strings.Contains(res.String(), secret) {
		t.Errorf("failed Upload: Error = %+v, Result = %q; want a plain failure that shows no body", e, res)
	}
}

// TestTransportUploadQuotesDest carries solace-util's test of the same name: a quote in
// the destination cannot break out of the `cat >` redirect.
func TestTransportUploadQuotesDest(t *testing.T) {
	r := newRig(t, kube.Config{}, nil)
	if _, err := r.client.Upload(context.Background(), kube.Pod{Name: "sol-0"}, "/tmp/a'b", []byte("x"), false); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	argv := r.fake.Calls()[0].Argv
	if got := argv[len(argv)-1]; got != `cat > '/tmp/a'\''b'` {
		t.Errorf("dest quoting = %q", got)
	}
}

// TestTransportEchoHidesUploadBody carries solace-util's test of the same name: over
// runner.Echo the upload shows as a byte count and the exec line as a normal command
// against the pod, and the body is never printed.
func TestTransportEchoHidesUploadBody(t *testing.T) {
	var buf bytes.Buffer
	c, err := kube.New(runner.Setup{Runner: runner.Echo{W: &buf}}, kube.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Upload(context.Background(), kube.Pod{Name: "sol-0"}, "/tmp/probe.cli", []byte("SECRET-CLI-BODY\n"), true); err != nil {
		t.Fatalf("Upload over Echo: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "SECRET-CLI-BODY") {
		t.Errorf("Echo leaked the uploaded body:\n%s", out)
	}
	if !strings.Contains(out, "bytes on stdin") || !strings.Contains(out, "sol-0") || !strings.Contains(out, "sh -c ") {
		t.Errorf("Echo should show the exec line and the upload as a byte count:\n%s", out)
	}
}

// TestUploadMkdirAndEmptyBody: mkdir makes the parent directory first, and an empty or nil
// body is still stdin, so the file is created empty.
func TestUploadMkdirAndEmptyBody(t *testing.T) {
	for _, body := range [][]byte{nil, {}} {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.Upload(context.Background(), kube.Pod{Name: "sol-0"}, "/tmp/solmq/status.sh", body, true)
		if err != nil {
			t.Fatal(err)
		}
		argv := r.fake.Calls()[0].Argv
		if got, want := argv[len(argv)-1], `mkdir -p '/tmp/solmq' && cat > '/tmp/solmq/status.sh'`; got != want {
			t.Errorf("script = %q, want %q", got, want)
		}
		if r.fake.Calls()[0].Stdin == nil || res.Stdin != 0 {
			t.Errorf("stdin = %v, Result.Stdin = %d; want an empty stdin, not none", r.fake.Calls()[0].Stdin, res.Stdin)
		}
	}
}

// TestUploadRefusals: a destination that is not absolute or holds a control character is
// refused before anything runs, and the error shows neither.
func TestUploadRefusals(t *testing.T) {
	for _, tt := range []struct {
		name, dest, want string
	}{
		{"empty destination", "", "absolute path"},
		{"relative destination", "tmp/" + marker, "absolute path"},
		{"tilde destination", "~/" + marker, "absolute path"},
		{"control character", "/tmp/\n" + marker, "control character"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			res, err := r.client.Upload(context.Background(), kube.Pod{Name: "sol-0"}, tt.dest, []byte("x"), true)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestTransportCopy carries solace-util's test of the same name: `cp [-n <ns>] [-c <c>]
// <local> <pod>:<dest>` and `cp [-n <ns>] [-c <c>] <pod>:<remote> <local>`, with the flags
// of the client in front and both streams on the writers.
func TestTransportCopy(t *testing.T) {
	ctx := context.Background()
	for _, cfg := range podCfgs {
		for _, tt := range []struct {
			name         string
			pod          kube.Pod
			toDest, from string
			wantTo       []string
			wantFrom     []string
		}{
			{"namespace and container", kube.Pod{Namespace: "solace", Name: "sol-0", Container: "broker"},
				"/usr/sw/jail/cliscripts/.x.cli", "/usr/sw/jail/logs/diag.tgz",
				[]string{"cp", "-n", "solace", "-c", "broker", "local/in.cli", "sol-0:/usr/sw/jail/cliscripts/.x.cli"},
				[]string{"cp", "-n", "solace", "-c", "broker", "sol-0:/usr/sw/jail/logs/diag.tgz", "out/diag.tgz"}},
			{"neither", kube.Pod{Name: "sol-0"}, "/tmp/a", "/tmp/b",
				[]string{"cp", "local/in.cli", "sol-0:/tmp/a"},
				[]string{"cp", "sol-0:/tmp/b", "out/diag.tgz"}},
		} {
			t.Run(cfg.name+" "+tt.name, func(t *testing.T) {
				r := newRig(t, cfg.cfg, always(runnertest.Reply{Stdout: "ok\n", Stderr: "w\n"}))
				res, err := r.client.CopyTo(ctx, tt.pod, "local/in.cli", tt.toDest)
				if err != nil {
					t.Fatalf("CopyTo: %v", err)
				}
				assertArgvs(t, r, res, cfg.argv(tt.wantTo...))
				if r.stdout.String() != "ok\n" || r.stderr.String() != "w\n" {
					t.Errorf("CopyTo wrote %q and %q, want both streams of the command", r.stdout, r.stderr)
				}
				r = newRig(t, cfg.cfg, nil)
				res, err = r.client.CopyFrom(ctx, tt.pod, tt.from, "out/diag.tgz")
				if err != nil {
					t.Fatalf("CopyFrom: %v", err)
				}
				assertArgvs(t, r, res, cfg.argv(tt.wantFrom...))
			})
		}
	}
	r := newRig(t, kube.Config{}, always(runnertest.Reply{Stderr: "no such file\n", Code: 1}))
	if _, err := r.client.CopyTo(ctx, kube.Pod{Name: "sol-0"}, "a", "/b"); asError(t, err).Kind != nil || asError(t, err).Stderr != "no such file\n" {
		t.Errorf("a failed copy: err = %v, want a plain failure with kubectl's stderr", err)
	}
}

// TestCopyColonRule: kubectl reads the first colon of either argument as the end of a pod
// name and nothing escapes it, so a local path with a colon is refused whatever its form
// (no ./ remedy), with the advice to give a path without one; a colon in the path inside
// the pod is no refusal.
func TestCopyColonRule(t *testing.T) {
	ctx := context.Background()
	p := kube.Pod{Name: "sol-0"}
	for _, local := range []string{"./a", "plain", "/abs/x", "dir/a.txt"} {
		r := newRig(t, kube.Config{}, nil)
		if _, err := r.client.CopyTo(ctx, p, local, "/x"); err != nil {
			t.Errorf("CopyTo(%q) = %v, want it accepted", local, err)
		}
		if _, err := r.client.CopyFrom(ctx, p, "/x", local); err != nil {
			t.Errorf("CopyFrom(%q) = %v, want it accepted", local, err)
		}
	}
	r := newRig(t, kube.Config{}, nil)
	res, err := r.client.CopyTo(ctx, p, "a", "/x:y")
	if err != nil {
		t.Fatalf("CopyTo with a colon in dest: %v", err)
	}
	assertArgvs(t, r, res, kc("cp", "a", "sol-0:/x:y"))
	for _, local := range []string{"./a:b" + marker, "a:b" + marker, "host:/x" + marker, marker + ":", `C:\x` + marker} {
		r := newRig(t, kube.Config{}, nil)
		res, err := r.client.CopyTo(ctx, p, local, "/x")
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
		for _, w := range []string{"first colon", "end of a pod name", "without a colon", "relative path"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("err = %q, want it to say %q", err, w)
			}
		}
		res, err = r.client.CopyFrom(ctx, p, "/x", local)
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
	}
}

// TestCopyRefusals: every other copy refusal happens before anything runs on both methods,
// and none shows the refused value.
func TestCopyRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name         string
		local, other string
		want         string
	}{
		{"empty local", "", "/b", "local path is empty"},
		{"local with a dash", "-" + marker, "/b", "starts with '-'"},
		{"local with a control character", "a\x07" + marker, "/b", "control character"},
		{"empty remote", "a", "", "is empty"},
		{"remote with a control character", "a", "/b\n" + marker, "control character"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			p := kube.Pod{Namespace: "solace", Name: "sol-0"}
			res, err := r.client.CopyTo(ctx, p, tt.local, tt.other)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("CopyTo: err = %q, want it to say %q", err, tt.want)
			}
			res, err = r.client.CopyFrom(ctx, p, tt.other, tt.local)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("CopyFrom: err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestPodRefusals: a Pod outside its rules is refused on every method that takes one
// before anything runs, naming the field and never showing the value.
func TestPodRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name string
		pod  kube.Pod
		want string
	}{
		{"empty name", kube.Pod{Namespace: "solace"}, "pod name"},
		{"upper-case name", kube.Pod{Name: "Bad" + marker}, "pod name"},
		{"name with a leading dash", kube.Pod{Name: "-" + marker}, "pod name"},
		{"name with a slash", kube.Pod{Name: "pod/" + marker}, "pod name"},
		{"name too long", kube.Pod{Name: strings.Repeat("a", 254)}, "pod name"},
		{"upper-case namespace", kube.Pod{Namespace: "Bad" + marker, Name: "p"}, "namespace"},
		{"namespace with a dot", kube.Pod{Namespace: "a." + marker, Name: "p"}, "namespace"},
		{"upper-case container", kube.Pod{Name: "p", Container: "Bad" + marker}, "container"},
		{"container with a dash first", kube.Pod{Name: "p", Container: "-" + marker}, "container"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			files := podSession(t)
			files.Stdin = true
			var errs []error
			res, err := r.client.Exec(ctx, tt.pod, "id")
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			out, res, err := r.client.ExecOutput(ctx, tt.pod, nil, "id")
			assertRefused(t, r, res, err)
			if out != nil {
				t.Errorf("ExecOutput = %q, want no output", out)
			}
			errs = append(errs, err)
			res, err = r.client.Attach(tt.pod, files, "id")
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			res, err = r.client.Upload(ctx, tt.pod, "/tmp/x", nil, false)
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			res, err = r.client.CopyTo(ctx, tt.pod, "a", "/b")
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			res, err = r.client.CopyFrom(ctx, tt.pod, "/b", "a")
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			res, err = r.client.Logs(ctx, tt.pod, runner.LogOptions{})
			assertRefused(t, r, res, err)
			errs = append(errs, err)
			for i, err := range errs {
				assertNoMarker(t, err)
				if !strings.Contains(err.Error(), tt.want) {
					t.Errorf("method %d: err = %q, want it to name %q", i, err, tt.want)
				}
			}
		})
	}
}

// TestPodMethodsStopOnADoneContext: a context that had already ended stops each method
// that takes one before its command starts, as kind ErrNotStarted.
func TestPodMethodsStopOnADoneContext(t *testing.T) {
	done, cancel := context.WithCancel(context.Background())
	cancel()
	p := kube.Pod{Namespace: "solace", Name: "pod-0"}
	for _, tt := range []struct {
		name string
		call func(c *kube.Client) error
	}{
		{"exec", func(c *kube.Client) error { _, err := c.Exec(done, p, "id"); return err }},
		{"exec output", func(c *kube.Client) error { _, _, err := c.ExecOutput(done, p, nil, "id"); return err }},
		{"upload", func(c *kube.Client) error { _, err := c.Upload(done, p, "/tmp/x", nil, false); return err }},
		{"copy to", func(c *kube.Client) error { _, err := c.CopyTo(done, p, "a", "/b"); return err }},
		{"copy from", func(c *kube.Client) error { _, err := c.CopyFrom(done, p, "/b", "a"); return err }},
		{"logs", func(c *kube.Client) error { _, err := c.Logs(done, p, runner.LogOptions{}); return err }},
		{"workload logs", func(c *kube.Client) error {
			_, err := c.WorkloadLogs(done, "deployment", "web", "solace", runner.LogOptions{})
			return err
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, kube.Config{}, nil)
			assertDoneContext(t, r, tt.call(r.client))
		})
	}
}
