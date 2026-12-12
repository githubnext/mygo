// Package move binds native UI controls to typed actions ("moves") with
// stable keys and reactive eligibility predicates, and audits views in
// ui.Tester to catch unclaimed controls and enabled-state drift.
//
// Apps adopt it one region ("place") at a time without touching the
// renderer or pulling any extra runtime dependency into apps that do
// not import it.
package move

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// Action is a typed user move with a permanent, stable key (for
// example, "^101" or "^101#card-7:0"). Keys identify the control across
// UI views, keyboard shortcuts, command palettes, plugins/automation,
// and ui.Tester.
type Action interface {
	Key() string
}

// Dispatcher evaluates whether a move is currently eligible and executes
// it. Enabled is called inside a reactive binding (Element.Disabled), so
// reading a ui.Signal or ui.Store inside Enabled automatically updates
// the bound control when state changes.
type Dispatcher[A Action] interface {
	Enabled(A) bool
	Dispatch(A)
}

// Funcs adapts plain functions into a Dispatcher. If Allow is nil,
// every action is treated as enabled.
type Funcs[A Action] struct {
	Allow func(A) bool
	Run   func(A)
}

// Enabled reports whether a is eligible.
func (f Funcs[A]) Enabled(a A) bool {
	if f.Allow == nil {
		return true
	}
	return f.Allow(a)
}

// Dispatch executes a if Run is non-nil.
func (f Funcs[A]) Dispatch(a A) {
	if f.Run != nil {
		f.Run(a)
	}
}

// Bind wires el's Key, reactive Disabled state, and OnClick handler to
// one typed action and dispatcher. Clicking re-checks d.Enabled(a)
// before calling d.Dispatch(a), preventing stale or duplicate triggers
// from escaping the eligibility predicate.
func Bind[A Action](el ui.Element, d Dispatcher[A], a A) ui.Element {
	return el.
		Key(a.Key()).
		Disabled(func() bool { return !d.Enabled(a) }).
		OnClick(func() {
			if d.Enabled(a) {
				d.Dispatch(a)
			}
		})
}

// Place marks a container element as a named region (setting its Key to
// id) so Unclaimed and Audit can scope checks to that region.
func Place(el ui.Element, id string) ui.Element {
	return el.Key(id)
}

// CommandItem adapts a typed move and dispatcher into a ui/command.Item
// so command-palette entries share the exact same key and eligibility
// predicate as buttons and shortcuts.
func CommandItem[A Action](d Dispatcher[A], a A, title, detail string, shortcut ...ui.KeyShortcut) command.Item {
	var sc ui.KeyShortcut
	if len(shortcut) > 0 {
		sc = shortcut[0]
	}
	return command.Item{
		ID:       a.Key(),
		Title:    title,
		Detail:   detail,
		Shortcut: sc,
		Disabled: !d.Enabled(a),
	}
}

// IsInteractive reports whether a describes an interactive control
// (button, toggle, input, link, menu item, tab, slider, or selectable
// item) that an audit expects to bind to a move.
func IsInteractive(a ui.AccessInfo) bool {
	switch a.Role {
	case ui.RoleButton,
		ui.RoleToggleButton,
		ui.RoleMenuButton,
		ui.RolePopUpButton,
		ui.RoleDisclosure,
		ui.RoleCheckBox,
		ui.RoleSwitch,
		ui.RoleRadio,
		ui.RoleLink,
		ui.RoleSlider,
		ui.RoleStepper,
		ui.RoleColorWell,
		ui.RoleComboBox,
		ui.RoleTextField,
		ui.RoleTab,
		ui.RoleMenuItem,
		ui.RoleMenuItemCheckBox,
		ui.RoleMenuItemRadio:
		return true
	}
	return a.Selectable
}

// Unclaimed returns every visible interactive element inside placeKey
// (or the entire window when placeKey is nil) whose Key is missing,
// not a string, or rejected by claimed. If claimed is nil, any non-empty
// string key counts as claimed.
func Unclaimed(tt *ui.Tester, placeKey any, claimed func(key string) bool) []ui.AccessInfo {
	nodes := regionNodes(tt, placeKey)
	var bad []ui.AccessInfo
	for _, a := range nodes {
		if !IsInteractive(a) {
			continue
		}
		k, ok := a.Key.(string)
		if !ok || k == "" || (claimed != nil && !claimed(k)) {
			bad = append(bad, a)
		}
	}
	return bad
}

// Mismatch describes one disagreement between the rendered UI inside a
// Place and the expected move eligibility map.
type Mismatch struct {
	Key    string
	Name   string
	Role   ui.AccessRole
	Reason string // "unclaimed", "enabled-drift", or "missing"
}

func (m Mismatch) String() string {
	return fmt.Sprintf("%s (key=%q name=%q role=%v)", m.Reason, m.Key, m.Name, m.Role)
}

// Audit checks three properties inside placeKey (or the whole window
// when placeKey is nil) against expected (move key -> should be enabled):
//
//  1. Every visible interactive control has a string Key present in
//     expected (otherwise Reason == "unclaimed").
//  2. Every rendered move control's Disabled state equals !expected[key]
//     (otherwise Reason == "enabled-drift").
//  3. Every key with expected[key] == true appears in the rendered
//     accessibility tree (otherwise Reason == "missing").
func Audit(tt *ui.Tester, placeKey any, expected map[string]bool) []Mismatch {
	nodes := regionNodes(tt, placeKey)
	var out []Mismatch
	seen := make(map[string]bool, len(expected))
	for _, a := range nodes {
		if !IsInteractive(a) {
			continue
		}
		k, ok := a.Key.(string)
		if !ok || k == "" {
			out = append(out, Mismatch{Name: a.Name, Role: a.Role, Reason: "unclaimed"})
			continue
		}
		wantEnabled, known := expected[k]
		if !known {
			out = append(out, Mismatch{Key: k, Name: a.Name, Role: a.Role, Reason: "unclaimed"})
			continue
		}
		seen[k] = true
		if a.Disabled == wantEnabled {
			out = append(out, Mismatch{Key: k, Name: a.Name, Role: a.Role, Reason: "enabled-drift"})
		}
	}
	// Report missing expected enabled moves in deterministic key order.
	var keys []string
	for k, wantEnabled := range expected {
		if wantEnabled && !seen[k] {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		out = append(out, Mismatch{Key: k, Reason: "missing"})
	}
	return out
}

func regionNodes(tt *ui.Tester, placeKey any) []ui.AccessInfo {
	if placeKey == nil {
		return tt.AccessAll()
	}
	return tt.AccessInKey(placeKey)
}
