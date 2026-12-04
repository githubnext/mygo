package editor

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// newManyFit shows n diffs of two versions of a Go file of about lines lines, a change every 10 lines, each as high
// as its content, one under another in a scrolling list, as an app shows a review's files. built counts the
// separators each frame builds.
func newManyFit(n, lines int, built *int) *ui.Tester {
	var ds []*DiffState
	for range n {
		old := bigGo(lines)
		ls := strings.Split(old, "\n")
		for i := 3; i < len(ls); i += 10 {
			ls[i] += " // changed"
		}
		d := &DiffState{Old: NewBuffer(old), New: NewBuffer(strings.Join(ls, "\n")), Layout: DiffUnified, FitContent: true,
			RenderSeparator: func(c *ui.Context, sep ui.Element, s *DiffSeparator) {
				*built++
				DefaultSeparator(c, sep, s)
			}}
		d.Old.SetLanguage(LanguageNamed("go"))
		d.New.SetLanguage(LanguageNamed("go"))
		ds = append(ds, d)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			for i, d := range ds {
				DiffView(c.Key(i), d).FillWidth()
			}
		})
	}, 1200, 800)
	for range 4 {
		tt.Frame()
	}
	tt.Move(600, 400)
	return tt
}

// Viewers as high as their content, far out of the window's view in the list they're in, build none of their
// separators: a review of 300 files built every one of every file each frame.
func TestFitContentOutOfViewBuildsNoBlocks(t *testing.T) {
	built := 0
	tt := newManyFit(100, 300, &built)
	built = 0
	tt.Frame()
	tt.Scroll(600, 400, 0, 300)
	// A screen of a unified diff with a change every 10 lines shows a few dozen separators; the files near the view
	// build theirs too, the rest none (all would be 100 files × ~25).
	if built == 0 || built > 300 {
		t.Fatalf("a frame of a scroll built %d separators", built)
	}
	// Scrolled far down, what comes into view has its separators.
	for range 40 {
		tt.Scroll(600, 400, 0, 800)
	}
	built = 0
	tt.Frame()
	if built == 0 {
		t.Fatal("scrolled to them, the files there built no separators")
	}
}

// BenchmarkDiffFitManyFiles scrolls a list of 300 diffs of 300 lines, each as high as its content, a page at a time,
// as an app's review of a wide change does.
func BenchmarkDiffFitManyFiles(b *testing.B) {
	built := 0
	tt := newManyFit(300, 300, &built)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		dy := float32(800)
		if i/100%2 == 1 {
			dy = -800
		}
		tt.Scroll(600, 400, 0, dy)
	}
}

// longLine is one line of minified JSON of about n bytes.
func longLine(n int) string {
	var b strings.Builder
	b.WriteString("[")
	for i := 0; b.Len() < n; i++ {
		b.WriteString(`{"id":` + strconv.Itoa(i) + `,"name":"item ` + strconv.Itoa(i) + `","tags":["a","b"],"ok":true},`)
	}
	b.WriteString("{}]\n")
	return b.String()
}

func benchLongLineType(b *testing.B, wrap bool) {
	st := &State{Buffer: NewBuffer(longLine(2_000_000)), SoftWrap: wrap}
	st.Buffer.SetLanguage(LanguageNamed("json"))
	tt := ui.NewTester(func(c *ui.Context) { View(c, st).Fill().AutoFocus() }, 1200, 800)
	tt.Frame()
	tt.ClickAt(400, 10)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Type("x")
	}
}

// BenchmarkCodeEditorLongLineType types in a line of 2 MB, a minified file's.
func BenchmarkCodeEditorLongLineType(b *testing.B) { benchLongLineType(b, false) }

// BenchmarkCodeEditorLongLineTypeWrap types in it wrapped.
func BenchmarkCodeEditorLongLineTypeWrap(b *testing.B) { benchLongLineType(b, true) }

// A long line wrapped again after an edit (rewrap) breaks where wrapping it from its start does: edits at its start,
// middle and end, inserting and deleting, of words and spaces, a few bytes and many.
func TestRewrapLongLineMatchesWrap(t *testing.T) {
	st := &State{Buffer: NewBuffer(longLine(200_000)), SoftWrap: true}
	tt := ui.NewTester(func(c *ui.Context) { View(c, st).Fill() }, 900, 600)
	tt.Frame()
	v := &st.ed.view
	s := strings.TrimSuffix(longLine(200_000), "\n")
	rng := uint64(1)
	next := func(n int) int { rng = rng*6364136223846793005 + 1442695040888963407; return int(rng>>33) % n }
	for i := range 300 {
		at := next(len(s))
		switch i % 4 {
		case 0:
			s = s[:at] + "x" + s[at:]
		case 1:
			s = s[:at] + " some words, and more " + s[at:]
		case 2:
			s = s[:at] + s[min(len(s), at+1+next(50)):]
		case 3:
			s = s[:at] + strings.Repeat("y", 300) + s[at:]
		}
		got := slices.Clone(v.wrapBreaks(s, nil, false))
		want, _ := v.wrapFrom(s, nil, false, nil, nil)
		if !slices.Equal(got, want) {
			t.Fatalf("edit %d at %d: %d breaks, want %d", i, at, len(got), len(want))
		}
	}
}
