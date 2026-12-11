package ui

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// Do runs its function as the window runs a handler: the window's
// Context is current, the write is a handler's (OwnedWrites lists
// none), and the next frame shows it. Written in the view's body
// instead, the same write is one OwnedWrites lists.
func TestTesterDo(t *testing.T) {
	count := NewSignal(0)
	var body func()
	tt := NewTester(func() {
		Text(func() string { return "count " + string(rune('0'+count.Get())) })
		if body != nil {
			body()
		}
	}, 200, 80)
	var c *Context
	tt.Do(func() {
		c = Current()
		count.Set(count.Peek() + 1)
	})
	if c == nil {
		t.Fatal("no Context was current in Do")
	}
	if !tt.HasExactText("count 1") {
		t.Errorf("after Do the window shows %q, want count 1", tt.Texts())
	}
	if w := tt.OwnedWrites(); len(w) != 0 {
		t.Errorf("Do's write was reported as one in an owned scope: %v", w)
	}

	// The same write in a body, which Do takes the place of, is reported.
	body = func() { count.Set(2) }
	again := NewTester(func() {
		Text("x")
		body()
	}, 100, 40)
	if len(again.OwnedWrites()) == 0 {
		t.Error("a write in a body was not reported: the check above proves nothing")
	}
}

// TextsIn and HasTextIn read one element and what is inside it: the
// same word shown in one region of two is found there alone, where
// HasText finds it in the window.
func TestTesterTextsIn(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Column().Label("Sidebar").Style(sty.Height(40)).Children(func() {
				Text("Inbox")
				Text("Drafts")
			})
			Column().Label("Main").Style(sty.Height(40)).Children(func() {
				Text("Drafts")
				Text("Compose")
			})
		})
	}, 300, 100)
	if !tt.HasText("Inbox") {
		t.Fatalf("the window shows %q", tt.Texts())
	}
	if !tt.HasTextIn("Sidebar", "Inbox") {
		t.Errorf("the sidebar shows %q, want Inbox in it", tt.TextsIn("Sidebar"))
	}
	if tt.HasTextIn("Main", "Inbox") {
		t.Errorf("the main region shows %q, which has no Inbox", tt.TextsIn("Main"))
	}
	if got := tt.TextsIn("Main"); !slices.Equal(got, []string{"Main", "Drafts", "Compose"}) {
		t.Errorf("TextsIn(Main) = %q", got)
	}
	if got := tt.TextsIn("Nowhere"); got != nil {
		t.Errorf("TextsIn of no element = %q, want nil", got)
	}
	// A region with no label: the box of the sidebar, as Find has it.
	box, ok := tt.Find("Sidebar")
	if !ok {
		t.Fatal("no sidebar")
	}
	if got := tt.TextsInRect(box); !slices.Equal(got, []string{"Sidebar", "Inbox", "Drafts"}) {
		t.Errorf("TextsInRect(sidebar's box) = %q", got)
	}
	// Texts lists what it listed before, the walk now shared.
	if got := tt.Texts(); !slices.Equal(got, []string{"Sidebar", "Inbox", "Drafts", "Main", "Drafts", "Compose"}) {
		t.Errorf("Texts() = %q", got)
	}
}

// ClickByRole clicks the element of the role and name asked for, never
// another that shows the same words: a clickable row "Remove" made
// before the button "Remove" takes Click("Remove"), the button
// ClickByRole(RoleButton, "Remove").
func TestTesterClickByRole(t *testing.T) {
	var row, button int
	tt := NewTester(func() {
		Column().Children(func() {
			Row().Style(sty.Height(30)).OnClick(func() { row++ }).Children(func() {
				Text("Remove")
			})
			Button("Remove").OnClick(func() { button++ })
		})
	}, 300, 120)
	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if row != 1 || button != 0 {
		t.Fatalf("Click(Remove): the row was clicked %d times, the button %d: the row should take it, which ClickByRole avoids", row, button)
	}
	if a, ok := tt.AccessByRole(RoleButton, "Remove"); !ok || a.Role != RoleButton {
		t.Fatalf("AccessByRole(RoleButton, Remove) = %+v, %v", a, ok)
	}
	if err := tt.ClickByRole(RoleButton, "Remove"); err != nil {
		t.Fatal(err)
	}
	if row != 1 || button != 1 {
		t.Errorf("ClickByRole(RoleButton, Remove): the row was clicked %d times, the button %d, want 1 and 1", row, button)
	}
	if err := tt.ClickByRole(RoleButton, "Delete"); err == nil {
		t.Error("ClickByRole of a name no button has sent no error")
	}
	if row != 1 || button != 1 {
		t.Errorf("a failed ClickByRole clicked: row %d, button %d", row, button)
	}
	if err := tt.ClickByRole(RoleButton, ""); err != nil || button != 2 {
		t.Errorf("ClickByRole(RoleButton, \"\"): %v, the button clicked %d times, want 2", err, button)
	}
}
