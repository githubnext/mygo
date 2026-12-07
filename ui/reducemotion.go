package ui

import (
	"sync/atomic"

	"github.com/egoist/mygo/internal/surface"
)

// ReduceMotionMode is an app's own choice of motion, over the desktop's
// (SetReduceMotion).
type ReduceMotionMode int32

const (
	// ReduceMotionSystem follows the desktop's Reduce Motion: the default.
	ReduceMotionSystem ReduceMotionMode = iota
	// ReduceMotionOn asks for less motion whatever the desktop says.
	ReduceMotionOn
	// ReduceMotionOff moves in full whatever the desktop says.
	ReduceMotionOff
)

// reduceMotionMode is the app's choice (SetReduceMotion).
var reduceMotionMode atomic.Int32

// SetReduceMotion sets Preferences.ReduceMotion for every window from the
// app's own setting, as an app with a Reduce motion setting of its own
// offers: ReduceMotionOn and ReduceMotionOff override the desktop, and
// ReduceMotionSystem follows it again. The open windows take it on their
// main loop's next turn, and windows opened later as they open: every
// animation that follows ReduceMotion (Animate, transitions, scrolling,
// lists' moves) and Context.Preferences follow it, as they follow a
// change of the desktop's. A change of the desktop's while overridden
// changes nothing until ReduceMotionSystem. MYGO_REDUCE_MOTION=1 still
// wins. Testers follow it as windows do, from their next frame; Recorders
// and Render keep the Preferences they were given. Safe from any
// goroutine.
func SetReduceMotion(m ReduceMotionMode) {
	if ReduceMotionMode(reduceMotionMode.Swap(int32(m))) == m {
		return
	}
	if h := windowsMain.Load(); h != nil && surface.RefreshPreferences != nil {
		h.post(surface.RefreshPreferences)
	}
}

// motionOver returns whether the window asks for less motion, the
// desktop asking for it or not: the app's choice over the desktop's for
// the windows that follow it.
func motionOver(desktop bool) bool {
	return ReduceMotionMode(reduceMotionMode.Load()).over(desktop)
}

func (m ReduceMotionMode) over(desktop bool) bool {
	switch m {
	case ReduceMotionOn:
		return true
	case ReduceMotionOff:
		return reduceMotionForced
	}
	return desktop
}

// followMotion applies the app setting on the Tester's own thread.
func (t *Tester) followMotion() {
	m := ReduceMotionMode(reduceMotionMode.Load())
	if m == t.motionMode {
		return
	}
	t.motionMode = m
	pr := t.e.preferences()
	pr.ReduceMotion = m.over(t.desktopMotion)
	t.e.setPreferences(pr)
}
