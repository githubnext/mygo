package ui

import "fmt"

// sizeHook is the widget of an element whose content knows its size as
// it lays out (Element.OnWidth, Element.OnSize): its content gives the
// element no width (and, for OnSize, no height), as CSS's size
// containment, and fn hears the size of its content box before its
// children are laid out in it.
type sizeHook struct {
	e  *engine
	id nodeID
	// both says the content gives the element no height either
	// (OnSize).
	both bool
	fn   func(Size)
	// told is the size fn heard last, once it heard one.
	told  Size
	heard bool
}

// sizeTeller is a widget told the size it lays out at, as arrange gives
// it, before its children are laid out: a sizeHook. arrange finds it by
// this interface, so that apps without OnWidth or OnSize do not link it.
type sizeTeller interface {
	tellSize(w, h float32)
}

// measureContent is the content's size: no width, and, for OnWidth, the
// height of the children laid out at the width the element has.
func (h *sizeHook) measureContent(maxW, _ float32) (float32, float32) {
	if h.both || maxW >= inf {
		// Asked for a width alone (measureWidths), or for nothing.
		return 0, 0
	}
	return 0, h.e.kidsHeight(h.id, h.e.style(h.id), maxW)
}

// tellSize tells fn the size of the element's content box, w×h being its
// border box, when it changed since fn heard it.
func (h *sizeHook) tellSize(w, ht float32) {
	l, t, r, b := h.e.style(h.id).edges()
	sz := Size{max(w-l-r, 0), max(ht-t-b, 0)}
	if !h.both {
		sz.Height = 0
	}
	if h.heard && sz == h.told {
		return
	}
	h.told, h.heard = sz, true
	// What fn sets changes what is inside the element, which lays out in
	// another round of the frame's layout, marked as it changes.
	h.e.handle(func() { h.fn(sz) })
}

// OnWidth tells fn the width of the element's content box as the layout
// gives it, as it first lays out and whenever it changes, before what is
// inside it is laid out: content that depends on the width (how many
// columns a masonry has, one pane or two, which tabs fit) is made for it
// in the same frame, never from the width of the frame before, as
// Size gives it. A signal fn sets lays out what reads it in that frame.
//
// It is CSS's inline-size container: what the element holds gives it no
// width, so the width fn hears never depends on what fn changes. Give
// the element its width from around it, growing in a row (Grow), as a
// column stretches it, or with Width (Fill, a percentage). It is as high
// as its content at that width, unless its style says otherwise.
//
//	w := ui.NewSignal[float32](0)
//	ui.Box().Style(s.Width(s.Fill)).OnWidth(w.Set).Children(func() {
//		ui.DynamicOn(func() int { return columnsFor(w.Get()) }, func(n int) {
//			masonry(posts, n)
//		})
//	})
//
// Use it for what layout cannot say: a grid's tracks that repeat to fit
// (RepeatAutoFill), shares of a row (Grow, Basis, MinWidth) and text
// cut to fit (Ellipsis) need no width. fn runs on the UI's goroutine,
// as the window lays out; it must not change the element's own width,
// nor what the layout around it gives it. OnWidth is for plain boxes
// (Box, Row, Column, a grid): an element that is a widget (a text input,
// a toolbar, a list, whose OnWidth is its own) panics.
func (el Element) OnWidth(fn func(w float32)) Element {
	return el.sizeHook(false, func(s Size) { fn(s.Width) }, "OnWidth")
}

// OnSize tells fn the size of the element's content box as the layout
// gives it, as it first lays out and whenever it changes, before what is
// inside it is laid out, as OnWidth does the width: what is placed by
// the size (panes at the rectangles a split tree works out, a page's
// zoom fitted to its area) is right in the same frame.
//
// It is CSS's size container: what the element holds gives it neither
// width nor height. Give it both from around it: growing (Grow), as its
// parent stretches it (Align, AlignSelf), or with Width and Height.
//
//	size := ui.NewSignal(ui.Size{})
//	ui.Box().Style(s.Grow(1), s.MinHeight(0)).OnSize(size.Set).Children(func() {
//		ui.For(panes, paneKey, func(p pane) { paneAt(p, size.Get) })
//	})
func (el Element) OnSize(fn func(Size)) Element {
	return el.sizeHook(true, fn, "OnSize")
}

func (el Element) sizeHook(both bool, fn func(Size), name string) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	if !both {
		// Only OnWidth lets its content determine its height. Remember
		// that on the row, even for hooks added later by a Dynamic.
		for child, p := id, e.n(id).parent; p != 0; child, p = p, e.n(p).parent {
			if e.n(p).flags&flagVirtual != 0 {
				if v, ok := e.ext[p].virt.(interface{ noteRowWidthHook(nodeID) }); ok {
					v.noteRowWidthHook(child)
				}
				break
			}
		}
	}
	x := e.x(id)
	switch w := x.widget.(type) {
	case nil:
	case *sizeHook:
		// Called again: fn replaces the last, and hears the size anew.
		w.both, w.fn, w.heard = both, fn, false
		e.mark(id, dirtyLayout)
		return el
	case *selScope:
		// A Selectable box: its selection keeps its scope where a
		// widget's goes.
		x.scope = w
	default:
		panic(fmt.Sprintf("ui: %s of an element that is a widget (%T): give it to a Box around it", name, w))
	}
	x.widget = &sizeHook{e: e, id: id, both: both, fn: fn}
	e.mark(id, dirtyLayout)
	return el
}
