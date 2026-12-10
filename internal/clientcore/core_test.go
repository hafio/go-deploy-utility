package clientcore_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

func isTerminal(*os.File) bool  { return true }
func notTerminal(*os.File) bool { return false }

// clock returns a time source that steps by d on every reading, so a Duration is exact.
// It is safe for concurrent use, since TestConcurrentCalls reads it from many goroutines.
func clock(d time.Duration) func() time.Time {
	var mu sync.Mutex
	t := time.Unix(1_700_000_000, 0)
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		t = t.Add(d)
		return t
	}
}

// rig is a Core over a fake with two buffers as its writers.
type rig struct {
	core   clientcore.Core
	fake   *runnertest.Fake
	stdout *bytes.Buffer
	stderr *bytes.Buffer
}

// newRig builds a Core for program "podman" with flags and env, over a fake that answers
// from script. Stderr is a buffer, so the core tees it; the terminal test says no.
func newRig(t *testing.T, script func(int, runnertest.Call) runnertest.Reply, flags, env []string) rig {
	t.Helper()
	r := rig{fake: &runnertest.Fake{Script: script}, stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}}
	c, err := clientcore.NewWith(r.fake.Setup(r.stdout, r.stderr), "podman", flags, env, clock(time.Millisecond),
		notTerminal)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r.core = c
	return r
}

// asError is err as the *runner.Error every failure of the core is.
func asError(t *testing.T, err error) *runner.Error {
	t.Helper()
	var e *runner.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a *runner.Error", err)
	}
	return e
}

// tempFile is an open regular file, which is no terminal.
func tempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "stream"))
	if err != nil {
		t.Fatalf("creating a file: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// signalled is the error of a child killed by a signal: os/exec reports its code as -1.
type signalled struct{}

func (signalled) Error() string { return "signal: killed" }
func (signalled) ExitCode() int { return -1 }

// TestNewRefusesABadSetupProgramOrEnv: the Setup check, an empty program and an entry that
// is not KEY=VALUE are each refused with the plain error, not an *runner.Error; the
// entry is never shown.
func TestNewRefusesABadSetupProgramOrEnv(t *testing.T) {
	var nilFile *os.File
	fake := &runnertest.Fake{}
	tests := []struct {
		name    string
		s       runner.Setup
		program string
		env     []string
		want    string
	}{
		{"nil runner", runner.Setup{}, "podman", nil, "Setup.Runner is nil"},
		{"typed-nil writer", fake.Setup(nilFile, nil), "podman", nil, "Setup.Stdout is a nil *os.File"},
		{"empty program", fake.Setup(nil, nil), "", nil, "Argv[0] is empty"},
		{"env entry without =", fake.Setup(nil, nil), "podman", []string{"hunter2"}, "is not KEY=VALUE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := clientcore.New(tt.s, tt.program, nil, tt.env)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("New = %v, want an error containing %q", err, tt.want)
			}
			var re *runner.Error
			if errors.As(err, &re) {
				t.Errorf("New returned a %T; the plain check's error must stay unmarked", re)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("New = %q, which shows the env entry", err)
			}
		})
	}
}

// TestNewUsesTheRealClockAndTerminalTest: New with no seams runs a command, measures a
// non-negative Duration, and keeps stderr for the error when the writer is a regular
// file (terminal.IsTerminal says it is no terminal).
func TestNewUsesTheRealClockAndTerminalTest(t *testing.T) {
	fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: "denied\n", Code: 1})}
	c, err := clientcore.New(fake.Setup(nil, tempFile(t)), "podman", nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	res, err := c.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	if e := asError(t, err); e.Stderr != "denied\n" {
		t.Errorf("Error.Stderr = %q, want it kept for a file that is no terminal", e.Stderr)
	}
	if res.Duration < 0 {
		t.Errorf("Duration = %v, want a non-negative time", res.Duration)
	}
}

// TestActWritesBothStreams: Act sends stdout and stderr to the writers, the argv is the
// program, the flags and the args, and a Result describes it.
func TestActWritesBothStreams(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "out\n", Stderr: "err\n"}), []string{"--log-level=error"}, nil)
	res, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps", "-a"}})
	if err != nil {
		t.Fatalf("Act: %v", err)
	}
	if r.stdout.String() != "out\n" || r.stderr.String() != "err\n" {
		t.Errorf("writers hold %q and %q, want out and err", r.stdout, r.stderr)
	}
	want := []string{"podman", "--log-level=error", "ps", "-a"}
	runnertest.AssertResult(t, res, want)
	if res.ExitCode != 0 || res.Stdin != -1 || len(res.EnvKeys) != 0 {
		t.Errorf("Result = %+v, want code 0, no stdin, no env", res)
	}
	if got := r.fake.Calls()[0]; got.Stdout != io.Writer(r.stdout) {
		t.Errorf("the runner saw stdout %v, want the writer itself", got.Stdout)
	}
}

// TestActPassesAFileDirect: a real *os.File as stdout reaches the runner as that file, so
// a terminal stays a terminal; as stderr it does too when the test says it is a terminal,
// and is piped (not the file) when it is not.
func TestActPassesAFileDirect(t *testing.T) {
	out, errFile := tempFile(t), tempFile(t)
	for _, tt := range []struct {
		name     string
		isTerm   func(*os.File) bool
		direct   bool
		wantKept string
	}{
		{"terminal stderr", isTerminal, true, ""},
		{"file stderr that is no terminal", notTerminal, false, "boom\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: "boom\n", Code: 1})}
			c, err := clientcore.NewWith(fake.Setup(out, errFile), "podman", nil, nil, clock(time.Millisecond), tt.isTerm)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			_, err = c.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
			call := fake.Calls()[0]
			if call.Stdout != io.Writer(out) {
				t.Errorf("stdout reached the runner as %v, want the file itself", call.Stdout)
			}
			if direct := call.Stderr == io.Writer(errFile); direct != tt.direct {
				t.Errorf("stderr reached the runner direct = %v, want %v", direct, tt.direct)
			}
			if got := asError(t, err).Stderr; got != tt.wantKept {
				t.Errorf("Error.Stderr = %q, want %q", got, tt.wantKept)
			}
		})
	}
}

// TestAnswerReturnsStdoutOnly: the answer is stdout's bytes, nothing of it reaches the
// stdout writer, and stderr goes to the stderr writer.
func TestAnswerReturnsStdoutOnly(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "answer\n", Stderr: "warn\n"}), nil, nil)
	data, res, err := r.core.Answer(context.Background(), "podman info", clientcore.Cmd{Args: []string{"info"}})
	if err != nil || string(data) != "answer\n" {
		t.Fatalf("Answer = %q, %v; want the stdout", data, err)
	}
	if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
		t.Errorf("writers hold %q and %q, want nothing and warn", r.stdout, r.stderr)
	}
	runnertest.AssertResult(t, res, []string{"podman", "info"})
}

// TestAnswerEmptyIsNilNotUnansweredOnARealRun: a command that ran and printed nothing is
// a nil answer and no error; the caller decides whether that is an answer.
func TestAnswerEmptyIsNilNotUnansweredOnARealRun(t *testing.T) {
	r := newRig(t, nil, nil, nil)
	data, res, err := r.core.Answer(context.Background(), "podman info", clientcore.Cmd{Args: []string{"info"}})
	if data != nil || err != nil || res.ExitCode != 0 {
		t.Errorf("Answer = %v, %+v, %v; want nil, code 0, nil", data, res, err)
	}
}

// TestAnswerFailureHasNoAnswer: a failed command gives no bytes, even when it printed some.
func TestAnswerFailureHasNoAnswer(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "partial", Code: 2}), nil, nil)
	data, _, err := r.core.Answer(context.Background(), "podman info", clientcore.Cmd{Args: []string{"info"}})
	if data != nil || err == nil {
		t.Errorf("Answer = %q, %v; want nil and an error", data, err)
	}
}

// wrapped is a tool's narrowing Runner (B's engine.NoEnv): it runs through the Runner it
// embeds and names it with Unwrap.
type wrapped struct{ runner.Runner }

func (w wrapped) Unwrap() runner.Runner { return w.Runner }

// selfWrap is a broken wrapper whose Unwrap names itself.
type selfWrap struct{ runner.Runner }

func (s selfWrap) Unwrap() runner.Runner { return s }

// TestAnswerUnderEchoIsUnanswered: Echo prints and runs nothing, so a read has no answer:
// ErrUnanswered, never a parsed empty one, with the echoed line still printed. Echo is
// seen as a value, a pointer, and behind wrappers that name it through Unwrap.
func TestAnswerUnderEchoIsUnanswered(t *testing.T) {
	for _, tt := range []struct {
		name string
		echo func(io.Writer) runner.Runner
	}{
		{"value", func(w io.Writer) runner.Runner { return runner.Echo{W: w} }},
		{"pointer", func(w io.Writer) runner.Runner { return &runner.Echo{W: w} }},
		{"wrapped", func(w io.Writer) runner.Runner { return wrapped{runner.Echo{W: w}} }},
		{"wrapped twice", func(w io.Writer) runner.Runner { return wrapped{wrapped{&runner.Echo{W: w}}} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var printed bytes.Buffer
			c, err := clientcore.New(runner.Setup{Runner: tt.echo(&printed)}, "podman", nil, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			data, res, err := c.Answer(context.Background(), "podman info", clientcore.Cmd{Args: []string{"info"}})
			if data != nil || !errors.Is(err, runner.ErrUnanswered) {
				t.Errorf("Answer = %v, %v; want nil and ErrUnanswered", data, err)
			}
			if res.ExitCode != 0 || printed.String() != "+ podman info\n" {
				t.Errorf("code %d, echoed %q; want code 0 and the line", res.ExitCode, printed.String())
			}
		})
	}
}

// TestAnswerThroughAWrapperIsAnAnswer: a wrapper around a real runner answers, and so does
// one whose Unwrap names itself: the walk through Unwrap is bounded and never hangs.
func TestAnswerThroughAWrapperIsAnAnswer(t *testing.T) {
	for _, tt := range []struct {
		name string
		wrap func(runner.Runner) runner.Runner
	}{
		{"wrapped fake", func(r runner.Runner) runner.Runner { return wrapped{r} }},
		{"self-wrapping", func(r runner.Runner) runner.Runner { return selfWrap{r} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stdout: "answer\n"})}
			c, err := clientcore.New(runner.Setup{Runner: tt.wrap(fake)}, "podman", nil, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			data, _, err := c.Answer(context.Background(), "podman info", clientcore.Cmd{Args: []string{"info"}})
			if err != nil || string(data) != "answer\n" {
				t.Errorf("Answer = %q, %v; want the stdout", data, err)
			}
		})
	}
}

// TestProbeDropsStdout: a probe reads the exit status; stdout reaches no writer (the
// runner is handed none) and stderr still goes to its writer.
func TestProbeDropsStdout(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "noise", Stderr: "warn\n"}), nil, nil)
	res, err := r.core.Probe(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if r.stdout.Len() != 0 || r.stderr.String() != "warn\n" {
		t.Errorf("writers hold %q and %q, want nothing and warn", r.stdout, r.stderr)
	}
	if got := r.fake.Calls()[0]; got.Stdout != nil {
		t.Errorf("the runner saw stdout %v, want none", got.Stdout)
	}
	runnertest.AssertResult(t, res, []string{"podman", "ps"})
}

// countW counts what is written to it and keeps none of it.
type countW struct{ n int }

func (c *countW) Write(p []byte) (int, error) {
	c.n += len(p)
	return len(p), nil
}

// TestStreamKeepsNoCopy: a long stream goes straight to the two writers, which the runner
// is handed as they are; the core keeps nothing, so the failure has no Stderr.
func TestStreamKeepsNoCopy(t *testing.T) {
	var out, errW countW
	chunk := strings.Repeat("x", 64<<10)
	fake := &runnertest.Fake{Script: func(_ int, c runnertest.Call) runnertest.Reply {
		for range 128 {
			_, _ = io.WriteString(c.Stdout, chunk)
			_, _ = io.WriteString(c.Stderr, chunk)
		}
		return runnertest.Reply{Code: 2}
	}}
	c, err := clientcore.NewWith(fake.Setup(&out, &errW), "kubectl", nil, nil, clock(time.Millisecond), notTerminal)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	res, err := c.Stream(context.Background(), "kubectl logs", clientcore.Cmd{Args: []string{"logs", "-f", "pod"}})
	if got := fake.Calls()[0]; got.Stdout != io.Writer(&out) || got.Stderr != io.Writer(&errW) {
		t.Errorf("the runner saw %v and %v, want the two writers themselves", got.Stdout, got.Stderr)
	}
	if out.n != 8<<20 || errW.n != 8<<20 {
		t.Errorf("writers counted %d and %d bytes, want 8 MiB each", out.n, errW.n)
	}
	if e := asError(t, err); e.Stderr != "" || res.ExitCode != 2 {
		t.Errorf("Error.Stderr = %d bytes, code %d; want none kept and code 2", len(e.Stderr), res.ExitCode)
	}
}

// TestSecretNeverReachesAWriterResultOrError: the marker in a secret read's stdout is
// returned and nowhere else: not in either writer, the Result, the error, or Error.Stderr,
// on success and on failure.
func TestSecretNeverReachesAWriterResultOrError(t *testing.T) {
	const marker = "hunter2"
	for name, reply := range map[string]runnertest.Reply{
		"success": {Stdout: marker},
		"failure": {Stdout: marker, Stderr: "no such secret\n", Code: 1},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(reply), nil, nil)
			data, res, err := r.core.Secret(context.Background(), "podman secret inspect",
				clientcore.Cmd{Args: []string{"secret", "inspect", "db"}})
			if name == "success" && string(data) != marker {
				t.Errorf("Secret = %q, want the marker", data)
			}
			if name == "failure" && data != nil {
				t.Errorf("a failed read returned %q", data)
			}
			seen := []string{r.stdout.String(), r.stderr.String(), res.String(), fmt.Sprintf("%+v", res)}
			if err != nil {
				e := asError(t, err)
				seen = append(seen, err.Error(), e.Stderr)
				if e.Stderr != "" {
					t.Errorf("Error.Stderr = %q, want none for a secret read", e.Stderr)
				}
			}
			for _, s := range seen {
				if strings.Contains(s, marker) {
					t.Errorf("%q holds the secret", s)
				}
			}
		})
	}
}

// TestSecretBufferZeroed: taking the bytes wipes the buffer's array, growing it wipes the
// array it leaves, and an empty buffer gives nil.
func TestSecretBufferZeroed(t *testing.T) {
	var b clientcore.SecretBuf
	_, _ = b.Write([]byte("hunter2"))
	first := b.Backing()
	_, _ = b.Write([]byte(strings.Repeat("y", 64)))
	if bytes.Count(first, []byte{0}) != len(first) {
		t.Errorf("the array the buffer outgrew holds %q, want zeros", first)
	}
	grown := b.Backing()
	got := b.Take()
	if string(got) != "hunter2"+strings.Repeat("y", 64) {
		t.Errorf("Take = %q, want everything written", got)
	}
	if bytes.Count(grown, []byte{0}) != len(grown) {
		t.Errorf("the array holds %q after Take, want zeros", grown)
	}
	var empty clientcore.SecretBuf
	if empty.Take() != nil {
		t.Error("Take of an empty buffer is not nil")
	}
}

// TestResultOnFailure: a failed command still returns its Result: the argv, the code and a
// Duration, and an Error with the method's name and the same code.
func TestResultOnFailure(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Code: 4}), nil, nil)
	res, err := r.core.Act(context.Background(), "podman rm", clientcore.Cmd{Args: []string{"rm", "x"}})
	runnertest.AssertResult(t, res, []string{"podman", "rm", "x"})
	e := asError(t, err)
	if res.ExitCode != 4 || e.Code != 4 || e.Op != "podman rm" || e.Kind != nil {
		t.Errorf("Result code %d, Error %+v; want code 4, op podman rm and a plain failure", res.ExitCode, e)
	}
	if res.Duration != time.Millisecond {
		t.Errorf("Duration = %v, want 1ms", res.Duration)
	}
}

// TestExitCodeNeverNegativeAfterRun: a code read from the error, a signalled child, a
// cancelled run and a zero code behind an error are never negative; only an error with no
// exit status at all, where nothing started, is -1.
func TestExitCodeNeverNegativeAfterRun(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		code     int
		notStart bool
	}{
		{"exit 3", exitcode.Exited("podman", 3), 3, false},
		{"signalled", fmt.Errorf("podman: %w", signalled{}), 1, false},
		{"cancelled", fmt.Errorf("podman: stopped: %w", context.Canceled), 1, false},
		{"never started", errors.New("podman: not found on PATH"), -1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(runnertest.Reply{Err: tt.err}), nil, nil)
			res, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
			e := asError(t, err)
			if res.ExitCode != tt.code || e.Code != tt.code {
				t.Errorf("Result code %d, Error code %d; want %d", res.ExitCode, e.Code, tt.code)
			}
			if got := errors.Is(err, runner.ErrNotStarted); got != tt.notStart {
				t.Errorf("errors.Is(err, ErrNotStarted) = %v, want %v", got, tt.notStart)
			}
		})
	}
}

// TestDurationMeasured: Duration is the time between the two readings of the injected
// clock around the runner call, on success and on failure.
func TestDurationMeasured(t *testing.T) {
	for _, code := range []int{0, 1} {
		fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Code: code})}
		c, err := clientcore.NewWith(fake.Setup(nil, nil), "podman", nil, nil, clock(250*time.Millisecond), notTerminal)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		res, _ := c.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
		if res.Duration != 250*time.Millisecond {
			t.Errorf("code %d: Duration = %v, want 250ms", code, res.Duration)
		}
	}
}

// TestCancelIsNotSuccess: a cancelled run is an error that wraps ctx.Err() and has code 1;
// it is a plain failure unless the method is bounded, when it is ErrTimedOut and still
// wraps the context error.
func TestCancelIsNotSuccess(t *testing.T) {
	for _, tt := range []struct {
		name    string
		cause   error
		bounded bool
		kind    error
	}{
		{"unbounded cancel", context.Canceled, false, nil},
		{"bounded deadline", context.DeadlineExceeded, true, runner.ErrTimedOut},
		{"bounded cancel", context.Canceled, true, runner.ErrTimedOut},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stopped := fmt.Errorf("kubectl: stopped: %w", tt.cause)
			r := newRig(t, runnertest.Seq(runnertest.Reply{Err: stopped}), nil, nil)
			res, err := r.core.Act(context.Background(), "kubectl delete",
				clientcore.Cmd{Args: []string{"delete", "x"}, Bounded: tt.bounded})
			e := asError(t, err)
			if !errors.Is(err, tt.cause) || e.Code != 1 || res.ExitCode != 1 || e.Kind != tt.kind {
				t.Errorf("Error %+v, code %d; want %v wrapped, code 1, kind %v", e, res.ExitCode, tt.cause, tt.kind)
			}
		})
	}
}

// TestCancelBeforeStartIsNotStarted: a context that is already done starts nothing: the
// runner is not called, the kind is ErrNotStarted, the code -1, and the cause is the
// context's.
func TestCancelBeforeStartIsNotStarted(t *testing.T) {
	r := newRig(t, nil, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := r.core.Act(ctx, "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	e := asError(t, err)
	if !errors.Is(err, runner.ErrNotStarted) || !errors.Is(err, context.Canceled) || e.Code != -1 || res.ExitCode != -1 {
		t.Errorf("Error %+v, code %d; want ErrNotStarted wrapping context.Canceled, code -1", e, res.ExitCode)
	}
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls reached the runner, want none", n)
	}
	runnertest.AssertResult(t, res, []string{"podman", "ps"})
}

// TestStderrTeeBounded: the error keeps the last 64 KiB of stderr, however it arrived,
// and the writer still gets all of it.
func TestStderrTeeBounded(t *testing.T) {
	const chunk = 30 << 10
	r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
		for _, b := range "ABC" {
			_, _ = io.WriteString(c.Stderr, strings.Repeat(string(b), chunk))
		}
		return runnertest.Reply{Code: 1}
	}, nil, nil)
	_, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	want := strings.Repeat("A", clientcore.TailMax-2*chunk) + strings.Repeat("B", chunk) + strings.Repeat("C", chunk)
	if got := asError(t, err).Stderr; got != want {
		t.Errorf("Error.Stderr is %d bytes, want the last %d", len(got), clientcore.TailMax)
	}
	if r.stderr.Len() != 3*chunk {
		t.Errorf("the writer got %d bytes, want %d", r.stderr.Len(), 3*chunk)
	}

	big := strings.Repeat("a", clientcore.TailMax+10) + "TAIL"
	r = newRig(t, runnertest.Seq(runnertest.Reply{Stderr: big, Code: 1}), nil, nil)
	_, err = r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	got := asError(t, err).Stderr
	if len(got) != clientcore.TailMax || !strings.HasSuffix(got, "aTAIL") {
		t.Errorf("one large write kept %d bytes ending %q, want %d ending aTAIL", len(got), got[len(got)-5:], clientcore.TailMax)
	}
}

// TestErrorStderrKeptExact: the bytes are kept as they came, CRLF, escapes, a bell and
// invalid UTF-8 included.
func TestErrorStderrKeptExact(t *testing.T) {
	const raw = "line one\r\n\x1b[0mbell\x07\n\xff"
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stderr: raw, Code: 1}), nil, nil)
	_, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	if got := asError(t, err).Stderr; got != raw {
		t.Errorf("Error.Stderr = %q, want %q", got, raw)
	}
}

// TestStderrTeeSkippedForTerminal: with the terminal test saying the stderr file is one,
// the runner gets the file itself and Error.Stderr is empty; with it saying no, the same
// file is piped through the tee and Error.Stderr holds what was written.
func TestStderrTeeSkippedForTerminal(t *testing.T) {
	for _, tt := range []struct {
		name   string
		isTerm func(*os.File) bool
		want   string
	}{
		{"a terminal", isTerminal, ""},
		{"not a terminal", notTerminal, "why\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := tempFile(t)
			fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: "why\n", Code: 1})}
			c, err := clientcore.NewWith(fake.Setup(nil, f), "podman", nil, nil, clock(time.Millisecond), tt.isTerm)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			_, err = c.Probe(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
			if got := asError(t, err).Stderr; got != tt.want {
				t.Errorf("Error.Stderr = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestKeepStderrAtATerminal: at a live terminal the core keeps no stderr, so no rule can
// name a refusal; with Cmd.KeepStderr set it does, in each of the three classes that keep
// stderr, and stderr still reaches the terminal writer either way.
func TestKeepStderrAtATerminal(t *testing.T) {
	const text = "Error from server (Forbidden): no\n"
	rule := clientcore.Rule{Kind: runner.ErrRefused, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "Forbidden")
	}}
	classes := map[string]func(c clientcore.Core, k clientcore.Cmd) error{
		"act": func(c clientcore.Core, k clientcore.Cmd) error {
			_, err := c.Act(context.Background(), "kubectl get", k)
			return err
		},
		"answer": func(c clientcore.Core, k clientcore.Cmd) error {
			_, _, err := c.Answer(context.Background(), "kubectl get", k)
			return err
		},
		"probe": func(c clientcore.Core, k clientcore.Cmd) error {
			_, err := c.Probe(context.Background(), "kubectl get", k)
			return err
		},
	}
	for name, run := range classes {
		for _, keep := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s keep=%v", name, keep), func(t *testing.T) {
				f := tempFile(t)
				fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: text, Code: 1})}
				c, err := clientcore.NewWith(fake.Setup(nil, f), "kubectl", nil, nil, clock(time.Millisecond), isTerminal)
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				err = run(c, clientcore.Cmd{Args: []string{"get"}, Rules: []clientcore.Rule{rule}, KeepStderr: keep})
				e := asError(t, err)
				if keep && (!errors.Is(err, runner.ErrRefused) || e.Stderr != text) {
					t.Errorf("Error = %+v, want ErrRefused with the stderr kept", e)
				}
				if !keep && (e.Kind != nil || e.Stderr != "") {
					t.Errorf("Error = %+v, want a plain failure with no stderr kept at a terminal", e)
				}
				got, rerr := os.ReadFile(f.Name())
				if rerr != nil || string(got) != text {
					t.Errorf("the terminal writer got %q (%v), want %q", got, rerr, text)
				}
			})
		}
	}
}

// TestWithFlagsSharesNothing: the copy carries the extra flags after the old ones and has a
// State of its own; the original keeps its flags and its State.
func TestWithFlagsSharesNothing(t *testing.T) {
	r := newRig(t, nil, []string{"--kubeconfig=/k"}, nil)
	cp := r.core.WithFlags("--context=prod")
	if _, err := cp.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}}); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if _, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}}); err != nil {
		t.Fatalf("Act: %v", err)
	}
	calls := r.fake.Calls()
	if want := []string{"podman", "--kubeconfig=/k", "--context=prod", "ps"}; !slices.Equal(calls[0].Argv, want) {
		t.Errorf("copy argv = %q, want %q", calls[0].Argv, want)
	}
	if want := []string{"podman", "--kubeconfig=/k", "ps"}; !slices.Equal(calls[1].Argv, want) {
		t.Errorf("original argv = %q, want %q", calls[1].Argv, want)
	}
	if cp.Shared() == r.core.Shared() {
		t.Error("the copy shares the original's State")
	}
}

// TestErrorTextHasNoStdout: the marker a failed command wrote to stdout is in neither the
// error text nor Error.Stderr, whichever class ran it.
func TestErrorTextHasNoStdout(t *testing.T) {
	const marker = "hunter2"
	reply := runnertest.Reply{Stdout: marker, Stderr: "boom\n", Code: 1}
	for _, class := range []string{"Act", "Answer", "Probe"} {
		t.Run(class, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(reply), nil, nil)
			ctx, k := context.Background(), clientcore.Cmd{Args: []string{"ps"}}
			var err error
			switch class {
			case "Act":
				_, err = r.core.Act(ctx, "podman ps", k)
			case "Answer":
				_, _, err = r.core.Answer(ctx, "podman ps", k)
			case "Probe":
				_, err = r.core.Probe(ctx, "podman ps", k)
			}
			if e := asError(t, err); strings.Contains(err.Error(), marker) || strings.Contains(e.Stderr, marker) {
				t.Errorf("the error shows stdout: %q, stderr %q", err, e.Stderr)
			}
		})
	}
}

// TestErrorTextHasNoArgumentValue: an argument that is a secret, and an env value, are in
// the Result's argv by design (an argv is never a secret) but never in the error text.
func TestErrorTextHasNoArgumentValue(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Code: 1}), nil, []string{"TOKEN=hunter2"})
	_, err := r.core.Act(context.Background(), "podman secret create",
		clientcore.Cmd{Args: []string{"secret", "create", "hunter2name"}, Stdin: []byte("hunter2")})
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error = %q, which shows an argument, the stdin or an env value", err)
	}
}

// TestErrorTextShowsTheLastStderrLineOnlyWithoutAWriter: with no stderr writer the last
// non-empty line, cleaned and cut, ends the text, since nobody else will see it; with a
// writer, or for a secret read, or with nothing printed, the text is the cause alone.
func TestErrorTextShowsTheLastStderrLineOnlyWithoutAWriter(t *testing.T) {
	long := strings.Repeat("e", clientcore.MaxLine+40)
	tests := []struct {
		name   string
		stderr string
		writer bool
		secret bool
		want   string
	}{
		{"cleaned last line", "first\n\x1b[31mlast line\x1b[0m\r\n\n", false, false,
			"podman ps: podman: exit status 1: [31mlast line[0m"},
		{"cut long line", long + "\n", false, false,
			"podman ps: podman: exit status 1: " + strings.Repeat("e", clientcore.MaxLine) + "..."},
		{"only blank lines", "\n  \n", false, false, "podman ps: podman: exit status 1"},
		{"nothing printed", "", false, false, "podman ps: podman: exit status 1"},
		{"a writer sees it", "last line\n", true, false, "podman ps: podman: exit status 1"},
		{"a secret read", "last line\n", false, true, "podman ps: podman: exit status 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: tt.stderr, Code: 1})}
			var w io.Writer
			if tt.writer {
				w = &bytes.Buffer{}
			}
			c, err := clientcore.NewWith(fake.Setup(nil, w), "podman", nil, nil, clock(time.Millisecond), notTerminal)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			k := clientcore.Cmd{Args: []string{"ps"}}
			if tt.secret {
				_, _, err = c.Secret(context.Background(), "podman ps", k)
			} else {
				_, err = c.Act(context.Background(), "podman ps", k)
			}
			if err == nil || err.Error() != tt.want {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
			if !exitcodeIs(errors.Unwrap(err), 1) {
				t.Errorf("the cause no longer carries its exit code: %v", err)
			}
		})
	}
}

// exitcodeIs reports whether the error chain still reaches an exit status of code.
func exitcodeIs(err error, code int) bool {
	var st interface{ ExitCode() int }
	return errors.As(err, &st) && st.ExitCode() == code
}

// TestWithCopies: With returns a Core that writes elsewhere and leaves the original
// writing where it did, and both share one State.
func TestWithCopies(t *testing.T) {
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "one"}, runnertest.Reply{Stdout: "two"}), nil, nil)
	var other bytes.Buffer
	copyCore := r.core.With(&other, nil)
	if _, err := copyCore.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}}); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if other.String() != "one" || r.stdout.Len() != 0 {
		t.Errorf("the copy wrote %q and the original %q, want one and nothing", other.String(), r.stdout.String())
	}
	if _, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}}); err != nil {
		t.Fatalf("Act: %v", err)
	}
	if r.stdout.String() != "two" || other.String() != "one" {
		t.Errorf("the original wrote %q and the copy %q, want two and one", r.stdout.String(), other.String())
	}
	if copyCore.Shared() != r.core.Shared() {
		t.Error("the copy does not share the original's State")
	}
}

// TestConcurrentCalls: many goroutines each call a With copy at once, each gets its own
// output, and the shared State runs a read once. Run under DEV_RACE=1.
func TestConcurrentCalls(t *testing.T) {
	r := newRig(t, func(_ int, c runnertest.Call) runnertest.Reply {
		return runnertest.Reply{Stdout: c.Argv[2]}
	}, nil, nil)
	var wg sync.WaitGroup
	var reads sync.Map
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			arg := fmt.Sprintf("n%d", i)
			var out bytes.Buffer
			c := r.core.With(&out, nil)
			c.Shared().Once("read").Do(func() { reads.Store(i, true) })
			if _, err := c.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps", arg}}); err != nil {
				t.Errorf("Act %d: %v", i, err)
			}
			if out.String() != arg {
				t.Errorf("call %d wrote %q, want %q", i, out.String(), arg)
			}
		}()
	}
	wg.Wait()
	n := 0
	reads.Range(func(_, _ any) bool { n++; return true })
	if n != 1 {
		t.Errorf("the shared read ran %d times, want 1", n)
	}
}

// TestClassifyRules: the first rule that matches sets the Kind, none leaves a plain
// failure, the rules see the code and the stderr, and a run that never started tries no
// rule.
func TestClassifyRules(t *testing.T) {
	var seen string
	has := func(sub string) func(int, string) bool {
		return func(_ int, stderr string) bool { return strings.Contains(stderr, sub) }
	}
	rules := []clientcore.Rule{
		{Kind: runner.ErrNotFound, Match: func(code int, stderr string) bool {
			seen = fmt.Sprintf("%d %s", code, stderr)
			return strings.Contains(stderr, "no such")
		}},
		{Kind: runner.ErrRefused, Match: has("forbidden")},
	}
	exited := exitcode.Exited("podman", 5)
	if e := clientcore.Classify(exited, "no such secret", rules...); e.Kind != runner.ErrNotFound || e.Code != 5 ||
		e.Stderr != "no such secret" || e.Err != exited || seen != "5 no such secret" {
		t.Errorf("first match: %+v, seen %q", e, seen)
	}
	if e := clientcore.Classify(exited, "forbidden", rules...); e.Kind != runner.ErrRefused {
		t.Errorf("second rule: Kind = %v, want ErrRefused", e.Kind)
	}
	if e := clientcore.Classify(exited, "no such but forbidden", rules...); e.Kind != runner.ErrNotFound {
		t.Errorf("both rules match: Kind = %v, want the first, ErrNotFound", e.Kind)
	}
	if e := clientcore.Classify(exited, "boom", rules...); e.Kind != nil || e.Code != 5 {
		t.Errorf("no match: %+v, want a plain failure", e)
	}
	never := []clientcore.Rule{{Kind: runner.ErrRefused, Match: func(int, string) bool {
		t.Error("a rule was tried for a command that never started")
		return true
	}}}
	if e := clientcore.Classify(errors.New("not found on PATH"), "", never...); e.Kind != runner.ErrNotStarted || e.Code != -1 {
		t.Errorf("never started: %+v, want ErrNotStarted and -1", e)
	}
}

// TestRunRefusesControlCharacter: an argument holding a control character (C0, DEL, C1,
// NEL) is refused by Run and by Output before anything starts, and the error shows
// neither the marker nor the argument; a space and braces are fine.
func TestRunRefusesControlCharacter(t *testing.T) {
	for _, bad := range []string{"hunter2\x1b", "hunter2\x7f", "hunter2\u009b", "hunter2\u0085"} {
		r := newRig(t, nil, nil, nil)
		_, err := r.core.Run(context.Background(), "podman run", clientcore.Cmd{Args: []string{"run", bad}})
		_, _, err2 := r.core.Output(context.Background(), "podman run", clientcore.Cmd{Args: []string{"run", bad}})
		for _, e := range []error{err, err2} {
			if !errors.Is(e, runner.ErrNotStarted) || strings.Contains(e.Error(), "hunter2") || strings.Contains(e.Error(), bad) {
				t.Errorf("%q: error = %v, want ErrNotStarted that shows nothing of the argument", bad, e)
			}
		}
		if n := len(r.fake.Calls()); n != 0 {
			t.Errorf("%q: %d calls reached the runner, want none", bad, n)
		}
	}
	r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: "ok"}, runnertest.Reply{Stdout: "ok"}), nil, nil)
	args := []string{"ps", "--format", "{{.Names}} {{.Image}}"}
	if _, err := r.core.Run(context.Background(), "podman ps", clientcore.Cmd{Args: args}); err != nil {
		t.Errorf("Run with spaces and braces: %v", err)
	}
	if data, _, err := r.core.Output(context.Background(), "podman ps", clientcore.Cmd{Args: args}); err != nil || string(data) != "ok" {
		t.Errorf("Output with spaces and braces = %q, %v", data, err)
	}
}

// TestRunRefusesEmptyArgs: no arguments at all is refused by Run and by Output, and the
// fake shows no call.
func TestRunRefusesEmptyArgs(t *testing.T) {
	r := newRig(t, nil, nil, nil)
	res, err := r.core.Run(context.Background(), "podman run", clientcore.Cmd{})
	_, _, err2 := r.core.Output(context.Background(), "podman run", clientcore.Cmd{})
	for _, e := range []error{err, err2} {
		if !errors.Is(e, runner.ErrNotStarted) || !strings.Contains(e.Error(), "no arguments") {
			t.Errorf("error = %v, want ErrNotStarted saying there are no arguments", e)
		}
	}
	if res.ExitCode != -1 || res.Stdin != -1 {
		t.Errorf("Result = %+v, want code -1 and no stdin", res)
	}
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls reached the runner, want none", n)
	}
}

// TestPrecheckRefusals: a typed-nil stderr writer set through With, and a per-call env
// entry that is not KEY=VALUE, start nothing and are ErrNotStarted; the entry is not
// shown and the Result carries no env key made from it.
func TestPrecheckRefusals(t *testing.T) {
	var nilFile *os.File
	r := newRig(t, nil, nil, nil)
	_, err := r.core.With(nil, nilFile).Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	if !errors.Is(err, runner.ErrNotStarted) || !strings.Contains(err.Error(), "Setup.Stderr is a nil *os.File") {
		t.Errorf("typed-nil writer: error = %v, want ErrNotStarted naming it", err)
	}
	res, err := r.core.Act(context.Background(), "podman ps",
		clientcore.Cmd{Args: []string{"ps"}, Env: []string{"hunter2"}})
	if !errors.Is(err, runner.ErrNotStarted) || strings.Contains(err.Error(), "hunter2") || len(res.EnvKeys) != 0 {
		t.Errorf("bad env entry: error = %v, keys %v; want ErrNotStarted showing nothing of it", err, res.EnvKeys)
	}
	if n := len(r.fake.Calls()); n != 0 {
		t.Errorf("%d calls reached the runner, want none", n)
	}
}

// TestEnvAndStdinAreDescribedNotKept: the client's env then the call's reach the runner,
// the Result names the keys and counts the stdin, and its text shows neither value; a nil
// stdin is -1 and an empty one is fed as 0 bytes.
func TestEnvAndStdinAreDescribedNotKept(t *testing.T) {
	r := newRig(t, nil, nil, []string{"CLIENT=hunter2"})
	res, err := r.core.Act(context.Background(), "podman secret create", clientcore.Cmd{
		Args: []string{"secret", "create", "db", "-"}, Stdin: []byte("hunter2"), Env: []string{"CALL=1"}})
	if err != nil {
		t.Fatalf("Act: %v", err)
	}
	call := r.fake.Calls()[0]
	if strings.Join(call.Env, " ") != "CLIENT=hunter2 CALL=1" || string(call.Stdin) != "hunter2" {
		t.Errorf("the runner saw env %v and stdin %q, want both, the client's first", call.Env, call.Stdin)
	}
	if strings.Join(res.EnvKeys, " ") != "CLIENT CALL" || res.Stdin != 7 {
		t.Errorf("Result keys %v, stdin %d; want CLIENT CALL and 7", res.EnvKeys, res.Stdin)
	}
	if s := res.String(); strings.Contains(s, "hunter2") || !strings.Contains(s, "(7 bytes on stdin)") {
		t.Errorf("Result.String() = %q, want a count and no value", s)
	}

	res, _ = r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}, Stdin: []byte{}})
	if res.Stdin != 0 || r.fake.Calls()[1].Stdin == nil {
		t.Errorf("an empty stdin: Result.Stdin = %d, fed %v; want 0 and a non-nil empty body", res.Stdin, r.fake.Calls()[1].Stdin)
	}
	if res, _ = r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}}); res.Stdin != -1 {
		t.Errorf("no stdin: Result.Stdin = %d, want -1", res.Stdin)
	}
}

// TestResultArgvIsACopy: the Result's argv is its own slice: editing it changes nothing the
// runner recorded, and editing the caller's args afterwards changes nothing in the Result.
func TestResultArgvIsACopy(t *testing.T) {
	r := newRig(t, nil, []string{"--flag"}, nil)
	args := []string{"ps", "-a"}
	res, err := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: args})
	if err != nil {
		t.Fatalf("Act: %v", err)
	}
	res.Argv[0] = "edited"
	args[0] = "changed"
	if got := r.fake.Calls()[0].Argv; strings.Join(got, " ") != "podman --flag ps -a" {
		t.Errorf("the runner recorded %v after the Result was edited", got)
	}
	again, _ := r.core.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}})
	if strings.Join(again.Argv, " ") != "podman --flag ps" {
		t.Errorf("a second Result = %v, want a fresh argv", again.Argv)
	}
}

// TestStderrRedirectedToNullIsKept: with the real terminal test, a stderr writer that is
// the null device (a 2>/dev/null redirect, or cron's >/dev/null 2>&1) is a character
// device but no terminal, so the tail is still kept: the failing run's stderr reaches
// Error.Stderr and a Rule that reads it still sets the kind.
func TestStderrRedirectedToNullIsKept(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("opening %s: %v", os.DevNull, err)
	}
	t.Cleanup(func() { _ = null.Close() })
	fake := &runnertest.Fake{Script: runnertest.Seq(runnertest.Reply{Stderr: "Error: Forbidden\n", Code: 1})}
	c, err := clientcore.New(fake.Setup(nil, null), "podman", nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rule := clientcore.Rule{Kind: runner.ErrRefused, Match: func(_ int, stderr string) bool {
		return strings.Contains(stderr, "Forbidden")
	}}
	_, err = c.Act(context.Background(), "podman ps", clientcore.Cmd{Args: []string{"ps"}, Rules: []clientcore.Rule{rule}})
	e := asError(t, err)
	if e.Stderr != "Error: Forbidden\n" || !errors.Is(err, runner.ErrRefused) {
		t.Errorf("Error = %+v, want the stderr kept and the kind ErrRefused", e)
	}
}

// TestAnswerAnyExitKeepsStdout: with AnyExit, a command that ran and exited non-zero returns
// the stdout it printed (nil if none) with the classified error; a command that never
// started or was cancelled returns nil, Echo is still unanswered, a zero exit is as before,
// and Secret never returns bytes on a failure.
func TestAnswerAnyExitKeepsStdout(t *testing.T) {
	const marker = "hunter2"
	notFound := clientcore.Rule{Kind: runner.ErrNotFound, Match: func(code int, _ string) bool { return code == 3 }}
	k := clientcore.Cmd{Args: []string{"is-active", "app"}, AnyExit: true, Rules: []clientcore.Rule{notFound}}
	tests := []struct {
		name     string
		reply    runnertest.Reply
		want     string
		wantNil  bool
		code     int
		notFound bool
		kind     error
	}{
		{"exit with stdout", runnertest.Reply{Stdout: "inactive\n", Stderr: "warn\n", Code: 3}, "inactive\n", false, 3, true, nil},
		{"exit with nothing", runnertest.Reply{Stderr: "warn\n", Code: 3}, "", true, 3, true, nil},
		{"exit without a matching rule", runnertest.Reply{Stdout: "failed\n", Code: 4}, "failed\n", false, 4, false, nil},
		{"zero exit", runnertest.Reply{Stdout: "active\n"}, "active\n", false, 0, false, nil},
		{"never started", runnertest.Reply{Stdout: "partial", Err: errors.New("systemctl: not found on PATH")}, "", true, -1,
			false, runner.ErrNotStarted},
		{"cancelled", runnertest.Reply{Stdout: "partial", Err: fmt.Errorf("systemctl: %w", context.Canceled)}, "", true, 1,
			false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, runnertest.Seq(tt.reply), nil, nil)
			data, res, err := r.core.Answer(context.Background(), "systemctl is-active", k)
			if tt.wantNil && data != nil || string(data) != tt.want {
				t.Errorf("Answer bytes = %q (nil %v), want %q (nil %v)", data, data == nil, tt.want, tt.wantNil)
			}
			if res.ExitCode != tt.code {
				t.Errorf("Result.ExitCode = %d, want %d", res.ExitCode, tt.code)
			}
			if tt.code == 0 {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			}
			e := asError(t, err)
			if e.Code != tt.code || errors.Is(err, runner.ErrNotFound) != tt.notFound {
				t.Errorf("Error code %d, ErrNotFound %v; want %d and %v", e.Code, errors.Is(err, runner.ErrNotFound),
					tt.code, tt.notFound)
			}
			if tt.kind != nil && !errors.Is(err, tt.kind) {
				t.Errorf("err = %v, want kind %v", err, tt.kind)
			}
		})
	}

	t.Run("echo", func(t *testing.T) {
		var printed bytes.Buffer
		c, err := clientcore.New(runner.Setup{Runner: runner.Echo{W: &printed}}, "systemctl", nil, nil)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		data, _, err := c.Answer(context.Background(), "systemctl is-active", k)
		if data != nil || !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("Answer = %q, %v; want nil and ErrUnanswered", data, err)
		}
	})

	t.Run("secret", func(t *testing.T) {
		r := newRig(t, runnertest.Seq(runnertest.Reply{Stdout: marker, Stderr: "no\n", Code: 3}), nil, nil)
		data, res, err := r.core.Secret(context.Background(), "systemctl show", k)
		if data != nil {
			t.Errorf("Secret returned %q on a failure, want nil", data)
		}
		e := asError(t, err)
		for _, s := range []string{r.stdout.String(), r.stderr.String(), res.String(), err.Error(), e.Stderr} {
			if strings.Contains(s, marker) {
				t.Errorf("%q holds the secret", s)
			}
		}
	})
}
