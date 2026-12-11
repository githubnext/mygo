package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A Draw follows what it reads with Get: a change paints the element
// again, alone, with no binding run and nothing measured or laid out;
// an equal Set and a Peek'd value paint nothing.
func TestDrawFollowsWhatItReads(t *testing.T) {
	level, peeked := NewSignal(0.25), NewSignal(1)
	drawn := 0
	var seen float64
	tt := NewTester(func() {
		Column().Children(func() {
			Text("label")
			Box().Style(style.Width(100), style.Height(4)).Draw(func(p *Painter, r Rect) {
				drawn++
				seen = level.Get()
				_ = peeked.Peek()
				p.Fill(Rect{X: r.X, Y: r.Y, W: r.W * float32(seen), H: r.H}, style.Palette.Accent, 0)
			})
		})
	}, 200, 100)
	if drawn != 1 {
		t.Fatalf("drawn %d times on the first frame, want 1", drawn)
	}
	before := tt.Stats()
	level.Set(0.5)
	tt.Frame()
	d := diff(tt.Stats(), before)
	if drawn != 2 || seen != 0.5 {
		t.Fatalf("a change of what it read: drawn %d times (want 2), saw %v", drawn, seen)
	}
	// Painted: the element and its two ancestors, as a Repaint paints, not
	// the text beside it.
	if d.Bindings != 0 || d.Made != 0 || d.Measured != 0 || d.Arranged != 0 || d.Shaped != 0 || d.Painted != 3 {
		t.Errorf("a repaint ran %d bindings, made %d, measured %d, arranged %d, shaped %d, painted %d; want 0, 0, 0, 0, 0, 3",
			d.Bindings, d.Made, d.Measured, d.Arranged, d.Shaped, d.Painted)
	}
	level.Set(0.5)
	tt.Frame()
	peeked.Set(2)
	tt.Frame()
	if drawn != 2 {
		t.Errorf("an equal Set and a Peek'd value painted it: drawn %d times, want 2", drawn)
	}
	// It goes on following after a repaint, and the repaint read anew.
	level.Set(0.75)
	tt.Frame()
	if drawn != 3 || seen != 0.75 {
		t.Errorf("a second change: drawn %d times (want 3), saw %v", drawn, seen)
	}
	if u, w := tt.Untracked(), tt.OwnedWrites(); len(u) != 0 || len(w) != 0 {
		t.Errorf("reported %v %v", u, w)
	}
}

// DrawOver follows what it reads, and so does a Draw reading a memo and a
// store's Select: only the element whose reads changed paints again.
func TestDrawOverAndSelectsFollow(t *testing.T) {
	type model struct{ A, B int }
	st := NewStore(model{})
	a := st.Select(func(m *model) int { return m.A })
	b := NewMemo(func() int { return st.Get().B * 2 })
	drawnA, drawnB := 0, 0
	tt := NewTester(func() {
		Row().Children(func() {
			Box().Style(style.Width(10), style.Height(10)).DrawOver(func(p *Painter, r Rect) {
				drawnA++
				_ = a.Get()
			})
			Box().Style(style.Width(10), style.Height(10)).Draw(func(p *Painter, r Rect) {
				drawnB++
				_ = b.Get()
			})
		})
	}, 100, 100)
	st.Update(func(m *model) { m.A = 1 })
	tt.Frame()
	if drawnA != 2 || drawnB != 1 {
		t.Errorf("A changed: drawn %d and %d times, want 2 and 1", drawnA, drawnB)
	}
	st.Update(func(m *model) { m.B = 1 })
	tt.Frame()
	if drawnA != 2 || drawnB != 2 {
		t.Errorf("B changed: drawn %d and %d times, want 2 and 2", drawnA, drawnB)
	}
}

// A Draw whose element went follows nothing: what it read changing
// paints nothing, and its tracker goes with what made the element.
func TestDrawGoesWithItsElement(t *testing.T) {
	shown, level := NewSignal(true), NewSignal(0)
	drawn := 0
	tt := NewTester(func() {
		Show(shown, func() {
			Box().Style(style.Width(10), style.Height(10)).Draw(func(p *Painter, r Rect) {
				drawn++
				_ = level.Get()
			})
		})
	}, 100, 100)
	shown.Set(false)
	tt.Frame()
	before := tt.Stats()
	level.Set(1)
	tt.Frame()
	if d := diff(tt.Stats(), before); drawn != 1 || d.Painted != 0 {
		t.Errorf("after its element went: drawn %d times (want 1), painted %d", drawn, d.Painted)
	}
}

// A window that closed follows nothing its drawings read: a change after
// it closed marks no node of the nodes it freed (it panicked so, a
// drawing reading the app's language as the app quit).
func TestDrawAfterTheWindowClosed(t *testing.T) {
	level := NewSignal(0)
	drawn := 0
	tt := NewTester(func() {
		Box().Style(style.Width(10), style.Height(10)).Draw(func(p *Painter, r Rect) {
			drawn++
			_ = level.Get()
		})
	}, 100, 100)
	tt.e.close()
	level.Set(1)
	if drawn != 1 {
		t.Errorf("drawn %d times, want 1", drawn)
	}
}
