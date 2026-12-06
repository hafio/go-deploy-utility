package clientcore_test

import (
	"bytes"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// events records what an attached session does around the child, in order: the console
// seam, the Ctrl-C seam, the runner call (a fake's script adds "attach") and both restores.
type events struct {
	log []string
	vt  []*os.File
}

func (e *events) enableVT(f *os.File) (bool, func()) {
	e.log = append(e.log, "vt")
	e.vt = append(e.vt, f)
	return true, func() { e.log = append(e.log, "vt restored") }
}

func (e *events) catchInterrupt() func() {
	e.log = append(e.log, "catch")
	return func() { e.log = append(e.log, "catch restored") }
}

// sessionCore is a Core for program "podman" with one flag and one env entry over setup,
// with both terminal seams recording into ev.
func sessionCore(t *testing.T, setup runner.Setup, ev *events) clientcore.Core {
	t.Helper()
	c, err := clientcore.NewWith(setup, "podman", []string{"--remote"}, []string{"CONTAINER_HOST=ssh://h"},
		clock(time.Millisecond), notTerminal)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c.WithTermSeams(ev.enableVT, ev.catchInterrupt)
}

// sessionFake is a fake that records "attach" into ev when the runner is called and then
// answers with reply.
func sessionFake(ev *events, reply runnertest.Reply) *runnertest.Fake {
	return &runnertest.Fake{Script: func(int, runnertest.Call) runnertest.Reply {
		ev.log = append(ev.log, "attach")
		return reply
	}}
}

// sessionOptions is an interactive session on three open files that are no terminal.
func sessionOptions(t *testing.T) runner.AttachOptions {
	t.Helper()
	return runner.AttachOptions{Stdin: true, TTY: true, In: tempFile(t), Out: tempFile(t), Err: tempFile(t)}
}

var execArgs = clientcore.Cmd{Args: []string{"exec", "-it", "web", "sh"}}

// TestAttachSuccessCarriesCode: a session that ran is a nil error whatever its code; the
// code is Result.ExitCode, the Result describes the command and measures it, and the
// runner got the argv, the env and the three files.
func TestAttachSuccessCarriesCode(t *testing.T) {
	for _, code := range []int{0, 7} {
		var ev events
		fake := sessionFake(&ev, runnertest.Reply{Code: code})
		c := sessionCore(t, fake.Setup(nil, nil), &ev)
		res, err := c.Attach("podman exec", execArgs, sessionOptions(t))
		if err != nil {
			t.Fatalf("code %d: Attach = %v, want a nil error for a session that ran", code, err)
		}
		want := []string{"podman", "--remote", "exec", "-it", "web", "sh"}
		runnertest.AssertResult(t, res, want)
		if res.ExitCode != code || res.Stdin != -1 || res.Duration != time.Millisecond ||
			!slices.Equal(res.EnvKeys, []string{"CONTAINER_HOST"}) {
			t.Errorf("code %d: Result = %+v, want code %d, stdin -1, 1ms and the env key", code, res, code)
		}
		calls := fake.Calls()
		if len(calls) != 1 || !calls[0].Attach || !slices.Equal(calls[0].Argv, want) ||
			!slices.Equal(calls[0].Env, []string{"CONTAINER_HOST=ssh://h"}) {
			t.Errorf("code %d: calls = %+v, want one Attach with the argv and the env", code, calls)
		}
	}
}

// TestAttachRefusesTTYWithoutStdin: a terminal without input is refused as not started
// before anything is touched: no runner call, no console change, no signal sink.
func TestAttachRefusesTTYWithoutStdin(t *testing.T) {
	var ev events
	fake := sessionFake(&ev, runnertest.Reply{})
	c := sessionCore(t, fake.Setup(nil, nil), &ev)
	o := sessionOptions(t)
	o.Stdin = false
	res, err := c.Attach("podman exec", execArgs, o)
	e := asError(t, err)
	if !errors.Is(err, runner.ErrNotStarted) || e.Code != -1 || e.Op != "podman exec" {
		t.Errorf("err = %+v, want ErrNotStarted, code -1 and the op", e)
	}
	if res.ExitCode != -1 || len(fake.Calls()) != 0 || len(ev.log) != 0 {
		t.Errorf("ExitCode %d, calls %d, events %v; want -1, none and none", res.ExitCode, len(fake.Calls()), ev.log)
	}
	runnertest.AssertResult(t, res, []string{"podman", "--remote", "exec", "-it", "web", "sh"})
}

// TestAttachRefusesMissingFile: each of the three files missing, and stdin bytes on the
// Cmd, are refused as not started before anything is touched.
func TestAttachRefusesMissingFile(t *testing.T) {
	for _, tt := range []struct {
		name string
		k    clientcore.Cmd
		edit func(*runner.AttachOptions)
	}{
		{"no In", execArgs, func(o *runner.AttachOptions) { o.In = nil }},
		{"no Out", execArgs, func(o *runner.AttachOptions) { o.Out = nil }},
		{"no Err", execArgs, func(o *runner.AttachOptions) { o.Err = nil }},
		{"Cmd.Stdin", clientcore.Cmd{Args: execArgs.Args, Stdin: []byte("hunter2")}, func(*runner.AttachOptions) {}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var ev events
			fake := sessionFake(&ev, runnertest.Reply{})
			c := sessionCore(t, fake.Setup(nil, nil), &ev)
			o := sessionOptions(t)
			tt.edit(&o)
			res, err := c.Attach("podman exec", tt.k, o)
			if e := asError(t, err); !errors.Is(err, runner.ErrNotStarted) || e.Code != -1 {
				t.Errorf("err = %+v, want ErrNotStarted and code -1", e)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("the error shows the stdin bytes: %v", err)
			}
			if res.ExitCode != -1 || len(fake.Calls()) != 0 || len(ev.log) != 0 {
				t.Errorf("ExitCode %d, calls %d, events %v; want -1, none and none", res.ExitCode, len(fake.Calls()),
					ev.log)
			}
		})
	}
}

// TestAttachNeverStartedIsErrNotStarted: an error from Runner.Attach (a missing binary)
// means the session never ran: ErrNotStarted, code -1, the cause reachable, the Result
// with code -1 and a measured Duration.
func TestAttachNeverStartedIsErrNotStarted(t *testing.T) {
	var ev events
	cause := errors.New("podman: not found on PATH")
	c := sessionCore(t, sessionFake(&ev, runnertest.Reply{Err: cause}).Setup(nil, nil), &ev)
	res, err := c.Attach("podman exec", execArgs, sessionOptions(t))
	e := asError(t, err)
	if !errors.Is(err, runner.ErrNotStarted) || !errors.Is(err, cause) || e.Code != -1 || e.Op != "podman exec" {
		t.Errorf("err = %+v, want ErrNotStarted, the cause, code -1 and the op", e)
	}
	if res.ExitCode != -1 || res.Duration != time.Millisecond {
		t.Errorf("Result = %+v, want code -1 and 1ms", res)
	}
}

// TestAttachRestoresInterruptAndConsole: the console is set first, then the interrupt
// catcher, then the runner is called, and the catcher is removed before the console is put
// back, on the error path too; without a terminal the console is left alone, and with one
// it is the Out file that is set.
func TestAttachRestoresInterruptAndConsole(t *testing.T) {
	for _, tt := range []struct {
		name  string
		tty   bool
		reply runnertest.Reply
		want  []string
	}{
		{"success", true, runnertest.Reply{Code: 3},
			[]string{"vt", "catch", "attach", "catch restored", "vt restored"}},
		{"error", true, runnertest.Reply{Err: errors.New("never ran")},
			[]string{"vt", "catch", "attach", "catch restored", "vt restored"}},
		{"no terminal", false, runnertest.Reply{},
			[]string{"catch", "attach", "catch restored"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var ev events
			c := sessionCore(t, sessionFake(&ev, tt.reply).Setup(nil, nil), &ev)
			o := sessionOptions(t)
			o.TTY = tt.tty
			_, _ = c.Attach("podman exec", execArgs, o)
			if !slices.Equal(ev.log, tt.want) {
				t.Errorf("events = %v, want %v", ev.log, tt.want)
			}
			if tt.tty && (len(ev.vt) != 1 || ev.vt[0] != o.Out) {
				t.Errorf("the console seam got %v, want the Out file alone", ev.vt)
			}
			if !tt.tty && len(ev.vt) != 0 {
				t.Errorf("the console seam was called without a terminal: %v", ev.vt)
			}
		})
	}
}

// TestAttachUnderEchoTouchesNothing: under Echo, value, pointer or behind a wrapper that
// names it, the command is printed and reported as code 0, and neither the console nor
// the Ctrl-C seam is called.
func TestAttachUnderEchoTouchesNothing(t *testing.T) {
	for _, tt := range []struct {
		name string
		echo func(*bytes.Buffer) runner.Runner
	}{
		{"value", func(b *bytes.Buffer) runner.Runner { return runner.Echo{W: b} }},
		{"pointer", func(b *bytes.Buffer) runner.Runner { return &runner.Echo{W: b} }},
		{"wrapped", func(b *bytes.Buffer) runner.Runner { return wrapped{runner.Echo{W: b}} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var ev events
			var printed bytes.Buffer
			c := sessionCore(t, runner.Setup{Runner: tt.echo(&printed)}, &ev)
			res, err := c.Attach("podman exec", execArgs, sessionOptions(t))
			if err != nil || res.ExitCode != 0 {
				t.Errorf("Attach = %+v, %v; want code 0 and a nil error", res, err)
			}
			if len(ev.log) != 0 {
				t.Errorf("events = %v, want none under Echo", ev.log)
			}
			if !strings.HasPrefix(printed.String(), "+ podman --remote exec -it web sh") {
				t.Errorf("echoed %q, want the command line", printed.String())
			}
		})
	}
}
