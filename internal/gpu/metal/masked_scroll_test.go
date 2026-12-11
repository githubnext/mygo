//go:build darwin && !ios

package metal

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

// maskedSidebar is a scene of a sidebar whose rows scroll under a clip
// masked by a gradient fading its bottom (ui's Element.Mask of one
// gradient), beside a pane of another color, with a tooltip over it.
type maskedSidebar struct {
	scroll  float32
	tooltip bool
	rows    int
	// clear leaves the window's background to the system: nothing
	// opaque under the sidebar, its rows translucent.
	clear bool
}

func (m *maskedSidebar) scene(s *scene.Scene) {
	const w, h = 640, 400
	s.Width, s.Height, s.Scale = w, h, 2
	s.Clear = scene.Color{R: 240, G: 244, B: 248, A: 255}
	s.Ops = s.Ops[:0]
	s.Kept = nil
	pane := scene.Color{R: 30, G: 120, B: 60, A: 255}
	side := scene.Color{R: 226, G: 232, B: 240, A: 255}
	if m.clear {
		s.Clear = scene.Color{}
		s.Ops = append(s.Ops, scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 250, W: w - 250, H: h}, Color: pane, Opacity: 1})
	} else {
		s.Ops = append(s.Ops,
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{W: w, H: h}, Color: pane, Opacity: 1},
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{W: 250, H: h}, Color: side, Opacity: 1})
	}
	s.Ops = append(s.Ops,
		scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{X: 8, Y: 8, W: 234, H: h - 16}, Continuous: true,
			Color: scene.Color{A: 255}, Paint: scene.PaintLinear, Gradient: [4]float32{125, h - 8 - 22, 125, h - 8}})
	for i := range m.rows {
		y := 8 + float32(i)*27 - m.scroll
		if y > h || y+27 < 0 {
			continue
		}
		row := scene.Color{R: 210, G: 220, B: 232, A: 255}
		if i%4 == 1 {
			row = scene.Color{R: 255, G: 255, B: 255, A: 255}
		}
		if m.clear {
			row = scene.Color{R: 0, G: 0, B: 0, A: 20}
			if i%4 == 1 {
				row = scene.Color{R: 40, G: 90, B: 200, A: 60}
			}
		}
		s.Ops = append(s.Ops,
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 12, Y: y + 2, W: 226, H: 23}, Radii: scene.Uniform(6), Continuous: true, Color: row, Opacity: 1},
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 18, Y: y + 6, W: 16, H: 16}, Radii: scene.Uniform(8), Color: scene.Color{R: 106, G: 159, B: 216, A: 255}, Opacity: 1},
			scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 42, Y: y + 10, W: float32(60 + (i*37)%120), H: 8}, Color: scene.Color{R: 20, G: 24, B: 32, A: 255}, Opacity: 1})
	}
	s.Ops = append(s.Ops, scene.Op{Kind: scene.OpPopClip})
	if m.tooltip {
		card := scene.Rect{X: 150, Y: 120, W: 180, H: 30}
		s.Ops = append(s.Ops,
			scene.Op{Kind: scene.OpShadow, Rect: card, Radii: scene.Uniform(8), Color: scene.Color{A: 60}, Blur: 12, Opacity: 1},
			scene.Op{Kind: scene.OpFill, Rect: card, Radii: scene.Uniform(8), Color: scene.Color{R: 32, G: 32, B: 36, A: 255}, Opacity: 1})
	}
}

// Rows scrolling by fractions of a pixel under a sidebar's gradient mask,
// a tooltip showing and going over them, draw in part into three targets
// in turn as they draw whole.
func TestPartialFramesOfAMaskedScroll(t *testing.T) {
	for _, c := range []struct{ wide, clear bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
		wide := c.wide
		r, err := newRenderer()
		if err != nil {
			unavailable(t, err)
		}
		m := &maskedSidebar{rows: 90, clear: c.clear}
		s := &scene.Scene{}
		m.scene(s)
		steps := []float32{9, 13, 17.5, -39.5, 0.25, 27, 54, -3, 81.75, 1}
		t.Run(fmt.Sprintf("wide=%v/clear=%v", wide, c.clear), func(t *testing.T) {
			partialFrames(t, r, s, wide, 3*len(steps), func(step int) string {
				d := steps[step%len(steps)]
				m.scroll = max(m.scroll+d, 0)
				m.tooltip = step%5 >= 2
				if step%7 == 3 {
					m.rows--
				}
				m.scene(s)
				return fmt.Sprintf("scroll %v tooltip %v", m.scroll, m.tooltip)
			})
		})
		r.Release()
	}
}

// layerTargets returns a function making targets of a CAMetalLayer's
// drawables, as a window's frames draw into, kept until the test ends;
// the layer is in no window.
func layerTargets(t *testing.T, r *Renderer) func(w, h int, format uint) id {
	var ml id
	var drawables []id
	t.Cleanup(func() {
		pool(func() {
			for i := range drawables {
				release(&drawables[i])
			}
			release(&ml)
		})
	})
	return func(w, h int, format uint) id {
		if ml == 0 {
			ml = send(send(class("CAMetalLayer"), "alloc"), "init")
			send(ml, "setDevice:", r.device)
			send(ml, "setPixelFormat:", uintptr(format))
			send(ml, "setFramebufferOnly:", 0)
			msgSetSize(ml, sel("setDrawableSize:"), cgSize{float64(w), float64(h)})
			if respondsTo(ml, "setMaximumDrawableCount:") {
				send(ml, "setMaximumDrawableCount:", 3)
			}
		}
		d := send(send(ml, "nextDrawable"), "retain")
		if d == 0 {
			t.Fatal("no drawable")
		}
		drawables = append(drawables, d)
		tex := send(d, "texture")
		send(tex, "retain")
		if send(tex, "iosurface") == 0 {
			t.Skip("drawables have no IOSurface here")
		}
		return tex
	}
}

// A drawable whose IOSurface the system discarded, as it does with the
// drawables waiting in Core Animation's pool under memory pressure, is
// drawn whole, rather than in part over what is no longer there.
func TestPartialFramesOfADiscardedDrawable(t *testing.T) {
	r, err := newRenderer()
	if err != nil {
		unavailable(t, err)
	}
	defer r.Release()
	watchPressure()
	if setPurgeable == 0 {
		t.Skip("no IOSurfaceSetPurgeable")
	}
	m := &maskedSidebar{rows: 90}
	s := &scene.Scene{}
	m.scene(s)
	const discarded = 7
	parts := 0
	partialFramesWith(t, r, s, false, 12, func(step int) string {
		m.scroll += 9.5
		m.scene(s)
		return fmt.Sprint("scroll ", m.scroll)
	}, partialOpts{
		newTarget: layerTargets(t, r),
		before: func(step int, tex id) {
			if step == discarded {
				// Its memory discarded: it holds nothing now.
				var old uint32
				ioSurfaceSetPurgeable(send(tex, "iosurface"), surfaceEmpty, &old)
			}
		},
		redrew: func(step int, how redrawn) {
			switch {
			case step == discarded && how != redrewWhole:
				t.Errorf("frame %d, into the discarded drawable, was drawn in part", step)
			case step > 3 && step != discarded && how == redrewPart:
				parts++
			}
		},
	})
	if parts == 0 {
		t.Error("no frame was drawn in part: the test checks nothing")
	}
}

// Memory coming under pressure forgets what every drawable held: frames
// draw whole while it lasts, and in part again once each drawable was
// drawn whole after it.
func TestPartialFramesUnderMemoryPressure(t *testing.T) {
	r, err := newRenderer()
	if err != nil {
		unavailable(t, err)
	}
	defer r.Release()
	other, err := newRenderer()
	if err != nil {
		unavailable(t, err)
	}
	defer other.Release()
	defer memoryPressured(memoryNormal)
	m := &maskedSidebar{rows: 90}
	s := &scene.Scene{}
	m.scene(s)
	junk := &scene.Scene{Width: s.Width, Height: s.Height, Scale: 2, Clear: scene.Color{R: 255, B: 255, A: 255}}
	got := map[int]redrawn{}
	partialFramesWith(t, r, s, false, 16, func(step int) string {
		m.scroll += 9.5
		m.scene(s)
		return fmt.Sprint("scroll ", m.scroll)
	}, partialOpts{
		before: func(step int, tex id) {
			switch step {
			case 6:
				// The system takes what the drawables held, drawn over
				// here behind the renderer's back, and tells.
				for _, x := range []id{tex} {
					cb, err := other.encode(junk, x)
					if err != nil {
						t.Fatal(err)
					}
					send(cb, "commit")
					send(cb, "waitUntilCompleted")
				}
				memoryPressured(memoryWarn)
			case 9:
				memoryPressured(memoryNormal)
			}
		},
		redrew: func(step int, how redrawn) { got[step] = how },
	})
	for step := 6; step < 12; step++ {
		if got[step] != redrewWhole {
			t.Errorf("frame %d, under pressure or just after, was drawn %v, want whole", step, got[step])
		}
	}
	if got[12] != redrewPart {
		t.Errorf("frame 12, each drawable drawn whole since, was drawn %v, want in part", got[12])
	}
}
