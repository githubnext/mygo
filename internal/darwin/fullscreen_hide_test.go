//go:build darwin && !ios

package darwin

import (
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// Use the real delegate with an NSObject that records window messages.
// No NSWindow, display, or full-screen animation is needed.
type exitRecorder struct {
	platform.WindowHandler
	full, ordered                   bool
	toggles, orders, left, failures int
	onEnter, onFailure              func()
}

func (r *exitRecorder) EnteredFullScreen() { r.onEnter() }
func (r *exitRecorder) LeftFullScreen()    { r.left++ }
func (r *exitRecorder) FullScreenExitFailed() {
	r.failures++
	if r.onFailure != nil {
		r.onFailure()
	}
}

func exitWindow(t *testing.T) (*window, *exitRecorder) {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	load()
	if objc.GetClass("MyGoWindowDelegate") == 0 {
		registerWindowClasses()
	}
	if objc.GetClass("MyGoExitRecorder") == 0 {
		rec := func(self id) *exitRecorder { return theBackend.byNSWindow[self].h.(*exitRecorder) }
		classDef("MyGoExitRecorder", "NSObject", nil, []objc.MethodDef{
			method("styleMask", func(self id, _ objc.SEL) uint {
				if rec(self).full {
					return styleFullScreen
				}
				return 0
			}),
			method("toggleFullScreen:", func(self id, _ objc.SEL, sender id) { rec(self).toggles++ }),
			method("orderOut:", func(self id, _ objc.SEL, sender id) {
				r := rec(self)
				r.orders++
				r.ordered = false
			}),
			method("isVisible", func(self id, _ objc.SEL) bool { return rec(self).ordered }),
			method("isMiniaturized", func(self id, _ objc.SEL) bool { return false }),
			method("orderFrontRegardless", func(self id, _ objc.SEL) { rec(self).ordered = true }),
			method("close", func(self id, _ objc.SEL) { theBackend.byNSWindow[self].closed = true }),
			method("standardWindowButton:", func(self id, _ objc.SEL, button uint) id { return 0 }),
		})
	}
	r := &exitRecorder{full: true, ordered: true}
	w := &window{h: r, opts: &platform.WindowOptions{}, win: alloc("MyGoExitRecorder"), delegate: alloc("MyGoWindowDelegate")}
	w.b = &Backend{mayFront: true, byNSWindow: map[id]*window{w.win: w}, byDelegate: map[id]*window{w.delegate: w}}
	// Only drain work posted by this test's delegate.
	mainQueueMu.Lock()
	queue := mainQueue
	mainQueue = nil
	mainQueueMu.Unlock()
	old := theBackend
	theBackend = w.b
	t.Cleanup(func() {
		theBackend = old
		mainQueueMu.Lock()
		mainQueue = queue
		mainQueueMu.Unlock()
		release(w.win)
		release(w.delegate)
	})
	return w, r
}

func TestHideDuringFullScreenExit(t *testing.T) {
	w, r := exitWindow(t)
	w.Hide()
	w.Show()
	w.Hide()
	if r.toggles != 1 || r.orders != 0 || w.IsVisible() {
		t.Errorf("before exit: %d toggles, %d orders out, visible %v", r.toggles, r.orders, w.IsVisible())
	}
	r.full = false
	send(w.delegate, "windowDidExitFullScreen:", 0)
	drainMainQueue()
	if r.left != 1 || r.failures != 0 || r.orders != 1 || w.IsVisible() {
		t.Errorf("after exit: %+v", r)
	}
}

func TestHideAfterFailedFullScreenExit(t *testing.T) {
	for _, action := range []string{"hide", "show", "showInactive", "close", "showThenHide"} {
		t.Run(action, func(t *testing.T) {
			w, r := exitWindow(t)
			w.Hide()
			w.Show()
			w.Hide()
			draft, saved := "late edit", "old"
			r.onFailure = func() {
				if !r.ordered || w.IsVisible() || r.orders != 0 {
					t.Error("failure must run while logically hidden, before orderOut:")
				}
				saved = draft
				switch action {
				case "show":
					w.Show()
				case "showInactive":
					w.ShowInactive()
				case "close":
					w.Close()
				case "showThenHide":
					w.Show()
					w.Hide()
				}
			}
			send(w.delegate, "windowDidFailToExitFullScreen:", uintptr(w.win))
			if saved != draft || r.failures != 1 || r.left != 0 || r.toggles != 1 {
				t.Errorf("saved %q, window %+v", saved, r)
			}
			if action == "hide" || action == "showThenHide" {
				if r.orders != 1 || w.IsVisible() {
					t.Error("pending hide did not order out exactly once")
				}
				w.Show()
				w.Hide()
				if r.toggles != 2 {
					t.Error("a later hide did not request a fresh exit")
				}
			} else if r.orders != 0 || !w.closed && !w.IsVisible() {
				t.Error("callback canceled the hide but the window still hid")
			}
		})
	}
}

func TestHideDuringUserFullScreenExit(t *testing.T) {
	w, r := exitWindow(t)
	send(w.delegate, "windowWillExitFullScreen:", 0)
	r.full = false // the style can change before the delegate finishes
	w.Hide()
	if r.orders != 0 || r.toggles != 0 || w.IsVisible() {
		t.Fatalf("did not wait for the existing exit: %+v", r)
	}
	w.ShowInactive()
	r.full = true
	send(w.delegate, "windowDidFailToExitFullScreen:", uintptr(w.win))
	if r.failures != 1 || r.orders != 0 || !w.IsVisible() {
		t.Errorf("exit failure undid ShowInactive: %+v", r)
	}
}

func TestHideDuringFullScreenEntry(t *testing.T) {
	w, r := exitWindow(t)
	w.enteringFullScreen = true
	w.Hide()
	r.onEnter = func() {
		w.Show()
		w.Hide() // AppKit still ignores toggles in this callback.
	}
	send(w.delegate, "windowDidEnterFullScreen:", 0)
	if r.toggles != 0 {
		t.Fatal("requested exit during entry")
	}
	w.Show()
	w.Hide()
	drainMainQueue()
	if r.toggles != 1 || r.orders != 0 || w.IsVisible() {
		t.Errorf("posted exit and new hide did not share an exit: %+v", r)
	}
}
