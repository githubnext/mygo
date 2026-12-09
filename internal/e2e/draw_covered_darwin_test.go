//go:build darwin && !ios

package e2e

import (
	"bytes"
	"image/png"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestDrawCoveredRunsAnimations: under MYGO_DRAW_COVERED=1, a window other
// windows cover goes on as one on screen does, its animations too: an
// element fading in as it appears gets there, and a capture of the window
// (as automation's screenshot of a test copy behind someone's windows)
// shows it. Without it, 1.0 draws no frames nobody sees, and the fade
// waits for the window to show.
func TestDrawCoveredRunsAnimations(t *testing.T) {
	defer darwin.TestSetDrawCovered(darwin.TestSetDrawCovered(true))
	shown := ui.NewSignal(false)
	var frames atomic.Int32
	w := newWindow(t, mygo.WindowOptions{Title: "Covered", X: 120, Y: 120, Width: 300, Height: 200, Content: ui.View(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 255, 255))).Draw(countFrames(&frames)).Children(func() {
			ui.Show(shown.Get, func() {
				ui.Box().Style(style.Width(100), style.Height(100), style.Background(style.RGB(255, 0, 0)),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond}}),
					style.Enter(style.Opacity(0)))
			})
		})
	})})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	b := w.Bounds()
	cover := mygo.NewWindow(mygo.WindowOptions{Title: "Cover", Frameless: true, AlwaysOnTop: true,
		X: b.X - 40, Y: b.Y - 40, Width: b.Width + 80, Height: b.Height + 80,
		Content: ui.View(func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(0, 0, 0))) })})
	defer cover.Destroy()
	cover.Show()
	eventually(t, "the window covered", func() (covered bool) {
		mygo.RunOnMain(func() { covered = !darwin.TestOnScreen(w.NativeHandle()) })
		return covered
	})

	mygo.RunOnMain(func() { shown.Set(true) })
	red := func() bool {
		data, err := w.CapturePage()
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		r, g, _, _ := img.At(img.Bounds().Min.X+img.Bounds().Dx()/12, img.Bounds().Min.Y+img.Bounds().Dy()/8).RGBA()
		return r>>8 == 255 && g>>8 == 0
	}
	eventually(t, "the box faded in while the window is covered", red)
	if f := frames.Load(); f < 3 {
		t.Errorf("%d frames drawn: the fade drew no frames of its own", f)
	}
}
