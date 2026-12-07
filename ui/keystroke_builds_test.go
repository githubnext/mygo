package ui_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// keyBuilds types three characters, a key going down, its text, the key
// going up, and returns how many times the view built for each of the
// last one's events.
func keyBuilds(t *testing.T, builds *int, tt *ui.Tester) [3]int {
	t.Helper()
	var got [3]int
	for _, s := range []string{"c", "d", "e"} {
		*builds = 0
		tt.KeyDown(ui.KeyC)
		got[0], *builds = *builds, 0
		tt.Type(s)
		got[1], *builds = *builds, 0
		tt.KeyUp(ui.KeyC)
		got[2] = *builds
	}
	if tt.FramePending() {
		t.Fatal("the view still asks for frames after a key")
	}
	return got
}

// A character typed into a text area builds the view once: the edit
// reaches the bound string before the view builds, so nothing built
// before the text area read the old text and has to build again. Its
// key's release builds nothing, as nothing watches it.
func TestTypedCharacterBuildsOnce(t *testing.T) {
	builds := 0
	s := "ab"
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.Root().Children(func() { ui.TextAreaBase(c.Key("draft"), &s).AutoFocus() })
	}, 400, 300)
	tt.Frame()
	if got := keyBuilds(t, &builds, tt); got != [3]int{1, 1, 0} {
		t.Errorf("builds for a key down, its text, and its release: %v, want [1 1 0]", got)
	}
	if s != "abcde" {
		t.Errorf("bound text %q, want %q", s, "abcde")
	}
}

// What the view builds before a text area, from its bound text, shows the
// text just typed in the same frame and pass, as a composer's suggestions
// for "/" above it.
func TestTypedTextReachesViewsAbove(t *testing.T) {
	builds := 0
	draft := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.Root().Children(func() {
			if len(draft) > 0 && draft[0] == '/' {
				ui.Text(c, "commands for "+draft)
			}
			ui.TextAreaBase(c.Key("draft"), &draft).AutoFocus()
		})
	}, 400, 300)
	tt.Frame()
	builds = 0
	tt.Type("/")
	if !slices.Contains(tt.Texts(), "commands for /") {
		t.Errorf("texts after typing /: %q, want the suggestions", tt.Texts())
	}
	if builds != 1 {
		t.Errorf("typing / built the view %d times, want 1", builds)
	}
	tt.Type("h")
	if !slices.Contains(tt.Texts(), "commands for /h") {
		t.Errorf("texts after typing /h: %q", tt.Texts())
	}
}

// A view that watches the edit (Changed, OnChange) builds again to show
// what it did with it, and sees each edit once.
func TestTypedTextObserversStillRebuild(t *testing.T) {
	builds, changes, onChanges := 0, 0, 0
	draft, derived := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.Root().Children(func() {
			ui.Text(c, "derived "+derived)
			e := ui.TextInputBase(c.Key("draft"), &draft).AutoFocus().OnChange(func() { onChanges++ })
			if e.Changed() {
				changes++
				derived = draft
			}
		})
	}, 400, 300)
	tt.Frame()
	builds = 0
	tt.Type("x")
	if changes != 1 || onChanges != 1 {
		t.Errorf("Changed reported %d times, OnChange ran %d times, want 1 and 1", changes, onChanges)
	}
	if !slices.Contains(tt.Texts(), "derived x") {
		t.Errorf("texts %q, want the derived value in the same frame", tt.Texts())
	}
	if builds != 2 {
		t.Errorf("built %d times, want 2: the second shows what Changed did", builds)
	}
}

// A local copy bound to a text input, made anew each build from the
// app's own value, holds the edit when the statement after the input
// reads it, as before.
func TestTypedTextReachesLocalBinding(t *testing.T) {
	name := "ab"
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Children(func() {
			v := name
			if ui.TextInputBase(c.Key("name"), &v).AutoFocus().Changed() {
				name = v
			}
		})
	}, 400, 300)
	tt.Frame()
	tt.Type("c")
	tt.Type("d")
	if name != "abcd" {
		t.Errorf("name %q, want %q", name, "abcd")
	}
}

// A key's release builds a frame when an element watches it.
func TestKeyUpObservedBuilds(t *testing.T) {
	builds, ups := 0, 0
	s := ""
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.Root().Children(func() {
			ui.TextAreaBase(c.Key("draft"), &s).AutoFocus()
		}).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyUp {
				ups++
			}
		})
	}, 400, 300)
	tt.Frame()
	tt.KeyDown(ui.KeyC)
	builds = 0
	tt.KeyUp(ui.KeyC)
	if ups != 1 || builds != 1 {
		t.Errorf("key up seen %d times and built %d times, want 1 and 1", ups, builds)
	}
}

// A view that reads the keys held builds again as one is let go.
func TestKeyUpReadKeysBuilds(t *testing.T) {
	builds := 0
	held := false
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		held = c.KeyDown(ui.KeyA)
	}, 400, 300)
	tt.Frame()
	tt.KeyDown(ui.KeyA)
	if !held {
		t.Fatal("Shift not held after KeyDown")
	}
	builds = 0
	tt.KeyUp(ui.KeyA)
	if held || builds != 1 {
		t.Errorf("held %v after KeyUp, built %d times; want false and 1", held, builds)
	}
}
