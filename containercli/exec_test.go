package containercli_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containercli"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// sessionFiles are three open files that are no terminal, for an attached session.
func sessionFiles(t *testing.T) runner.AttachOptions {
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

// TestExecArgvPerPlatform carries solmq-conn-util's test of the same name for the two
// engines: `exec [-i] [-t] <name> <argv...>`, with the engine's flags first, and neither
// a `--` nor a -c, which the container would be handed as arguments. Exec and a plain
// ExecOutput have no flag; stdin adds -i; a session adds -i and -t as it says.
func TestExecArgvPerPlatform(t *testing.T) {
	ctx := context.Background()
	for _, e := range bothEngines {
		for _, tt := range []struct {
			name string
			run  func(*containercli.Client, runner.AttachOptions) error
			want []string
		}{
			{"exec", func(c *containercli.Client, _ runner.AttachOptions) error {
				_, err := c.Exec(ctx, "pod-0", "id", "-u")
				return err
			}, []string{"exec", "pod-0", "id", "-u"}},
			{"output without stdin", func(c *containercli.Client, _ runner.AttachOptions) error {
				_, _, err := c.ExecOutput(ctx, "pod-0", nil, "id", "-u")
				return err
			}, []string{"exec", "pod-0", "id", "-u"}},
			{"output with stdin", func(c *containercli.Client, _ runner.AttachOptions) error {
				_, _, err := c.ExecOutput(ctx, "pod-0", []byte("x"), "id", "-u")
				return err
			}, []string{"exec", "-i", "pod-0", "id", "-u"}},
			{"session with stdin", func(c *containercli.Client, o runner.AttachOptions) error {
				o.Stdin = true
				_, err := c.Attach("pod-0", o, "id", "-u")
				return err
			}, []string{"exec", "-i", "pod-0", "id", "-u"}},
			{"session with a terminal", func(c *containercli.Client, o runner.AttachOptions) error {
				o.Stdin, o.TTY = true, true
				_, err := c.Attach("pod-0", o, "id", "-u")
				return err
			}, []string{"exec", "-i", "-t", "pod-0", "id", "-u"}},
			{"session with neither", func(c *containercli.Client, o runner.AttachOptions) error {
				_, err := c.Attach("pod-0", o, "id", "-u")
				return err
			}, []string{"exec", "pod-0", "id", "-u"}},
		} {
			t.Run(string(e.engine)+" "+tt.name, func(t *testing.T) {
				r := newRig(t, containercli.Config{Engine: e.engine, Env: sessionEnv()}, nil)
				if err := tt.run(r.client, sessionFiles(t)); err != nil {
					t.Fatal(err)
				}
				calls := r.fake.Calls()
				if len(calls) != 1 || !slices.Equal(calls[0].Argv, e.argv(tt.want...)) {
					t.Fatalf("commands = %v, want one %q", calls, e.argv(tt.want...))
				}
				if slices.Contains(calls[0].Argv, "--") || slices.Contains(calls[0].Argv, "-c") {
					t.Errorf("%v holds a `--` or -c, which docker and podman hand to the container", calls[0])
				}
				if !slices.Equal(calls[0].Env, sessionEnv()) {
					t.Errorf("env = %q, want the session's", calls[0].Env)
				}
			})
		}
	}
}

// TestExecArgvRefusesAnEmptyCommand carries solmq-conn-util's test of the same name: an
// exec with nothing to run is a caller mistake on every method and engine, refused before
// anything runs.
func TestExecArgvRefusesAnEmptyCommand(t *testing.T) {
	ctx := context.Background()
	for _, e := range bothEngines {
		r := newRig(t, containercli.Config{Engine: e.engine}, nil)
		res, err := r.client.Exec(ctx, "pod-0")
		assertRefused(t, r, res, err)
		_, res, err = r.client.ExecOutput(ctx, "pod-0", []byte("x"))
		assertRefused(t, r, res, err)
		res, err = r.client.Attach("pod-0", sessionFiles(t))
		assertRefused(t, r, res, err)
		if !strings.Contains(err.Error(), "no command to run") {
			t.Errorf("%s: err = %q, want it to say what is missing", e.engine, err)
		}
	}
}

// TestExecArgvRefusesATTYWithoutStdin carries solmq-conn-util's test of the same name: a
// terminal the child cannot read from is a caller mistake, refused and not run.
func TestExecArgvRefusesATTYWithoutStdin(t *testing.T) {
	for _, e := range bothEngines {
		r := newRig(t, containercli.Config{Engine: e.engine}, nil)
		o := sessionFiles(t)
		o.TTY = true
		_, err := r.client.Attach("pod-0", o, "sh")
		if !errors.Is(err, runner.ErrNotStarted) {
			t.Fatalf("%s: err = %v, want kind ErrNotStarted", e.engine, err)
		}
		if !strings.Contains(err.Error(), "Stdin") {
			t.Errorf("%s: err = %q, want it to say what is missing", e.engine, err)
		}
		if calls := r.fake.Calls(); len(calls) != 0 {
			t.Errorf("%s: %d commands ran, want none", e.engine, len(calls))
		}
	}
}

// TestExecRefusals: a bad container name and an argument that holds a NUL byte are
// refused on Exec, ExecOutput and Attach before anything runs, and the error shows
// neither. A control character that is not a NUL is not refused (see the next test).
func TestExecRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name  string
		cname string
		argv  []string
		want  string
	}{
		{"nul in the command", "pod-0", []string{"sh", "-c", "echo a\x00" + marker}, "NUL byte"},
		{"nul in the program", "pod-0", []string{marker + "\x00"}, "NUL byte"},
		{"bad name", "-" + marker, []string{"id"}, "container name"},
		{"empty name", "", []string{"id"}, "container name"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			res, err := r.client.Exec(ctx, tt.cname, tt.argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
			out, res, err := r.client.ExecOutput(ctx, tt.cname, nil, tt.argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if out != nil {
				t.Errorf("ExecOutput = %q, want no output", out)
			}
			res, err = r.client.Attach(tt.cname, sessionFiles(t), tt.argv...)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
		})
	}
}

// TestExecPassesAMultiLineScriptAsOneArgument: a script of several lines, with tabs and a
// carriage return, reaches `sh -c` as a single argument, untouched, on every method.
func TestExecPassesAMultiLineScriptAsOneArgument(t *testing.T) {
	const script = "set -e\n\tcd /usr/sw\r\nexec cli -Apes <<'EOF'\nshow version\nEOF\n"
	ctx := context.Background()
	r := dockerRig(t, nil)
	if _, err := r.client.Exec(ctx, "sol", "sh", "-c", script); err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if _, _, err := r.client.ExecOutput(ctx, "sol", nil, "sh", "-c", script); err != nil {
		t.Fatalf("ExecOutput: %v", err)
	}
	o := sessionFiles(t)
	o.Stdin = true
	if _, err := r.client.Attach("sol", o, "sh", "-c", script); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	calls := r.fake.Calls()
	if len(calls) != 3 {
		t.Fatalf("%d commands ran, want 3: %v", len(calls), calls)
	}
	for _, c := range calls {
		if got := c.Argv[len(c.Argv)-1]; got != script || c.Argv[len(c.Argv)-2] != "-c" || c.Argv[len(c.Argv)-3] != "sh" {
			t.Errorf("%q does not end `sh -c <script>` with the script untouched", c.Argv)
		}
	}
}

// TestExecWritersAndFailures: Exec streams both streams to the writers and keeps the
// stderr of a failure; ExecOutput returns stdout without writing it and keeps what it wrote on a
// failure.
func TestExecWritersAndFailures(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, always(runnertest.Reply{Stdout: "uid=1000\n", Stderr: "warn\n"}))
	if _, err := r.client.Exec(ctx, "sol", "id"); err != nil {
		t.Fatal(err)
	}
	if r.stdout.String() != "uid=1000\n" || r.stderr.String() != "warn\n" {
		t.Errorf("Exec: writers hold %q and %q, want both streams", r.stdout, r.stderr)
	}
	r = dockerRig(t, always(runnertest.Reply{Stdout: "uid=1000\n", Stderr: "warn\n"}))
	out, res, err := r.client.ExecOutput(ctx, "sol", nil, "id")
	if err != nil || string(out) != "uid=1000\n" || res.ExitCode != 0 {
		t.Fatalf("ExecOutput = %q, %+v, %v; want the stdout", out, res, err)
	}
	if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
		t.Errorf("ExecOutput: writers hold %q and %q, want stderr only", r.stdout, r.stderr)
	}

	r = dockerRig(t, always(runnertest.Reply{Stdout: "partial\n", Stderr: "cli: bad\n", Code: 3}))
	res, err = r.client.Exec(ctx, "sol", "id")
	if e := asError(t, err); e.Kind != nil || e.Code != 3 || e.Stderr != "cli: bad\n" || res.ExitCode != 3 {
		t.Errorf("Exec: Error = %+v, Result = %+v; want a plain failure with code and stderr", e, res)
	}
	out, res, err = r.client.ExecOutput(ctx, "sol", nil, "id")
	if e := asError(t, err); e.Kind != nil || e.Code != 3 || string(out) != "partial\n" || res.ExitCode != 3 {
		t.Errorf("ExecOutput: Error = %+v, out = %q; want a plain failure and the stdout it wrote", e, out)
	}
}

// TestExecOutputFeedsStdin: stdin is fed and adds -i when non-nil, an empty slice
// included; nil feeds nothing and adds no flag.
func TestExecOutputFeedsStdin(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name  string
		stdin []byte
		flag  bool
	}{{"nil", nil, false}, {"empty", []byte{}, true}, {"bytes", []byte("user = \"a:b\"\n"), true}} {
		r := podmanRig(t, nil)
		_, res, err := r.client.ExecOutput(ctx, "sol-pod", tt.stdin, "curl", "-K", "-")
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

// TestTransportExecArgs carries solace-util's test of the same name: the container exec
// is `<runtime> exec [-i] <name> argv...` and never holds a `--`, which docker exec
// rejects; stdin rides on the command, not argv.
func TestTransportExecArgs(t *testing.T) {
	ctx := context.Background()
	r := dockerRig(t, nil)
	if _, err := r.client.Exec(ctx, "solace", "show", "version"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.client.ExecOutput(ctx, "solace", nil, "hostname"); err != nil {
		t.Fatal(err)
	}
	rp := podmanRig(t, nil)
	if _, _, err := rp.client.ExecOutput(ctx, "sol-pod", []byte("user = \"a:b\"\n"), "curl", "-K", "-"); err != nil {
		t.Fatal(err)
	}
	for i, want := range [][]string{
		dockerArgv("exec", "solace", "show", "version"),
		dockerArgv("exec", "solace", "hostname"),
	} {
		if got := r.fake.Calls()[i].Argv; !slices.Equal(got, want) {
			t.Errorf("call %d argv = %q, want %q", i, got, want)
		}
	}
	got := rp.fake.Calls()[0]
	if want := podmanArgv("exec", "-i", "sol-pod", "curl", "-K", "-"); !slices.Equal(got.Argv, want) || string(got.Stdin) != "user = \"a:b\"\n" {
		t.Errorf("podman call = %q with stdin %q, want %q and the credentials on stdin", got.Argv, got.Stdin, want)
	}
	for _, c := range append(r.fake.Calls(), rp.fake.Calls()...) {
		if slices.Contains(c.Argv, "--") {
			t.Errorf("%v holds `--`, which docker exec rejects", c)
		}
	}
}

// TestAttachRunsASessionOnTheFiles: a session that ran is a nil error whatever its exit
// code, which is the Result's; the runner is asked to attach, with the session
// environment and no stdin bytes; one that never ran is ErrNotStarted.
func TestAttachRunsASessionOnTheFiles(t *testing.T) {
	o := sessionFiles(t)
	o.Stdin, o.TTY = true, true
	r := dockerRig(t, always(runnertest.Reply{Code: 5}))
	res, err := r.client.Attach("sol", o, "sh")
	if err != nil || res.ExitCode != 5 {
		t.Fatalf("Attach = %+v, %v; want exit code 5 and a nil error", res, err)
	}
	assertArgvs(t, r, res, dockerArgv("exec", "-i", "-t", "sol", "sh"))
	if c := r.fake.Calls()[0]; !c.Attach || c.Stdin != nil || !slices.Equal(c.Env, sessionEnv()) {
		t.Errorf("call = %+v, want an attach with the session's env and no stdin bytes", c)
	}
	if !slices.Equal(res.EnvKeys, []string{"XDG_RUNTIME_DIR", "DOCKER_CONFIG"}) {
		t.Errorf("EnvKeys = %q, want the session's keys", res.EnvKeys)
	}

	r = dockerRig(t, always(runnertest.Reply{Err: errors.New("exec: no such file")}))
	if _, err := r.client.Attach("sol", o, "sh"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("a session that never ran: err = %v, want kind ErrNotStarted", err)
	}
	r = dockerRig(t, nil)
	if _, err := r.client.Attach("sol", runner.AttachOptions{Stdin: true}, "sh"); !errors.Is(err, runner.ErrNotStarted) {
		t.Errorf("no files: err = %v, want kind ErrNotStarted", err)
	}
	if calls := r.fake.Calls(); len(calls) != 0 {
		t.Errorf("%d commands ran with no files, want none", len(calls))
	}
}

// TestTransportUpload carries solace-util's test of the same name: the body goes on stdin
// through `sh -c 'cat > <dest>'` and never into argv, a Result or an error.
func TestTransportUpload(t *testing.T) {
	r := podmanRig(t, nil)
	const secret = "PRIVATE-KEY-MATERIAL"
	const dest = "/usr/sw/jail/certs/tls-2026-08-03.crt.key"
	res, err := r.client.Upload(context.Background(), "sol-pod", dest, []byte(secret), false)
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	assertArgvs(t, r, res, podmanArgv("exec", "-i", "sol-pod", "sh", "-c", "cat > '"+dest+"'"))
	if got := r.fake.Calls()[0].Stdin; string(got) != secret {
		t.Errorf("stdin = %q, want the body", got)
	}
	if res.Stdin != len(secret) || strings.Contains(res.String(), secret) {
		t.Errorf("Result = %q (stdin %d), want the byte count and no body", res, res.Stdin)
	}
	if strings.Contains(strings.Join(r.fake.Calls()[0].Argv, " "), secret) {
		t.Error("secret body leaked into the Upload argv")
	}

	r = podmanRig(t, always(runnertest.Reply{Stderr: "cat: read-only\n", Code: 1}))
	res, err = r.client.Upload(context.Background(), "sol-pod", dest, []byte(secret), false)
	if e := asError(t, err); e.Kind != nil || e.Code != 1 || strings.Contains(err.Error(), secret) || strings.Contains(res.String(), secret) {
		t.Errorf("failed Upload: Error = %+v, Result = %q; want a plain failure that shows no body", e, res)
	}
}

// TestTransportUploadQuotesDest carries solace-util's test of the same name: a quote in
// the destination cannot break out of the `cat >` redirect.
func TestTransportUploadQuotesDest(t *testing.T) {
	r := dockerRig(t, nil)
	if _, err := r.client.Upload(context.Background(), "solace", "/tmp/a'b", []byte("x"), false); err != nil {
		t.Fatalf("Upload: %v", err)
	}
	argv := r.fake.Calls()[0].Argv
	if got := argv[len(argv)-1]; got != `cat > '/tmp/a'\''b'` {
		t.Errorf("dest quoting = %q", got)
	}
}

// TestTransportEchoHidesUploadBody carries solace-util's test of the same name: over
// runner.Echo the upload shows as a byte count and the exec line as a normal command
// against the container, and the body is never printed.
func TestTransportEchoHidesUploadBody(t *testing.T) {
	var buf bytes.Buffer
	c, err := containercli.New(runner.Setup{Runner: runner.Echo{W: &buf}}, containercli.Config{Engine: containercli.Podman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Upload(context.Background(), "sol-pod", "/tmp/probe.cli", []byte("SECRET-CLI-BODY\n"), true); err != nil {
		t.Fatalf("Upload over Echo: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "SECRET-CLI-BODY") {
		t.Errorf("Echo leaked the uploaded body:\n%s", out)
	}
	if !strings.Contains(out, "bytes on stdin") || !strings.Contains(out, "sol-pod sh -c ") {
		t.Errorf("Echo should show the exec line and the upload as a byte count:\n%s", out)
	}
}

// TestUploadMkdirAndEmptyBody: mkdir makes the parent directory first, and an empty or nil
// body is still stdin, so the file is created empty.
func TestUploadMkdirAndEmptyBody(t *testing.T) {
	for _, body := range [][]byte{nil, {}} {
		r := dockerRig(t, nil)
		res, err := r.client.Upload(context.Background(), "solmq-connector", "/tmp/solmq/status.sh", body, true)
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

// TestUploadRefusals: a bad name, a destination that is not absolute or holds a control
// character are refused before anything runs, and the error shows neither.
func TestUploadRefusals(t *testing.T) {
	for _, tt := range []struct {
		name, cname, dest, want string
	}{
		{"bad name", "-" + marker, "/tmp/x", "container name"},
		{"empty destination", "sol", "", "absolute path"},
		{"relative destination", "sol", "tmp/" + marker, "absolute path"},
		{"tilde destination", "sol", "~/" + marker, "absolute path"},
		{"control character", "sol", "/tmp/\n" + marker, "control character"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			res, err := r.client.Upload(context.Background(), tt.cname, tt.dest, []byte("x"), true)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestCopyArgv carries solace-util's TestTransportCopy rows: `cp <local> <name>:<dest>`
// and `cp <name>:<remote> <local>`, on both engines, with both streams on the writers.
func TestCopyArgv(t *testing.T) {
	ctx := context.Background()
	for _, e := range bothEngines {
		r := newRig(t, containercli.Config{Engine: e.engine}, always(runnertest.Reply{Stdout: "ok\n"}))
		res, err := r.client.CopyTo(ctx, "solace", "local/in.cli", "/usr/sw/jail/cliscripts/.x.cli")
		if err != nil {
			t.Fatalf("CopyTo: %v", err)
		}
		assertArgvs(t, r, res, e.argv("cp", "local/in.cli", "solace:/usr/sw/jail/cliscripts/.x.cli"))
		if r.stdout.String() != "ok\n" {
			t.Errorf("CopyTo wrote %q to stdout, want the command's output", r.stdout)
		}
		r = newRig(t, containercli.Config{Engine: e.engine}, nil)
		res, err = r.client.CopyFrom(ctx, "solace", "/usr/sw/jail/logs/diag.tgz", "out/diag.tgz")
		if err != nil {
			t.Fatalf("CopyFrom: %v", err)
		}
		assertArgvs(t, r, res, e.argv("cp", "solace:/usr/sw/jail/logs/diag.tgz", "out/diag.tgz"))
	}
	r := dockerRig(t, always(runnertest.Reply{Stderr: "no such file\n", Code: 1}))
	if _, err := r.client.CopyTo(ctx, "solace", "a", "/b"); asError(t, err).Kind != nil || asError(t, err).Stderr != "no such file\n" {
		t.Errorf("a failed copy: err = %v, want a plain failure with the engine's stderr", err)
	}
}

// TestCopyColonRule: a relative local path with a colon is read by the engine as
// <container>:<path>, so unless it starts with '.' or is absolute it is refused, with the
// advice to write ./ in front; the other forms pass.
func TestCopyColonRule(t *testing.T) {
	ctx := context.Background()
	for _, local := range []string{"./a:b", "../a:b", ".hidden:x", "/abs/a:b", "plain"} {
		r := dockerRig(t, nil)
		if _, err := r.client.CopyTo(ctx, "sol", local, "/x"); err != nil {
			t.Errorf("CopyTo(%q) = %v, want it accepted", local, err)
		}
		if _, err := r.client.CopyFrom(ctx, "sol", "/x", local); err != nil {
			t.Errorf("CopyFrom(%q) = %v, want it accepted", local, err)
		}
	}
	for _, local := range []string{"a:b" + marker, "host:/x" + marker, marker + ":"} {
		r := dockerRig(t, nil)
		res, err := r.client.CopyTo(ctx, "sol", local, "/x")
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
		if !strings.Contains(err.Error(), "write ./ in front") || !strings.Contains(err.Error(), "<container>:<path>") {
			t.Errorf("err = %q, want the colon rule and the ./ advice", err)
		}
		res, err = r.client.CopyFrom(ctx, "sol", "/x", local)
		assertRefused(t, r, res, err)
		assertNoMarker(t, err)
	}
}

// TestCopyRefusals: every other copy refusal happens before anything runs on both methods,
// and none shows the refused value.
func TestCopyRefusals(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name                string
		cname, local, other string
		want                string
	}{
		{"bad name", "-" + marker, "a", "/b", "container name"},
		{"empty local", "sol", "", "/b", "local path is empty"},
		{"local with a dash", "sol", "-" + marker, "/b", "starts with '-'"},
		{"local with a control character", "sol", "a\x07" + marker, "/b", "control character"},
		{"empty remote", "sol", "a", "", "is empty"},
		{"remote with a control character", "sol", "a", "/b\n" + marker, "control character"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := dockerRig(t, nil)
			res, err := r.client.CopyTo(ctx, tt.cname, tt.local, tt.other)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("CopyTo: err = %q, want it to say %q", err, tt.want)
			}
			res, err = r.client.CopyFrom(ctx, tt.cname, tt.other, tt.local)
			assertRefused(t, r, res, err)
			assertNoMarker(t, err)
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("CopyFrom: err = %q, want it to say %q", err, tt.want)
			}
		})
	}
}
