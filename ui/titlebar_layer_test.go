package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestAttachedClearOfControls: a panel attached beside an element near
// the window's controls, in a window with a hidden title bar, goes where
// it doesn't overlap them (with the placement's margin round them): to
// the other side of its anchor, or else out of their way, below or beside
// them, and AttachedPlacement tells the side it went to. With no title
// bar, and for a menu at a point, it goes where it would; clearing it
// lays out nothing more.
func TestAttachedClearOfControls(t *testing.T) {
	macOS := TitleBar{Height: 28, Left: 70, Bottom: 20} // the traffic lights
	windows := TitleBar{Height: 32, Right: 138}         // the window buttons
	for _, c := range []struct {
		name     string
		bar      TitleBar
		target   Rect // where the anchor is
		place    Placement
		want     Rect // where the panel goes, 40×30
		wantSide Side
	}{
		// A tip above a button below the traffic lights would cover them:
		// it goes below.
		{"above, flips below", macOS, Rect{60, 40, 40, 20}, Placement{Side: SideTop, Offset: 6}, Rect{60, 66, 40, 30}, SideBottom},
		// To the right of a button under the traffic lights, the panel
		// beside them: the left has no room, so it moves out of their
		// way, below them, which moves it less than past them…
		{"right, moves below them", macOS, Rect{0, 0, 30, 20}, Placement{Side: SideRight, Offset: 4}, Rect{34, 24, 40, 30}, SideRight},
		// …or past them, which moves it less than below them.
		{"right, moves past them", macOS, Rect{30, 0, 30, 20}, Placement{Side: SideRight, Offset: 4}, Rect{74, 4, 40, 30}, SideRight},
		// Below a button at the right, under the window buttons: below
		// them.
		{"below, moves below", windows, Rect{356, 0, 40, 28}, Placement{Offset: 2, Align: style.End}, Rect{356, 36, 40, 30}, SideBottom},
		{"beside either would overlap the other", TitleBar{Left: 195, Right: 175, Bottom: 50}, Rect{150, 0, 30, 20},
			Placement{Side: SideRight, Offset: 4}, Rect{184, 54, 40, 30}, SideRight},
		{"neither move fits", TitleBar{Left: 395, Bottom: 285}, Rect{150, 0, 30, 20},
			Placement{Side: SideRight, Offset: 4}, Rect{184, 4, 40, 30}, SideRight},
		// Clear of the controls: as asked.
		{"clear", macOS, Rect{200, 100, 40, 20}, Placement{Side: SideTop, Offset: 6}, Rect{200, 64, 40, 30}, SideTop},
		{"no title bar", TitleBar{}, Rect{60, 40, 40, 20}, Placement{Side: SideTop, Offset: 6}, Rect{60, 4, 40, 30}, SideTop},
	} {
		t.Run(c.name, func(t *testing.T) {
			open := NewSignal(false)
			var panel Element
			tt := NewTester(func() {
				target := Box().Label("Target").Style(style.Position(style.Absolute), style.Left(c.target.X), style.Top(c.target.Y),
					style.Width(c.target.W), style.Height(c.target.H))
				Show(open, func() {
					AttachTo(target, c.place, func(p Element) {
						panel = p
						p.Label("Panel").Style(style.Width(40), style.Height(30))
					})
				})
			}, 400, 300)
			tt.SetTitleBar(c.bar)
			before := tt.Stats()
			open.Set(true)
			tt.Frame()
			got := box(t, tt, "Panel")
			if got != c.want {
				t.Errorf("the panel is at %v, want %v", got, c.want)
			}
			tt.Frame() // the view hears of the side after the frame
			if s := panel.AttachedPlacement().Side; s != c.wantSide {
				t.Errorf("AttachedPlacement's side %v, want %v", s, c.wantSide)
			}
			after := tt.Stats()
			if m, a := after.Measured-before.Measured, after.Arranged-before.Arranged; m > 2 || a > 2 {
				t.Errorf("opening the panel measured %d and arranged %d nodes", m, a)
			}
		})
	}
}

// TestContextMenuUnderControls: a menu at a point opens there, under the
// controls too, as the system's menus do.
func TestContextMenuUnderControls(t *testing.T) {
	tt := NewTester(func() {
		Box().Label("Area").Style(style.Width(style.Fill), style.Height(style.Fill)).PopoverMenu(func(m *Menu) {
			m.Item("Copy")
		})
	}, 400, 300)
	tt.SetTitleBar(TitleBar{Height: 28, Left: 70, Bottom: 20})
	tt.RightClickAt(Point{20, 10})
	r := box(t, tt, "Copy")
	if r.X > 40 || r.Y > 30 {
		t.Errorf("the menu at (20, 10) went to %v", r)
	}
}
