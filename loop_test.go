//go:build !js

package mygo

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/wait"
)

// TestLoopInsideQueuedFunction checks that a function on the main thread
// running a loop of its own, as a context menu does, runs the functions
// queued behind it, which it may be waiting for.
func TestLoopInsideQueuedFunction(t *testing.T) {
	done := make(chan struct{})
	waited := make(chan bool, 1)
	// Both at once, as when a test asks for the menu just as it opens.
	loop.mu.Lock()
	first := len(loop.queue) == 0
	loop.queue = append(loop.queue, func() {
		for deadline := time.Now().Add(wait.Guard); time.Now().Before(deadline); {
			select {
			case <-done:
				waited <- true
				return
			default:
			}
			backend().Step()
		}
		waited <- false
	}, func() { close(done) })
	loop.mu.Unlock()
	if first {
		backend().Signal()
	}
	if !<-waited {
		t.Fatal("the function queued behind one running a loop did not run")
	}
}

// Use a separate queue to observe a single dispatch without the fake
// event loop picking up the next signal as soon as it returns.
func TestLoopYieldsToNativeEvents(t *testing.T) {
	var l mainLoop
	calls := 0
	var next func()
	next = func() {
		calls++
		if calls < 8 {
			l.post(next)
		}
	}
	l.post(next)
	for want := 1; want <= 8; want++ {
		l.drain()
		if calls != want {
			t.Fatalf("after dispatch %d ran %d callbacks", want, calls)
		}
	}
}

func TestLoopYieldsWithBacklog(t *testing.T) {
	var l mainLoop
	const total = 257
	calls := 0
	for i := range total {
		l.post(func() {
			if calls != i {
				t.Fatalf("callback %d ran at position %d", i, calls)
			}
			calls++
		})
	}
	for calls < total {
		before := calls
		l.drain()
		if got, want := calls-before, min(64, total-before); got != want {
			t.Fatalf("one dispatch ran %d callbacks, want %d", got, want)
		}
	}
}

// The fake backend coalesces signals into one slot. While the first
// callback waits, Step must find a signal for the backlog before that
// callback returns, and again at every batch boundary.
func TestLoopAwaitAcrossDispatches(t *testing.T) {
	const total = 257
	done := make(chan int, 1)
	postMain(func() {
		reply := make(chan int, 1)
		calls := 0
		postMain(func() {
			done <- await(reply)
		})
		for i := range total {
			postMain(func() {
				if calls != i {
					t.Errorf("callback %d ran at position %d", i, calls)
				}
				calls++
				if i == total-1 {
					postMain(func() { deliver(reply, calls) })
				}
			})
		}
	})
	if got := wait.For(t, "nested dispatches", done); got != total {
		t.Fatalf("await returned after %d callbacks", got)
	}
}

func TestLoopShutdownFlushesPosts(t *testing.T) {
	const total = 257
	var l mainLoop
	calls := 0
	for i := range total {
		l.post(func() {
			if i != calls {
				t.Fatalf("callback %d ran at position %d", i, calls)
			}
			calls++
			if i == total-1 && !l.post(func() { calls++ }) {
				t.Fatal("rejected post during flush")
			}
		})
	}
	l.shutdown()
	if calls != total+1 || !l.stopped() {
		t.Fatalf("after shutdown: %d calls, stopped %t", calls, l.stopped())
	}
	if l.post(func() { t.Fatal("ran after shutdown") }) {
		t.Fatal("accepted post after shutdown")
	}
}
