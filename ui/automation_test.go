//go:build !mygo_noinspector

package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/style"
)

// automationFixture is a view with what plugins/automation drives: a
// keyed button, keyed rows, a text input, a slider and a checkbox.
func automationFixture() (view func(), count *Signal[int], name *Signal[string], level *Signal[float64], dark *Signal[bool]) {
	count, name, level, dark = NewSignal(0), NewSignal(""), NewSignal(0.5), NewSignal(false)
	items := NewSignalFunc([]string{"one", "two"}, nil)
	view = func() {
		Column().Children(func() {
			Button("Add").Key("add").OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
			For(items, func(s string) string { return s }, func(s string) {
				Row().Children(func() { Button("Row " + s) })
			})
			TextInput(name).Label("Name")
			Slider(level, 0, 1).Label("Level")
			Checkbox(dark, "Dark mode")
		})
	}
	return
}

// TestAutomationKeys: the keys an app gives elements, and those of the
// rows of a For, name elements assistive technology sees.
func TestAutomationKeys(t *testing.T) {
	view, _, _, _, _ := automationFixture()
	tt := NewTester(view, 400, 300)
	tree := tt.Access()
	keys := tt.e.automationKeys(tree)
	byKey := map[any]string{}
	for _, n := range tree.Nodes {
		if k, ok := keys[n.ID]; ok {
			byKey[k] = n.Label
		}
	}
	for k, label := range map[any]string{"add": "Add", "one": "Row one", "two": "Row two"} {
		if byKey[k] != label {
			t.Errorf("key %v names %q, not %q (keys %v)", k, byKey[k], label, byKey)
		}
	}
}

// TestAutomationActions: plugins/automation's actions, which come as
// assistive technology's, press, type into, step and check elements.
func TestAutomationActions(t *testing.T) {
	view, count, name, level, dark := automationFixture()
	tt := NewTester(view, 400, 300)
	id := func(label string) uint64 {
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return n.ID
			}
		}
		t.Fatalf("no element %q", label)
		return 0
	}
	act := func(label string, a platform.AccessActionKind, text string, from, to int) {
		tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: id(label), Action: a, Text: text, From: from, To: to})
	}
	act("Add", platform.AccessPress, "", 0, 0)
	act("Add", platform.AccessPress, "", 0, 0)
	if count.Peek() != 2 {
		t.Errorf("two presses counted %d", count.Peek())
	}
	act("Name", platform.AccessSetValue, "Ada", 0, 0)
	if name.Peek() != "Ada" || !tt.Focused("Name") {
		t.Errorf("set to Ada, the input holds %q, focused %v", name.Peek(), tt.Focused("Name"))
	}
	act("Name", platform.AccessSelectText, "", 1, 3)
	act("Name", platform.AccessInsertText, "l", 0, 0)
	if name.Peek() != "Al" {
		t.Errorf("da replaced by l: %q", name.Peek())
	}
	act("Name", platform.AccessSetValue, "Grace", 0, 0)
	if name.Peek() != "Grace" {
		t.Errorf("set again: %q", name.Peek())
	}
	before := level.Peek()
	act("Level", platform.AccessIncrement, "", 0, 0)
	if level.Peek() <= before {
		t.Errorf("incremented, the slider went from %v to %v", before, level.Peek())
	}
	act("Level", platform.AccessDecrement, "", 0, 0)
	if level.Peek() != before {
		t.Errorf("decremented, the slider is at %v, not %v", level.Peek(), before)
	}
	act("Dark mode", platform.AccessPress, "", 0, 0)
	if !dark.Peek() || !tt.Checked("Dark mode") {
		t.Error("pressed, the checkbox is not checked")
	}
	act("Add", platform.AccessFocus, "", 0, 0)
	if !tt.Focused("Add") {
		t.Error("focus did not move to Add")
	}
}

// automatedSurface is a surface of a size that tells whether any of it
// shows and draws what it is given nowhere.
type automatedSurface struct{ occludableSurface }

func (s *automatedSurface) Size() (float64, float64, float64)   { return 200, 100, 1 }
func (s *automatedSurface) PresentPixels([]byte, int, int, int) {}

// TestAutomationSettlesOutOfSight presses a button of a window out of
// sight whose surface draws no frame, as macOS's of a hidden window or
// behind the locked screen: the frame the press asks for, which Settle
// builds, then reads as pending no more, and the tree shows the outcome.
// Settling again builds nothing.
func TestAutomationSettlesOutOfSight(t *testing.T) {
	t.Setenv("MYGO_GPU", "0")
	s := &automatedSurface{}
	h := &windowHost{conn: &surface.Conn{Surface: s, Post: func(f func()) { f() }}}
	h.e = newEngine(h)
	count, builds := NewSignal(0), 0
	h.view = func() {
		Column().Children(func() {
			Text(func() string { builds++; return fmt.Sprintf("Count: %d", count.Get()) })
			Button("Add").OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
		})
	}
	a := automated{h}
	find := func(label string) uint64 {
		tree, _ := a.AutomationTree()
		for _, n := range tree.Nodes {
			if n.Label == label {
				return n.ID
			}
		}
		return 0
	}
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	add := find("Add")
	if add == 0 || !h.shown {
		t.Fatalf("no button, or the window never showed (%v)", h.shown)
	}

	s.occluded = true
	h.event(platform.SurfaceEvent{Kind: platform.AccessAction, ID: add, Action: platform.AccessPress})
	if !a.FramePending() {
		t.Fatal("no frame pending after the press")
	}
	a.Settle()
	if count.Peek() != 1 || a.FramePending() || find("Count: 1") == 0 {
		t.Fatalf("settled: count %d, pending %v", count.Peek(), a.FramePending())
	}
	built := builds
	a.Settle()
	if builds != built {
		t.Errorf("settling again built %d more", builds-built)
	}

	// A window that shows waits for the surface to draw what it built.
	s.occluded = false
	h.event(platform.SurfaceEvent{Kind: platform.AccessAction, ID: add, Action: platform.AccessPress})
	a.Settle()
	if count.Peek() != 2 || !a.FramePending() {
		t.Fatalf("a press in a window that shows, settled: count %d, pending %v", count.Peek(), a.FramePending())
	}
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	if a.FramePending() || find("Count: 2") == 0 {
		t.Errorf("after its frame: pending %v", a.FramePending())
	}
}

// TestAutomationSettlesWithEndlessLoops shows a pulse that repeats for
// ever, as an app's "working" dot: plugins/automation's settle (Settle,
// then FramePending until false) must not wait on it, which never stops,
// while the pulse goes on in the frames the surface draws. A Loop rests
// under Reduce Motion (MYGO_REDUCE_MOTION=1, as end-to-end tests run),
// but a pulse of opacity that says NonMotion goes on there too. A finite
// animation beside it is still pending until it ends.
func TestAutomationSettlesWithEndlessLoops(t *testing.T) {
	t.Setenv("MYGO_GPU", "0")
	for _, c := range []struct {
		name              string
		reduce, nonMotion bool
	}{
		{"Loop", false, false},
		{"Loop under Reduce Motion", true, false},
		{"NonMotion pulse", false, true},
		{"NonMotion pulse under Reduce Motion", true, true},
		{"Timeline repeating for ever", false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			was := reduceMotionForced
			reduceMotionForced = c.reduce
			t.Cleanup(func() { reduceMotionForced = was })
			s := &automatedSurface{}
			h := &windowHost{conn: &surface.Conn{Surface: s, Post: func(f func()) { f() },
				Preferences: func() platform.Preferences { return platform.Preferences{} }}}
			h.e = newEngine(h)
			h.preferences()
			width := NewSignal[float32](10)
			var pulse *Animated
			var tl *Timeline
			var grow *Animated
			h.view = func() {
				switch {
				case c.name == "Timeline repeating for ever":
					tl = NewTimeline(TimelineOptions{Repeat: RepeatForever})
					op := tl.Tween(Tween{From: 0.3, To: 1, Duration: time.Second})
					Box().Style(style.Width(10), style.Height(10), LiveOpacity(op.Get))
				case c.nonMotion:
					pulse = Keyframes([]Keyframe{{Value: 0.3}, {At: time.Second, Value: 1}},
						KeyframeOptions{Repeat: RepeatForever, NonMotion: true})
					Box().Style(style.Width(10), style.Height(10), LiveOpacity(pulse))
				default:
					pulse = Loop(time.Second, Linear)
					Box().Style(style.Width(10), style.Height(10), LiveOpacity(pulse))
				}
				grow = AnimateTo(width.Get, Animation{Duration: time.Hour})
				Box().Style(style.Dynamic(func() style.Attr { return style.Of(style.Width(grow.Get()), style.Height(10)) }))
			}
			a := automated{h}
			frames := func() int { return h.e.stats.Frames }
			// Each frame the surface asks for comes a refresh after the
			// last, as a display's do: drawn at time.Now(), two frames in
			// a row could have the same time where the clock moves in
			// ticks (Windows), and a loop's value stays put between them.
			frame := func() {
				at := h.e.now
				if now := time.Now(); now.After(at) {
					at = now
				}
				h.frameAt = at.Add(16 * time.Millisecond)
				h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
			}
			frame()
			frame()
			running := pulse != nil && pulse.loop.Running() || tl != nil && tl.Playing()
			if want := !c.reduce || c.nonMotion; running != want {
				t.Fatalf("the pulse runs %v, want %v", running, want)
			}
			if a.FramePending() {
				t.Fatal("pending with only the endless pulse running")
			}
			n := frames()
			a.Settle()
			if frames() != n || a.FramePending() {
				t.Errorf("settling built %d frames, pending %v", frames()-n, a.FramePending())
			}
			if running {
				// The surface still draws the pulse's frames.
				frame()
				if frames() == n {
					t.Error("the pulse drew no frame")
				}
			}

			// A change that animates is pending while it moves, beside
			// the pulse, and no more once it stops.
			width.Set(50)
			if !a.FramePending() {
				t.Fatal("no frame pending after a change")
			}
			frame()
			if a.FramePending() != !c.reduce {
				// Under Reduce Motion the change moves at once.
				t.Fatalf("pending %v while the change animates, Reduce Motion %v", a.FramePending(), c.reduce)
			}
			h.e.handle(grow.Stop)
			frame()
			if a.FramePending() {
				t.Error("pending after the change stopped")
			}
			if tl != nil {
				h.e.frame(h.e.now.Add(100 * time.Millisecond))
				// The loop is already running; reversing it does not need
				// to change the current style to make its next frame pending.
				h.e.handle(tl.Reverse)
				if !tl.Playing() || !a.FramePending() {
					t.Fatalf("after reversing: playing %v, pending %v", tl.Playing(), a.FramePending())
				}
			}
		})
	}
}
