package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

func leadY(t *testing.T, l *ListElement[int, int], key int) float32 {
	t.Helper()
	r := l.v.rows[key]
	if r == nil {
		first, last := l.Visible()
		t.Fatalf("key %d missing, visible [%d, %d)", key, first, last)
	}
	return r.element().Bounds().Y
}

func TestListLeadPrepend(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		ids := ints(6000)
		items := NewSignalFunc(append([]int{-1}, ids[5000:]...), nil)
		var l *ListElement[int, int]
		tt := NewTester(func() {
			l = List(items, self, laBoxRow(func(i int) float32 {
				if i < 0 {
					return 30
				}
				return laVaried(i)
			})).Style(laFlat, style.Gap(2)).RowStyle(laFlat).Lead(1)
			if fixed {
				l.RowHeight(30)
			}
		}, 300, 200)
		tt.Scroll(Point{50, 50}, 0, 11.25)
		y := leadY(t, l, 5000)
		items.Set(append([]int{-1}, ids...))
		tt.Frame()
		for range 2 {
			if got := leadY(t, l, 5000); got != y || y != 20.75 {
				t.Errorf("fixed %v: key 5000 went from %v to %v", fixed, y, got)
			}
			tt.Frame()
		}
	}
}

func TestListLeadHeading(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    int
		keep bool
		want float32
	}{
		{"default", 0, false, 0},
		{"disabled", -1, false, 0},
		{"only heading visible", 20, false, 0},
		{"keep offset", 2, true, 0},
		{"second heading", 2, false, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := NewSignalFunc(append([]int{-2, -1}, ints(30)...), nil)
			var l *ListElement[int, int]
			tt := NewTester(func() {
				l = List(items, self, textRow).RowHeight(20).Style(laFlat).RowStyle(laFlat).KeepOffset(tc.keep)
				if tc.n != 0 {
					l.Lead(tc.n)
				}
			}, 300, 120)
			l.ScrollTo(1, style.Start)
			tt.Frame()
			items.Set(append([]int{-2, -1, 100, 101, 102}, ints(30)...))
			tt.Frame()
			if tc.want == 0 {
				if got := leadY(t, l, -1); got != 0 {
					t.Errorf("heading y %v", got)
				}
			} else if got := leadY(t, l, 0); got != tc.want {
				t.Errorf("first item y %v, want %v", got, tc.want)
			}
		})
	}
}

func TestListLeadChanges(t *testing.T) {
	items := NewSignalFunc(append([]int{-1}, ints(40)...), nil)
	height := NewSignal[float32](36)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, func(i int, _ ListRow) {
			if i < 0 {
				Box().Style(style.Dynamic(func() style.Attr { return style.Height(height.Get()) }))
			} else {
				Box().Style(style.Height(20))
			}
		}).Style(laFlat).RowStyle(laFlat).Lead(1)
	}, 300, 160)
	// A new label or height alone must not scroll the heading out.
	height.Set(24)
	items.Set(append([]int{-2}, ints(41)...))
	tt.Frame()
	if got := leadY(t, l, 0); got != 24 {
		t.Fatalf("after resizing the heading: %v", got)
	}
	// The first item disappears in the update. Keep the second, even
	// though the heading collapses and the new items have different keys.
	height.Set(0)
	items.Set(append([]int{-2, 70, 71, 72, 73}, ints(41)[1:]...))
	tt.Frame()
	if got := leadY(t, l, 1); got != 44 {
		t.Fatalf("surviving key at %v, want 44", got)
	}
	for _, rows := range [][]int{{-2}, nil, {-2, 72}, append([]int{-2}, ints(30)...)} {
		items.Set(rows)
		tt.Frame()
		if l.v.anchor != 0 || l.v.off != 0 {
			t.Fatalf("after shrinking to %d rows: %d + %v", len(rows), l.v.anchor, l.v.off)
		}
	}
}

func TestListLeadLookup(t *testing.T) {
	ids := ints(105000)
	items := NewSignalFunc(append([]int{-1}, ids[5000:]...), nil)
	var l *ListElement[int, int]
	reads := 0
	tt := NewTester(func() {
		l = List(items, func(i int) int { reads++; return i }, textRow).RowHeight(20).Style(laFlat).RowStyle(laFlat).Lead(1)
	}, 300, 400)
	update := func(rows []int, limit int) {
		t.Helper()
		reads = 0
		items.Set(append([]int{-1}, rows...))
		tt.Frame()
		t.Logf("%d rows, %d key reads", len(rows), reads)
		if reads > limit {
			t.Fatalf("read %d keys, limit %d", reads, limit)
		}
	}
	update(ids[5000:], 150)
	update(ids, 150)
	if got := leadY(t, l, 5000); got != 20 {
		t.Fatalf("large page at %v", got)
	}
	l.ScrollTo(0, style.Start)
	tt.Frame()
	// Every visible item is gone. One search near the top suffices.
	update(ids[5000:], 1150)
	// Remove all but one visible key and append at the same time. The
	// count difference alone misses the survivor by one.
	mixed := append([]int{}, ids[:5000]...)
	mixed = append(mixed, ids[5018:]...)
	mixed = append(mixed, 105000)
	update(mixed, 3500)
	if got := leadY(t, l, 5018); got != 380 {
		t.Errorf("last surviving row at %v", got)
	}
	// A kept header can be mounted far from the visible range. Scroll
	// there without a layout, then update before the next frame.
	l.Keep(func() []int { return []int{0} })
	l.ScrollTo(80000, style.Start)
	tt.Frame()
	l.ScrollBy(-2_000_000)
	update(mixed, 150)
	if y := leadY(t, l, -1); y != 0 {
		t.Fatalf("kept header at %v", y)
	}
}

func TestListLeadFollow(t *testing.T) {
	ids := ints(60)
	items := NewSignalFunc([]int{-1, 58, 59}, nil)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, textRow).Style(laFlat, style.Height(120), style.Justify(style.End)).RowStyle(laFlat).RowHeight(20).Lead(1).FollowEnd()
	}, 300, 120)
	check := func() {
		t.Helper()
		tt.Frame()
		if y := leadY(t, l, 59); y != 100 || !l.AtEnd() {
			t.Fatalf("last row at %v, at end %v", y, l.AtEnd())
		}
	}
	check()
	items.Set(append([]int{-1}, ids[40:]...))
	check()
	l.ScrollTo(0, style.Start)
	tt.Frame()
	items.Set(append([]int{-1}, ids[20:]...))
	tt.Frame()
	if y := leadY(t, l, 40); y != 20 || l.AtEnd() {
		t.Fatalf("reading at %v, at end %v", y, l.AtEnd())
	}
	l.ScrollTo(0, style.Start)
	tt.Frame()
	// Follow requested before the new count is bound must win.
	l.FollowEnd()
	items.Set(append([]int{-1}, ids...))
	check()
}

func TestListLeadMotion(t *testing.T) {
	for _, mode := range []string{"notch", "precise", "fixed", "glide"} {
		t.Run(mode, func(t *testing.T) {
			ids := ints(100)
			items := NewSignalFunc(append([]int{-1}, ids[30:]...), nil)
			var l *ListElement[int, int]
			tt := NewTester(func() {
				l = List(items, self, laBoxRow(func(int) float32 { return 40 })).Style(laFlat).RowStyle(laFlat).Lead(1)
				if mode == "fixed" {
					l.RowHeight(40)
				}
			}, 300, 200)
			tt.SetReduceMotion(false)
			p := Point{50, 50}
			tt.MoveTo(p)
			switch mode {
			case "notch":
				wheelNotch(tt, p, 24)
				tt.Advance(wheelDuration / 4)
				if y := leadY(t, l, 30); y <= 16 || y >= 40 {
					t.Fatalf("no motion in progress at %v", y)
				}
			case "glide":
				l.ScrollTo(10, style.Start, Animation{Duration: time.Second, Ease: Linear})
				tt.Advance(20 * time.Millisecond)
			default:
				tt.Scroll(p, 0, 8.25)
			}
			items.Set(append([]int{-1}, ids...))
			Flush()
			switch mode {
			case "notch":
				tt.Advance(wheelDuration)
			case "glide":
				tt.Advance(time.Second)
				tt.Frame()
				if y := leadY(t, l, 39); y != 0 {
					t.Fatalf("target landed at %v", y)
				}
				return
			default:
				tt.Scroll(p, 0, 15.75)
			}
			if y := leadY(t, l, 30); abs32(y-16) > 0.01 {
				t.Errorf("after 24pt motion, y %v", y)
			}
		})
	}
}

// Rows in a short list can start below the top even with no scroll offset.
func TestListLeadShort(t *testing.T) {
	for _, justify := range []style.Alignment{style.Start, style.Center, style.End} {
		items := NewSignalFunc([]int{-1, 20, 21}, nil)
		var l *ListElement[int, int]
		tt := NewTester(func() {
			l = List(items, self, textRow).Style(laFlat, style.Height(120), style.Justify(justify)).RowStyle(laFlat).RowHeight(20).Lead(1)
		}, 300, 120)
		y := leadY(t, l, 20)
		// Add enough below as well to leave room to keep the old position.
		items.Set(append([]int{-1}, ints(30)...))
		tt.Frame()
		if got := leadY(t, l, 20); got != y {
			t.Errorf("justify %v: first item moved from %v to %v", justify, y, got)
		}
		items.Set(append([]int{-1}, ints(22)...))
		tt.Frame()
		if got := leadY(t, l, 20); got != 80 {
			t.Errorf("justify %v: should clamp at end, got %v", justify, got)
		}
	}
}
