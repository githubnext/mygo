package ui

import (
	"fmt"

	"github.com/egoist/mygo/internal/platform"
)

// AccessInfo is what assistive technology reads of an element of the
// window (Tester.AccessNamed, AccessByRole, AccessAll): its role, name,
// value and states, as the accessibility tree gives them to screen
// readers.
type AccessInfo struct {
	// Role is the element's role as the platforms read it: a list box's
	// is RoleList, its options RoleListItem, which are Selectable.
	Role AccessRole
	// Key is the element's key (Element.Key), or that of the row of a For
	// or a collection whose first element it is; nil when not given.
	Key any
	// Name is the accessible name: the Label, or the text inside the
	// element. Value is its value, as a text field's text, or what a
	// slider reads (Element.Value). Description is read after the name,
	// as a tooltip or a field's error, and Placeholder is what an empty
	// text field shows.
	Name, Value, Description, Placeholder string
	// RoleDescription is what the app calls the role in its place
	// (Element.RoleDescription); "" for the platform's name of Role.
	RoleDescription string
	// Bounds is what shows of the element's box in the window, in DIPs:
	// Find's, clipped by the scroll containers and clips around it, its W
	// and H 0 where none of it shows (Offscreen).
	Bounds Rect
	// Checked is set on a check box, switch, radio button or menu item
	// that is on, and on a toggle button pressed; Mixed in its place on
	// one partly on.
	Checked, Mixed bool
	// Expanded is set while what the element opens shows; Expandable on
	// an item of a tree with children.
	Expanded, Expandable bool
	// Selected is set on what is chosen among others that are
	// Selectable; Multiselectable on a list, a table or a grid choosing
	// several.
	Selected, Selectable, Multiselectable bool
	// Busy is set while the element's content is about to change.
	Busy bool
	// Disabled is set on an element that takes no input, Invalid on one
	// whose value is not valid, as a field with an error.
	Disabled, Invalid bool
	// Focusable is set on an element that takes the keyboard focus, and
	// Focused on the one assistive technology has the focus on: the
	// element with it, or its active descendant (ActiveDescendant).
	Focusable, Focused bool
	// ReadOnly, Multiline, Password and Search tell of a text field.
	ReadOnly, Multiline, Password, Search bool
	// Sort is the order a table's rows are sorted in by the column whose
	// header the element is, SortNone for others.
	Sort SortDirection
	// HasPopup is the kind of popup the element opens, PopupNone for
	// none.
	HasPopup Popup
	// Controls are the accessible names of the elements the element
	// controls (Controls), DescribedBy those of the elements describing
	// it, and ErrorMessage those holding its error, in the order given.
	Controls, DescribedBy, ErrorMessage []string
	// Vertical is set on a slider going up, a separator running up and
	// down, and an element told it is vertical (Orientation); Horizontal
	// on one told it runs across. Segment is set on a segment of a
	// segmented control or a group of toggles.
	Vertical, Horizontal, Segment bool
	// Offscreen is set on an element made out of view.
	Offscreen bool
	// Current is the item the element is the current one of
	// (Element.Current), CurrentNone for none.
	Current AccessCurrent
	// AutoComplete is what the suggestions of a text field complete as
	// the user types, AutoCompleteNone for none.
	AutoComplete AutoComplete
	// KeyShortcuts are the keys that press or focus the element, as the
	// platform's menus write them, separated by spaces.
	KeyShortcuts string
	// Level is the rank of a heading, or how deep an item of a tree is,
	// from 1; 0 for other elements.
	Level int
	// PosInSet is the place of an item in its set, from 1, and SetSize
	// the size of the set; 0 when not given.
	PosInSet, SetSize int
	// RowCount and ColumnCount are how many rows and columns a table or
	// a grid has, RowIndex and ColumnIndex the place of a row or a cell
	// among them, from 1, and RowSpan and ColumnSpan how many a cell
	// covers; 0 when not given.
	RowCount, ColumnCount, RowIndex, ColumnIndex, RowSpan, ColumnSpan int
	// Min, Max and Now are the range and the value of a slider, progress
	// bar, meter or stepper; Step is how far the keys move it, 0 for
	// none.
	Min, Max, Now, Step float64
}

// AccessNamed returns what assistive technology reads of the first
// element, in the order screen readers read them, whose accessible name
// is name: its Label, or the text it shows. The tree is the one screen
// readers would get, whether or not one reads the window, and reading it
// changes nothing.
func (t *Tester) AccessNamed(name string) (AccessInfo, bool) {
	return t.accessFind(func(n *platform.AccessNode) bool { return n.Label == name })
}

// AccessByRole returns what assistive technology reads of the first
// element with role r and the accessible name name, as Testing Library's
// getByRole(role, {name}) finds it; "" for name finds the first element
// of the role whatever its name. r is the role the platforms read (a list
// box is a RoleList). Only an element of that role matches: a text or a
// row showing the same words is not one (ClickByRole clicks the element
// it finds).
func (t *Tester) AccessByRole(r AccessRole, name string) (AccessInfo, bool) {
	return t.accessFind(func(n *platform.AccessNode) bool {
		return n.Role == r && (name == "" || n.Label == name)
	})
}

// ClickByRole clicks the element with role r and the accessible name
// name, as AccessByRole finds it ("" for any name), in the order screen
// readers read them: the first of them a click reaches, as Click has it.
// Where Click("Remove") clicks the first element labeled or showing
// "Remove" that takes clicks, which may be a row or a link with those
// words before the button, ClickByRole(ui.RoleButton, "Remove") clicks
// only a button. It returns an error, sending nothing, when no element
// has the role and name, or a click reaches none of them.
func (t *Tester) ClickByRole(r AccessRole, name string) error {
	tree, _ := t.accessShown()
	var ids []nodeID
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if n.Role != r || name != "" && n.Label != name || n.ID&(linkNodeID|pageNodeID) != 0 {
			continue
		}
		if id := nodeID(n.ID); int(id) < len(t.e.nodes) && id != 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		var named []string
		for i := range tree.Nodes {
			if n := &tree.Nodes[i]; n.Role == r && n.Label != "" {
				named = append(named, n.Label)
			}
		}
		return fmt.Errorf("ui: no element of role %v named %q; those of the role are named %q", r, name, named)
	}
	_, at, ok := t.clickOf(ids)
	if !ok {
		return fmt.Errorf("ui: no element of role %v named %q takes a click at its middle: another or a scroll bar covers it, it has no size, or it is outside the window", r, name)
	}
	t.ClickAt(t.e.windowPoint(at))
	return nil
}

// AccessByKey returns what assistive technology reads of the first
// element, in the order screen readers read them, whose key matches key
// (Element.Key, or a row of For or a collection).
func (t *Tester) AccessByKey(key any) (AccessInfo, bool) {
	if key == nil {
		return AccessInfo{}, false
	}
	tree, shown := t.accessShown()
	keys := t.e.elementKeys(tree)
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if k, ok := keys[n.ID]; ok && sameKey(k, key) {
			a := accessInfo(tree, n)
			a.Bounds = shown[i]
			a.Key = k
			return a, true
		}
	}
	return AccessInfo{}, false
}

// AccessInKey returns what assistive technology reads of the element
// keyed key (Element.Key) and every element inside it, in the order
// screen readers read them. It returns nil when no visible element has
// key. When the keyed element is a layout container not itself in the
// accessibility tree, its key is not inherited by an unkeyed child in
// the returned slice.
func (t *Tester) AccessInKey(key any) []AccessInfo {
	if key == nil {
		return nil
	}
	root := t.findKey(key)
	if root == 0 {
		return nil
	}
	tree, shown := t.accessShown()
	keys := t.e.elementKeys(tree)
	inSubtree := make([]bool, len(tree.Nodes))
	var out []AccessInfo
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		inside := false
		if n.ID&(linkNodeID|pageNodeID) == 0 {
			if id := nodeID(n.ID); id != 0 && int(id) < len(t.e.nodes) {
				inside = t.e.within(id, root)
			}
		} else if n.Parent >= 0 && n.Parent < len(inSubtree) {
			inside = inSubtree[n.Parent]
		}
		inSubtree[i] = inside
		if !inside {
			continue
		}
		a := accessInfo(tree, n)
		a.Bounds = shown[i]
		if k, ok := keys[n.ID]; ok {
			// Do not report the container's own key as an unkeyed child's key.
			own := n.ID&(linkNodeID|pageNodeID) == 0 && int(n.ID) < len(t.e.ext) && t.e.ext[nodeID(n.ID)] != nil && t.e.ext[nodeID(n.ID)].key != nil
			if uint64(root) == n.ID || own || !sameKey(k, key) {
				a.Key = k
			}
		}
		out = append(out, a)
	}
	return out
}

// FindKey returns the box of the element keyed key (Element.Key), in
// the window's DIPs, as it shows (Find). With several, it is the first
// of the layers on top (a dialog, a toast), else the first in tree
// order.
func (t *Tester) FindKey(key any) (Rect, bool) {
	if key == nil {
		return Rect{}, false
	}
	id := t.findKey(key)
	if id == 0 {
		return Rect{}, false
	}
	return t.e.windowRect(t.e.shownBox(id)), true
}

// ClickKey clicks the element keyed key (Element.Key, or a row of For
// or a collection), in the layers on top first, then tree order: the
// first of them a click reaches, as Click has it. It returns an error,
// sending nothing, when no visible element has key or a click reaches
// none of them.
func (t *Tester) ClickKey(key any) error {
	if key == nil {
		return fmt.Errorf("ui: ClickKey called with nil key")
	}
	var ids []nodeID
	seen := map[nodeID]bool{}
	add := func(id nodeID) {
		if id != 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	t.walkKeyed(key, func(id nodeID) bool {
		add(id)
		return false
	})
	// Also consider accessibility nodes mapped to key (e.g. a button inside a keyed For row).
	tree, _ := t.accessShown()
	keys := t.e.elementKeys(tree)
	for i := range tree.Nodes {
		n := &tree.Nodes[i]
		if k, ok := keys[n.ID]; ok && sameKey(k, key) && n.ID&(linkNodeID|pageNodeID) == 0 {
			if id := nodeID(n.ID); id != 0 && int(id) < len(t.e.nodes) {
				add(id)
			}
		}
	}
	if len(ids) == 0 {
		var have []any
		for _, n := range tree.Nodes {
			if k, ok := keys[n.ID]; ok {
				have = append(have, k)
			}
		}
		return fmt.Errorf("ui: no element keyed %v among %v", key, have)
	}
	_, at, ok := t.clickOf(ids)
	if !ok {
		return fmt.Errorf("ui: no element keyed %v takes a click at its middle: another or a scroll bar covers it, it has no size, or it is outside the window", key)
	}
	t.ClickAt(t.e.windowPoint(at))
	return nil
}

// findKey returns the first visible node keyed key, layers on top first.
func (t *Tester) findKey(key any) nodeID {
	var found nodeID
	t.walkKeyed(key, func(id nodeID) bool { found = id; return true })
	return found
}

// walkKeyed calls fn with each visible node keyed key, layers on top
// first, each in tree order, until fn returns true.
func (t *Tester) walkKeyed(key any, fn func(nodeID) bool) {
	e := t.e
	var walk func(nodeID) bool
	walk = func(id nodeID) bool {
		n := e.n(id)
		if n.flags&(flagHidden|flagExiting) != 0 && !e.runShown(id) {
			return false
		}
		if x := e.ext[id]; x != nil && x.key != nil && sameKey(x.key, key) {
			if fn(id) {
				return true
			}
		}
		for c := n.first; c != 0; c = e.n(c).next {
			if walk(c) {
				return true
			}
		}
		return false
	}
	for i := len(e.layers) - 1; i >= 0; i-- {
		if walk(e.layers[i].root) {
			return
		}
	}
	walk(e.root)
}

// AccessAll returns what assistive technology reads of every element of
// the window, in the order screen readers read them: to check what a
// whole view tells, as that every control has a name.
//
//	for _, a := range tt.AccessAll() {
//		if a.Role == ui.RoleButton && a.Name == "" {
//			t.Errorf("a button at %v has no name", a.Bounds)
//		}
//	}
func (t *Tester) AccessAll() []AccessInfo {
	tree, shown := t.accessShown()
	keys := t.e.elementKeys(tree)
	all := make([]AccessInfo, len(tree.Nodes))
	for i := range tree.Nodes {
		all[i] = accessInfo(tree, &tree.Nodes[i])
		all[i].Bounds = shown[i]
		all[i].Key = keys[tree.Nodes[i].ID]
	}
	return all
}

// accessFind returns the info of the first node of the tree that match
// takes.
func (t *Tester) accessFind(match func(n *platform.AccessNode) bool) (AccessInfo, bool) {
	tree, shown := t.accessShown()
	keys := t.e.elementKeys(tree)
	for i := range tree.Nodes {
		if n := &tree.Nodes[i]; match(n) {
			a := accessInfo(tree, n)
			a.Bounds = shown[i]
			a.Key = keys[n.ID]
			return a, true
		}
	}
	return AccessInfo{}, false
}

// accessShown returns the tree assistive technology reads, and what
// shows of each of its nodes.
func (t *Tester) accessShown() (*platform.AccessTree, []Rect) {
	var shown []Rect
	t.e.accessShown = &shown
	defer func() { t.e.accessShown = nil }()
	tree := t.e.accessTree()
	return tree, shown
}

// accessInfo describes n, a node of tree.
func accessInfo(tree *platform.AccessTree, n *platform.AccessNode) AccessInfo {
	s := n.States
	on := func(st platform.AccessStates) bool { return s&st != 0 }
	names := func(ids []uint64) []string {
		var out []string
		for _, id := range ids {
			for i := range tree.Nodes {
				if tree.Nodes[i].ID == id {
					out = append(out, tree.Nodes[i].Label)
					break
				}
			}
		}
		return out
	}
	sort := SortNone
	switch {
	case on(platform.AccessSortAscending):
		sort = SortAscending
	case on(platform.AccessSortDescending):
		sort = SortDescending
	case on(platform.AccessSortOther):
		sort = SortOther
	}
	// The choice among tabs, a tree's items, the rows of a list and the
	// cells of a grid is AccessChecked as the platforms read it: it is
	// Selected, not Checked.
	chosen := false
	switch n.Role {
	case platform.RoleTab, platform.RoleTreeItem, platform.RoleRow, platform.RoleListItem, platform.RoleCell, platform.RoleColumnHeader, platform.RoleRowHeader:
		chosen = on(platform.AccessChecked)
	}
	b := n.Bounds
	return AccessInfo{
		Role: n.Role, Name: n.Label, Value: n.Value, Description: n.Description, Placeholder: n.Placeholder,
		RoleDescription: n.RoleDescription,
		Bounds:          Rect{float32(b.X), float32(b.Y), float32(b.W), float32(b.H)},
		Checked:         on(platform.AccessChecked) && !chosen, Mixed: on(platform.AccessMixed),
		Expanded: on(platform.AccessExpanded), Expandable: on(platform.AccessExpandable),
		Selected: on(platform.AccessSelected) || chosen, Selectable: on(platform.AccessSelectable),
		Multiselectable: on(platform.AccessMultiselectable),
		Busy:            on(platform.AccessBusy),
		Disabled:        on(platform.AccessDisabled), Invalid: on(platform.AccessInvalid),
		Focusable: on(platform.AccessFocusable), Focused: tree.Focus == n.ID,
		ReadOnly: on(platform.AccessReadOnly), Multiline: on(platform.AccessMultiline),
		Password: on(platform.AccessPassword), Search: on(platform.AccessSearch),
		Sort: sort, HasPopup: n.HasPopup,
		Controls: names(n.Controls), DescribedBy: names(n.DescribedBy), ErrorMessage: names(n.ErrorMessage),
		Vertical: on(platform.AccessVertical), Horizontal: on(platform.AccessHorizontal),
		Segment: on(platform.AccessSegment), Offscreen: on(platform.AccessOffscreen),
		Current: n.Current, AutoComplete: n.AutoComplete, KeyShortcuts: n.KeyShortcuts,
		Level: n.Level, PosInSet: n.PosInSet, SetSize: n.SetSize,
		RowCount: n.RowCount, ColumnCount: n.ColCount, RowIndex: n.RowIndex, ColumnIndex: n.ColIndex,
		RowSpan: n.RowSpan, ColumnSpan: n.ColSpan,
		Min: n.Min, Max: n.Max, Now: n.Now, Step: n.Step,
	}
}
