//go:build darwin && !ios

package e2e

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// The room native UI's TitleBar reports in a window with a hidden title
// bar is where AppKit has the traffic lights: from the window's left edge
// to the zoom button's right edge, and from its top edge to the buttons'
// bottom edge, rounded out to whole points. Anchored layers keep clear of
// that room (ui's clearOfControls), so a room short of the buttons puts
// tooltips and popovers under them.
func TestTitleBarRoomIsTheTrafficLights(t *testing.T) {
	for _, tc := range []struct {
		name string
		pos  *mygo.Point
	}{
		{"where AppKit puts them", nil},
		{"TrafficLightPosition", &mygo.Point{X: 17, Y: 13}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var bar ui.Reader[ui.TitleBar]
			view := func() {
				bar = ui.Current().TitleBar()
				ui.Box()
			}
			w := newWindow(t, mygo.WindowOptions{Title: "Lights", Width: 480, Height: 320,
				TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: tc.pos, Content: ui.View(view)})
			read := func() (got ui.TitleBar, left, top, right, bottom float64) {
				mygo.RunOnMain(func() {
					if bar != nil {
						got = bar.Peek()
					}
					left, top, right, bottom = darwin.TestTrafficLightsBox(w.NativeHandle())
				})
				return
			}
			var why string
			if !wait.Poll(func() bool {
				got, left, top, right, bottom := read()
				why = fmt.Sprintf("TitleBar %+v, the lights at %v,%v to %v,%v", got, left, top, right, bottom)
				if right <= left || bottom <= top || got.Height <= 0 {
					return false
				}
				if tc.pos != nil && (left != float64(tc.pos.X) || top != float64(tc.pos.Y)) {
					return false
				}
				return got.Left == float32(math.Ceil(right)) && got.Bottom == float32(math.Ceil(bottom)) &&
					got.Right == 0 && got.Height >= got.Bottom
			}) {
				t.Fatalf("TitleBar isn't the traffic lights' room (waited %v): %s", wait.Guard, why)
			}
			t.Log(why)
		})
	}
}
