package editor

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// An editor and a diff scrolled down by a touchpad whose fingers drift sideways stay at their left edge: the gesture
// locks to the axis it starts on (ui's scrollLock), handlers that scroll themselves included.
func TestVerticalGestureWithDriftKeepsCodeAtItsLeft(t *testing.T) {
	long := strings.Repeat(strings.Repeat("x", 400)+"\n", 400)
	st := &State{Buffer: NewBuffer(long)}
	d := &DiffState{Old: NewBuffer(long), New: NewBuffer(strings.Replace(long, "x", "y", 50)), Layout: DiffSplit}
	for _, tc := range []struct {
		name string
		view func(c *ui.Context)
		x    func() float32
	}{
		{"editor", func(c *ui.Context) { View(c, st).Fill() }, func() float32 { return st.ed.scrollX }},
		{"diff", func(c *ui.Context) { DiffView(c, d).Fill() }, func() float32 { return d.eds[0].scrollX + d.eds[1].scrollX }},
	} {
		tt := ui.NewTester(tc.view, 800, 600)
		tt.Frame()
		moves := make([]ui.Point, 30)
		for i := range moves {
			moves[i] = ui.Point{X: 1.5, Y: 12}
		}
		tt.ScrollGesture(400, 300, moves...)
		if x := tc.x(); x != 0 {
			t.Errorf("%s: a vertical gesture drifting sideways scrolled it %v sideways", tc.name, x)
		}
	}
}
