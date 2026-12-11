package ui

import (
	"fmt"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// Text taller than its fold is cut to the fold with a Show more under it,
// by the height it lays out at: on the first frame, and in the frame its
// content grows past the fold or shrinks under it, never a frame late.
func TestOnResizeFoldsTallContentInTheSameFrame(t *testing.T) {
	const fold = 60
	content := NewSignal[float32](100)
	open := NewSignal(false)
	told := 0
	tt := NewTester(func() {
		h := NewSignal[float32](0)
		long := NewMemo(func() bool { return h.Get() > fold })
		Column().Style(sty.Width(sty.Fill)).Children(func() {
			Column().Label("box").Style(sty.When(func() bool { return long.Get() && !open.Get() }, sty.MaxHeight(fold), sty.Overflow(sty.Clip))).Children(func() {
				Column().Label("body").Style(sty.NoShrink(true)).OnResize(func(sz Size) { told++; h.Set(sz.Height) }).Children(func() {
					Box().Style(sty.Height(content.Get))
				})
			})
			Show(long.Get, func() { Box().Label("more").Style(sty.Height(20)) })
			Box().Label("below").Style(sty.Height(10))
		})
	}, 300, 400)
	check := func(when string, boxH float32, more bool) {
		t.Helper()
		if r := box(t, tt, "box"); r.H != boxH {
			t.Errorf("%s: the box is %v high, want %v", when, r.H, boxH)
		}
		r, ok := tt.Find("more")
		if ok != more {
			t.Errorf("%s: Show more shows %v, want %v", when, ok, more)
		}
		below := boxH
		if more {
			if r.Y != boxH {
				t.Errorf("%s: Show more is at %v, want under the box at %v", when, r.Y, boxH)
			}
			below += 20
		}
		if r := box(t, tt, "below"); r.Y != below {
			t.Errorf("%s: below is at %v, want %v", when, r.Y, below)
		}
	}
	check("first frame", fold, true)
	if n := tt.Stats().Frames; n != 1 {
		t.Errorf("the first layout took %d frames, want 1", n)
	}
	if told != 1 {
		t.Errorf("the first frame told the size %d times, want 1", told)
	}

	frames := tt.Stats().Frames
	told = 0
	content.Set(40)
	tt.Frame()
	check("shrunk under the fold", 40, false)
	content.Set(90)
	tt.Frame()
	check("grown past it", fold, true)
	if n := tt.Stats().Frames - frames; n != 2 {
		t.Errorf("two changes took %d frames, want 2", n)
	}
	if told != 2 {
		t.Errorf("two changes told the size %d times, want 2", told)
	}

	// Opening it changes the box around the body, not the body: nothing
	// is told.
	told = 0
	open.Set(true)
	tt.Frame()
	check("open", 90, true)
	if told != 0 {
		t.Errorf("opening told the size %d times, want 0", told)
	}
}

// overhang is the room kept above and below a box w×h for what is drawn
// turned past it.
func overhang(sz Size) float32 { return sz.Height/10 + sz.Width/100 }

// A box keeps room around it by its own size, its margins set from it: on
// the first frame and as what it holds resizes it, what follows starts
// clear of it in the same frame.
func TestOnResizeSetsMarginsFromTheBoxsSize(t *testing.T) {
	content := NewSignal[float32](100)
	tt := NewTester(func() {
		size := NewSignal(Size{})
		Column().Style(sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
			Box().Label("stack").OnResize(size.Set).Style(sty.Width(200), sty.Margin(func() sty.Edges {
				o := overhang(size.Get())
				return sty.Pad(o, 0, o, 0)
			})).Children(func() {
				Box().Style(sty.Height(content.Get))
			})
			Box().Label("below").Style(sty.Height(10))
		})
	}, 300, 600)
	check := func(when string, h float32) {
		t.Helper()
		o := overhang(Size{200, h})
		if r := box(t, tt, "stack"); r.Y != o || r.H != h {
			t.Errorf("%s: the stack is %v, want at %v and %v high", when, r, o, h)
		}
		if r := box(t, tt, "below"); r.Y != h+2*o {
			t.Errorf("%s: below is at %v, want %v", when, r.Y, h+2*o)
		}
	}
	check("first frame", 100)
	for _, h := range []float32{300, 50} {
		frames := tt.Stats().Frames
		content.Set(h)
		tt.Frame()
		check(fmt.Sprint("grown to ", h), h)
		if n := tt.Stats().Frames - frames; n != 1 {
			t.Errorf("grown to %v: took %d frames, want 1", h, n)
		}
	}
}

// Blocks measured one by one, each in a box cut to what shows of it, fold
// between them by their heights: the boxes around the blocks change, the
// blocks don't, and the fold is right on the first frame.
func TestOnResizeMeasuresBlocksForAFold(t *testing.T) {
	heights := []float32{30, 50, 40}
	const limit = 100
	tt := NewTester(func() {
		hs := make([]float32, len(heights))
		measured := NewSignal(0)
		Column().Style(sty.Width(sty.Fill)).Children(func() {
			for i, bh := range heights {
				Column().Label(fmt.Sprint("cut", i)).Style(sty.Overflow(sty.Clip), sty.Dynamic(func() sty.Attr {
					measured.Get()
					top := float32(0)
					for _, h := range hs[:i] {
						top += h
					}
					return sty.Height(max(0, min(hs[i], limit-top)))
				})).Children(func() {
					Column().Style(sty.NoShrink(true)).OnResize(func(sz Size) {
						if sz.Height != hs[i] {
							hs[i] = sz.Height
							measured.Set(measured.Peek() + 1)
						}
					}).Children(func() {
						Box().Style(sty.Height(bh))
					})
				})
			}
			Box().Label("below").Style(sty.Height(10))
		})
	}, 300, 400)
	for i, want := range []float32{30, 50, 20} {
		if r := box(t, tt, fmt.Sprint("cut", i)); r.H != want {
			t.Errorf("block %d shows %v high, want %v", i, r.H, want)
		}
	}
	if r := box(t, tt, "below"); r.Y != limit {
		t.Errorf("below is at %v, want the fold's %v", r.Y, limit)
	}
}

// An element inside another, both with OnResize, where the inner's fn
// resizes the outer: both hear their sizes in the same frame.
func TestOnResizeNested(t *testing.T) {
	var outerH, innerH float32
	tt := NewTester(func() {
		extra := NewSignal[float32](0)
		Column().Style(sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
			Column().Label("outer").OnResize(func(sz Size) { outerH = sz.Height }).Children(func() {
				Column().Style(sty.NoShrink(true)).OnResize(func(sz Size) { innerH = sz.Height; extra.Set(sz.Height / 2) }).Children(func() {
					Box().Style(sty.Height(40))
				})
				Box().Style(sty.Height(extra.Get))
			})
		})
	}, 300, 400)
	if innerH != 40 || outerH != 60 {
		t.Errorf("told inner %v and outer %v, want 40 and 60", innerH, outerH)
	}
	if r := box(t, tt, "outer"); r.H != 60 {
		t.Errorf("outer is %v high, want 60", r.H)
	}
}

// fn that resizes its own element, against the rule, ends the frame: the
// frame's rounds are few, and the size goes on settling in the frames
// after, each telling it a few times at most.
func TestOnResizeOfItselfEndsTheFrame(t *testing.T) {
	told := 0
	tt := NewTester(func() {
		h := NewSignal[float32](10)
		Column().Style(sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
			Column().Label("grows").OnResize(func(sz Size) { told++; h.Set(sz.Height + 1) }).Children(func() {
				Box().Style(sty.Height(h.Get))
			})
		})
	}, 300, 400)
	if told == 0 || told > 8 {
		t.Errorf("the first frame told it %d times, want 1 to 8", told)
	}
	told = 0
	tt.Frame()
	if told > 8 {
		t.Errorf("a frame told it %d times, want 8 at most", told)
	}
}

// An element removed hears nothing more, and one shown again hears the
// size it shows at.
func TestOnResizeRemovedAndHidden(t *testing.T) {
	shown := NewSignal(true)
	hidden := NewSignal(false)
	content := NewSignal[float32](20)
	var heard []float32
	tt := NewTester(func() {
		Column().Style(sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
			Show(shown.Get, func() {
				Box().Label("box").Hidden(hidden.Get).OnResize(func(sz Size) { heard = append(heard, sz.Height) }).Children(func() {
					Box().Style(sty.Height(content.Get))
				})
			})
		})
	}, 300, 400)
	if len(heard) != 1 || heard[0] != 20 {
		t.Fatalf("heard %v, want [20]", heard)
	}
	hidden.Set(true)
	tt.Frame()
	content.Set(30)
	tt.Frame()
	if len(heard) != 1 {
		t.Errorf("hidden, it heard %v", heard[1:])
	}
	hidden.Set(false)
	tt.Frame()
	if len(heard) != 2 || heard[1] != 30 {
		t.Errorf("shown again, heard %v, want [20 30]", heard)
	}
	shown.Set(false)
	tt.Frame()
	content.Set(40)
	tt.Frame()
	if len(heard) != 2 {
		t.Errorf("removed, it heard %v", heard[2:])
	}
}
