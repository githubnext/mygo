//go:build darwin && !ios

package darwin

import (
	"runtime"
	"sync"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	correctionTestOnce sync.Once
	msgShowCorrection  func(sc id, s objc.SEL, typ int, primary, alternatives id, rect NSRect, view, handler id)
)

// TestPressTakesDownTheCorrectionOfAWebView checks that a press in a window
// takes down the autocorrection indicator of the web view that has its
// keyboard before the window gets it: AppKit spends the press on the
// indicator otherwise, and the page under the pointer never gets it (Hive's
// #578: a field clicked in another page never focused, and typing went
// nowhere).
func TestPressTakesDownTheCorrectionOfAWebView(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	load()
	correctionTestOnce.Do(func() {
		classDef("MyGoCorrectionTestView", "NSView", nil, []objc.MethodDef{
			method("acceptsFirstResponder", func(self id, _ objc.SEL) bool { return true }),
		})
		purego.RegisterFunc(&msgShowCorrection, msgSendAddr)
	})
	previous := theBackend
	b := &Backend{byWebView: map[id]*window{}}
	theBackend = b
	defer func() { theBackend = previous }()
	accepted := make(chan string, 2)
	var got string
	taken := false
	withPool(func() {
		app := send(class("NSApplication"), "sharedApplication")
		// A window never shown: the press goes through the app's monitors
		// as AppKit dispatches it, and nothing comes on screen.
		win := msgInitWindow(send(class("NSWindow"), "alloc"), sel("initWithContentRect:styleMask:backing:defer:"),
			NSRect{Size: NSSize{Width: 400, Height: 300}}, 0, 2, false)
		defer send(win, "close")
		web := msgInitRect(send(class("MyGoCorrectionTestView"), "alloc"), sel("initWithFrame:"), NSRect{Size: NSSize{Width: 400, Height: 300}})
		send(send(win, "contentView"), "addSubview:", uintptr(web))
		b.byWebView[web] = &window{b: b, web: web, win: win}
		if !sendBool(win, "makeFirstResponder:", uintptr(web)) {
			t.Fatal("the web view didn't take the keyboard")
		}
		handler := newBlock(func(_ objc.Block, s id) {
			accepted <- goString(s)
		})
		sc := send(class("NSSpellChecker"), "sharedSpellChecker")
		msgShowCorrection(sc, sel("showCorrectionIndicatorOfType:primaryString:alternativeStrings:forStringInRect:view:completionHandler:"),
			0 /* NSCorrectionIndicatorTypeDefault */, nsString("Live"), nsArray(), NSRect{Origin: NSPoint{X: 20, Y: 20}, Size: NSSize{Width: 30, Height: 16}}, web, id(handler))
		b.watchCorrectionPresses()
		ev := msgMouseEvent(class("NSEvent"), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"),
			1 /* NSEventTypeLeftMouseDown */, NSPoint{X: 200, Y: 150}, 0, 0, sendInt(win, "windowNumber"), 0, 0, 1, 1)
		send(app, "sendEvent:", uintptr(ev))
		// The indicator calls back as the run loop turns.
		for i := 0; i < 50 && len(accepted) == 0; i++ {
			until := msgDateSince(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), 0.02)
			send(send(class("NSRunLoop"), "currentRunLoop"), "runUntilDate:", uintptr(until))
		}
		select {
		case got = <-accepted:
			taken = true
		default:
		}
		send(sc, "dismissCorrectionIndicatorForView:", uintptr(web)) // none left up, whatever the outcome
	})
	if !taken {
		t.Fatal("a press in the window left the web view's correction indicator up")
	}
	if got != "Live" {
		t.Errorf("the indicator was taken down with %q, want its correction %q", got, "Live")
	}
}
