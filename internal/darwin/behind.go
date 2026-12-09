//go:build darwin && !ios

package darwin

import (
	"fmt"
	"os"
	"runtime/debug"
	"time"

	"github.com/ebitengine/purego"
)

// The app comes to the front only when the user brings it there: a click on
// one of its windows or its Dock icon, ⌘-Tab, a click on one of its
// notifications, or open. The system activates it for each of those. Nothing
// it shows, focuses or opens by itself while another app is in front
// activates it, makes one of its windows key in front of that app, or orders
// one over that app's windows: a window that shows then is ordered in just
// behind the front app's frontmost window, a window that is asked for the
// focus becomes the app's key window where it is, and both are there when
// the user comes back (keyOnActivate).

// staysBehind is the behavior above. Only MyGo's own GUI tests turn it off
// (TestSetStaysBehind), which expect the app to come in front by itself,
// as upstream's does, while another app is in front. Main thread only.
var staysBehind = true

// launchFrontFor is how long after it finished launching in front the app
// may still activate as it shows its first windows (Backend.mayFront).
const launchFrontFor = 5 * time.Second

var cgWindowListCopyWindowInfo func(option, relativeTo uint32) uintptr

const (
	cgWindowListOptionOnScreenOnly     = 1 << 0
	cgWindowListExcludeDesktopElements = 1 << 4
)

func loadBehind() {
	purego.RegisterLibFunc(&cgWindowListCopyWindowInfo, libCG, "CGWindowListCopyWindowInfo")
}

// frontmost tells that the app is the one in front, from NSWorkspace, as
// NSApp's isActive does not tell while a nonactivating panel of the app is
// the key window: it reports the app active then.
func (b *Backend) frontmost() bool {
	var front bool
	withPool(func() {
		app := send(send(class("NSWorkspace"), "sharedWorkspace"), "frontmostApplication")
		front = app != 0 && sendInt(app, "processIdentifier") == os.Getpid()
	})
	return front
}

// frontAppWindow returns the window number of the frontmost window of the
// app in front, on the normal level, or 0.
func frontAppWindow() uintptr {
	if cgWindowListCopyWindowInfo == nil {
		return 0
	}
	var num uintptr
	withPool(func() {
		app := send(send(class("NSWorkspace"), "sharedWorkspace"), "frontmostApplication")
		if app == 0 {
			return
		}
		pid := sendInt(app, "processIdentifier")
		list := id(cgWindowListCopyWindowInfo(cgWindowListOptionOnScreenOnly|cgWindowListExcludeDesktopElements, 0))
		if list == 0 {
			return
		}
		defer cfRelease(uintptr(list))
		owner, layer, number := nsString("kCGWindowOwnerPID"), nsString("kCGWindowLayer"), nsString("kCGWindowNumber")
		for _, d := range arrayItems(list) { // front to back
			if sendInt(send(d, "objectForKey:", uintptr(owner)), "intValue") == pid &&
				sendInt(send(d, "objectForKey:", uintptr(layer)), "intValue") == 0 {
				num = uintptr(sendInt(send(d, "objectForKey:", uintptr(number)), "intValue"))
				return
			}
		}
	})
	return num
}

// orderBehindFront orders w in, without the focus, just behind the front
// app's frontmost window, or at the back when that app shows none.
func (w *window) orderBehindFront() {
	if n := frontAppWindow(); n != 0 {
		send(w.win, "orderWindow:relativeTo:", nsWindowBelow, n)
	} else {
		send(w.win, "orderBack:", 0)
	}
}

// focusBehind gives w the focus while another app is in front: it becomes
// the app's key window, which it is once the user brings the app forward,
// without coming in front of that app. A window not on screen yet is
// ordered in behind it.
func (w *window) focusBehind() {
	if !sendBool(w.win, "isVisible") && !w.IsMinimized() {
		w.orderBehindFront()
	}
	if !w.IsMinimized() && sendBool(w.win, "canBecomeKeyWindow") {
		send(w.win, "makeKeyWindow")
	}
	w.b.keyOnActivate = w.win
}

// keyOnActivate makes the window the app last focused behind the front app
// the key one as the app becomes active, as AppKit leaves a window made key
// while the app was inactive, or none, depending on how the user came back.
func (b *Backend) keyOnActivated() {
	win := b.keyOnActivate
	b.keyOnActivate = 0
	if win == 0 || b.byNSWindow[win] == nil || b.byNSWindow[win].closed {
		return
	}
	if k := send(b.app, "keyWindow"); k == 0 && sendBool(win, "isVisible") {
		send(win, "makeKeyWindow")
	}
}

// focusTrace is MYGO_FOCUS_TRACE: the file to which every request to bring
// the app forward, show or focus a window that is kept behind is written,
// with the stack that asked, to find what asks.
var focusTrace = os.Getenv("MYGO_FOCUS_TRACE")

func traceBehind(what string) {
	if focusTrace == "" {
		return
	}
	f, err := os.OpenFile(focusTrace, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s kept behind: %s\n%s\n", time.Now().Format("15:04:05.000"), what, debug.Stack())
}

// showBehind shows w while another app is in front: a child window above
// its parent, the others ordered in behind that app's windows, and the
// app's key window when key.
func (w *window) showBehind(key bool) {
	if w.isChild() && w.parent.onScreen() {
		w.showAboveParent(key) // above a parent that is behind
		return
	}
	w.hiddenWithParent, w.hidMiniaturized = false, false
	if key {
		w.focusBehind()
	} else if !sendBool(w.win, "isVisible") && !w.IsMinimized() {
		w.orderBehindFront()
	}
	w.attach()
	w.orderChildrenLater()
}

// orderOver orders w in just above p, without the focus, or behind the
// front app's windows without p.
func (w *window) orderOver(p *window) {
	if p == nil || p.closed || p.win == 0 || !sendBool(p.win, "isVisible") {
		w.orderBehindFront()
		return
	}
	send(w.win, "orderWindow:relativeTo:", 1, uintptr(sendInt(p.win, "windowNumber"))) // NSWindowAbove
}
