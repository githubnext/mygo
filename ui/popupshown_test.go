package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// TestPopupShown: Context.PopupShown changes as a popover, a menu drawn
// in the window, a combo box's options and a dialog open and close, and
// not for a tooltip, a toast or AttachTo's panel; an effect reading it
// runs once for each change and for nothing else.
func TestPopupShown(t *testing.T) {
	popover, dialog, attached := NewSignal(false), NewSignal(false), NewSignal(false)
	fruit := NewSignal("")
	var c *Context
	var shown Reader[bool]
	runs := 0
	var seen []bool
	tt := NewTester(func() {
		c = cur()
		shown = c.PopupShown()
		Effect(func() {
			runs++
			seen = append(seen, shown.Get())
		})
		Column().Style(style.Padding(20), style.Gap(20), style.Align(style.Start)).Children(func() {
			more := Button("More").OnClick(func() { popover.Set(!popover.Peek()) })
			Popover(more, popover, func(Element) { Text("In the popover") })
			PopoverMenuButton("File", func(m *Menu) { m.Item("New") })
			Combobox(fruit, []string{"Apple", "Banana"}).Label("Fruit")
			Button("Tip").Tooltip("A tip")
			Dialog(dialog, func(Element) { Text("In the dialog") })
			pin := Text("Pinned")
			Show(attached.Get, func() {
				AttachTo(pin, Placement{}, func(Element) { Text("Attached") })
			})
		})
	}, 600, 600)
	want := func(step string, on bool, wantRuns int) {
		t.Helper()
		if shown.Peek() != on || runs != wantRuns {
			t.Errorf("%s: PopupShown %v, want %v; the effect ran %d times, want %d (%v)", step, shown.Peek(), on, runs, wantRuns, seen)
		}
	}
	// As a handler sets them, in one batch.
	set := func(fn func()) { tt.e.handle(fn); tt.Frame() }
	want("at first", false, 1)

	// What isn't a popup.
	if err := tt.Hover("Tip"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if !tt.HasText("A tip") {
		t.Fatal("the tooltip didn't show")
	}
	set(func() { c.Toast("Saved") })
	set(func() { attached.Set(true) })
	if !tt.HasText("Attached") || !tt.HasText("Saved") {
		t.Fatal("the toast or the attached panel didn't show")
	}
	want("a tooltip, a toast and an attached panel", false, 1)
	tt.MoveTo(Point{590, 590})

	set(func() { popover.Set(true) })
	want("a popover", true, 2)
	set(func() { popover.Set(false) })
	want("the popover closed", false, 3)

	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("New") {
		t.Fatal("no menu")
	}
	want("a menu drawn in the window", true, 4)
	tt.Key(0, KeyEscape)
	want("the menu closed", false, 5)

	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Banana") {
		t.Fatal("no options")
	}
	want("a combo box's options", true, 6)
	tt.Key(0, KeyEscape)
	want("the options closed", false, 7)

	// Two at once: a popover and a dialog over it, which change it once.
	set(func() { popover.Set(true); dialog.Set(true) })
	want("a popover and a dialog", true, 8)
	set(func() { dialog.Set(false) })
	want("the dialog closed, the popover open", true, 8)
	set(func() { popover.Set(false) })
	want("both closed", false, 9)
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestPopupShownAfterWindowCloses(t *testing.T) {
	open := NewSignal(true)
	var shown Reader[bool]
	tt := NewTester(func() {
		shown = Current().PopupShown()
		Dialog(open, func(Element) { Text("Dialog") })
	}, 300, 200)
	if !shown.Peek() {
		t.Fatal("the dialog is not reported open")
	}
	tt.e.close()
	if shown.Peek() {
		t.Fatal("the closed window still reports an open popup")
	}
}
