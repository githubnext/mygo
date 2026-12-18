package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// What took the pointer over a still web view stops covering it without
// moving any box: removed, made invisible, or no longer taking the
// pointer. The page takes the pointer there again, as no frame that moves
// a box comes to make the placements again.
func TestWebViewCoverGoneWithoutMoving(t *testing.T) {
	abs := func(attrs ...style.Attr) style.Attr {
		return style.Of(append([]style.Attr{style.Position(style.Absolute), style.Top(0), style.Left(0), style.Width(300), style.Height(200)}, attrs...)...)
	}
	for _, tc := range []struct {
		name  string
		cover func(on *Signal[bool])
	}{
		{"removed", func(on *Signal[bool]) {
			Show(on.Get, func() { Box().Style(abs()).OnClick(func() {}) })
		}},
		{"invisible", func(on *Signal[bool]) {
			Box().Style(abs(style.Invisible(func() bool { return !on.Get() }))).OnClick(func() {})
		}},
		{"hidden", func(on *Signal[bool]) {
			Box().Style(abs()).Hidden(func() bool { return !on.Get() }).OnClick(func() {})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := newTestWebView()
			bare := newTestWebView()
			on := NewSignal(true)
			tt := NewTester(func() {
				Row().Children(func() {
					Box().Style(style.Width(300), style.Height(200)).Children(func() {
						WebView(page).Style(abs())
						tc.cover(on)
					})
					// Nothing ever covers this one: the platform's hit
					// test finds a page where nothing paints over it.
					WebView(bare).Style(style.Width(100), style.Height(200))
				})
			}, 400, 200)
			if tt.WebViewAt(Point{350, 100}) != bare {
				t.Fatal("an uncovered page does not take the pointer")
			}
			if tt.WebViewAt(Point{150, 100}) != nil {
				t.Fatal("a covered page takes the pointer")
			}
			on.Set(false)
			tt.Frame()
			if tt.WebViewAt(Point{150, 100}) != page {
				t.Error("its cover is gone, and the page still does not take the pointer")
			}
			on.Set(true)
			tt.Frame()
			if tt.WebViewAt(Point{150, 100}) != nil {
				t.Error("covered again, the page takes the pointer")
			}
		})
	}
}
