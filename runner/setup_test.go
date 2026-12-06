package runner_test

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
	"github.com/hafio/go-deploy-utility/runner/runnertest"
)

// TestSetupCheck: a Setup needs a Runner, and a typed-nil *os.File writer is refused
// naming its stream (it would reach the child as a broken descriptor); nil writers, a
// real file and a buffer all pass.
func TestSetupCheck(t *testing.T) {
	var nilFile *os.File
	fake := &runnertest.Fake{}
	tests := []struct {
		name string
		s    runner.Setup
		want string
	}{
		{"nil runner", runner.Setup{}, "Setup.Runner is nil"},
		{"typed-nil stdout", runner.Setup{Runner: fake, Stdout: nilFile}, "Setup.Stdout is a nil *os.File"},
		{"typed-nil stderr", runner.Setup{Runner: fake, Stderr: nilFile}, "Setup.Stderr is a nil *os.File"},
		{"nil writers discard", runner.Setup{Runner: fake}, ""},
		{"a file and a buffer", runner.Setup{Runner: fake, Stdout: os.Stdout, Stderr: &bytes.Buffer{}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.s.Check()
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("Check() = %v, want nil", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("Check() = %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

// TestSetupWritersDirect: a Setup built by the fake carries a file as the same *os.File
// and a buffer as the same buffer, and a call that passes them on reaches the fake with
// those very values, so a client can tell a streamed call from a captured one.
func TestSetupWritersDirect(t *testing.T) {
	var buf bytes.Buffer
	fake := &runnertest.Fake{}
	s := fake.Setup(os.Stdout, &buf)
	if f, ok := s.Stdout.(*os.File); !ok || f != os.Stdout {
		t.Errorf("Stdout = %v, want os.Stdout itself", s.Stdout)
	}
	if b, ok := s.Stderr.(*bytes.Buffer); !ok || b != &buf {
		t.Errorf("Stderr = %v, want the same buffer", s.Stderr)
	}
	if err := s.Runner.Run(context.Background(), runner.Cmd{Argv: []string{"kubectl", "get"}}, s.Stdout, s.Stderr); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if c := fake.Calls()[0]; c.Stdout != s.Stdout || c.Stderr != s.Stderr {
		t.Errorf("the fake saw %v and %v, want the Setup's writers", c.Stdout, c.Stderr)
	}
}
