//go:build !mygo_noinspector

package ui

import (
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
)

// automate hands the window's content to plugins/automation, when the app
// links it and MYGO_AUTOMATION asks for it (surface.Automate). Production
// builds leave it out, as they do the inspector.
func (h *windowHost) automate() {
	if a := surface.Automate; a != nil {
		a(h.conn, automated{h})
	}
}

// automated is a window's content as plugins/automation reads it.
type automated struct{ h *windowHost }

// AutomationTree returns what assistive technology reads of the last
// frame, and the keys of the rows of For and the collections, by element.
func (a automated) AutomationTree() (*platform.AccessTree, map[uint64]any) {
	e := a.h.e
	if e.closed {
		return &platform.AccessTree{}, map[uint64]any{}
	}
	t := e.accessTree()
	return t, e.automationKeys(t)
}

// automationKeys returns the keys of the elements of t, by ID.
func (e *engine) automationKeys(t *platform.AccessTree) map[uint64]any {
	return e.elementKeys(t)
}

// FramePending reports whether the content asked for a frame that has not
// come, as after input and while something changes. In a window none of
// which shows, whose surface may draw no frame until it shows, only a
// frame that waits to be built is pending: once Settle built it, the
// window has settled, though no surface drew it.
func (a automated) FramePending() bool {
	h := a.h
	switch {
	case h.detached:
		return false
	case h.occluded():
		return h.changeAsked()
	}
	return h.changeAsked() || h.unshown || h.deferred
}

// changeAsked reports whether the content asked for a frame that shows a
// change: not one asked only by loops that never end, as a pulse
// repeating for ever, which a settle would wait on for ever.
func (h *windowHost) changeAsked() bool { return h.e.asked && !h.e.endless }

// Settle builds at once the frame the content waits to build, whose
// surface may draw none before the window shows: the view takes the input
// plugins/automation gave it, and the plugin reads and captures what the
// window shows now. The surface presents the frame when it next draws.
func (a automated) Settle() {
	h := a.h
	if !h.detached && !contentUpdating() && h.changeAsked() {
		h.size()
		h.e.frame(time.Now())
	}
}
