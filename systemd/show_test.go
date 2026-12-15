package systemd_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
	"github.com/hafio/go-deploy-utility/systemd"
)

// assertPlainFailure fails t unless err is a failure that ran (code 1 here) and is none of
// the kinds a method marks: a refusal of the engine, say, is something else.
func assertPlainFailure(t *testing.T, err error) {
	t.Helper()
	e := asError(t, err)
	if e.Kind != nil || e.Code != 1 || e.Stderr != "denied\n" || e.Err == nil {
		t.Errorf("Error = %+v, want a plain failure with code 1, the stderr and the cause kept", e)
	}
	for _, k := range []error{runner.ErrRefused, runner.ErrNotFound, runner.ErrUnanswered, runner.ErrTimedOut,
		runner.ErrUnsupported, runner.ErrNoContext, runner.ErrPartial, runner.ErrNotStarted} {
		if errors.Is(err, k) {
			t.Errorf("err = %v, is of kind %v, want a plain failure", err, k)
		}
	}
}

// failed is the reply of a command that exits 1 with a reason on stderr.
var failed = runnertest.Reply{Stderr: "denied\n", Code: 1}

// TestShowDecodesProperties: K=V lines split at the first '=', so a value holding '=' and
// an empty value survive; CRLF is dropped, and a line with no '=' or no key is skipped.
func TestShowDecodesProperties(t *testing.T) {
	out := "Id=" + unit + "\nDescription=a=b=c\nEmpty=\nnot a property\r\nCRLF=x\r\n=nokey\n\n"
	r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
	got, res, err := r.client.Show(context.Background(), unit, systemd.ShowOptions{}, "Id", "Description", "Empty", "CRLF")
	if err != nil {
		t.Fatalf("Show: %v", err)
	}
	want := map[string]string{"Id": unit, "Description": "a=b=c", "Empty": "", "CRLF": "x"}
	if !maps.Equal(got, want) {
		t.Errorf("Show = %q, want %q", got, want)
	}
	assertCall(t, r, res, systemctlArgv(true, "show", unit, "-p", "Id", "-p", "Description", "-p", "Empty", "-p", "CRLF"))
}

// TestShowSystemDropsUser: System reads the system manager, with no --user, even on a
// client built for the user manager; without it the client's own manager is read.
func TestShowSystemDropsUser(t *testing.T) {
	for _, tt := range []struct {
		name   string
		user   bool
		system bool
		want   []string
	}{
		{"user client", true, false, systemctlArgv(true, "show", unit, "-p", "Id")},
		{"user client, System", true, true, systemctlArgv(false, "show", unit, "-p", "Id")},
		{"system client", false, false, systemctlArgv(false, "show", unit, "-p", "Id")},
		{"system client, System", false, true, systemctlArgv(false, "show", unit, "-p", "Id")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.user, runnertest.Seq(runnertest.Reply{Stdout: "Id=x\n"}))
			_, res, err := r.client.Show(context.Background(), unit, systemd.ShowOptions{System: tt.system}, "Id")
			if err != nil {
				t.Fatalf("Show: %v", err)
			}
			assertCall(t, r, res, tt.want)
		})
	}
}

// TestShowEmptyManagerUnit: unit "" names no unit, so the manager itself is read.
func TestShowEmptyManagerUnit(t *testing.T) {
	for _, system := range []bool{false, true} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: "Version=255\n"}))
		got, res, err := r.client.Show(context.Background(), "", systemd.ShowOptions{System: system}, "Version")
		if err != nil || got["Version"] != "255" {
			t.Fatalf("Show = %q, %v; want the version", got, err)
		}
		assertCall(t, r, res, systemctlArgv(!system, "show", "-p", "Version"))
	}
}

// TestShowNothingPrintedIsUnanswered: no output, blank lines and lines that are no K=V are
// ErrUnanswered, not an empty map, with a hint on what to check.
func TestShowNothingPrintedIsUnanswered(t *testing.T) {
	for _, out := range []string{"", "\n\n", "not a property\n", "=nokey\n"} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
		got, _, err := r.client.Show(context.Background(), unit, systemd.ShowOptions{}, "Id")
		if got != nil || !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("Show(%q) = %q, %v; want nil and ErrUnanswered", out, got, err)
			continue
		}
		if e := asError(t, err); e.Code != 0 || !strings.Contains(err.Error(), "check the unit name") {
			t.Errorf("Show(%q) Error = %+v, want code 0 and a hint", out, e)
		}
	}
}

// TestShowRefusesBadProperty: no property, an empty one and one outside [A-Za-z0-9]
// are ErrNotStarted with no command run, and the property is not shown.
func TestShowRefusesBadProperty(t *testing.T) {
	for name, props := range map[string][]string{
		"none":         nil,
		"empty":        {""},
		"assignment":   {"Id=x"},
		"whitespace":   {"a b"},
		"second bad":   {"Id", "bad-name"},
		"control char": {"Id\n"},
		"non-ASCII":    {"Id\u00e9"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, true, nil)
			got, res, err := r.client.Show(context.Background(), unit, systemd.ShowOptions{}, props...)
			if got != nil {
				t.Errorf("Show = %q, want nil", got)
			}
			assertRefused(t, r, res, err)
			for _, p := range props {
				if p != "" && strings.Contains(err.Error(), p) {
					t.Errorf("err = %q, which shows the property %q", err, p)
				}
			}
		})
	}
}

// TestReadsRefuseBadUnit: Show (for a named unit), LoadState and NRestarts refuse a bad
// unit name, an empty one too for the last two, with no command run.
func TestReadsRefuseBadUnit(t *testing.T) {
	ctx := context.Background()
	reads := map[string]func(*systemd.Client, string) (runner.Result, error){
		"Show": func(c *systemd.Client, u string) (runner.Result, error) {
			_, res, err := c.Show(ctx, u, systemd.ShowOptions{}, "Id")
			return res, err
		},
		"LoadState": func(c *systemd.Client, u string) (runner.Result, error) {
			_, res, err := c.LoadState(ctx, u)
			return res, err
		},
		"NRestarts": func(c *systemd.Client, u string) (runner.Result, error) {
			_, res, err := c.NRestarts(ctx, u)
			return res, err
		},
	}
	for read, call := range reads {
		for name, bad := range badUnits() {
			if read == "Show" && bad == "" {
				continue // Show reads the manager for an empty unit
			}
			t.Run(read+" "+name, func(t *testing.T) {
				r := newRig(t, true, nil)
				res, err := call(r.client, bad)
				assertRefused(t, r, res, err)
			})
		}
	}
}

// TestShowFailureIsAPlainFailure: a show that ran and exited non-zero is a plain failure
// with the code, the stderr and the cause, in Show, LoadState and NRestarts alike.
func TestShowFailureIsAPlainFailure(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, true, func(int, runnertest.Call) runnertest.Reply { return failed })
	_, res, err := r.client.Show(ctx, unit, systemd.ShowOptions{}, "Id")
	assertPlainFailure(t, err)
	if res.ExitCode != 1 {
		t.Errorf("Result.ExitCode = %d, want 1", res.ExitCode)
	}
	_, _, err = r.client.LoadState(ctx, unit)
	assertPlainFailure(t, err)
	_, _, err = r.client.NRestarts(ctx, unit)
	assertPlainFailure(t, err)
}

// TestLoadStateWrapsShow: LoadState is a Show of that one property and returns the word;
// an empty or missing word is ErrUnanswered.
func TestLoadStateWrapsShow(t *testing.T) {
	ctx := context.Background()
	for _, word := range []string{"loaded", "not-found", "masked"} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: "LoadState=" + word + "\n"}))
		got, res, err := r.client.LoadState(ctx, unit)
		if err != nil || got != word {
			t.Fatalf("LoadState = %q, %v; want %q", got, err, word)
		}
		assertCall(t, r, res, systemctlArgv(true, "show", unit, "-p", "LoadState"))
	}
	for _, out := range []string{"LoadState=\n", "Other=x\n", ""} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
		got, _, err := r.client.LoadState(ctx, unit)
		if got != "" || !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("LoadState(%q) = %q, %v; want no word and ErrUnanswered", out, got, err)
		}
	}
}

// TestSystemctlNRestarts carries solmq-conn-util's TestSystemctlNRestarts cases onto the
// client: the argv for each manager asks for LoadState and NRestarts in one call, and the
// counts parse.
func TestSystemctlNRestarts(t *testing.T) {
	for _, user := range []bool{true, false} {
		for out, want := range map[string]int{
			"LoadState=loaded\nNRestarts=7\n":      7,
			"LoadState=loaded\nNRestarts=0\n":      0,
			"NRestarts=12\r\nLoadState=loaded\r\n": 12,
		} {
			r := newRig(t, user, runnertest.Seq(runnertest.Reply{Stdout: out}))
			got, res, err := r.client.NRestarts(context.Background(), unit)
			if err != nil || got != want {
				t.Fatalf("NRestarts(%q) = %d, %v; want %d", out, got, err, want)
			}
			assertCall(t, r, res, systemctlArgv(user, "show", unit, "-p", "LoadState", "-p", "NRestarts"))
		}
	}
}

// TestNRestartsParses: a count behind a loaded unit parses; a unit that is not loaded, a
// missing line and an empty, negative or non-numeric count are ErrUnanswered (replacing the
// known flag), so the caller falls back to the engine's count.
func TestNRestartsParses(t *testing.T) {
	ctx := context.Background()
	r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: "LoadState=loaded\nNRestarts=3\n"}))
	if got, _, err := r.client.NRestarts(ctx, unit); err != nil || got != 3 {
		t.Fatalf("NRestarts = %d, %v; want 3", got, err)
	}
	for name, out := range map[string]string{
		"nothing printed":      "",
		"empty count":          "LoadState=loaded\nNRestarts=\n",
		"not a number":         "LoadState=loaded\nNRestarts=abc\n",
		"negative":             "LoadState=loaded\nNRestarts=-1\n",
		"not loaded":           "LoadState=not-found\nNRestarts=\n",
		"not loaded with zero": "LoadState=not-found\nNRestarts=0\n",
		"no LoadState line":    "NRestarts=3\n",
		"no NRestarts line":    "LoadState=loaded\n",
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
			got, _, err := r.client.NRestarts(ctx, unit)
			if got != 0 || !errors.Is(err, runner.ErrUnanswered) {
				t.Errorf("NRestarts(%q) = %d, %v; want 0 and ErrUnanswered", out, got, err)
			}
			if !strings.Contains(err.Error(), "check the unit name") {
				t.Errorf("err = %q, want it to say what to check", err)
			}
		})
	}
}

// TestExecStartPath: the path= of the first command, whatever follows it; a path with a
// space is kept; an empty value, no group, no path= or an empty path is false.
func TestExecStartPath(t *testing.T) {
	for _, tt := range []struct {
		name, in, want string
		ok             bool
	}{
		{"single entry", "{ path=/usr/bin/podman ; argv[]=/usr/bin/podman run --name x ; ignore_errors=no ; start_time=[n/a] }",
			"/usr/bin/podman", true},
		{"several entries", "{ path=/usr/bin/podman ; argv[]=/usr/bin/podman run ; ignore_errors=no }\n" +
			"{ path=/usr/bin/other ; argv[]=/usr/bin/other ; ignore_errors=no }", "/usr/bin/podman", true},
		{"path with a space", "{ path=/opt/my podman/bin/podman ; argv[]=x ; ignore_errors=no }",
			"/opt/my podman/bin/podman", true},
		{"path only", "{ path=/usr/bin/podman }", "/usr/bin/podman", true},
		{"surrounding space", "  { path=/usr/bin/podman ; argv[]=x }\n", "/usr/bin/podman", true},
		{"missing path", "{ argv[]=/usr/bin/podman run ; ignore_errors=no }", "", false},
		{"empty path", "{ path= ; argv[]=x }", "", false},
		{"empty path, closed", "{ path=}", "", false},
		{"malformed", "path=/usr/bin/podman", "", false},
		{"empty", "", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := systemd.ExecStartPath(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ExecStartPath(%q) = %q, %v, want %q, %v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

// TestUnitProgram: one `show -p ExecStart` on the chosen manager, the path of its value.
func TestUnitProgram(t *testing.T) {
	out := "ExecStart={ path=/usr/bin/podman ; argv[]=/usr/bin/podman run ; ignore_errors=no }\n"
	for _, tt := range []struct {
		name         string
		user, system bool
		wantUser     bool
	}{
		{"user manager", true, false, true},
		{"system manager from a user client", true, true, false},
		{"system manager", false, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t, tt.user, runnertest.Seq(runnertest.Reply{Stdout: out}))
			got, res, err := r.client.UnitProgram(context.Background(), unit, systemd.ShowOptions{System: tt.system})
			if err != nil || got != "/usr/bin/podman" {
				t.Fatalf("UnitProgram = %q, %v, want /usr/bin/podman", got, err)
			}
			assertCall(t, r, res, systemctlArgv(tt.wantUser, "show", unit, "-p", "ExecStart"))
		})
	}
}

// TestUnitProgramUnanswered: an ExecStart the parser cannot read, or none printed, is
// ErrUnanswered with a hint.
func TestUnitProgramUnanswered(t *testing.T) {
	for _, out := range []string{"ExecStart=\n", "ExecStart={ argv[]=x }\n", "\n"} {
		r := newRig(t, true, runnertest.Seq(runnertest.Reply{Stdout: out}))
		got, _, err := r.client.UnitProgram(context.Background(), unit, systemd.ShowOptions{})
		if got != "" || !errors.Is(err, runner.ErrUnanswered) {
			t.Errorf("out %q: UnitProgram = %q, %v, want ErrUnanswered", out, got, err)
		}
	}
}

// TestUnitProgramFailureAndRefusal: a failing systemctl is a plain failure; a bad unit name
// runs nothing.
func TestUnitProgramFailureAndRefusal(t *testing.T) {
	r := newRig(t, true, runnertest.Seq(failed))
	if _, _, err := r.client.UnitProgram(context.Background(), unit, systemd.ShowOptions{}); err == nil {
		t.Error("UnitProgram on a failing systemctl: no error")
	} else {
		assertPlainFailure(t, err)
	}
	r = newRig(t, true, nil)
	_, res, err := r.client.UnitProgram(context.Background(), "bad unit;", systemd.ShowOptions{})
	assertRefused(t, r, res, err)
}
