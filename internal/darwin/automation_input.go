//go:build darwin && !ios && !mygo_noinspector

package darwin

import (
	"fmt"
	"os"
	"slices"
	"sync"
	"unicode"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/internal/platform"
)

// AutomationWebInput targets only this window. AppKit's hit test accounts for
// clipping, zoomed panes and UI drawn over the page. Never activate the app.
func AutomationWebInput(handle uintptr, ev platform.SurfaceEvent) (bool, error) {
	w := theBackend.byNSWindow[id(handle)]
	if w == nil {
		return false, nil
	}
	if automationNativeKeys && (ev.Kind == platform.KeyPressed || ev.Kind == platform.KeyReleased) &&
		!slices.ContainsFunc(w.webViews, func(v *window) bool { return !v.foreign && v.hasKeyboard() }) {
		// As the keyboard's: an NSEvent to the first responder, whose keyDown: has the input method interpret it
		// (interpretKeyEvents:, insertText: into the focused field's text input client).
		return true, w.automationKey(ev)
	}
	if len(w.webViews) == 0 {
		return false, nil
	}
	switch ev.Kind {
	case platform.KeyPressed, platform.KeyReleased, platform.TextInput:
		for _, v := range w.webViews {
			if v.foreign || !v.hasKeyboard() {
				continue
			}
			return true, v.automationKey(ev)
		}
	case platform.PointerDown, platform.PointerUp, platform.PointerMove, platform.PointerScroll:
		at := msgPointFromView(w.surface.view, sel("convertPoint:toView:"), NSPoint{ev.X, ev.Y}, 0)
		content := send(w.win, "contentView")
		hit := msgHitTest(content, sel("hitTest:"), at)
		for _, v := range w.webViews {
			if v.automationButton != 0 && (ev.Kind == platform.PointerMove || ev.Kind == platform.PointerUp) {
				return true, v.automationPointer(ev, at, v.web)
			}
		}
		for _, v := range w.webViews {
			if !v.foreign && hit != 0 && sendBool(hit, "isDescendantOf:", uintptr(v.web)) {
				return true, v.automationPointer(ev, at, hit)
			}
		}
		if ev.Kind == platform.PointerDown {
			for _, v := range w.webViews {
				if !v.foreign && v.hasKeyboard() {
					send(w.win, "makeFirstResponder:", uintptr(w.surface.view))
					break
				}
			}
		}
	}
	return false, nil
}

// automationNativeKeys (MYGO_AUTOMATION_NATIVE_KEYS=1) sends automation's keys to the window as NSEvents, the
// keyboard's path through AppKit and the input method, rather than as the surface's events: what typing costs is
// measured as a person's typing costs it.
var automationNativeKeys = os.Getenv("MYGO_AUTOMATION_NATIVE_KEYS") == "1"

func (w *window) automationKey(ev platform.SurfaceEvent) error {
	flags := uint(ev.Mods) << 17 // NSEventModifierFlagShift through Command
	number := sendInt(w.win, "windowNumber")
	responder := send(w.win, "firstResponder")
	if ev.Kind == platform.TextInput {
		if !respondsTo(responder, "insertText:replacementRange:") {
			return fmt.Errorf("web preview responder cannot insert text")
		}
		loadTestInput()
		msgInsertText(responder, sel("insertText:replacementRange:"), nsString(ev.Text), nsRange{Location: nsNotFound})
		return nil
	}
	chars, code, ok := webKey(ev.Key)
	if !ok {
		return fmt.Errorf("web preview input: unsupported key %d", ev.Key)
	}
	typ := uint(10)
	if ev.Kind == platform.KeyReleased {
		typ = 11
	}
	ch := chars
	if ev.Mods&platform.ModShift != 0 {
		ch = unicode.ToUpper(ch)
	}
	e := msgKeyEvent(class("NSEvent"), sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"), typ, NSPoint{}, flags, 0, number, 0, nsString(string(ch)), nsString(string(chars)), false, code)
	if typ == 10 && ev.Mods&platform.ModSuper != 0 && sendBool(responder, "performKeyEquivalent:", uintptr(e)) {
		return nil
	}
	method := "keyDown:"
	if typ == 11 {
		method = "keyUp:"
	}
	send(responder, method, uintptr(e))
	return nil
}

func (w *window) automationPointer(ev platform.SurfaceEvent, at NSPoint, hit id) error {
	typ, method := uint(5), "mouseMoved:"
	switch ev.Kind {
	case platform.PointerDown:
		typ = []uint{1, 3, 25}[ev.Button]
		method = []string{"mouseDown:", "rightMouseDown:", "otherMouseDown:"}[ev.Button]
		w.automationButton = ev.Button + 1
		send(w.win, "makeFirstResponder:", uintptr(w.web))
	case platform.PointerUp:
		typ = []uint{2, 4, 26}[ev.Button]
		method = []string{"mouseUp:", "rightMouseUp:", "otherMouseUp:"}[ev.Button]
		w.automationButton = 0
	case platform.PointerMove:
		if held := w.automationButton; held != 0 {
			typ = []uint{6, 7, 27}[held-1]
			method = []string{"mouseDragged:", "rightMouseDragged:", "otherMouseDragged:"}[held-1]
		}
	case platform.PointerScroll:
		return w.automationScroll(hit, at, ev)
	}
	e := msgMouseEvent(class("NSEvent"), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), typ, at, uint(ev.Mods)<<17, 0, sendInt(w.win, "windowNumber"), 0, 0, ev.Clicks, 0)
	send(hit, method, uintptr(e))
	return nil
}

var wheelOnce sync.Once
var createWheel func(uintptr, uint32, uint32, int32, int32, int32) uintptr
var wheelLocation func(uintptr, NSPoint)
var wheelField func(uintptr, uint32, int64)
var wheelFlags func(uintptr, uint64)

func (w *window) automationScroll(hit id, at NSPoint, ev platform.SurfaceEvent) error {
	wheelOnce.Do(func() {
		purego.RegisterLibFunc(&createWheel, libCG, "CGEventCreateScrollWheelEvent2")
		purego.RegisterLibFunc(&wheelLocation, libCG, "CGEventSetLocation")
		purego.RegisterLibFunc(&wheelField, libCG, "CGEventSetIntegerValueField")
		purego.RegisterLibFunc(&wheelFlags, libCG, "CGEventSetFlags")
	})
	cg := createWheel(0, 0, 2, -int32(ev.DY), -int32(ev.DX), 0)
	if cg == 0 {
		return fmt.Errorf("web preview input: could not create wheel event")
	}
	defer cfRelease(cg)
	number := int64(sendInt(w.win, "windowNumber"))
	wheelField(cg, 91, number) // kCGMouseEventWindowUnderMousePointer
	wheelField(cg, 92, number) // kCGMouseEventWindowUnderMousePointerThatCanHandleThisEvent
	wheelFlags(cg, uint64(ev.Mods)<<17)
	// eventWithCGEvent: leaves this wheel windowless. The fields above
	// describe the window under the pointer but don't bind the NSEvent
	// to it. WebKit reads locationInWindow directly on scrollWheel:.
	// Encode the same window point as the click, undoing only AppKit's
	// flip of the Quartz Y axis. A screen conversion adds the window origin.
	wheelLocation(cg, NSPoint{at.X, primaryScreenHeight() - at.Y})
	e := send(class("NSEvent"), "eventWithCGEvent:", cg)
	if e == 0 {
		return fmt.Errorf("web preview input: could not translate wheel event")
	}
	send(hit, "scrollWheel:", uintptr(e))
	return nil
}

func webKey(key platform.Key) (rune, uint16, bool) {
	if key == platform.KeyEnter {
		return '\r', 0x24, true
	} // Return, not keypad Enter
	for r := rune(32); r < 127; r++ {
		if platform.KeyForRune(r) != key {
			continue
		}
		for code, k := range ansiKeys {
			if k == key {
				return unicode.ToLower(r), code, true
			}
		}
	}
	// AppKit's function-key characters, in platform.Key order.
	special := []rune{0, '\r', 27, 127, '\t', ' ', 0xf728, 0xf727, 0xf729, 0xf72b, 0xf72c, 0xf72d, 0xf702, 0xf703, 0xf700, 0xf701}
	for code, k := range macKeys {
		if k != key {
			continue
		}
		if int(k) < len(special) {
			return special[k], code, true
		}
		if k >= platform.KeyF1 && k <= platform.KeyF12 {
			return 0xf704 + rune(k-platform.KeyF1), code, true
		}
	}
	return 0, 0, false
}
