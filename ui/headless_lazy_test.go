package ui

import "testing"

// A Tester draws a frame's pixels only when they're read, and then draws
// the newest frame: frames no test looks at cost no rasterizing.
func TestTesterDrawsOnlyFramesItsPixelsAreReadOf(t *testing.T) {
	red := true
	tt := NewTester(func(c *Context) {
		col := RGB(0, 0, 255)
		if red {
			col = RGB(255, 0, 0)
		}
		Box(c).Size(40, 40).Background(col)
	}, 40, 40)
	if tt.h.drawn {
		t.Fatal("the first frame was rasterized before its pixels were read")
	}
	if r, _, b, _ := tt.Image().At(10, 10).RGBA(); r>>8 != 255 || b != 0 {
		t.Fatalf("first frame: %v", tt.Image().At(10, 10))
	}
	red = false
	tt.h.invalidated.Store(true)
	tt.Frame()
	if tt.h.drawn {
		t.Fatal("a frame was rasterized before its pixels were read")
	}
	if r, _, b, _ := tt.Image().At(10, 10).RGBA(); r != 0 || b>>8 != 255 {
		t.Fatalf("the image isn't the newest frame: %v", tt.Image().At(10, 10))
	}
}
