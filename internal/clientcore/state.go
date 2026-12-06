package clientcore

import "sync"

// State is the cache one client and every copy made from it by With share, behind a
// pointer: the podman version, a pinned context. A client hangs a value on it with Once,
// so the first caller reads it and every later one, on any goroutine, waits for that
// read and then sees it. It is state per client, not a global: two clients never share
// one. The zero value is ready to use.
type State struct {
	mu    sync.Mutex
	onces map[string]*sync.Once
}

// Once returns the sync.Once for key, the same one on every call, so a client writes
// "s.Once("version").Do(read)" and reads its cached field afterwards.
func (s *State) Once(key string) *sync.Once {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.onces == nil {
		s.onces = make(map[string]*sync.Once)
	}
	o, ok := s.onces[key]
	if !ok {
		o = new(sync.Once)
		s.onces[key] = o
	}
	return o
}
