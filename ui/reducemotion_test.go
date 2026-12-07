package ui

import (
	"runtime"
	"testing"
	"time"
	"weak"
)

// motionProbe is a Tester whose view reads Preferences in an effect,
// counting its runs, and holds a value that animates over a second.
type motionProbe struct {
	tt     *Tester
	a      *Animated
	reduce bool
	runs   int
}

func newMotionProbe(t *testing.T) *motionProbe {
	t.Helper()
	m := &motionProbe{}
	m.tt = NewTester(func() {
		c := Current()
		m.a = NewAnimated(0, Animation{Duration: time.Second, Ease: Linear})
		Effect(func() {
			m.reduce = c.Preferences().ReduceMotion
			m.runs++
		})
	}, 100, 100)
	return m
}

// moves sets the value to a new target and reports whether the next frame
// left it on its way, as it is with motion, rather than at the target.
func (m *motionProbe) moves(t *testing.T) bool {
	t.Helper()
	to := m.a.Peek() + 100
	m.a.Set(to)
	m.tt.Frame()
	moving := m.a.Peek() != to
	// Settle, for the next.
	m.tt.Advance(2 * time.Second)
	if m.a.Peek() != to {
		t.Fatalf("the value settled at %v, not %v", m.a.Peek(), to)
	}
	return moving
}

func (m *motionProbe) want(t *testing.T, what string, reduce bool, runs int) {
	t.Helper()
	if m.reduce != reduce || m.runs != runs {
		t.Fatalf("%s: Preferences().ReduceMotion %v after %d runs of the effect; want %v after %d", what, m.reduce, m.runs, reduce, runs)
	}
	if got := m.tt.e.preferences().ReduceMotion; got != reduce {
		t.Fatalf("%s: the window's ReduceMotion %v, want %v", what, got, reduce)
	}
	if m.moves(t) == reduce {
		t.Fatalf("%s: with ReduceMotion %v, Animated moved %v", what, reduce, !reduce)
	}
}

// An open window takes the app's choice on its next turn, once, and its
// animations follow it.
func TestSetReduceMotionOpenWindow(t *testing.T) {
	defer SetReduceMotion(ReduceMotionSystem)
	m := newMotionProbe(t)
	m.want(t, "by default", false, 1)
	SetReduceMotion(ReduceMotionOn)
	if m.reduce || !m.tt.FrameRequested() {
		t.Fatalf("SetReduceMotion: applied at once (%v) or posted nothing (%v)", m.reduce, m.tt.FrameRequested())
	}
	m.tt.Frame()
	m.want(t, "ReduceMotionOn", true, 2)
	// The same choice again posts nothing.
	SetReduceMotion(ReduceMotionOn)
	if m.tt.FrameRequested() {
		t.Fatal("the same choice again posted to the window")
	}
	m.tt.Frame()
	m.want(t, "ReduceMotionOn again", true, 2)
}

// A window opened after the choice follows it from its first frame.
func TestSetReduceMotionWindowOpenedLater(t *testing.T) {
	defer SetReduceMotion(ReduceMotionSystem)
	SetReduceMotion(ReduceMotionOn)
	m := newMotionProbe(t)
	m.want(t, "opened under ReduceMotionOn", true, 1)
	// TesterOptions.ReduceMotion is the desktop's, under the app's choice.
	SetReduceMotion(ReduceMotionOff)
	var reduce bool
	NewTesterWith(func() { reduce = Current().Preferences().ReduceMotion }, 100, 100, TesterOptions{ReduceMotion: true})
	if reduce {
		t.Fatal("ReduceMotionOff: a Tester opened with the desktop's Reduce Motion reduces motion")
	}
}

// ReduceMotionSystem follows the desktop again, whatever it said.
func TestSetReduceMotionBackToSystem(t *testing.T) {
	defer SetReduceMotion(ReduceMotionSystem)
	m := newMotionProbe(t)
	m.tt.SetReduceMotion(true)
	m.want(t, "the desktop's Reduce Motion", true, 2)
	SetReduceMotion(ReduceMotionOff)
	m.tt.Frame()
	m.want(t, "ReduceMotionOff", false, 3)
	SetReduceMotion(ReduceMotionSystem)
	m.tt.Frame()
	m.want(t, "back to ReduceMotionSystem", true, 4)
	m.tt.SetReduceMotion(false)
	m.want(t, "the desktop's motion", false, 5)
}

// A change of the desktop's while overridden changes nothing, and runs
// nothing that reads Preferences, until the app follows the desktop again,
// which then takes the desktop's latest.
func TestSetReduceMotionDesktopChangesWhileOverridden(t *testing.T) {
	defer SetReduceMotion(ReduceMotionSystem)
	m := newMotionProbe(t)
	SetReduceMotion(ReduceMotionOff)
	m.tt.Frame()
	m.want(t, "ReduceMotionOff", false, 1)
	m.tt.SetReduceMotion(true)
	m.want(t, "ReduceMotionOff under the desktop's Reduce Motion", false, 1)
	SetReduceMotion(ReduceMotionOn)
	m.tt.Frame()
	m.want(t, "ReduceMotionOn", true, 2)
	m.tt.SetReduceMotion(false)
	m.want(t, "ReduceMotionOn under the desktop's motion", true, 2)
	m.tt.SetReduceMotion(true)
	m.want(t, "ReduceMotionOn under the desktop's Reduce Motion", true, 2)
	SetReduceMotion(ReduceMotionSystem)
	m.tt.Frame()
	m.want(t, "back to the desktop's Reduce Motion", true, 2)
	m.tt.SetReduceMotion(false)
	m.want(t, "the desktop's motion", false, 3)
}

// An event handler may close over its own Tester. A process-wide engine
// registry would keep the handler, Tester, and entire window tree live.
func TestReduceMotionReleasesTester(t *testing.T) {
	w := func() weak.Pointer[Tester] {
		var tt *Tester
		tt = NewTester(func() { Button("Frame").OnClick(func() { tt.Frame() }) }, 100, 100)
		return weak.Make(tt)
	}()
	runtime.GC()
	if w.Value() != nil {
		t.Fatal("unreachable Tester is retained")
	}
}
