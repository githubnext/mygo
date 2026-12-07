package terminal

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// repaintTester shows term in a Tester and counts the builds of its view.
func repaintTester(t *testing.T) (*Terminal, *ui.Tester, *int) {
	t.Helper()
	if err := Load(); err != nil {
		t.Skip(err)
	}
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	builds := new(int)
	tt := ui.NewTester(func(c *ui.Context) {
		*builds++
		View(c, term).Fill()
	}, 400, 200)
	tt.Advance(100 * time.Millisecond)
	return term, tt, builds
}

// noSettle keeps the build that follows output from coming during a test.
func noSettle(t *testing.T) {
	old := settleAfter
	settleAfter = time.Hour
	t.Cleanup(func() { settleAfter = old })
}

// Output streaming into a terminal paints its view again without building
// the window, and what it paints is what a frame built anew paints.
func TestOutputRepaintsWithoutBuilding(t *testing.T) {
	noSettle(t)
	term, tt, builds := repaintTester(t)
	before := tt.Image()
	start := *builds
	for i := range 40 {
		term.Feed(fmt.Appendf(nil, "\x1b[32mline %d\x1b[0m the quick brown fox\r\n", i))
		tt.Advance(16 * time.Millisecond)
	}
	if got := *builds - start; got != 0 {
		t.Fatalf("40 chunks of output built the window %d times, want 0", got)
	}
	painted := tt.Image()
	if bytes.Equal(before.Pix, painted.Pix) {
		t.Fatal("the output was not painted")
	}
	tt.Frame()
	if *builds == start {
		t.Fatal("Frame built nothing")
	}
	if built := tt.Image(); !bytes.Equal(painted.Pix, built.Pix) {
		t.Fatal("the repainted terminal differs from the one a built frame draws")
	}
}

// Once output stops, the window is built once, for what its build reads of
// the screen (the cursor's cell, the link under the pointer).
func TestOutputSettlesInOneBuild(t *testing.T) {
	old := settleAfter
	settleAfter = 20 * time.Millisecond
	t.Cleanup(func() { settleAfter = old })
	term, tt, builds := repaintTester(t)
	start := *builds
	for i := range 5 {
		term.Feed(fmt.Appendf(nil, "line %d\r\n", i))
	}
	tt.Advance(16 * time.Millisecond)
	if got := *builds - start; got != 0 {
		t.Fatalf("output built the window %d times before it settled, want 0", got)
	}
	deadline := time.Now().Add(5 * time.Second)
	for *builds == start && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		tt.Advance(16 * time.Millisecond)
	}
	if got := *builds - start; got != 1 {
		t.Fatalf("settled output built the window %d times, want 1", got)
	}
}

// Output that changes what the view's build reads, the pointer a program
// asks for or a cursor starting to blink, builds the window.
func TestOutputBuildsForWhatTheBuildReads(t *testing.T) {
	noSettle(t)
	t.Run("pointer", func(t *testing.T) {
		term, tt, builds := repaintTester(t)
		start := *builds
		term.Feed([]byte("\x1b]22;pointer\x1b\\"))
		tt.Advance(50 * time.Millisecond)
		if *builds == start {
			t.Fatal("a pointer shape the program asked for built nothing")
		}
	})
	t.Run("blink", func(t *testing.T) {
		term, tt, builds := repaintTester(t)
		tt.ClickAt(10, 10)            // the focus, in which the cursor blinks
		term.Feed([]byte("\x1b[2 q")) // a steady block
		// The blink due when it stopped builds the view, which sees it.
		tt.Advance(time.Second)
		start := *builds
		term.Feed([]byte("\x1b[1 q")) // a blinking one
		tt.Advance(50 * time.Millisecond)
		if *builds == start {
			t.Fatal("a cursor that started blinking built nothing")
		}
	})
	t.Run("search", func(t *testing.T) {
		term, tt, builds := repaintTester(t)
		term.Search("needle")
		tt.Advance(50 * time.Millisecond)
		start := *builds
		term.Feed([]byte("a needle\r\n"))
		tt.Advance(50 * time.Millisecond)
		if *builds == start {
			t.Fatal("output during a search built nothing")
		}
	})
}
