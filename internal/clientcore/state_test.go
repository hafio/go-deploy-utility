package clientcore_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// TestStateOnce: the same key gives the same Once, a different key a different one, and
// the zero State is ready; callers on many goroutines run the read once and all see it.
func TestStateOnce(t *testing.T) {
	var s clientcore.State
	if s.Once("version") != s.Once("version") {
		t.Error("two calls for one key returned different Onces")
	}
	if s.Once("version") == s.Once("context") {
		t.Error("two keys shared one Once")
	}
	var reads atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Once("read").Do(func() { reads.Add(1) })
		}()
	}
	wg.Wait()
	if n := reads.Load(); n != 1 {
		t.Errorf("the read ran %d times, want 1", n)
	}
}
