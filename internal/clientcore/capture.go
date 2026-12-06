package clientcore

// tailMax is how much of a command's stderr Error.Stderr keeps: the last 64 KiB, which
// is where a command says why it stopped.
const tailMax = 64 << 10

// tail is a writer that keeps the last tailMax bytes written to it.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	n := len(p)
	if n >= tailMax {
		t.b = append(t.b[:0], p[n-tailMax:]...)
		return n, nil
	}
	t.b = append(t.b, p...)
	if over := len(t.b) - tailMax; over > 0 {
		t.b = append(t.b[:0], t.b[over:]...)
	}
	return n, nil
}

func (t *tail) String() string { return string(t.b) }

// secretBuf collects a secret's bytes off a command's stdout. It is never given to a
// writer, a Result or an error, and it is wiped when its bytes are taken and each time
// it outgrows its array, so no earlier copy of the secret stays behind in memory the
// buffer owns.
type secretBuf struct{ b []byte }

func (s *secretBuf) Write(p []byte) (int, error) {
	if len(s.b)+len(p) > cap(s.b) {
		grown := make([]byte, len(s.b), 2*cap(s.b)+len(p))
		copy(grown, s.b)
		clear(s.b[:cap(s.b)])
		s.b = grown
	}
	s.b = append(s.b, p...)
	return len(p), nil
}

// take returns a copy of the bytes written, nil when there were none, and wipes the
// buffer.
func (s *secretBuf) take() []byte {
	var out []byte
	if len(s.b) > 0 {
		out = append([]byte{}, s.b...)
	}
	clear(s.b[:cap(s.b)])
	s.b = nil
	return out
}
