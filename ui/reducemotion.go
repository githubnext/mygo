package ui

import (
	"runtime"
	"sync"
	"sync/atomic"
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

// followers are the engines that follow the app's choice of motion: the
// open windows' and the Testers'. SetReduceMotion tells each on its own
// thread (host.post).
var followers struct {
	sync.Mutex
	all map[*engine]struct{}
}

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
	followers.Lock()
	defer followers.Unlock()
	for e := range followers.all {
		e.host.post(e.followMotion)
	}
}

// motionOver returns whether the window asks for less motion, the
// desktop asking for it or not: the app's choice over the desktop's for
// the windows that follow it.
func (e *engine) motionOver(desktop bool) bool {
	if !e.appMotion {
		return desktop
	}
	switch ReduceMotionMode(reduceMotionMode.Load()) {
	case ReduceMotionOn:
		return true
	case ReduceMotionOff:
		return reduceMotionForced
	}
	return desktop
}

// followMotion lays the app's choice of motion over the desktop's again,
// on the engine's thread.
func (e *engine) followMotion() {
	if e.closed {
		return
	}
	pr := e.prefs
	pr.ReduceMotion = e.desktopMotion
	e.setPreferences(pr)
}

// followApp makes the engine follow the app's choice of motion
// (SetReduceMotion) until unfollowApp.
func (e *engine) followApp() {
	followers.Lock()
	if followers.all == nil {
		followers.all = map[*engine]struct{}{}
	}
	followers.all[e] = struct{}{}
	e.appMotion = true
	followers.Unlock()
	e.followMotion()
}

func (e *engine) unfollowApp() {
	followers.Lock()
	delete(followers.all, e)
	followers.Unlock()
}

// followAppTester makes a Tester's engine follow the app's choice of
// motion while the Tester is reachable: Testers are never closed.
func followAppTester(t *Tester) {
	t.e.followApp()
	runtime.AddCleanup(t, (*engine).unfollowApp, t.e)
}
