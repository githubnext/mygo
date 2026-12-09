package ui

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/style"
)

// TestCaptureSettled: a capture of the window as it rests shows no hover,
// no tooltip, no element leaving and nothing the view hides while
// Capturing, with what moves at its end; a pulse that never ends goes on.
// It makes one frame, Capturing changes twice, and the next frame shows
// the window as it was, the tip and the hover back at once, what moved at
// its end.
func TestCaptureSettled(t *testing.T) {
	hoverBg := style.RGB(255, 0, 0)
	leave, target := NewSignal(true), NewSignal[float32](20)
	var c *Context
	var grow, pulse *Animated
	capturingRuns := 0
	tt := NewTester(func() {
		c = cur()
		capturing := c.Capturing()
		Effect(func() { capturing.Get(); capturingRuns++ })
		grow = AnimateTo(target.Get, Animation{Duration: time.Second})
		pulse = Loop(time.Second, Linear)
		Column().Style(style.Padding(20), style.Gap(10), style.Align(style.Start)).Children(func() {
			Button("Hover me").Style(style.Hover(style.Background(hoverBg))).Tooltip("A tip")
			Text("Passing").Hidden(capturing.Get)
			Show(leave, func() {
				Text("Leaving").Style(Animate(&Transition{Animation: Animation{Duration: time.Second}}), style.Exit(style.Opacity(0)))
			})
			Box().Label("Grows").Style(style.Dynamic(func() style.Attr { return style.Of(style.Width(grow.Get()), style.Height(10)) }))
			Box().Style(style.Width(10), style.Height(10), LiveOpacity(pulse))
		})
	}, 400, 300)
	b := box(t, tt, "Hover me")
	tt.MoveTo(b.Center())
	tt.Advance(2 * time.Second)
	if !tt.HasText("A tip") {
		t.Fatal("no tooltip on the button")
	}
	target.Set(200)
	leave.Set(false)
	tt.Advance(100 * time.Millisecond)
	if got := visibleTexts(tt); !contains(got, "Leaving") || !contains(got, "A tip") || grow.Peek() >= 200 {
		t.Fatalf("before the capture: shown %q, the value at %v", got, grow.Peek())
	}
	hoverPx := func() color.RGBA { return tt.Image().RGBAAt(int(b.X+3), int(b.Y+b.H/2)) }
	if px := hoverPx(); px.R < 200 || px.G > 60 {
		t.Fatalf("the hovered button paints %v, not its hover", px)
	}

	frames, runs := tt.Stats().Frames, capturingRuns
	var during []string
	var hovered nodeID
	tt.e.captureSettled(tt.now, func() {
		during, hovered = visibleTexts(tt), tt.e.hovered
	})
	for _, s := range []string{"A tip", "Passing", "Leaving"} {
		if contains(during, s) {
			t.Errorf("the capture shows %q: %q", s, during)
		}
	}
	if hovered != 0 || grow.Peek() != 200 {
		t.Errorf("in the capture: hovered %d, the value at %v, not 200", hovered, grow.Peek())
	}
	if n := tt.Stats().Frames - frames; n != 1 {
		t.Errorf("the capture made %d frames, want 1", n)
	}
	if n := capturingRuns - runs; n != 2 {
		t.Errorf("Capturing changed %d times, want 2", n)
	}
	if !pulse.loop.Running() {
		t.Error("the capture stopped the pulse")
	}

	// The image is the settled frame's: the button doesn't hover.
	img := tt.CaptureSettled()
	if px := img.RGBAAt(int(b.X+3), int(b.Y+b.H/2)); px.R > 200 && px.G < 60 {
		t.Errorf("the capture paints the button hovering: %v", px)
	}

	// The next frame: as it was, at once, but for what moved.
	tt.Frame()
	got := visibleTexts(tt)
	if !contains(got, "A tip") || !contains(got, "Passing") || contains(got, "Leaving") {
		t.Errorf("after the capture: painted %q", got)
	}
	if px := hoverPx(); px.R < 200 || px.G > 60 {
		t.Errorf("after the capture the button paints %v, not its hover", px)
	}
	if grow.Peek() != 200 || !pulse.loop.Running() {
		t.Errorf("after the capture: the value at %v, the pulse running %v", grow.Peek(), pulse.loop.Running())
	}

	// A tip the keyboard's focus shows, the pointer elsewhere.
	tt.MoveTo(Point{390, 290})
	tt.Key(0, KeyTab)
	tt.Advance(time.Second)
	if !tt.Focused("Hover me") || !contains(visibleTexts(tt), "A tip") {
		t.Fatalf("the focus on the button shows %q", visibleTexts(tt))
	}
	tt.e.captureSettled(tt.now, func() { during = visibleTexts(tt) })
	if contains(during, "A tip") {
		t.Errorf("the capture shows the focus's tip: %q", during)
	}
	tt.Frame()
	if !contains(visibleTexts(tt), "A tip") {
		t.Errorf("the focus's tip didn't come back: %q", visibleTexts(tt))
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCaptureSettledInsideHandler(t *testing.T) {
	var before, during, after []string
	tt := NewTester(func() {
		Text("Passing").Hidden(Current().Capturing().Get)
	}, 100, 100)
	before = visibleTexts(tt)
	tt.e.handle(func() {
		tt.e.captureSettled(tt.now, func() { during = visibleTexts(tt) })
		after = visibleTexts(tt)
	})
	if !contains(before, "Passing") || contains(during, "Passing") || !contains(after, "Passing") {
		t.Fatalf("before %q, during %q, after %q", before, during, after)
	}
}

func TestCaptureRestoresSignalFirstReadDuringFrame(t *testing.T) {
	var c *Context
	var capturing Reader[bool]
	tt := NewTester(func() { c = Current() }, 100, 100)
	tt.e.beforeLayout = append(tt.e.beforeLayout, func() {
		capturing = c.Capturing()
	})
	var during bool
	tt.e.captureSettled(tt.now, func() { during = capturing.Peek() })
	if !during || capturing.Peek() {
		t.Fatalf("Capturing during = %v, after = %v; want true, false", during, capturing.Peek())
	}
}

func TestCapturingEffectCanCloseTheWindow(t *testing.T) {
	var capturing Reader[bool]
	tt := NewTester(func() {
		c := Current()
		capturing = c.Capturing()
		Effect(func() {
			if capturing.Get() {
				c.e.close()
			}
		})
		Button("Close")
	}, 100, 100)
	if err := tt.Hover("Close"); err != nil {
		t.Fatal(err)
	}
	if tt.e.under == 0 {
		t.Fatal("the pointer is not over the window's content")
	}
	tt.e.captureSettled(tt.now, func() { t.Error("capture drew after closing the window") })
	if !tt.e.closed || capturing.Peek() {
		t.Fatalf("closed = %v, Capturing = %v", tt.e.closed, capturing.Peek())
	}
}

func TestWindowCaptureDoesNotReenterFirstFrame(t *testing.T) {
	t.Setenv("MYGO_GPU", "0")
	h := &windowHost{conn: &surface.Conn{Surface: &testSurface{}, Post: func(f func()) { f() }}}
	h.e = newEngine(h)
	draws := 0
	h.view = func() {
		Box().Style(style.Width(30), style.Height(30)).Draw(func(*Painter, Rect) {
			draws++
			if draws == 1 {
				if w, _, _ := h.CaptureSettledPixels(); w != 0 {
					t.Errorf("capture in the first paint returned a %d-pixel frame", w)
				}
			}
		})
	}
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	if draws != 1 || h.last == nil {
		t.Fatalf("first frame: %d draws, a completed frame: %v", draws, h.last != nil)
	}
}

// visibleTexts returns the texts the window shows, in its view and its
// layers, those leaving too, but not those hidden.
func visibleTexts(tt *Tester) []string {
	var out []string
	e := tt.e
	var walk func(nodeID)
	walk = func(id nodeID) {
		n := e.n(id)
		if n.flags&(flagHidden|flagRemoved) != 0 {
			return
		}
		if n.kind == kindText {
			out = append(out, e.texts[id])
		}
		for c := n.first; c != 0; c = e.n(c).next {
			walk(c)
		}
	}
	walk(e.root)
	for _, l := range e.layers {
		if l.root != 0 {
			walk(l.root)
		}
	}
	return out
}
