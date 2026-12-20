package runnertest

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

	"github.com/hafio/go-deploy-utility/exitcode"
	"github.com/hafio/go-deploy-utility/runner"
)

// files opens three temp files to stand in for a terminal.
func files(t *testing.T) (stdin, stdout, stderr *os.File) {
	t.Helper()
	dir := t.TempDir()
	open := func(name string) *os.File {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("creating %s: %v", name, err)
		}
		t.Cleanup(func() { _ = f.Close() })
		return f
	}
	return open("stdin"), open("stdout"), open("stderr")
}

func cmd(argv ...string) runner.Cmd { return runner.Cmd{Argv: argv} }

// TestFakeZeroValue: a zero Fake answers every call with the zero Reply and still
// records it, and it satisfies runner.Runner.
func TestFakeZeroValue(t *testing.T) {
	var r runner.Runner = &Fake{}
	out, err := combined(context.Background(), r, cmd("kubectl", "get", "pods"))
	if out != "" || err != nil {
		t.Errorf("Combined = %q, %v; want the zero reply", out, err)
	}
	stdin, stdout, stderr := files(t)
	code, err := r.Attach(cmd("bash"), stdin, stdout, stderr)
	if code != 0 || err != nil {
		t.Errorf("Attach = %d, %v; want the zero reply", code, err)
	}
	if n := len(r.(*Fake).Calls()); n != 2 {
		t.Errorf("recorded %d calls, want 2", n)
	}
}

func TestFakeRecordsCallsInOrder(t *testing.T) {
	f := &Fake{}
	var out bytes.Buffer
	stdin, stdout, stderr := files(t)
	_ = f.Run(context.Background(), runner.Cmd{Argv: []string{"kubectl", "apply", "-f", "-"}, Stdin: []byte("kind: Pod")},
		&out, os.Stderr)
	_ = f.Run(context.Background(), runner.Cmd{Argv: []string{"docker", "compose", "up"}, Env: []string{"A=b"}}, nil, nil)
	_, _ = f.Attach(runner.Cmd{Argv: []string{"bash"}}, stdin, stdout, stderr)

	calls := f.Calls()
	if len(calls) != 3 {
		t.Fatalf("recorded %d calls, want 3", len(calls))
	}
	if got := calls[0].String(); got != "kubectl apply -f -" {
		t.Errorf("call 0 = %q", got)
	}
	if string(calls[0].Stdin) != "kind: Pod" || calls[0].Stdout != &out || calls[0].Stderr != os.Stderr || calls[0].Attach {
		t.Errorf("call 0 recorded %+v", calls[0])
	}
	if calls[1].Stdin != nil || len(calls[1].Env) != 1 || calls[1].Env[0] != "A=b" || calls[1].Stdout != nil {
		t.Errorf("call 1 recorded %+v", calls[1])
	}
	if !calls[2].Attach || calls[2].Stdout != nil || calls[2].String() != "bash" {
		t.Errorf("call 2 recorded %+v", calls[2])
	}
}

// TestFakeCopiesItsInputs: a caller that reuses its slices, or a test that edits what
// Calls returned, cannot rewrite the record. A non-nil empty stdin stays non-nil.
func TestFakeCopiesItsInputs(t *testing.T) {
	f := &Fake{}
	argv := []string{"kubectl", "get"}
	stdin := []byte("abc")
	env := []string{"A=b"}
	_ = f.Run(context.Background(), runner.Cmd{Argv: argv, Stdin: stdin, Env: env}, nil, nil)
	_ = f.Run(context.Background(), runner.Cmd{Argv: argv, Stdin: []byte{}}, nil, nil)
	argv[1], stdin[0], env[0] = "delete", 'X', "A=changed"

	got := f.Calls()
	got[0].Argv[0] = "edited"
	again := f.Calls()
	if again[0].String() != "kubectl get" || string(again[0].Stdin) != "abc" || again[0].Env[0] != "A=b" {
		t.Errorf("the record changed: %+v", again[0])
	}
	if again[1].Stdin == nil || len(again[1].Stdin) != 0 {
		t.Errorf("a non-nil empty stdin must stay non-nil and empty, got %#v", again[1].Stdin)
	}
}

// TestFakeWritesScriptedStreams: the scripted output goes to the writers the caller
// passed, so every capture helper works against the Fake.
func TestFakeWritesScriptedStreams(t *testing.T) {
	boom := errors.New("boom")
	f := &Fake{Script: func(int, Call) Reply { return Reply{Stdout: "out\n", Stderr: "err\n", Err: boom} }}
	ctx := context.Background()

	combined, err := combined(ctx, f, cmd("oc", "get"))
	if combined != "out\nerr\n" || !errors.Is(err, boom) {
		t.Errorf("Combined = %q, %v", combined, err)
	}
	out, errOut, err := split(ctx, f, cmd("oc", "get"))
	if out != "out\n" || errOut != "err\n" || !errors.Is(err, boom) {
		t.Errorf("Split = %q, %q, %v", out, errOut, err)
	}
	var live bytes.Buffer
	b, err := runner.Output(ctx, f, cmd("oc", "get"), &live)
	if string(b) != "out\n" || live.String() != "err\n" || !errors.Is(err, boom) {
		t.Errorf("Output = %q, stderr %q, %v", b, live.String(), err)
	}
	// Nil writers discard, as they do for Exec.
	if err := f.Run(ctx, cmd("oc", "get"), nil, nil); !errors.Is(err, boom) {
		t.Errorf("Run with nil writers = %v", err)
	}
}

// TestFakeSeq answers by position, the way solmq-conn-util's fakes do, and gives the
// zero Reply past the end.
func TestFakeSeq(t *testing.T) {
	boom := errors.New("second fails")
	replies := []Reply{{Stdout: "first"}, {Err: boom}}
	f := &Fake{Script: Seq(replies...)}
	replies[0].Stdout = "edited after Seq"
	ctx := context.Background()

	if out, err := combined(ctx, f, cmd("a")); out != "first" || err != nil {
		t.Errorf("call 0 = %q, %v", out, err)
	}
	if _, err := combined(ctx, f, cmd("b")); !errors.Is(err, boom) {
		t.Errorf("call 1 = %v", err)
	}
	if out, err := combined(ctx, f, cmd("c")); out != "" || err != nil {
		t.Errorf("call 2, past the end = %q, %v; want the zero reply", out, err)
	}
}

// TestFakeFailOn answers by argv content, the way solace-util's fakes do: a token
// containing the text fails, everything else succeeds.
func TestFakeFailOn(t *testing.T) {
	boom := errors.New("refused")
	f := &Fake{Script: FailOn("secret", boom)}
	ctx := context.Background()
	if err := f.Run(ctx, cmd("podman", "secret", "create", "x", "-"), nil, nil); !errors.Is(err, boom) {
		t.Errorf("matching call = %v, want the error", err)
	}
	if err := f.Run(ctx, cmd("podman", "ps"), nil, nil); err != nil {
		t.Errorf("other call = %v, want nil", err)
	}
	if err := f.Run(ctx, runner.Cmd{Argv: []string{"podman", "login"}, Stdin: []byte("secret")}, nil, nil); err != nil {
		t.Errorf("stdin is not argv: %v", err)
	}
}

// TestFakeFailOnMatchesWholeTokens: "rm" fails a call with an rm token and leaves a call
// whose token only contains it ("--format") alone.
func TestFakeFailOnMatchesWholeTokens(t *testing.T) {
	boom := errors.New("refused")
	f := &Fake{Script: FailOn("rm", boom)}
	ctx := context.Background()
	if err := f.Run(ctx, cmd("podman", "rm", "web"), nil, nil); !errors.Is(err, boom) {
		t.Errorf("rm call = %v, want the error", err)
	}
	if err := f.Run(ctx, cmd("podman", "ps", "--format", "{{.Names}}"), nil, nil); err != nil {
		t.Errorf("--format call = %v, want nil", err)
	}
	if err := f.Run(ctx, cmd("podman", "inspect", "--format=rm"), nil, nil); err != nil {
		t.Errorf("--format=rm call = %v, want nil", err)
	}
}

// TestScriptTakesAFunctionLiteral: the named Script type assigns from a plain function
// literal and from the results of Seq, FailOn and Match.
func TestScriptTakesAFunctionLiteral(t *testing.T) {
	var s Script = func(n int, _ Call) Reply { return Reply{Code: n} }
	var plain func(int, Call) Reply = s
	f := &Fake{Script: plain}
	stdin, stdout, stderr := files(t)
	if code, _ := f.Attach(cmd("bash"), stdin, stdout, stderr); code != 0 {
		t.Errorf("Attach 0 = %d", code)
	}
	if code, _ := f.Attach(cmd("bash"), stdin, stdout, stderr); code != 1 {
		t.Errorf("Attach 1 = %d, want 1", code)
	}
	for _, sc := range []Script{Seq(), FailOn("x", nil), Match(nil)} {
		if r := sc(0, Call{}); r != (Reply{}) {
			t.Errorf("empty script answered %+v", r)
		}
	}
}

// ctxKey keys the value TestFakeContextScript puts in the context.
type ctxKey struct{}

// TestFakeContextScript: ContextScript answers Run in place of Script, sees the call's
// context (a value and a cancel), runs outside the lock, and is not asked for Attach,
// which still goes to Script.
func TestFakeContextScript(t *testing.T) {
	scripted := 0
	f := &Fake{Script: func(int, Call) Reply { scripted++; return Reply{Code: 9} }}
	started := make(chan struct{})
	f.ContextScript = func(ctx context.Context, n int, c Call) Reply {
		if len(f.Calls()) != n+1 {
			return Reply{Err: errors.New("the record does not end with this call")}
		}
		if v, _ := ctx.Value(ctxKey{}).(string); v != "" {
			return Reply{Stdout: v}
		}
		close(started)
		<-ctx.Done()
		return Reply{Err: ctx.Err()}
	}

	ctx := context.WithValue(context.Background(), ctxKey{}, "from ctx")
	if out, err := combined(ctx, f, cmd("kubectl", "get")); out != "from ctx" || err != nil {
		t.Errorf("Combined = %q, %v; want the context value", out, err)
	}
	cctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	if err := f.Run(cctx, cmd("kubectl", "wait"), nil, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("Run = %v, want context.Canceled from the script", err)
	}
	if scripted != 0 {
		t.Errorf("Script was asked %d times for Run, want 0", scripted)
	}
	stdin, stdout, stderr := files(t)
	if code, err := f.Attach(cmd("bash"), stdin, stdout, stderr); code != 9 || err != nil || scripted != 1 {
		t.Errorf("Attach = %d, %v (Script asked %d times); want 9, nil, 1", code, err, scripted)
	}
}

// TestFakeNoAttach: with NoAttach set, Attach records the call and fails with an error
// naming it, without asking Script and whatever files it was handed.
func TestFakeNoAttach(t *testing.T) {
	scripted := 0
	f := &Fake{NoAttach: true, Script: func(int, Call) Reply { scripted++; return Reply{} }}
	stdin, stdout, stderr := files(t)
	code, err := f.Attach(cmd("kubectl", "exec", "-it", "web"), stdin, stdout, stderr)
	if code != 0 || err == nil || err.Error() != "runnertest: unexpected Attach: kubectl exec -it web" {
		t.Errorf("Attach = %d, %v; want 0 and the unexpected-Attach error", code, err)
	}
	if _, err := f.Attach(cmd("bash"), nil, nil, nil); err == nil || !strings.Contains(err.Error(), "unexpected Attach: bash") {
		t.Errorf("Attach with nil files = %v, want the unexpected-Attach error", err)
	}
	calls := f.Calls()
	if len(calls) != 2 || !calls[0].Attach || calls[0].String() != "kubectl exec -it web" {
		t.Errorf("recorded %+v, want both Attach calls", calls)
	}
	if scripted != 0 {
		t.Errorf("Script was asked %d times, want 0", scripted)
	}
	if err := f.Run(context.Background(), cmd("kubectl", "get"), nil, nil); err != nil {
		t.Errorf("Run with NoAttach = %v, want nil", err)
	}
}

// TestCallHasTokenAndHasTokens: whole tokens only; HasTokens wants the order but not
// adjacency; no tokens is true; a repeated token needs two matches.
func TestCallHasTokenAndHasTokens(t *testing.T) {
	c := Call{Argv: []string{"kubectl", "--context=prod", "auth", "can-i", "get", "pods"}}
	for _, tok := range []string{"kubectl", "auth", "pods"} {
		if !c.HasToken(tok) {
			t.Errorf("HasToken(%q) = false, want true", tok)
		}
	}
	for _, tok := range []string{"prod", "pod", "--context", ""} {
		if c.HasToken(tok) {
			t.Errorf("HasToken(%q) = true, want false (a fragment is not a token)", tok)
		}
	}
	for _, c2 := range []struct {
		tokens []string
		want   bool
	}{
		{nil, true},
		{[]string{"auth", "can-i"}, true},
		{[]string{"kubectl", "can-i", "pods"}, true},
		{[]string{"can-i", "auth"}, false},
		{[]string{"auth", "pod"}, false},
		{[]string{"pods", "pods"}, false},
		{[]string{"kubectl", "auth", "can-i", "get", "pods", "extra"}, false},
	} {
		if got := c.HasTokens(c2.tokens...); got != c2.want {
			t.Errorf("HasTokens(%q) = %v, want %v", c2.tokens, got, c2.want)
		}
	}
	if (Call{}).HasToken("x") || !(Call{}).HasTokens() {
		t.Error("an empty Call has no token, and matches no tokens")
	}
}

// TestMatch: the first matching rule answers, a call no rule matches goes to rest, a nil
// rest gives the zero Reply, and the rules are copied.
func TestMatch(t *testing.T) {
	rules := []Rule{
		{Tokens: []string{"get", "pods"}, Reply: Reply{Stdout: "pods"}},
		{Tokens: []string{"get"}, Reply: Reply{Stdout: "get"}},
	}
	s := Match(func(n int, _ Call) Reply { return Reply{Stdout: fmt.Sprintf("rest %d", n)} }, rules...)
	rules[0].Reply.Stdout = "edited after Match"
	for _, c := range []struct {
		n    int
		argv []string
		want string
	}{
		{0, []string{"kubectl", "get", "pods"}, "pods"},
		{1, []string{"kubectl", "get", "nodes"}, "get"},
		{2, []string{"kubectl", "apply"}, "rest 2"},
	} {
		if got := s(c.n, Call{Argv: c.argv}).Stdout; got != c.want {
			t.Errorf("%q answered %q, want %q", c.argv, got, c.want)
		}
	}
	if r := Match(nil, rules...)(0, Call{Argv: []string{"kubectl", "apply"}}); r != (Reply{}) {
		t.Errorf("nil rest answered %+v, want the zero Reply", r)
	}
	f := &Fake{Script: Match(nil, Rule{Tokens: []string{"rm"}, Reply: Reply{Err: errors.New("no")}})}
	if err := f.Run(context.Background(), cmd("podman", "rm", "x"), nil, nil); err == nil {
		t.Error("Match through a Fake did not answer the matching call")
	}
}

// TestRecorder: each stream is kept apart, All joins them in the order of the writes, the
// zero value is ready, and a Write copies its bytes.
func TestRecorder(t *testing.T) {
	var r Recorder
	if r.Out() != "" || r.Err() != "" || r.All() != "" {
		t.Error("a zero Recorder is not empty")
	}
	buf := []byte("one")
	if n, err := r.Stdout().Write(buf); n != 3 || err != nil {
		t.Errorf("Write = %d, %v", n, err)
	}
	copy(buf, "XXX")
	_, _ = io.WriteString(r.Stderr(), "two ")
	_, _ = io.WriteString(r.Stdout(), " three")
	if r.Out() != "one three" || r.Err() != "two " || r.All() != "onetwo  three" {
		t.Errorf("Out = %q, Err = %q, All = %q", r.Out(), r.Err(), r.All())
	}
	f := &Fake{Script: Seq(Reply{Stdout: "o", Stderr: "e"})}
	_ = f.Run(context.Background(), cmd("x"), r.Stdout(), r.Stderr())
	if !strings.HasSuffix(r.All(), "oe") {
		t.Errorf("All = %q, want it to end with the Fake's writes in order", r.All())
	}
}

// TestRecorderConcurrentStreams: two goroutines write to the two streams at once and every
// byte is accounted for. Run with DEV_RACE=1 to have the race detector check the locking.
func TestRecorderConcurrentStreams(t *testing.T) {
	var r Recorder
	const each = 500
	var wg sync.WaitGroup
	for _, w := range []struct {
		out io.Writer
		c   string
	}{{r.Stdout(), "o"}, {r.Stderr(), "e"}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				_, _ = io.WriteString(w.out, w.c)
			}
		}()
	}
	wg.Wait()
	if r.Out() != strings.Repeat("o", each) || r.Err() != strings.Repeat("e", each) {
		t.Errorf("Out has %d bytes and Err %d, want %d each", len(r.Out()), len(r.Err()), each)
	}
	if all := r.All(); len(all) != 2*each || strings.Count(all, "o") != each {
		t.Errorf("All has %d bytes, want %d with %d of each", len(all), 2*each, each)
	}
}

func TestFakeAttach(t *testing.T) {
	boom := errors.New("no tty")
	f := &Fake{Script: Seq(Reply{Code: 7}, Reply{Err: boom})}
	stdin, stdout, stderr := files(t)
	if code, err := f.Attach(cmd("bash"), stdin, stdout, stderr); code != 7 || err != nil {
		t.Errorf("Attach 0 = %d, %v; want 7, nil", code, err)
	}
	if _, err := f.Attach(cmd("bash"), stdin, stdout, stderr); !errors.Is(err, boom) {
		t.Errorf("Attach 1 = %v", err)
	}
}

// TestFakeRefusesWhatExecRefuses: a builder bug fails under the Fake as it would in
// production, and the refused call is neither recorded nor shown to the Script.
func TestFakeRefusesWhatExecRefuses(t *testing.T) {
	scripted := 0
	f := &Fake{Script: func(int, Call) Reply { scripted++; return Reply{} }}
	stdin, stdout, stderr := files(t)
	var nilFile *os.File
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	for name, err := range map[string]error{
		"empty argv":       f.Run(context.Background(), runner.Cmd{}, nil, nil),
		"malformed env":    f.Run(context.Background(), runner.Cmd{Argv: []string{"x"}, Env: []string{"hunter2"}}, nil, nil),
		"typed-nil writer": f.Run(context.Background(), cmd("x"), nilFile, nil),
		"done context":     f.Run(cancelled, cmd("x"), nil, nil),
	} {
		if err == nil {
			t.Errorf("Run with %s must be refused", name)
		}
	}
	if _, err := f.Attach(runner.Cmd{Argv: []string{"bash"}, Stdin: []byte("x")}, stdin, stdout, stderr); err == nil {
		t.Error("Attach with stdin bytes must be refused")
	}
	if _, err := f.Attach(cmd("bash"), stdin, nil, stderr); err == nil {
		t.Error("Attach with a nil file must be refused")
	}
	if n := len(f.Calls()); n != 0 || scripted != 0 {
		t.Errorf("refused calls reached the record (%d) or the Script (%d)", n, scripted)
	}
}

// TestFakeScriptMayReadCalls: the Script runs outside the lock, so a Script that looks
// at the record does not deadlock.
func TestFakeScriptMayReadCalls(t *testing.T) {
	f := &Fake{}
	f.Script = func(n int, c Call) Reply {
		calls := f.Calls()
		if len(calls) != n+1 || calls[n].String() != c.String() {
			return Reply{Err: errors.New("the Script saw a record that does not end with its own call")}
		}
		return Reply{Stdout: c.String()}
	}
	out, err := combined(context.Background(), f, cmd("kubectl", "version"))
	if err != nil || out != "kubectl version" {
		t.Errorf("Combined = %q, %v", out, err)
	}
}

// TestFakeConcurrentUse: a Fake shared by goroutines records every call once. Run with
// DEV_RACE=1 to have the race detector check the locking.
func TestFakeConcurrentUse(t *testing.T) {
	f := &Fake{Script: func(int, Call) Reply { return Reply{Stdout: "x"} }}
	const workers, each = 8, 50
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				_, _ = combined(context.Background(), f, cmd("kubectl", "get"))
			}
		}()
	}
	wg.Wait()
	if n := len(f.Calls()); n != workers*each {
		t.Errorf("recorded %d calls, want %d", n, workers*each)
	}
}

// TestCallHasAndString: Has matches inside any argv token, and String quotes as Echo
// does; a hand-built empty Call renders as nothing rather than panicking.
func TestCallHasAndString(t *testing.T) {
	c := Call{Argv: []string{"kubectl", "--context=prod", "get", "pods"}}
	if !c.Has("prod") || !c.Has("kubectl") || c.Has("staging") {
		t.Errorf("Has misreports on %v", c.Argv)
	}
	if got := (Call{Argv: []string{"echo", "hello world"}}).String(); got != "echo 'hello world'" {
		t.Errorf("String = %q", got)
	}
	if got := (Call{}).String(); got != "" {
		t.Errorf("empty Call String = %q", got)
	}
}

// TestFakeRunReplyCodeIsExitStatus: a Run whose Reply has a Code and no Err fails with an
// error that carries the code in ExitCode(), as a real *exec.ExitError does, so
// exitcode.ChildStatus reads it off a marked error; a scripted Err wins over a Code, and
// a zero Code is success.
func TestFakeRunReplyCodeIsExitStatus(t *testing.T) {
	boom := errors.New("boom")
	f := &Fake{Script: Seq(Reply{Code: 3}, Reply{Code: 3, Err: boom}, Reply{})}
	ctx := context.Background()

	err := f.Run(ctx, cmd("kubectl", "get"), nil, nil)
	if err == nil || err.Error() != "kubectl: exit status 3" {
		t.Fatalf("Run with Code 3 = %v, want %q", err, "kubectl: exit status 3")
	}
	if code, ok := exitcode.ChildStatus(exitcode.ChildExit(err)); code != 3 || !ok {
		t.Errorf("ChildStatus = %d, %v; want 3, true", code, ok)
	}
	if exitcode.Code(err) != exitcode.Failure {
		t.Errorf("an unmarked Code error is exit %d, want %d", exitcode.Code(err), exitcode.Failure)
	}
	if err := f.Run(ctx, cmd("kubectl", "get"), nil, nil); !errors.Is(err, boom) {
		t.Errorf("Run with Code and Err = %v, want the scripted Err", err)
	}
	if err := f.Run(ctx, cmd("kubectl", "get"), nil, nil); err != nil {
		t.Errorf("Run with the zero Reply = %v, want nil", err)
	}
}

// TestFakeSetup: Setup hands the Fake and the two writers to a client unchanged, the
// result passes Setup.Check, and a call through it is recorded with the same writers.
func TestFakeSetup(t *testing.T) {
	f := &Fake{}
	_, stdout, _ := files(t)
	var stderr bytes.Buffer
	s := f.Setup(stdout, &stderr)
	if s.Runner != runner.Runner(f) || s.Stdout != io.Writer(stdout) || s.Stderr != io.Writer(&stderr) {
		t.Errorf("Setup = %+v, want the Fake and the two writers as given", s)
	}
	if err := s.Check(); err != nil {
		t.Errorf("Setup.Check() = %v, want nil", err)
	}
	if err := s.Runner.Run(context.Background(), cmd("podman", "info"), s.Stdout, s.Stderr); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if c := f.Calls()[0]; c.Stdout != io.Writer(stdout) || c.Stderr != io.Writer(&stderr) {
		t.Errorf("recorded writers = %v, %v; want the Setup's", c.Stdout, c.Stderr)
	}
	if z := f.Setup(nil, nil); z.Stdout != nil || z.Stderr != nil || z.Check() != nil {
		t.Errorf("Setup(nil, nil) = %+v, want nil writers that pass Check", z)
	}
}

// recorder stands in for a test so AssertResult's failures can be read.
type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// TestAssertResult: a Result for the argv passes; a different argv fails once and shows
// both.
func TestAssertResult(t *testing.T) {
	want := []string{"podman", "secret", "ls"}
	r := &recorder{TB: t}
	AssertResult(r, runner.Result{Argv: want}, want)
	if len(r.errs) != 0 {
		t.Errorf("a matching Result failed: %q", r.errs)
	}
	AssertResult(r, runner.Result{Argv: []string{"podman", "info"}}, want)
	if len(r.errs) != 1 || !strings.Contains(r.errs[0], `"info"`) || !strings.Contains(r.errs[0], `"secret"`) {
		t.Errorf("a different argv reported %q, want one failure showing both", r.errs)
	}
}

// TestSeqThen: call n gets replies[n]; a call past the end goes to rest with the same n and
// call; a nil rest gives the zero Reply; the replies are copied.
func TestSeqThen(t *testing.T) {
	rest := func(n int, c Call) Reply { return Reply{Stdout: c.String(), Code: n} }
	replies := []Reply{{Stdout: "one"}, {Stdout: "two", Code: 7}}
	s := SeqThen(rest, replies...)
	replies[0].Stdout = "changed"
	c := Call{Argv: []string{"kubectl", "get", "pods"}}
	for n, want := range []Reply{{Stdout: "one"}, {Stdout: "two", Code: 7}, {Stdout: c.String(), Code: 2},
		{Stdout: c.String(), Code: 3}} {
		if got := s(n, c); got != want {
			t.Errorf("call %d answered %+v, want %+v", n, got, want)
		}
	}
	nilRest := SeqThen(nil, Reply{Stdout: "only"})
	if got := nilRest(0, c); got != (Reply{Stdout: "only"}) {
		t.Errorf("call 0 answered %+v, want the queued reply", got)
	}
	if got := nilRest(1, c); got != (Reply{}) {
		t.Errorf("call 1 with a nil rest answered %+v, want the zero Reply", got)
	}
	if got := SeqThen(nil)(0, c); got != (Reply{}) {
		t.Errorf("no replies and a nil rest answered %+v, want the zero Reply", got)
	}
}

// TestCallStreamed: a call a Fake recorded with os.Stdout as its stdout is streamed, and
// stays so after os.Stdout is swapped for a pipe and back; a captured call, one with no
// writer, one with os.Stderr and an attached one are not, and neither is a Call built by
// hand. It must not run in parallel, as it swaps os.Stdout.
func TestCallStreamed(t *testing.T) {
	f := &Fake{}
	ctx := context.Background()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() {
		os.Stdout = orig
		_ = r.Close()
		_ = w.Close()
	})
	os.Stdout = w
	if err := f.Run(ctx, cmd("tool", "swapped"), os.Stdout, nil); err != nil {
		t.Fatalf("Run with the swapped os.Stdout: %v", err)
	}
	os.Stdout = orig
	for _, c := range []struct {
		name   string
		stdout io.Writer
	}{
		{"a buffer", &bytes.Buffer{}},
		{"no writer", nil},
		{"os.Stderr", os.Stderr},
		{"the restored os.Stdout", os.Stdout},
	} {
		if err := f.Run(ctx, cmd("tool", c.name), c.stdout, nil); err != nil {
			t.Fatalf("Run with %s: %v", c.name, err)
		}
	}
	stdin, stdout, stderr := files(t)
	if _, err := f.Attach(cmd("tool", "attached"), stdin, stdout, stderr); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	for i, want := range []bool{true, false, false, false, true, false} {
		if got := f.Calls()[i].Streamed(); got != want {
			t.Errorf("call %d (%s): Streamed() = %v, want %v", i, f.Calls()[i], got, want)
		}
	}
	if (Call{Stdout: os.Stdout}).Streamed() {
		t.Error("a hand-built Call with Stdout os.Stdout reports Streamed() true, want false")
	}
}

// TestByKind: attached, streamed and captured calls go to their own script, each counting
// its own calls from zero; a nil script gives the zero Reply.
func TestByKind(t *testing.T) {
	named := func(name string) Script {
		return func(n int, _ Call) Reply { return Reply{Stdout: name, Code: n} }
	}
	s := ByKind(named("captured"), named("streamed"), named("attached"))
	captured := Call{Stdout: &bytes.Buffer{}}
	streamed := Call{Stdout: os.Stdout, streamed: true}
	attached := Call{Attach: true}
	for i, c := range []struct {
		call Call
		want Reply
	}{
		{captured, Reply{Stdout: "captured", Code: 0}},
		{streamed, Reply{Stdout: "streamed", Code: 0}},
		{attached, Reply{Stdout: "attached", Code: 0}},
		{captured, Reply{Stdout: "captured", Code: 1}},
		{captured, Reply{Stdout: "captured", Code: 2}},
		{attached, Reply{Stdout: "attached", Code: 1}},
		{streamed, Reply{Stdout: "streamed", Code: 1}},
	} {
		// The first argument is the Fake's own count, which ByKind ignores.
		if got := s(100+i, c.call); got != c.want {
			t.Errorf("call %d answered %+v, want %+v", i, got, c.want)
		}
	}
	nils := ByKind(nil, nil, nil)
	for _, c := range []Call{captured, streamed, attached} {
		if got := nils(0, c); got != (Reply{}) {
			t.Errorf("nil script answered %+v, want the zero Reply", got)
		}
	}
}

// TestByKindOnAFake: a Fake sends Run with a buffer, Run with os.Stdout and Attach to the
// three scripts, as Call.Streamed and Call.Attach record them.
func TestByKindOnAFake(t *testing.T) {
	f := &Fake{Script: ByKind(
		Seq(Reply{Stdout: "captured\n"}),
		Seq(Reply{Err: errors.New("streamed script")}),
		Seq(Reply{Code: 5}),
	)}
	var buf bytes.Buffer
	if err := f.Run(context.Background(), runner.Cmd{Argv: []string{"tool", "a"}}, &buf, nil); err != nil {
		t.Fatalf("captured Run: %v", err)
	}
	if buf.String() != "captured\n" {
		t.Errorf("captured Run wrote %q, want the captured reply", buf.String())
	}
	stdin, stdout, stderr := files(t)
	code, err := f.Attach(cmd("tool", "b"), stdin, stdout, stderr)
	if err != nil || code != 5 {
		t.Errorf("Attach = %d, %v, want 5 and nil", code, err)
	}
	// os.Stdout takes the streamed script, which answers with an error so nothing is written
	// to the real stream.
	err = f.Run(context.Background(), runner.Cmd{Argv: []string{"tool", "c"}}, os.Stdout, nil)
	if err == nil || err.Error() != "streamed script" {
		t.Errorf("streamed Run = %v, want the error of the streamed script", err)
	}
	calls := f.Calls()
	if len(calls) != 3 || calls[0].Streamed() || calls[1].Streamed() || !calls[2].Streamed() {
		t.Errorf("Streamed() over the record = %v, want false, false, true", calls)
	}
}

// TestByKindConcurrent: concurrent calls of one kind each get a distinct count, so the
// script is safe for concurrent use; meaningful under DEV_RACE=1.
func TestByKindConcurrent(t *testing.T) {
	s := ByKind(func(n int, _ Call) Reply { return Reply{Code: n} }, nil, nil)
	const calls = 50
	seen := make([]bool, calls)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range calls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := s(0, Call{Stdout: &bytes.Buffer{}})
			mu.Lock()
			seen[r.Code] = true
			mu.Unlock()
		}()
	}
	wg.Wait()
	for n, ok := range seen {
		if !ok {
			t.Errorf("count %d was never handed out", n)
		}
	}
}

// TestFakeCallsWith: the recorded calls that hold every token in order, as copies, in
// arrival order; no match gives an empty result and no tokens gives every call.
func TestFakeCallsWith(t *testing.T) {
	f := &Fake{}
	for _, argv := range [][]string{
		{"kubectl", "get", "pods"},
		{"kubectl", "delete", "pods", "x"},
		{"kubectl", "get", "namespace", "prod"},
		{"kubectl", "pods", "get"},
	} {
		if err := f.Run(context.Background(), runner.Cmd{Argv: argv}, nil, nil); err != nil {
			t.Fatalf("Run %q: %v", argv, err)
		}
	}
	got := f.CallsWith("get", "pods")
	if len(got) != 1 || got[0].String() != "kubectl get pods" {
		t.Errorf("CallsWith(get, pods) = %v, want the one call in that order", got)
	}
	if got := f.CallsWith("pods"); len(got) != 3 {
		t.Errorf("CallsWith(pods) = %d calls, want 3", len(got))
	}
	if got := f.CallsWith("apply"); len(got) != 0 {
		t.Errorf("CallsWith(apply) = %v, want none", got)
	}
	if got := f.CallsWith(); len(got) != 4 {
		t.Errorf("CallsWith() = %d calls, want every call", len(got))
	}
	got = f.CallsWith("delete")
	got[0].Argv[0] = "changed"
	if f.Calls()[1].Argv[0] != "kubectl" {
		t.Error("editing a returned call changed the record")
	}
}

// TestCallNameAndArgs: the program and its arguments, with none for a call with no argv and
// nothing for a call with only a program.
func TestCallNameAndArgs(t *testing.T) {
	for _, c := range []struct {
		argv     []string
		wantName string
		wantArgs []string
	}{
		{[]string{"kubectl", "get", "pods"}, "kubectl", []string{"get", "pods"}},
		{[]string{"kubectl"}, "kubectl", nil},
		{nil, "", nil},
	} {
		call := Call{Argv: c.argv}
		if got := call.Name(); got != c.wantName {
			t.Errorf("Name() of %q = %q, want %q", c.argv, got, c.wantName)
		}
		if got := call.Args(); !slices.Equal(got, c.wantArgs) || (got == nil) != (c.wantArgs == nil) {
			t.Errorf("Args() of %q = %q, want %q", c.argv, got, c.wantArgs)
		}
	}
}

// TestCallKindAndCaptured: a Fake records each way a call can run, and Kind names it with
// "+stdin" and then "+env" when it carried them (an empty stdin counts); Captured is true
// only for a Run that was neither streamed nor attached; a hand-built Call is captured.
func TestCallKindAndCaptured(t *testing.T) {
	f := &Fake{}
	ctx := context.Background()
	var buf bytes.Buffer
	env := []string{"A=1"}
	for _, c := range []struct {
		cmd runner.Cmd
		out io.Writer
	}{
		{runner.Cmd{Argv: []string{"t", "0"}}, &buf},
		{runner.Cmd{Argv: []string{"t", "1"}, Stdin: []byte{}}, &buf},
		{runner.Cmd{Argv: []string{"t", "2"}}, os.Stdout},
		{runner.Cmd{Argv: []string{"t", "3"}, Stdin: []byte("x")}, os.Stdout},
		{runner.Cmd{Argv: []string{"t", "4"}, Env: env}, os.Stdout},
		{runner.Cmd{Argv: []string{"t", "5"}, Stdin: []byte("x"), Env: env}, os.Stdout},
		{runner.Cmd{Argv: []string{"t", "6"}, Env: env}, &buf},
	} {
		if err := f.Run(ctx, c.cmd, c.out, nil); err != nil {
			t.Fatalf("Run %q: %v", c.cmd.Argv, err)
		}
	}
	stdin, stdout, stderr := files(t)
	if _, err := f.Attach(runner.Cmd{Argv: []string{"t", "7"}}, stdin, stdout, stderr); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	if _, err := f.Attach(runner.Cmd{Argv: []string{"t", "8"}, Env: env}, stdin, stdout, stderr); err != nil {
		t.Fatalf("Attach with env: %v", err)
	}
	wantKinds := []string{"captured", "captured+stdin", "streamed", "streamed+stdin", "streamed+env",
		"streamed+stdin+env", "captured+env", "attached", "attached+env"}
	wantCaptured := []bool{true, true, false, false, false, false, true, false, false}
	calls := f.Calls()
	for i, c := range calls {
		if got := c.Kind(); got != wantKinds[i] {
			t.Errorf("call %d Kind() = %q, want %q", i, got, wantKinds[i])
		}
		if got := c.Captured(); got != wantCaptured[i] {
			t.Errorf("call %d Captured() = %v, want %v", i, got, wantCaptured[i])
		}
	}
	if got := (Call{Stdout: os.Stdout}).Kind(); got != "captured" {
		t.Errorf("a hand-built Call has Kind() = %q, want captured", got)
	}
}

// TestCallHasPrefix: the argv must start with the tokens, whole tokens only; no tokens is
// true; more tokens than the argv is false.
func TestCallHasPrefix(t *testing.T) {
	c := Call{Argv: []string{"kubectl", "get", "pods"}}
	for _, p := range []struct {
		prefix []string
		want   bool
	}{
		{nil, true},
		{[]string{"kubectl"}, true},
		{[]string{"kubectl", "get"}, true},
		{[]string{"kubectl", "get", "pods"}, true},
		{[]string{"kubect"}, false},
		{[]string{"get"}, false},
		{[]string{"kubectl", "get", "pods", "-n"}, false},
	} {
		if got := c.HasPrefix(p.prefix...); got != p.want {
			t.Errorf("HasPrefix(%q) = %v, want %v", p.prefix, got, p.want)
		}
	}
	if (Call{}).HasPrefix("kubectl") || !(Call{}).HasPrefix() {
		t.Error("a Call with no argv must hold no prefix but the empty one")
	}
}

// TestFakeLast: the last recorded call as a copy, and the zero Call when there is none.
func TestFakeLast(t *testing.T) {
	f := &Fake{}
	if got := f.Last(); !SameCalls([]Call{got}, []Call{{}}) || got.Argv != nil {
		t.Errorf("Last() of no calls = %+v, want the zero Call", got)
	}
	for _, argv := range [][]string{{"a"}, {"b", "x"}} {
		if err := f.Run(context.Background(), runner.Cmd{Argv: argv}, nil, nil); err != nil {
			t.Fatalf("Run: %v", err)
		}
	}
	got := f.Last()
	if got.Name() != "b" {
		t.Errorf("Last() = %q, want the call of b", got)
	}
	got.Argv[0] = "changed"
	if f.Last().Name() != "b" {
		t.Error("editing the returned call changed the record")
	}
}

// TestFakeDump: one numbered line per call from 0, with its kind and quoted argv; stdin and
// env are never shown; no calls give an empty text.
func TestFakeDump(t *testing.T) {
	f := &Fake{}
	if got := f.Dump(); got != "" {
		t.Errorf("Dump() of no calls = %q, want empty", got)
	}
	var buf bytes.Buffer
	ctx := context.Background()
	_ = f.Run(ctx, runner.Cmd{Argv: []string{"podman", "run", "a b"}}, &buf, nil)
	_ = f.Run(ctx, runner.Cmd{Argv: []string{"podman", "secret", "create"}, Stdin: []byte("hunter2"),
		Env: []string{"TOKEN=hunter3"}}, os.Stdout, nil)
	want := "0. captured podman run 'a b'\n1. streamed+stdin+env podman secret create\n"
	if got := f.Dump(); got != want {
		t.Errorf("Dump() = %q, want %q", got, want)
	}
	if strings.Contains(f.Dump(), "hunter") {
		t.Error("Dump shows stdin or env")
	}
}

// TestSameCalls: Argv, Stdin and Env are compared in order; the writers and the kind are
// not; lists of another length or order differ; nil and empty are alike.
func TestSameCalls(t *testing.T) {
	a := []Call{{Argv: []string{"x", "1"}, Stdin: []byte("s"), Env: []string{"K=V"}}, {Argv: []string{"y"}}}
	same := []Call{{Argv: []string{"x", "1"}, Stdin: []byte("s"), Env: []string{"K=V"}, Stdout: os.Stdout,
		streamed: true}, {Argv: []string{"y"}, Attach: true}}
	for _, c := range []struct {
		name string
		b    []Call
		want bool
	}{
		{"the same calls with other writers and kinds", same, true},
		{"a shorter list", a[:1], false},
		{"another order", []Call{a[1], a[0]}, false},
		{"another argv", []Call{{Argv: []string{"x", "2"}, Stdin: []byte("s"), Env: []string{"K=V"}}, a[1]}, false},
		{"another stdin", []Call{{Argv: []string{"x", "1"}, Env: []string{"K=V"}}, a[1]}, false},
		{"another env", []Call{{Argv: []string{"x", "1"}, Stdin: []byte("s")}, a[1]}, false},
	} {
		if got := SameCalls(a, c.b); got != c.want {
			t.Errorf("%s: SameCalls = %v, want %v", c.name, got, c.want)
		}
	}
	if !SameCalls(nil, []Call{}) || !SameCalls(nil, nil) {
		t.Error("no calls and an empty list must be alike")
	}
}

// TestExit: the error has the test's message and the status, read by exitcode.ChildStatus
// once marked and by errors.As through a wrapper.
func TestExit(t *testing.T) {
	err := Exit("engine said no", 3)
	if err.Error() != "engine said no" {
		t.Errorf("Error() = %q, want the test's message", err.Error())
	}
	if code, ok := exitcode.ChildStatus(exitcode.ChildExit(fmt.Errorf("wrapped: %w", err))); !ok || code != 3 {
		t.Errorf("ChildStatus = %d, %v, want 3, true", code, ok)
	}
	var st interface{ ExitCode() int }
	if !errors.As(fmt.Errorf("wrapped: %w", err), &st) || st.ExitCode() != 3 {
		t.Error("the status is not found through a wrapper")
	}
}

// TestAsExit: nil stays nil, an error that carries a status is returned as it is (one from
// Exit or exitcode.Exited, wrapped or not), and any other is exit 1 with its text.
func TestAsExit(t *testing.T) {
	if AsExit(nil) != nil {
		t.Error("AsExit(nil) is not nil")
	}
	own := Exit("own", 4)
	if got := AsExit(own); got != own {
		t.Errorf("AsExit(Exit) = %v, want it unchanged", got)
	}
	wrapped := fmt.Errorf("wrapped: %w", exitcode.Exited("tool", 9))
	if got := AsExit(wrapped); got != wrapped {
		t.Errorf("AsExit(wrapped Exited) = %v, want it unchanged", got)
	}
	cause := errors.New("plain")
	got := AsExit(cause)
	var st interface{ ExitCode() int }
	if !errors.As(got, &st) || st.ExitCode() != 1 || got.Error() != "plain" {
		t.Errorf("AsExit(plain) = %v, want exit 1 with the text plain", got)
	}
	if !errors.Is(got, cause) || errors.Unwrap(got) != cause {
		t.Errorf("AsExit(plain) = %v, want the cause kept for errors.Is and Unwrap", got)
	}
	if errors.Unwrap(Exit("own", 2)) != nil {
		t.Error("Exit wraps a cause, want none")
	}
}

// TestFail: the text goes to both streams and the error carries a status; a nil error is a
// failure by Code 1.
func TestFail(t *testing.T) {
	r := Fail("no such container\n", Exit("boom", 125))
	var st interface{ ExitCode() int }
	if r.Stdout != "no such container\n" || r.Stderr != "no such container\n" ||
		!errors.As(r.Err, &st) || st.ExitCode() != 125 || r.Code != 0 {
		t.Errorf("Fail = %+v, want the text on both streams and exit 125", r)
	}
	cause := errors.New("plain")
	if r := Fail("x", cause); !errors.As(r.Err, &st) || st.ExitCode() != 1 || !errors.Is(r.Err, cause) {
		t.Errorf("Fail with a plain error = %+v, want exit 1 that keeps the cause", r)
	}
	if r := Fail("x", nil); r.Err != nil || r.Code != 1 || r.Stderr != "x" {
		t.Errorf("Fail with a nil error = %+v, want Code 1", r)
	}
}

// TestFailFrom: calls before from answer as rest does (the zero Reply with a nil rest), and
// every call from index from on fails with the text of err on both streams.
func TestFailFrom(t *testing.T) {
	boom := Exit("boom", 2)
	rest := Seq(Reply{Stdout: "ok0"}, Reply{Stdout: "ok1"})
	s := FailFrom(rest, 1, boom)
	c := Call{}
	if got := s(0, c); got != (Reply{Stdout: "ok0"}) {
		t.Errorf("call 0 answered %+v, want rest's answer", got)
	}
	for _, n := range []int{1, 2, 9} {
		if got := s(n, c); got != Fail("boom", boom) {
			t.Errorf("call %d answered %+v, want the failure", n, got)
		}
	}
	if got := FailFrom(nil, 1, boom)(0, c); got != (Reply{}) {
		t.Errorf("a nil rest answered %+v before from, want the zero Reply", got)
	}
}

// combined runs c with stdout and stderr merged into one string, in arrival order.
func combined(ctx context.Context, r runner.Runner, c runner.Cmd) (string, error) {
	var buf bytes.Buffer
	err := r.Run(ctx, c, &buf, &buf)
	return buf.String(), err
}

// split runs c with each stream captured on its own.
func split(ctx context.Context, r runner.Runner, c runner.Cmd) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	err = r.Run(ctx, c, &out, &errOut)
	return out.String(), errOut.String(), err
}
