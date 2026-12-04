package ui

import (
	"math"
	"time"
)

// scrollLock locks a touchpad gesture to the axis it starts on, as AppKit's
// scroll views and browsers do: a gesture that starts mostly vertical
// scrolls only vertically until it ends, its momentum included, however
// the fingers drift sideways, and one mostly horizontal only sideways; one
// that starts clearly diagonal scrolls both ways. Without it the least
// drift of the fingers scrolled code, diffs and tables sideways as they
// were read down. A wheel's notches aren't locked (Shift turning one
// sideways is the app's, in scroll). Every scroll goes through it, before
// handlers see it, so an editor that scrolls itself is locked as
// containers are; a handler of ScrollFreely, as a canvas that pans both
// ways, gets the scroll unlocked.
type scrollLock struct {
	axis scrollAxis
	// at is when the last touchpad scroll came; held is what a gesture
	// moved before its direction was clear, given once it is.
	at    time.Time
	heldX float32
	heldY float32
}

type scrollAxis uint8

const (
	axisUndecided scrollAxis = iota
	axisY
	axisX
	axisBoth
)

const (
	// scrollGestureGap is the pause between touchpad scrolls that ends a
	// gesture where the platform doesn't mark its start (ScrollBegan).
	scrollGestureGap = 250 * time.Millisecond
	// scrollLockRatio is how many times more one axis must move than the
	// other to lock to it (about 27°): between, it scrolls both ways.
	scrollLockRatio = 2
)

// scroll returns what of a scroll of dx, dy at now moves, locked to its
// gesture's axis.
func (l *scrollLock) scroll(now time.Time, dx, dy float32, precise, momentum, began bool) (float32, float32) {
	if !precise {
		*l = scrollLock{}
		return dx, dy
	}
	if began || !momentum && now.Sub(l.at) > scrollGestureGap {
		l.axis = axisUndecided
	}
	l.at = now
	if l.axis == axisUndecided {
		// Decided by the gesture's first move.
		ax, ay := float32(math.Abs(float64(dx))), float32(math.Abs(float64(dy)))
		switch {
		case ax == 0 && ay == 0:
			return 0, 0
		case ay >= scrollLockRatio*ax:
			l.axis = axisY
		case ax >= scrollLockRatio*ay:
			l.axis = axisX
		default:
			l.axis = axisBoth
		}
	}
	switch l.axis {
	case axisY:
		dx = 0
	case axisX:
		dy = 0
	}
	return dx, dy
}
