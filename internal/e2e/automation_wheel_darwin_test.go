//go:build darwin && !ios && !mygo_noinspector

package e2e

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WebKit can scroll a page even when the wheel lands outside its DOM.
// Check the DOM point against a click through the same native hit test.
func TestAutomationWebWheel(t *testing.T) {
	const left, top = 299, 73
	for _, tc := range []struct{ height, winX, winY, x, y int }{
		{650, 0, 33, 700, 300},
		{750, 0, 33, 700, 300},
		{800, 0, 33, 700, 300},
		{750, 125, 90, 523, 403},
	} {
		t.Run(fmt.Sprintf("%d_at_%d_%d", tc.height, tc.winX, tc.winY), func(t *testing.T) {
			view := ui.NewSignal[*mygo.WebView](nil)
			w := newWindow(t, mygo.WindowOptions{
				Frameless: true, Hidden: true,
				Width: 1200, Height: tc.height, Position: &mygo.Point{X: tc.winX, Y: tc.winY},
				Content: ui.View(func() {
					ui.Box().Style(fill, style.PaddingLeft(left), style.PaddingTop(top)).Children(func() {
						webViewSlot(view, fill)
					})
				}),
			})
			v, err := w.NewWebView(mygo.WebViewOptions{})
			if err != nil {
				t.Fatal(err)
			}
			setOnMain(view, v)
			// Build the frame that places the web view in the hidden host.
			if _, err := w.CapturePage(); err != nil {
				t.Fatal(err)
			}
			p := v.Page()
			p.LoadHTML(`<!doctype html><body style="margin:0;height:4000px">
<script>
window.events = {};
addEventListener("click", e => events.click = [e.clientX, e.clientY]);
addEventListener("wheel", e => events.wheel = [e.clientX, e.clientY, e.deltaY], {passive:true});
</script>`, "")
			waitForPage(t, p, fmt.Sprintf("window.events && innerWidth === %d && innerHeight === %d", 1200-left, tc.height-top))
			// Wait for WebKit to render the scrollable document. The DOM
			// can already answer Eval and receive clicks before that.
			if _, err := v.CapturePage(); err != nil {
				t.Fatal(err)
			}
			input := func(ev platform.SurfaceEvent) {
				t.Helper()
				ev.X, ev.Y = float64(tc.x), float64(tc.y)
				var handled bool
				var err error
				mygo.RunOnMain(func() {
					handled, err = darwin.AutomationWebInput(w.NativeHandle(), ev)
				})
				if err != nil || !handled {
					t.Fatalf("input %v: handled=%v, err=%v", ev.Kind, handled, err)
				}
			}
			input(platform.SurfaceEvent{Kind: platform.PointerMove})
			input(platform.SurfaceEvent{Kind: platform.PointerDown, Clicks: 1})
			input(platform.SurfaceEvent{Kind: platform.PointerUp, Clicks: 1})
			waitForPage(t, p, "events.click")
			input(platform.SurfaceEvent{Kind: platform.PointerScroll, DY: 120, ScrollBegan: true})
			type delivery struct {
				Click  [2]int  `json:"click"`
				Wheel  *[3]int `json:"wheel"`
				Scroll int     `json:"scroll"`
			}
			var got delivery
			delivered := wait.Poll(func() bool {
				got, err = mygo.EvalAs[delivery](p, "({...events, scroll:scrollY})")
				return err != nil || (got.Wheel != nil && got.Scroll == 120)
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("host=%v surface=(%d,%d) click=%v wheel=%v scrollY=%d", w.Bounds(), tc.x, tc.y, got.Click, got.Wheel, got.Scroll)
			want := [2]int{tc.x - left, tc.y - top}
			if !delivered || got.Click != want || *got.Wheel != [3]int{want[0], want[1], 120} {
				t.Errorf("want click and wheel at %v with deltaY and scrollY 120", want)
			}
		})
	}
}
