package ui

import (
	"image"
	"time"

	"github.com/egoist/mygo/internal/reactive"
)

// Capturing reports whether the window makes a frame for a picture of
// itself as it rests (mygo.Window.CaptureSettled, Tester.CaptureSettled):
// what only passes over the window, as a toast, a drag's preview or a hint
// held up by a key, hides while it reads true, so that the picture leaves
// it out. It is read as a signal is, true for that frame alone; what hid
// shows again at once after it, without its Enter.
//
//	ui.Text("Saved").Hidden(c.Capturing().Get)
func (c *Context) Capturing() Reader[bool] {
	e := c.e
	if s, ok := e.capturingSig.(*reactive.Signal[bool]); ok {
		return s
	}
	s := reactive.NewSignal(e.capturing).OwnedWrite()
	e.capturingSig = s
	return s
}

// captureSettled makes a frame at now of the window as it rests, has draw
// render it, and puts back what it took away. Nothing is under the
// pointer, so nothing hovers and no tooltip shows; the changes go to
// their ends at once (DisableAnimations), what moves already with them,
// elements leaving with them, though loops that never end go on; and the
// view hides what Capturing hides. Then Capturing is false again, the
// hover comes back where the pointer is, at once too, and the window asks
// for its next frame. OnHover hears the pointer leave and come back.
func (e *engine) captureSettled(now time.Time, draw func()) {
	if e.closed || e.capturing || contentUpdating() {
		draw()
		return
	}
	set := func(on bool) {
		e.capturing = on
		if sig, ok := e.capturingSig.(*reactive.Signal[bool]); ok {
			e.handle(func() {
				sig.Set(on)
				reactive.Flush()
			})
		}
	}
	defer func() {
		// The first capture frame can mount a reader of Capturing.
		// Look up the signal again when restoring it.
		e.instant, e.keepLoops = true, true
		set(false)
		if !e.closed && !e.closing {
			e.rehover()
			if e.tips != nil {
				e.tips.update()
			}
			e.wake()
		}
	}()
	e.instant, e.keepLoops = true, true
	set(true)
	if e.closed || e.closing {
		return
	}
	e.setHover(0)
	if e.tips != nil {
		e.tips.update()
	}
	e.frame(now)
	draw()
}

// CaptureSettled returns a picture of the window as it rests, as
// mygo.Window.CaptureSettled renders it: a frame made for it with nothing
// hovered, no tooltip, what moves at its end and what Capturing hides
// hidden. The Tester's clock does not move; its next frame shows the
// window as it was, but for what moved, which stays at its end.
func (t *Tester) CaptureSettled() *image.RGBA {
	defer testerBusy()()
	var img *image.RGBA
	t.e.captureSettled(t.now, func() { img = t.Image() })
	return img
}
