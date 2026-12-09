//go:build darwin && !ios

package e2e

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// autofocusPage focuses an element of its own as it loads, which has
// WebKit make its web view the window's first responder.
const autofocusPage = `<input autofocus><script>window.ready = true</script>`

// TestContentWindowWebViewAutofocusKeepsTheKeyboard: a page that focuses
// an element as it loads (autofocus, element.focus()) takes the window's
// keyboard from the content only while it shows, and the app's Focus of
// an element of the content takes it back. Before, a page loading in a
// web view the content had hidden took the keyboard all the same, and
// Focus left it there: the focused field showed its caret while the keys
// went to the page nobody saw.
func TestContentWindowWebViewAutofocusKeepsTheKeyboard(t *testing.T) {
	view := ui.NewSignal[*mygo.WebView](nil)
	text := ui.NewSignal("")
	var frames atomic.Int32
	var input ui.Element
	w := newWindow(t, mygo.WindowOptions{Title: "Autofocus", Width: 400, Height: 300, Content: ui.View(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Draw(countFrames(&frames)).Children(func() {
			input = ui.TextInput(text).Label("Composer")
			webViewSlot(view, style.Grow(1))
		})
	})})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	w.Focus()
	mygo.RunOnMain(func() { input.Focus() })
	// show sets the web view shown, and waits for the frame that places it.
	show := func(v *mygo.WebView) {
		t.Helper()
		n := frames.Load()
		mygo.RunOnMain(func() { view.Set(v) })
		eventually(t, "a frame placing the web view", func() bool { return frames.Load() > n })
	}
	newWebView := func() *mygo.WebView {
		t.Helper()
		v, err := w.NewWebView(mygo.WebViewOptions{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(v.Destroy)
		return v
	}
	pageHas := func() (has bool) {
		mygo.RunOnMain(func() { has = darwin.TestWebViewHasKeyboard(w.NativeHandle()) })
		return has
	}
	// loaded waits for the page, and for a turn after its autofocus ran.
	loaded := func(v *mygo.WebView) {
		t.Helper()
		waitForPage(t, v.Page(), "window.ready")
		waitForPage(t, v.Page(), "new Promise((r) => requestAnimationFrame(() => setTimeout(() => r(true))))")
	}

	// A page loading in a web view the content hid.
	v := newWebView()
	show(v)
	show(nil)
	v.Page().LoadHTML(autofocusPage, "")
	loaded(v)
	if pageHas() {
		t.Fatal("a hidden page took the keyboard as it focused its input")
	}
	show(v)
	if pageHas() {
		t.Error("the page took the keyboard as it showed again")
	}

	// A page shown as it loads may take it (WebKit's way); Focus of the
	// composer, which had the focus throughout, takes it back.
	show(nil)
	v = newWebView()
	show(v)
	v.Page().LoadHTML(autofocusPage, "")
	loaded(v)
	if !pageHas() {
		v.Focus()
	}
	eventually(t, "the visible web view owning the keyboard before restoring it", pageHas)
	mygo.RunOnMain(func() { input.Focus() })
	if pageHas() {
		t.Fatal("Focus of the composer left the keyboard to the page")
	}

	// WebView.Focus gives the keyboard once the web view shows.
	show(nil)
	v = newWebView()
	v.Page().LoadHTML(`<input><script>window.ready = true</script>`, "")
	loaded(v)
	v.Focus()
	if pageHas() {
		t.Fatal("the web view took the keyboard before it showed")
	}
	show(v)
	eventually(t, "the web view taking the keyboard as it shows", pageHas)
}
