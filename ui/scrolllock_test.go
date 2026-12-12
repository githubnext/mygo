package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// scrollLockTester is a container that scrolls both ways over content
// wider and taller than it.
func scrollLockTester(s *ScrollState) *Tester {
	return NewTester(func() {
		Box().Style(style.Width(200), style.Height(200), style.Overflow(style.ScrollBoth)).TrackScroll(s).Children(func() {
			Box().Style(style.Width(2000), style.Height(2000), style.NoShrink(true))
		})
	}, 300, 300)
}

// gesture sends a touchpad gesture of n moves of dx, dy, a frame apart.
func gesture(tt *Tester, n int, dx, dy float32) {
	moves := make([]Point, n)
	for i := range moves {
		moves[i] = Point{dx, dy}
	}
	tt.ScrollGesture(Point{100, 100}, moves...)
}

// gestureOn goes on with the gesture gesture began: more moves, no new
// start.
func gestureOn(tt *Tester, n int, dx, dy float32) {
	for range n {
		tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, DX: float64(dx), DY: float64(dy), Precise: true})
		tt.Advance(16 * time.Millisecond)
	}
}

// A touchpad gesture locks to the axis it starts on, as AppKit's scroll
// views and browsers do: mostly vertical stays vertical however the
// fingers drift sideways, mostly horizontal stays horizontal, and a
// clearly diagonal start scrolls both ways. A new gesture decides again;
// a wheel, Shift turning it sideways, isn't locked.
func TestScrollLocksToTheAxisAGestureStartsOn(t *testing.T) {
	s := NewScrollState()
	tt := scrollLockTester(s)

	gesture(tt, 20, 1.5, 10) // down, drifting right
	if s.X() != 0 || s.Y() == 0 {
		t.Fatalf("a vertical gesture drifting sideways scrolled to %v, %v: want x 0", s.X(), s.Y())
	}
	gestureOn(tt, 10, 4, 3) // the same gesture, the fingers turning: still vertical
	if s.X() != 0 {
		t.Fatalf("a vertical gesture turning sideways scrolled x to %v", s.X())
	}

	// A platform that marks no gesture's start: a pause starts the next.
	tt.Advance(time.Second)
	gestureOn(tt, 10, 10, 1.5)
	if s.X() == 0 {
		t.Fatal("after a pause, a horizontal gesture with no start marked didn't scroll sideways")
	}
	tt.Advance(time.Second)
	y := s.Y()
	gesture(tt, 20, 10, 1.5) // right, drifting down
	if s.Y() != y {
		t.Fatalf("a horizontal gesture drifting down scrolled y from %v to %v", y, s.Y())
	}

	tt.Advance(time.Second)
	x, y := s.X(), s.Y()
	gesture(tt, 10, 6, 6) // diagonal
	if s.X() == x || s.Y() == y {
		t.Fatalf("a diagonal gesture scrolled from %v, %v to %v, %v: want both", x, y, s.X(), s.Y())
	}

	// A wheel turned with Shift goes sideways, and a wheel's notches
	// aren't a gesture to lock.
	tt.Advance(time.Second)
	x = s.X()
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, DY: 40, Mods: platform.Modifiers(Shift)})
	tt.Advance(time.Second)
	if s.X() == x {
		t.Fatal("Shift and the wheel didn't scroll sideways")
	}
}

// Windows delivers horizontal and vertical wheel messages separately.
// Either may arrive first even for a diagonal gesture.
func TestSplitScrollPreservesBothAxes(t *testing.T) {
	for _, horizontalFirst := range []bool{false, true} {
		s := NewScrollState()
		tt := scrollLockTester(s)
		for i := range 20 {
			ev := platform.SurfaceEvent{Kind: platform.PointerScroll, X: 100, Y: 100, Precise: true, SplitScroll: true}
			if (i%2 == 0) == horizontalFirst {
				ev.DX = 6
			} else {
				ev.DY = 6
			}
			tt.send(ev)
			tt.Advance(16 * time.Millisecond)
		}
		if s.X() != 60 || s.Y() != 60 {
			t.Errorf("horizontal first %v: got (%v, %v), want (60, 60)", horizontalFirst, s.X(), s.Y())
		}
		tt.Close()
	}
}
