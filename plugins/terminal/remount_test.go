package terminal

import (
	stdcolor "image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestViewMadeAgainKeepsAskingFrames checks that a view made again, as its
// place in the layout changes (one pane, then two side by side), keeps
// asking frames for the terminal's output: the old view's cleanup, which
// runs after the new view took the terminal, must not stop the new one.
func TestViewMadeAgainKeepsAskingFrames(t *testing.T) {
	loadLib(t)
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	split, shown := ui.NewSignal(false), ui.NewSignal(true)
	tt := newTester(func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{shown.Get(), split.Get()} }, func(k [2]bool) {
			two := k[1]
			if !k[0] {
				return
			}
			if !two {
				show(term)
				return
			}
			ui.Row().Style(fill).Children(func() {
				ui.Box().Style(style.Grow(1), style.Height(style.Fill)).Children(func() { show(term) })
				ui.Box().Style(style.Grow(1), style.Height(style.Fill))
			})
		})
	}, 600, 300)
	defer tt.Close()

	split.Set(true)
	tt.Frame()
	if term.draw.Load() == nil {
		t.Fatal("the view made again asks no frames for the terminal's output")
	}
	split.Set(false)
	tt.Frame()
	if term.draw.Load() == nil {
		t.Fatal("the view made again for one pane asks no frames")
	}

	// A view that leaves for good stops asking.
	shown.Set(false)
	tt.Frame()
	if term.draw.Load() != nil {
		t.Fatal("a view gone still asks frames")
	}
}

// A reader may have loaded the old draw just before the view went away.
// It must not wake either the old window or the next one.
func TestRemountLateDraw(t *testing.T) {
	term := &Terminal{}
	shown := ui.NewSignal(true)
	old := newTester(func() {
		ui.Show(shown.Get, func() { View(term).Style(fill) })
	}, 200, 100)
	defer old.Close()
	draw := term.draw.Load().invalidate
	shown.Set(false)
	old.Frame()
	draw()
	if old.FrameRequested() {
		t.Error("a detached view asked its former window for a frame")
	}
	old.Frame()
	next := mountScreen(term)
	defer next.Close()
	draw()
	if old.FrameRequested() || next.FrameRequested() {
		t.Error("a superseded draw woke a window after remount")
	}
}

func mountScreen(term *Terminal) *tester {
	return newTester(func() { View(term).Style(fill) }, 200, 100)
}

// Check the new window's pixels. The emulator alone takes output even
// with no view at all.
func checkFirstCell(t *testing.T, term *Terminal, tt *tester, want stdcolor.RGBA) {
	t.Helper()
	tt.Frame()
	v := term.v
	if got := tt.Image().RGBAAt(v.ox+v.cellW/2, v.oy+v.cellH/2); got != want {
		t.Fatalf("first cell on the new screen is %v, want %v", got, want)
	}
}

func TestRemountPendingRefresh(t *testing.T) {
	loadLib(t)
	for _, order := range []string{"close first", "close last"} {
		t.Run(order, func(t *testing.T) {
			term, err := New(Options{Conn: newPipe(), NoBlink: true})
			if err != nil {
				t.Fatal(err)
			}
			defer term.Close()
			old := mountScreen(term)
			defer old.Close()
			term.Feed([]byte("old"))
			if !old.FrameRequested() {
				t.Fatal("no refresh pending in the old window")
			}
			if order == "close first" {
				old.Close() // its post will never run
			}
			next := mountScreen(term)
			defer next.Close()
			term.Feed([]byte("\x1b[H\x1b[48;2;0;255;0m "))
			checkFirstCell(t, term, next, stdcolor.RGBA{G: 255, A: 255})
			if order == "close last" {
				term.Feed([]byte("\x1b[H\x1b[48;2;255;0;0m "))
				built := term.v.built
				old.Frame() // deliver the old post while the new one waits
				if term.v.built != built || !term.v.queued.Load() {
					t.Error("old post consumed the new window's refresh")
				}
				old.Close() // its row cleanups must leave the new rows alone
				checkFirstCell(t, term, next, stdcolor.RGBA{R: 255, A: 255})
			}
		})
	}
}

func TestRemountConcurrentOutput(t *testing.T) {
	loadLib(t)
	term, err := New(Options{Conn: newPipe(), NoBlink: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	old := mountScreen(term)
	for range 16 {
		draw := term.draw.Load().invalidate
		done := make(chan struct{})
		go func() {
			defer close(done)
			draw()
			term.Feed([]byte("\routput"))
		}()
		old.Close()
		old = mountScreen(term)
		wait.For(t, "terminal output", done)
	}
	defer old.Close()
	term.Feed([]byte("\x1b[H\x1b[48;2;0;255;0m "))
	checkFirstCell(t, term, old, stdcolor.RGBA{G: 255, A: 255})
}

// A held screen still needs its timeout after the old view cancels its
// timers. No more output arrives to end the synchronized update.
func TestRemountHeldScreen(t *testing.T) {
	loadLib(t)
	term, err := New(Options{Conn: newPipe(), NoBlink: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	old := mountScreen(term)
	defer old.Close()
	term.Feed([]byte("\x1b[?2026h\x1b[48;2;0;255;0m "))
	old.Frame()
	old.Advance(time.Second / 2)
	next := &tester{Tester: ui.NewTesterWith(func() { View(term).Style(fill) }, 200, 100, ui.TesterOptions{Now: old.Now()})}
	defer next.Close()
	next.Frame()
	if old.Timers() != 0 || next.Timers() != 1 {
		t.Fatalf("timers on old and new screens: %d and %d, want 0 and 1", old.Timers(), next.Timers())
	}
	old.Close()
	next.Advance(time.Second / 2)
	checkFirstCell(t, term, next, stdcolor.RGBA{G: 255, A: 255})
}

// A timer may refresh independently of a posted draw. Only the post
// itself can release its place in the queue.
func TestViewCoalescesDraws(t *testing.T) {
	term := &Terminal{}
	tt := mountScreen(term)
	defer tt.Close()
	m := term.draw.Load()
	tt.c.Post(func() {
		term.v.refresh()
		if !m.queued.Load() {
			t.Error("an independent refresh cleared the pending draw")
		}
	})
	term.redraw()
	tt.c.Post(term.redraw) // ask again after the first draw runs
	term.redraw()          // must coalesce with the first draw
	tt.c.Post(func() {
		if !m.queued.Load() {
			t.Error("a duplicate draw consumed the next request")
		}
	})
	tt.Frame()
	if m.queued.Load() {
		t.Error("draw still pending after the frame")
	}
}
