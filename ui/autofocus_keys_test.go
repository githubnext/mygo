package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// A key opens a field that focuses itself as it shows (AutoFocus), and
// the key typed next, before the next frame, goes to that field.
func TestKeysBeforeTheFrameReachAutoFocus(t *testing.T) {
	open := NewSignal(false)
	v := NewSignal("")
	tt := NewTester(func() {
		Column().OnKey(func(k KeyEvent) bool {
			if k.Key == KeyR {
				open.Set(true)
				return true
			}
			return false
		}).Focusable().Label("root").Children(func() {
			Show(open, func() { TextInput(v).Label("reply").AutoFocus() })
		})
	}, 300, 300)
	tt.Focus("root")
	tt.e.event(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.Key(KeyR)})
	tt.e.event(platform.SurfaceEvent{Kind: platform.TextInput, Text: "x"})
	tt.Frame()
	if v.Peek() != "x" {
		t.Errorf("the key typed before the frame went elsewhere: value %q", v.Peek())
	}
}
