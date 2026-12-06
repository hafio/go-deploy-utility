package clientcore

import (
	"os"
	"time"

	"github.com/hafio/go-deploy-utility/internal/terminal"
	"github.com/hafio/go-deploy-utility/runner"
)

// NewWith is New with the clock and the terminal test replaced, for the external tests;
// the console and Ctrl-C seams stay real until WithTermSeams replaces them.
func NewWith(s runner.Setup, program string, flags, env []string, now func() time.Time,
	isTerm func(*os.File) bool) (Core, error) {
	return newCore(s, program, flags, env, seams{now: now, isTerm: isTerm, enableVT: terminal.EnableVT,
		catchInterrupt: terminal.CatchInterrupt})
}

// TailMax and MaxLine are the two limits the tests probe.
const (
	TailMax = tailMax
	MaxLine = maxLine
)

// SecretBuf is the private secret buffer; Backing shows its whole array, so a test can
// see that it was wiped, and Take is take.
type SecretBuf = secretBuf

func (s *secretBuf) Backing() []byte { return s.b[:cap(s.b)] }
func (s *secretBuf) Take() []byte    { return s.take() }

// WithTermSeams returns c with the console and Ctrl-C seams of an attached session
// replaced, so a test can record them without touching the real terminal.
func (c Core) WithTermSeams(enableVT func(*os.File) (bool, func()), catchInterrupt func() func()) Core {
	c.sm.enableVT, c.sm.catchInterrupt = enableVT, catchInterrupt
	return c
}
