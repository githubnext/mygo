package ui

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// Cmd+Z and Shift+Cmd+Z (and Ctrl+Y off macOS) go to the window's shortcuts
// when the focused text field has nothing to undo or redo, and stay in the
// field while its history has entries. On macOS the Edit menu's Undo and Redo
// items follow the same rule.
func TestTextInputEmptyUndoGoesToShortcuts(t *testing.T) {
	for _, multi := range []bool{false, true} {
		name := "input"
		if multi {
			name = "area"
		}
		t.Run(name, func(t *testing.T) {
			v := NewSignal("hello")
			undos, redos, ctrlYs := 0, 0, 0
			tt := NewTester(func() {
				Shortcut(Cmd, KeyZ, func() { undos++ })
				Shortcut(Cmd|Shift, KeyZ, func() { redos++ })
				if !platform.MacKeys {
					Shortcut(Ctrl, KeyY, func() { ctrlYs++ })
				}
				if multi {
					TextArea(v).Label("field")
				} else {
					TextInput(v).Label("field")
				}
			}, 400, 120)
			tt.Focus("field")

			// Empty history: keys pass through to shortcuts.
			tt.Key(Cmd, KeyZ)
			if undos != 1 || v.Peek() != "hello" {
				t.Fatalf("empty undo key: undos=%d text=%q, want 1 and %q", undos, v.Peek(), "hello")
			}
			tt.Key(Cmd|Shift, KeyZ)
			if redos != 1 || v.Peek() != "hello" {
				t.Fatalf("empty redo key: redos=%d text=%q, want 1 and %q", redos, v.Peek(), "hello")
			}
			if !platform.MacKeys {
				tt.Key(Ctrl, KeyY)
				if ctrlYs != 1 {
					t.Fatalf("empty Ctrl+Y: ctrlYs=%d, want 1", ctrlYs)
				}
			}

			// Empty history on macOS: Edit menu's Undo/Redo enable and run the shortcuts.
			if runtime.GOOS == "darwin" {
				if !commandEnabled(tt, "undo") {
					t.Error("Edit > Undo disabled with empty history though a shortcut takes it")
				}
				if !commandEnabled(tt, "redo") {
					t.Error("Edit > Redo disabled with empty history though a shortcut takes it")
				}
				if !tt.Command("undo") || undos != 2 {
					t.Fatalf("Edit > Undo with empty history: undos=%d, want 2", undos)
				}
				if !tt.Command("redo") || redos != 2 {
					t.Fatalf("Edit > Redo with empty history: redos=%d, want 2", redos)
				}
			}

			// Type an edit: the field keeps undo until its history is drained,
			// then yields the next Cmd+Z; same for redo.
			tt.Type("!")
			if v.Peek() != "hello!" {
				t.Fatalf("after type: text=%q, want %q", v.Peek(), "hello!")
			}
			wantUndos, wantRedos := undos, redos
			tt.Key(Cmd, KeyZ)
			if v.Peek() != "hello" || undos != wantUndos {
				t.Fatalf("undo edit via key: text=%q undos=%d, want %q and %d", v.Peek(), undos, "hello", wantUndos)
			}
			// Undo history is now empty; next Cmd+Z goes to the shortcut.
			tt.Key(Cmd, KeyZ)
			wantUndos++
			if undos != wantUndos || v.Peek() != "hello" {
				t.Fatalf("after draining undo: undos=%d text=%q, want %d and %q", undos, v.Peek(), wantUndos, "hello")
			}
			// Redo history has the undone edit; Shift+Cmd+Z stays in the field.
			tt.Key(Cmd|Shift, KeyZ)
			if v.Peek() != "hello!" || redos != wantRedos {
				t.Fatalf("redo edit via key: text=%q redos=%d, want %q and %d", v.Peek(), redos, "hello!", wantRedos)
			}
			// Redo history is now empty; next Shift+Cmd+Z goes to the shortcut.
			tt.Key(Cmd|Shift, KeyZ)
			wantRedos++
			if redos != wantRedos || v.Peek() != "hello!" {
				t.Fatalf("after draining redo: redos=%d text=%q, want %d and %q", redos, v.Peek(), wantRedos, "hello!")
			}

			if runtime.GOOS == "darwin" {
				// Same drain sequence through the Edit menu's commands.
				if !tt.Command("undo") || v.Peek() != "hello" || undos != wantUndos {
					t.Fatalf("Edit > Undo edit: text=%q undos=%d, want %q and %d", v.Peek(), undos, "hello", wantUndos)
				}
				if !tt.Command("undo") || undos != wantUndos+1 {
					t.Fatalf("Edit > Undo after drain: undos=%d, want %d", undos, wantUndos+1)
				}
				if !tt.Command("redo") || v.Peek() != "hello!" || redos != wantRedos {
					t.Fatalf("Edit > Redo edit: text=%q redos=%d, want %q and %d", v.Peek(), redos, "hello!", wantRedos)
				}
				if !tt.Command("redo") || redos != wantRedos+1 {
					t.Fatalf("Edit > Redo after drain: redos=%d, want %d", redos, wantRedos+1)
				}
			}
		})
	}
}

// Without a shortcut for undo or redo, empty history keeps them disabled.
func TestTextInputEmptyUndoDisabledWithoutShortcut(t *testing.T) {
	v := NewSignal("hello")
	tt := NewTester(func() {
		TextInput(v).Label("field")
	}, 400, 100)
	tt.Focus("field")
	if commandEnabled(tt, "undo") {
		t.Error("Edit > Undo enabled with empty history and no shortcut")
	}
	if commandEnabled(tt, "redo") {
		t.Error("Edit > Redo enabled with empty history and no shortcut")
	}
	if tt.Command("undo") {
		t.Error("Edit > Undo ran with empty history and no shortcut")
	}
	if tt.Command("redo") {
		t.Error("Edit > Redo ran with empty history and no shortcut")
	}
}
