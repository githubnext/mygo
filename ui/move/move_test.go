package move_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/move"
)

type cardAction struct {
	claim  string
	cardID string
	choice int
}

func (a cardAction) Key() string {
	return fmt.Sprintf("%s#%s:%d", a.claim, a.cardID, a.choice)
}

func TestBindReactiveEligibilityAndSingleDispatch(t *testing.T) {
	open := ui.NewSignal(true)
	sent := 0
	disp := move.Funcs[cardAction]{
		Allow: func(a cardAction) bool { return open.Get() && a.choice >= 0 },
		Run: func(a cardAction) {
			open.Set(false)
			sent++
		},
	}
	yes := cardAction{claim: "^101", cardID: "ask-1", choice: 0}
	no := cardAction{claim: "^101", cardID: "ask-1", choice: 1}

	tt := ui.NewTester(func() {
		move.Place(ui.Column(), "^P1").Children(func() {
			move.Bind(ui.Button("Yes"), disp, yes)
			move.Bind(ui.Button("No"), disp, no)
		})
	}, 360, 240)

	// Before answering: both moves are enabled and Audit passes cleanly.
	want := map[string]bool{yes.Key(): true, no.Key(): true}
	if mm := move.Audit(tt, "^P1", want); len(mm) != 0 {
		t.Fatalf("initial Audit mismatches: %v", mm)
	}

	// Click "Yes" by its permanent move key.
	if err := tt.ClickKey(yes.Key()); err != nil {
		t.Fatalf("ClickKey(yes): %v", err)
	}
	if sent != 1 {
		t.Fatalf("sent = %d, want 1", sent)
	}

	// After answering: both buttons are disabled and a second click sends nothing.
	_ = tt.ClickKey(yes.Key())
	_ = tt.ClickKey(no.Key())
	if sent != 1 {
		t.Fatalf("second click dispatched again: sent = %d", sent)
	}
	wantAfter := map[string]bool{yes.Key(): false, no.Key(): false}
	if mm := move.Audit(tt, "^P1", wantAfter); len(mm) != 0 {
		t.Fatalf("post-answer Audit mismatches: %v", mm)
	}

	// CommandItem shares the exact same key and disabled state.
	item := move.CommandItem(disp, yes, "Answer Yes", "Confirm", ui.KeyShortcut{Mods: ui.Cmd, Key: ui.Key1})
	if item.ID != yes.Key() || !item.Disabled || item.Shortcut.Key != ui.Key1 {
		t.Fatalf("CommandItem = %+v, want ID=%q Disabled=true Key=1", item, yes.Key())
	}
}

func TestAuditCatchesUnclaimedDriftAndMissing(t *testing.T) {
	disp := move.Funcs[cardAction]{
		Allow: func(a cardAction) bool { return a.choice == 0 },
		Run:   func(cardAction) {},
	}
	opt0 := cardAction{claim: "^101", cardID: "ask-2", choice: 0}
	opt1 := cardAction{claim: "^101", cardID: "ask-2", choice: 1}
	missing := cardAction{claim: "^102", cardID: "ask-2", choice: 0}

	tt := ui.NewTester(func() {
		move.Place(ui.Column(), "^P1").Children(func() {
			move.Bind(ui.Button("Accept"), disp, opt0)
			move.Bind(ui.Button("Reject"), disp, opt1)
			// Rogue button with raw OnClick and no Move key.
			ui.Button("Sneaky").OnClick(func() {})
		})
		// Outside ^P1: should not taint ^P1's audit.
		ui.Button("Outside").OnClick(func() {})
	}, 400, 260)

	unclaimed := move.Unclaimed(tt, "^P1", func(k string) bool { return strings.HasPrefix(k, "^101#") })
	if len(unclaimed) != 1 || unclaimed[0].Name != "Sneaky" {
		t.Fatalf("Unclaimed(^P1) = %+v, want [Sneaky]", unclaimed)
	}

	// Expect opt0 enabled, opt1 enabled (causes enabled-drift since opt1 is disabled),
	// and missing enabled (causes missing since not rendered). Sneaky causes unclaimed.
	mm := move.Audit(tt, "^P1", map[string]bool{
		opt0.Key():    true,
		opt1.Key():    true,
		missing.Key(): true,
	})
	reasons := map[string]int{}
	for _, m := range mm {
		reasons[m.Reason]++
	}
	if reasons["unclaimed"] != 1 || reasons["enabled-drift"] != 1 || reasons["missing"] != 1 {
		t.Fatalf("Audit reasons = %v (mismatches: %v), want 1 each of unclaimed, enabled-drift, missing", reasons, mm)
	}
}
