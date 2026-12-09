package e2e

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestTextInputEmptyUndoEditMenu checks through AppKit's real Edit menu that
// Undo and Redo stay enabled and run the window's shortcuts when the focused
// text input has empty undo/redo history, while edits in the field still undo
// and redo locally first.
func TestTextInputEmptyUndoEditMenu(t *testing.T) {
	var frames, undos, redos atomic.Int32
	value := ui.NewSignal("hello")
	view := func() {
		ui.Shortcut(ui.Cmd, ui.KeyZ, func() { undos.Add(1) })
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { redos.Add(1) })
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Draw(countFrames(&frames)).Children(func() {
			ui.TextInput(value).Label("field")
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Undo passthrough", Width: 400, Height: 160, Content: ui.View(view)})
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "Edit", Submenu: []*mygo.MenuItem{
		{Role: mygo.RoleUndo},
		{Role: mygo.RoleRedo},
		{Role: mygo.RolePaste},
		{Role: mygo.RoleSelectAll},
	}}}))
	defer mygo.App.SetMenu(nil)
	clipboard := mygo.Clipboard.ReadText()
	defer mygo.Clipboard.WriteText(clipboard)

	w.Focus()
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	if _, err := menuItemEnabled(w, "Edit", "Undo"); errors.Is(err, errors.ErrUnsupported) {
		t.Skip("menu validation automation not available on this platform")
	}
	if !click(w, 200, 36) {
		t.Skip("click automation not available on this platform")
	}

	// Empty history: Edit > Undo and Edit > Redo are enabled for the window's shortcuts.
	for _, label := range []string{"Undo", "Redo"} {
		enabled, err := menuItemEnabled(w, "Edit", label)
		if err != nil {
			t.Fatal(err)
		}
		if !enabled {
			t.Fatalf("Edit > %s disabled with empty history though a shortcut takes it", label)
		}
	}
	if err := activateMenu(w, "Edit", "Undo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "empty undo shortcut", func() bool { return undos.Load() == 1 })
	if err := activateMenu(w, "Edit", "Redo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "empty redo shortcut", func() bool { return redos.Load() == 1 })

	// Make an edit via Edit > Select All + Paste so the text input has undo history.
	mygo.Clipboard.WriteText("edited")
	if err := activateMenu(w, "Edit", "Select All"); err != nil {
		t.Fatal(err)
	}
	if err := activateMenu(w, "Edit", "Paste"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "paste applied", func() bool { return value.Peek() == "edited" })

	// First Undo stays in the field; second Undo drains into the app shortcut.
	if err := activateMenu(w, "Edit", "Undo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "field edit undone", func() bool { return value.Peek() == "hello" })
	if got := undos.Load(); got != 1 {
		t.Fatalf("undo shortcut ran while field had undo history: undos=%d, want 1", got)
	}
	if err := activateMenu(w, "Edit", "Undo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "undo shortcut after drain", func() bool { return undos.Load() == 2 })

	// First Redo stays in the field; second Redo drains into the app shortcut.
	if err := activateMenu(w, "Edit", "Redo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "field edit redone", func() bool { return value.Peek() == "edited" })
	if got := redos.Load(); got != 1 {
		t.Fatalf("redo shortcut ran while field had redo history: redos=%d, want 1", got)
	}
	if err := activateMenu(w, "Edit", "Redo"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "redo shortcut after drain", func() bool { return redos.Load() == 2 })
}
