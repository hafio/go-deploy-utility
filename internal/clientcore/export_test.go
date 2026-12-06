package clientcore

import (
	"os"
	"time"

	"github.com/hafio/go-deploy-utility/runner"
)

// NewWith is New with the clock and the terminal test replaced, for the external tests.
func NewWith(s runner.Setup, program string, flags, env []string, now func() time.Time,
	isTerm func(*os.File) bool) (Core, error) {
	return newCore(s, program, flags, env, seams{now: now, isTerm: isTerm})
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
