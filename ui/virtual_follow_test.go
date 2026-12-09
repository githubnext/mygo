package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// A reply streaming into the last row of a list following its end, as a
// transcript: each delta shapes the row that grew once, for the width it
// is laid out at, and no text of the rows that stayed.
func TestFollowEndDeltaShapesOnce(t *testing.T) {
	const n = 500
	ids := make([]int, n)
	texts := make([]*Signal[string], n)
	for i := range n {
		ids[i] = i
		texts[i] = NewSignal(fmt.Sprintf("Message %d: words that wrap across the row, as a reply does", i))
	}
	keys := NewSignalFunc(ids, func(a, b []int) bool { return false })
	tt := NewTester(func() {
		List(keys, func(i int) int { return i }, func(i int, r ListRow) {
			Text(texts[i]).Style(style.Padding(4, 8))
		}).FollowEnd().EstimatedRowHeight(40).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 400, 300)
	last := texts[n-1]
	last.Set(last.Peek() + strings.Repeat(" word", 200))
	tt.Frame()
	before := tt.Stats()
	const deltas = 10
	for range deltas {
		last.Set(last.Peek() + " word")
		tt.Frame()
	}
	if d := tt.Stats().Shaped - before.Shaped; d > deltas {
		t.Errorf("%d deltas shaped text %d times, want at most %d", deltas, d, deltas)
	}
}
