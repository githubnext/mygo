package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// bindingsRun counts the bindings and effects run so far.
func bindingsRun() int { return reactive.ReadStats().Effects }

// roleOf returns the role assistive technology reads of the node labeled
// label, and whether it reads one.
func roleOf(tt *Tester, label string) (AccessRole, bool) {
	for _, n := range tt.Access().Nodes {
		if n.Label == label {
			return n.Role, true
		}
	}
	return 0, false
}

// Role given a function follows it: a row that comes to open something is
// read as a button, and acts as one, with no node made anew and no
// binding run but its role's.
func TestRoleFollowsAReader(t *testing.T) {
	opens := NewSignal(false)
	clicks := 0
	tt := NewTester(func() {
		Row().Style(style.Width(100), style.Height(20)).Label("Thought").Focusable().
			Role(func() AccessRole {
				if opens.Get() {
					return RoleButton
				}
				return RoleGroup
			}).
			OnClick(func() { clicks++ }).
			Children(func() { Text("Thought") })
	}, 200, 100)
	tt.Frame()
	if r, ok := roleOf(tt, "Thought"); !ok || r != RoleGroup {
		t.Fatalf("read as %v (%v), want a group", r, ok)
	}
	before := tt.Stats()
	opens.Set(true)
	tt.Frame()
	d := diff(tt.Stats(), before)
	if r, _ := roleOf(tt, "Thought"); r != RoleButton {
		t.Errorf("after it opens something: read as %v, want a button", r)
	}
	if d.Made != 0 || d.Bindings != 1 || d.Measured != 0 {
		t.Errorf("the role changing made %d nodes, ran %d bindings, measured %d; want 0, 1, 0", d.Made, d.Bindings, d.Measured)
	}
	// It acts as its role says: a link takes Enter alone, a button Space too.
	if err := tt.Focus("Thought"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, KeySpace)
	if clicks != 1 {
		t.Errorf("Space on the button: %d clicks, want 1", clicks)
	}
	link := NewSignal(RoleLink)
	clicks = 0
	tt2 := NewTester(func() {
		Row().Style(style.Width(100), style.Height(20)).Label("More").Focusable().Role(link).
			OnClick(func() { clicks++ })
	}, 200, 100)
	if err := tt2.Focus("More"); err != nil {
		t.Fatal(err)
	}
	tt2.Key(0, KeySpace)
	link.Set(RoleButton)
	tt2.Frame()
	tt2.Key(0, KeySpace)
	if clicks != 1 {
		t.Errorf("Space on a link, then on the button its signal made it: %d clicks, want 1", clicks)
	}
	if r, _ := roleOf(tt2, "More"); r != RoleButton {
		t.Errorf("a signal's role: read as %v, want a button", r)
	}
}

// A role given as a value makes no binding.
func TestRoleValueBindsNothing(t *testing.T) {
	var made int
	tt := NewTester(func() {
		before := bindingsRun()
		Box().Role(RoleImage).Label("Logo").Style(style.Width(10), style.Height(10))
		made = bindingsRun() - before
	}, 100, 100)
	if made != 0 {
		t.Errorf("a role given as a value ran %d bindings", made)
	}
	if r, _ := roleOf(tt, "Logo"); r != RoleImage {
		t.Errorf("read as %v, want an image", r)
	}
}

// A handle that moves the window only at times is a box a Show puts
// under what is there (docs/ui/windows.md): while shown, a press on the
// header's empty room moves the window and one on its button clicks it;
// hidden, neither moves it; and only the handle is made or goes.
func TestDragWindowHandleWhileShown(t *testing.T) {
	folded := NewSignal(false)
	clicks := 0
	tt := NewTester(func() {
		Column().Style(style.Align(style.Start)).Children(func() {
			Row().Style(style.Width(400), style.Height(40)).Children(func() {
				Show(folded, func() {
					Box().Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
						style.ZIndex(-1)).DragWindow()
				})
				Button("Pick").OnClick(func() { clicks++ })
			})
		})
	}, 400, 300)
	pick, _ := tt.Find("Pick")
	tt.ClickAt(Point{300, 20})
	if tt.WindowDrags() != 0 {
		t.Fatalf("not folded: the header moved the window %d times", tt.WindowDrags())
	}
	before := tt.Stats()
	folded.Set(true)
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Made != 1 {
		t.Errorf("folding made %d nodes, want 1 (the handle)", d.Made)
	}
	tt.ClickAt(Point{300, 20})
	tt.ClickAt(pick.Center())
	if tt.WindowDrags() != 1 || clicks != 1 {
		t.Errorf("folded: the window moved %d times, the button clicked %d times; want 1, 1", tt.WindowDrags(), clicks)
	}
	if !tt.DragRegionAt(Point{300, 20}) || tt.DragRegionAt(pick.Center()) {
		t.Error("the handle's drag region is not the header's empty room")
	}
}
