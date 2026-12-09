package ui

import "github.com/egoist/mygo/internal/reactive"

// PopupShown reports whether a popup the user works in is open in the
// window: a popover, a menu drawn in the window (a context menu, a
// select's or a menu button's, their submenus), a combo box's options or
// a dialog. Tooltips, toasts, preview cards, overlays and AttachTo's
// panels are not popups, nor is a popup hidden with what opened it. It
// is read as a signal is, and changes as popups open and close: an app
// holds back what would pull the window from under the user meanwhile.
//
//	open := c.PopupShown()
//	ui.Effect(func() { busy.Set(open.Get() || dragging.Get()) })
//
// A menu of the system's (MenuPresentation, a select on macOS) waits
// for the user in a loop of its own, outside the window's layers: the
// window tells of those (mygo.Window.PopupMenuOpen).
func (c *Context) PopupShown() Reader[bool] {
	e := c.e
	if s, ok := e.popupSig.(*reactive.Signal[bool]); ok {
		return s
	}
	s := reactive.NewSignal(e.popupsOpen()).OwnedWrite()
	e.popupSig = s
	e.popupChanged = func() { s.Set(e.popupsOpen()) }
	return s
}

// popupsChanged tells PopupShown's signal, if a view asked for it, that
// l opened, closed or hid.
func (e *engine) popupsChanged(l *layer) {
	if l.flags&layerPopup == 0 {
		return
	}
	e.updatePopupShown()
}

func (e *engine) updatePopupShown() {
	if e.popupChanged != nil {
		e.popupChanged()
	}
}

// popupsOpen reports whether a popup's layer is open and not hidden.
func (e *engine) popupsOpen() bool {
	for _, l := range e.layers {
		if l.flags&layerPopup != 0 && l.open && !l.muted && !l.ghost {
			return true
		}
	}
	return false
}
