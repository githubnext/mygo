package ui

import (
	"fmt"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// masonryCols is how many columns of at least 100 DIPs, 10 apart, fit w.
func masonryCols(w float32) int { return min(3, max(1, int((w+10)/110))) }

// A masonry's columns are made for the width the layout gives its box,
// on the first frame and in the frame of each resize, and the box is as
// high as its tallest column: what follows it sits under it.
func TestOnWidthMakesColumnsForTheWidthInTheSameFrame(t *testing.T) {
	heights := []float32{40, 70, 30, 50, 20, 60}
	w := NewSignal[float32](0)
	told := 0
	tt := NewTester(func() {
		Column().Style(sty.Width(sty.Fill), sty.Padding(8)).Children(func() {
			Box().Label("room").Style(sty.Padding(5)).OnWidth(func(v float32) { told++; w.Set(v) }).Children(func() {
				DynamicOn(func() int { return masonryCols(w.Get()) }, func(n int) {
					Row().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
						for c := range n {
							Column().Label(fmt.Sprint("col", c)).Style(sty.Grow(1), sty.Basis(0), sty.MinWidth(0)).Children(func() {
								for i := c; i < len(heights); i += n {
									Box().Style(sty.Height(heights[i]))
								}
							})
						}
					})
				})
			})
			Box().Label("below").Style(sty.Height(10))
		})
	}, 356, 400)
	// tallest returns the height of the tallest of n columns.
	tallest := func(n int) float32 {
		hs := make([]float32, n)
		for i, h := range heights {
			hs[i%n] += h
		}
		return max(hs[0], hs[min(1, n-1)], hs[min(2, n-1)])
	}
	check := func(when string, win float32) {
		t.Helper()
		inner := win - 16 - 10 // the column's padding, the room's
		n := masonryCols(inner)
		if got := w.Peek(); got != inner {
			t.Errorf("%s: OnWidth told %v, want the room's content box, %v", when, got, inner)
		}
		for c := range 3 {
			_, ok := tt.Find(fmt.Sprint("col", c))
			if ok != (c < n) {
				t.Errorf("%s: column %d shows %v, want %d columns", when, c, ok, n)
			}
		}
		colW := (inner - float32(n-1)*10) / float32(n)
		if r := box(t, tt, "col0"); r.W != colW || r.X != 8+5 {
			t.Errorf("%s: col0 is %v, want %v wide at 13", when, r, colW)
		}
		room := box(t, tt, "room")
		if want := tallest(n) + 10; room.H != want {
			t.Errorf("%s: the room is %v high, want its tallest column's %v", when, room.H, want)
		}
		if r := box(t, tt, "below"); r.Y != room.Y+room.H {
			t.Errorf("%s: below is at %v, want under the room at %v", when, r.Y, room.Y+room.H)
		}
	}
	check("first frame", 356) // 330 inside: 3 columns
	if told != 1 {
		t.Errorf("the first frame told the width %d times, want 1", told)
	}

	for _, win := range []float32{246, 136, 600} { // 2, 1, then 3 columns
		frames := tt.Stats().Frames
		told = 0
		tt.Resize(win, 400)
		check(fmt.Sprint("resized to ", win), win)
		if n := tt.Stats().Frames - frames; n != 1 {
			t.Errorf("resized to %v: took %d frames, want 1", win, n)
		}
		if told != 1 {
			t.Errorf("resized to %v: told the width %d times, want 1", win, told)
		}
	}

	// Only the height changes: nothing is told, nothing made.
	told = 0
	made := tt.Stats().Made
	tt.Resize(600, 300)
	tt.Frame()
	check("a frame after", 600)
	if told != 0 {
		t.Errorf("a height-only resize told the width %d times", told)
	}
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("a height-only resize made %d nodes", n)
	}
}

// What an element with OnWidth holds gives it no width, as CSS's
// inline-size containment: its width is the row's share, never its
// content's, so what fn changes cannot change what it hears. Its height
// is its content's.
func TestOnWidthTakesNoWidthFromItsContent(t *testing.T) {
	var heard []float32
	tt := NewTester(func() {
		Row().Style(sty.Width(sty.Fill), sty.Align(sty.Start)).Children(func() {
			Box().Label("side").Style(sty.Width(100), sty.Height(20))
			Box().Label("room").Style(sty.Grow(1), sty.MinWidth(0)).OnWidth(func(w float32) { heard = append(heard, w) }).Children(func() {
				Box().Style(sty.Width(1000), sty.Height(33))
			})
		})
	}, 400, 300)
	if r := box(t, tt, "room"); r.W != 300 || r.H != 33 {
		t.Errorf("room is %v, want 300 wide (the row's share) and 33 high (its content's)", r)
	}
	if len(heard) != 1 || heard[0] != 300 {
		t.Errorf("OnWidth heard %v, want [300]", heard)
	}

	// Without a width from around it, it is as narrow as its padding, as
	// a CSS inline-size container is: content does not widen it.
	tt = NewTester(func() {
		Row().Children(func() {
			Box().Label("bare").Style(sty.Padding(4)).OnWidth(func(float32) {}).Children(func() {
				Box().Style(sty.Width(80), sty.Height(10))
			})
		})
	}, 400, 300)
	if r := box(t, tt, "bare"); r.W != 8 || r.H != 18 {
		t.Errorf("bare is %v, want 8 wide (its padding) and 18 high", r)
	}
}

// OnSize places what it holds by the size the layout gives the element,
// two panes splitting it, right on the first frame and in the frame of a
// resize; what it holds gives it no height either.
func TestOnSizePlacesByItsSizeInTheSameFrame(t *testing.T) {
	size := NewSignal(Size{})
	told := 0
	tt := NewTester(func() {
		Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			Box().Label("head").Style(sty.Height(30))
			Box().Label("space").Style(sty.Grow(1), sty.MinHeight(0)).OnSize(func(s Size) { told++; size.Set(s) }).Children(func() {
				Box().Label("left").Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0),
					sty.Width(func() float32 { return size.Get().Width / 3 }), sty.Height(func() float32 { return size.Get().Height }))
				Box().Label("right").Style(sty.Position(sty.Absolute), sty.Top(0),
					sty.Left(func() float32 { return size.Get().Width / 3 }),
					sty.Width(func() float32 { return size.Get().Width * 2 / 3 }), sty.Height(func() float32 { return size.Get().Height / 2 }))
				Box().Style(sty.Height(5000)) // gives the space no height
			})
		})
	}, 300, 330)
	check := func(when string, w, h float32) {
		t.Helper()
		if s := size.Peek(); s != (Size{w, h}) {
			t.Errorf("%s: OnSize told %v, want %vx%v", when, s, w, h)
		}
		if r := box(t, tt, "left"); r != (Rect{0, 30, w / 3, h}) {
			t.Errorf("%s: left is %v", when, r)
		}
		if r := box(t, tt, "right"); r != (Rect{w / 3, 30, w * 2 / 3, h / 2}) {
			t.Errorf("%s: right is %v", when, r)
		}
	}
	check("first frame", 300, 300)
	if told != 1 {
		t.Errorf("the first frame told the size %d times, want 1", told)
	}
	for _, s := range []Size{{600, 330}, {600, 630}, {150, 90}} {
		frames, made := tt.Stats().Frames, tt.Stats().Made
		told = 0
		tt.Resize(s.Width, s.Height)
		check(fmt.Sprint("resized to ", s), s.Width, s.Height-30)
		if n := tt.Stats().Frames - frames; n != 1 {
			t.Errorf("resized to %v: took %d frames, want 1", s, n)
		}
		if told != 1 {
			t.Errorf("resized to %v: told %d times, want 1", s, told)
		}
		if n := tt.Stats().Made - made; n != 0 {
			t.Errorf("resized to %v: made %d nodes", s, n)
		}
	}
	told = 0
	tt.Frame()
	if told != 0 {
		t.Errorf("a frame with nothing to do told the size %d times", told)
	}
}

// A width-dependent part inside another, made only once the outer one
// knows its width, knows its own in that same first frame; one shown
// again after being hidden hears a width that changed while it was.
func TestOnWidthNestedAndHidden(t *testing.T) {
	outer, inner := NewSignal[float32](0), NewSignal[float32](0)
	hidden := NewSignal(false)
	tt := NewTester(func() {
		Column().Style(sty.Width(sty.Fill)).Children(func() {
			Box().Style(sty.Padding(10)).Hidden(hidden.Get).OnWidth(outer.Set).Children(func() {
				Show(func() bool { return outer.Get() > 0 }, func() {
					Box().Style(sty.Width(sty.Percent(50))).OnWidth(inner.Set).Children(func() {
						Box().Label("cell").Style(sty.Height(10), sty.Width(func() float32 { return inner.Get() / 2 }))
					})
				})
			})
		})
	}, 400, 300)
	if r := box(t, tt, "cell"); r.W != 95 || outer.Peek() != 380 || inner.Peek() != 190 {
		t.Errorf("first frame: cell %v, outer %v, inner %v; want 95 wide, 380 and 190", r, outer.Peek(), inner.Peek())
	}
	hidden.Set(true)
	tt.Frame()
	tt.Resize(200, 300)
	if outer.Peek() != 380 {
		t.Errorf("hidden, it heard %v", outer.Peek())
	}
	hidden.Set(false)
	tt.Frame()
	if r := box(t, tt, "cell"); r.W != 45 || outer.Peek() != 180 || inner.Peek() != 90 {
		t.Errorf("shown again: cell %v, outer %v, inner %v; want 45 wide, 180 and 90", r, outer.Peek(), inner.Peek())
	}
}

// A grid's tracks that only follow the width (one column or two) are a
// style binding of it: no element is made anew as they change.
func TestOnWidthStyleBindingMakesNothing(t *testing.T) {
	w := NewSignal[float32](0)
	tt := NewTester(func() {
		Box().Style(sty.Width(sty.Fill)).OnWidth(w.Set).Children(func() {
			Box().Style(sty.GapX(20), sty.Columns(func() sty.TrackList {
				if w.Get() >= 420 {
					return sty.Repeat(2, sty.Fr(1))
				}
				return sty.Repeat(1, sty.Fr(1))
			})).Children(func() {
				for i := range 4 {
					Box().Label(fmt.Sprint("item", i)).Style(sty.Height(10))
				}
			})
		})
	}, 500, 300)
	if r := box(t, tt, "item1"); r.X != 260 || r.W != 240 {
		t.Errorf("500 wide: item1 is %v, want the second column, 240 wide at 260", r)
	}
	made := tt.Stats().Made
	tt.Resize(300, 300)
	if r := box(t, tt, "item1"); r.X != 0 || r.Y != 10 || r.W != 300 {
		t.Errorf("300 wide: item1 is %v, want the second row of one column", r)
	}
	if n := tt.Stats().Made - made; n != 0 {
		t.Errorf("made %d nodes", n)
	}
}

// Columns that repeat to fit need no width at all: RepeatAutoFill with
// a least width makes as many as fit, as a grid of cards counts
// them.
func TestRepeatAutoFillCountsColumnsWithoutAWidth(t *testing.T) {
	for _, c := range []struct {
		w    float32
		cols int
	}{{300, 1}, {534, 1}, {535, 2}, {809, 2}, {810, 3}, {966, 3}} {
		tt := NewTester(func() {
			Box().Style(sty.Width(sty.Fill), sty.GapX(15), sty.Columns(sty.RepeatAutoFill(sty.Fr(1).Min(260)))).Children(func() {
				for i := range 4 {
					Box().Label(fmt.Sprint("card", i)).Style(sty.Height(10))
				}
			})
		}, c.w, 300)
		want := max(1, int((c.w+15)/(260+15)))
		if want != c.cols {
			t.Fatalf("the test's formula gives %d for %v", want, c.w)
		}
		r := box(t, tt, fmt.Sprint("card", c.cols-1))
		next := box(t, tt, fmt.Sprint("card", c.cols))
		if r.Y != 0 || next.Y == 0 || next.X != 0 {
			t.Errorf("%v wide: card%d at %v and card%d at %v, want %d columns", c.w, c.cols-1, r, c.cols, next, c.cols)
		}
	}
}

// OnWidth is for plain boxes: a widget's element panics, naming it; a
// Selectable box keeps its selection.
func TestOnWidthOfAWidgetPanics(t *testing.T) {
	var msg any
	NewTester(func() {
		b := Box().Selectable()
		b.OnWidth(func(float32) {})
		if b.c.e.x(b.node()).scoped() == nil {
			t.Error("a Selectable box lost its selection to OnWidth")
		}
		func() {
			defer func() { msg = recover() }()
			Toolbar(func() {}).OnWidth(func(float32) {})
		}()
	}, 200, 100)
	if s, _ := msg.(string); s != "ui: OnWidth of an element that is a widget (*ui.toolbar): give it to a Box around it" {
		t.Errorf("panicked with %v", msg)
	}
}

// Two panes sharing a row, the first a share of it with a least width,
// the second taking the rest with its own, need no width: the row works
// out min(max(w×46%, 320), max(320, w−340)), as a split view would by
// hand from the width it read.
func TestPanesShareARowWithoutAWidth(t *testing.T) {
	for _, w := range []float32{500, 650, 700, 1000, 1600} {
		tt := NewTester(func() {
			Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				Box().Label("chat").Style(sty.Width(sty.Percent(46)), sty.MinWidth(320))
				Box().Label("docs").Style(sty.Grow(1), sty.MinWidth(340))
			})
		}, w, 300)
		want := min(max(w*0.46, 320), max(320, w-340))
		if r := box(t, tt, "chat"); r.W != want {
			t.Errorf("%v wide: chat is %v wide, want %v", w, r.W, want)
		}
		if r := box(t, tt, "docs"); w-want >= 340 && r.W != w-want {
			t.Errorf("%v wide: docs is %v wide, want %v", w, r.W, w-want)
		}
	}
}

// The height of a measured row includes what OnWidth builds during
// arrangement. Check the next row too: on a narrower resize the content
// can fit while the list still leaves room for the old height.
func TestOnWidthInMeasuredListRow(t *testing.T) {
	for _, mode := range []string{"list", "follow"} {
		t.Run(mode, func(t *testing.T) {
			var list *ListElement[int, int]
			items := NewSignalFunc(ints(2), nil)
			tt := NewTester(func() {
				list = List(items, self, func(i int, _ ListRow) {
					if i == 1 {
						Box().Style(sty.Height(24))
						return
					}
					width := NewSignal[float32](0)
					Column().Style(sty.Padding(5, 15), sty.Align(sty.Center)).Children(func() {
						Column().Style(sty.Width(sty.Fill), sty.MaxWidth(640)).Children(func() {
							Box().Style(sty.Height(20))
							Column().Style(sty.Padding(3, 0)).OnWidth(width.Set).Children(func() {
								Dynamic(func() {
									if w := width.Get(); w > 0 {
										Column().Key("sheet").Style(sty.Padding(10), sty.Overflow(sty.Clip)).Children(func() {
											Box().Style(sty.Height(w/5), sty.NoShrink(true))
										})
									}
								})
							})
						})
					})
				}).Style(sty.Grow(1), sty.MinHeight(0))
				if mode == "follow" {
					list.FollowEnd()
				}
			}, 577, 480)
			defer tt.Close()

			check := func(when string, height, nextY float32) {
				t.Helper()
				sheet, ok := tt.FindKey("sheet")
				next, made := rowBox(list, 1)
				if !ok || !made || abs32(sheet.H-height) > 0.01 || abs32(next.Y-nextY) > 0.01 ||
					abs32(list.ContentHeight()-nextY-24) > 0.01 {
					t.Errorf("%s: sheet height %v, next Y %v, content %v, want %v, %v, %v",
						when, sheet.H, next.Y, list.ContentHeight(), height, nextY, nextY+24)
				}
			}
			check("mount", 129.4, 165.4)
			tt.Resize(340, 480)
			check("narrow", 82, 118)
			tt.Resize(720, 480)
			check("wide", 148, 184)
			items.Set(nil)
			tt.Frame()
			if _, ok := tt.FindKey("sheet"); ok {
				t.Fatal("sheet still mounted")
			}
			items.Set(ints(2))
			tt.Frame()
			check("remount", 148, 184)
			before := tt.Stats()
			tt.Frame()
			check("settled", 148, 184)
			if after := tt.Stats(); after.Measured != before.Measured || after.Arranged != before.Arranged || tt.FrameRequested() {
				t.Errorf("list did not settle: %+v", diff(after, before))
			}
		})
	}
}

// Measure before choosing the anchor, even when every row starts empty.
// Rows outside the viewport and overscan need never be made.
func TestOnWidthListAnchor(t *testing.T) {
	for _, mode := range []string{"measured", "fixed"} {
		t.Run(mode, func(t *testing.T) {
			var list *ListElement[int, int]
			made := 0
			tt := NewTester(func() {
				list = List(ints(32), self, func(i int, _ ListRow) {
					made++
					width := NewSignal[float32](0)
					Box().OnWidth(width.Set).Children(func() {
						Dynamic(func() {
							Box().Style(sty.Height(width.Get() / 5))
						})
					})
				}).Style(sty.Height(180)).FollowEnd()
				if mode == "fixed" {
					list.RowHeight(60)
				}
			}, 300, 180)
			defer tt.Close()
			if made != 3+virtualOverscan {
				t.Errorf("mounted %d rows, want three plus overscan", made)
			}
			if end, bottom, ok := lastRowEnd(list); !ok || end != bottom || !list.AtEnd() {
				t.Errorf("last row ends at %v, want %v at end", end, bottom)
			}
			tt.Resize(350, 180)
			if end, bottom, ok := lastRowEnd(list); !ok || end != bottom || !list.AtEnd() {
				t.Errorf("resized: last row ends at %v, want %v at end", end, bottom)
			}
			list.ScrollTo(10, sty.Start)
			tt.Frame()
			tt.Scroll(Point{50, 50}, 0, 7.5)
			tt.Resize(400, 180)
			h := float32(80)
			if mode == "fixed" {
				h = 60
			}
			if r, ok := rowBox(list, 10); !ok || r.Y != -7.5 || r.H != h || list.AtEnd() {
				t.Errorf("scrolled away: row 10 %v, want Y -7.5 and height %v", r, h)
			}
			list.ScrollTo(24, sty.End)
			tt.Frame()
			if r, ok := rowBox(list, 24); !ok || r.Y+r.H != 180 || r.H != h {
				t.Errorf("scroll to unmounted row: got %v, want height %v ending at 180", r, h)
			}
			list.ScrollToEnd()
			tt.Frame()
			if r, ok := rowBox(list, 31); !ok || r.Y+r.H != 180 || r.H != h || !list.AtEnd() {
				t.Errorf("remounted last row: got %v, want height %v ending at 180", r, h)
			}
		})
	}
}
