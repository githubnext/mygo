package ui

// resizeHook is an element's OnResize: fn hears the size of its box as a
// round of the frame's layout leaves it.
type resizeHook struct {
	fn func(Size)
	// told is the size fn heard last, once it heard one; due says the
	// element is queued to be told after the round.
	told       Size
	heard, due bool
}

// OnResize tells fn the size of the element's box as the layout gives
// it, its content's when nothing around it sets it: as it first lays out
// and whenever that changes, in the same frame, before it is drawn. A
// signal fn sets lays out what reads it in the frame's next round of
// layout, so what depends on the content's size (a Show more under text
// taller than its fold, a fold cut between blocks, room kept for what is
// drawn past the box) is right on the first frame and in the frame of
// each change, never a frame late, as Size tells it.
//
// It is CSS's ResizeObserver, told before the frame draws: the element
// lays out as it would without it, and fn hears the result. So fn must
// change only what is around the element (its margins, its siblings, the
// style of a box it is in) and never what gives it its size, its
// content or the room it is given: a change that resizes it again is
// heard in the round after, and a frame's rounds are few, so a size that
// never settles is told on in the frames after. A box that clips it, or
// a column with a MaxHeight around it, leaves its own size alone where
// the element does not shrink (NoShrink):
//
//	h := ui.NewSignal[float32](0)
//	long := ui.NewMemo(func() bool { return h.Get() > fold })
//	ui.Column().Style(s.When(func() bool { return long.Get() && !open.Get() }, s.MaxHeight(fold), s.Overflow(s.Clip))).Children(func() {
//		ui.Column().Style(s.NoShrink(true)).OnResize(func(sz ui.Size) { h.Set(sz.Height) }).Children(body)
//	})
//	ui.Show(long.Get, showMore)
//
// What only needs the room the element is given, not its content's
// size, as how many columns fit, is OnWidth or OnSize, which tell it
// before what is inside lays out. A hidden element hears nothing until
// it shows again. Called again, fn replaces the last and hears the size
// anew.
func (el Element) OnResize(fn func(Size)) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	if e.arranged == nil {
		e.watchResizes()
	}
	x := e.x(id)
	if x.resize == nil {
		x.resize = &resizeHook{}
	}
	x.resize.fn, x.resize.heard = fn, false
	e.mark(id, dirtyLayout)
	return el
}

// watchResizes sets the engine's arranged, which queues each element
// with OnResize that arrange lays out, and tellSizes, which tells those
// whose size changed since they last heard it.
func (e *engine) watchResizes() {
	var due []nodeID
	e.arranged = func(id nodeID) {
		if x := e.ext[id]; x != nil && x.resize != nil && !x.resize.due {
			x.resize.due = true
			due = append(due, id)
		}
	}
	e.tellSizes = func() bool {
		list := due
		due = nil
		told := false
		for _, id := range list {
			x := e.ext[id]
			if x == nil || x.resize == nil {
				continue // gone since
			}
			h := x.resize
			h.due = false
			n := e.n(id)
			if n.flags&(flagRemoved|flagHidden|flagExiting) != 0 {
				continue
			}
			sz := Size{n.w, n.h}
			if h.heard && sz == h.told {
				continue
			}
			h.told, h.heard = sz, true
			fn := h.fn
			e.handle(func() { fn(sz) })
			told = true
		}
		if due == nil {
			due = list[:0]
		}
		return told
	}
}
