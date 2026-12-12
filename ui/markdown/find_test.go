package markdown

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hit is a match a view highlights: its text, and whether it is the
// selected one.
type hit struct {
	text string
	sel  bool
}

// hits returns the matches view v highlights, in order, as the spans it
// shows have them: each highlighted run is read back from the spans its
// text's signal holds.
func hits(t *testing.T, v *ViewElement) []hit {
	t.Helper()
	var out []hit
	add := func(ls *litSpans, shown []ui.Span) {
		raw := []rune(spansText(ls.raw))
		if got := spansText(shown); got != string(raw) {
			t.Errorf("shows %q, its text is %q", got, string(raw))
		}
		// A highlighted run is cut out of the span it is in, its style
		// that span's over a background: as many runs differ from the
		// raw spans' as there are marks.
		lit := 0
		pos := 0
		for _, sp := range shown {
			n := len([]rune(sp.Text))
			if k := spanAt(ls.raw, pos); k >= 0 && sp.Style != ls.raw[k].Style {
				lit++
				for _, m := range ls.marks {
					if pos >= m[0] && pos < m[1] {
						bg := v.st.find.found
						if m[2] == 1 {
							bg = v.st.find.selected
						}
						if style.Resolve(sp.Style).Background() != style.Resolve(bg).Background() {
							t.Errorf("wrong match style for %q", sp.Text)
						}
					}
				}
			}
			pos += n
		}
		if lit != len(ls.marks) {
			t.Errorf("%q: %d highlighted runs, %d matches", string(raw), lit, len(ls.marks))
		}
		for _, m := range ls.marks {
			out = append(out, hit{string(raw[m[0]:m[1]]), m[2] == 1})
		}
	}
	for _, u := range v.st.find.units {
		if u.ch != nil {
			add(&u.ch.ls, u.ch.spans.Peek())
			continue
		}
		for _, row := range u.r.pieces.Peek() {
			if row.spans != nil {
				add(&row.ls, row.spans.Peek())
			}
		}
	}
	return out
}

// spanAt returns the index of the span holding rune pos of spans.
func spanAt(spans []ui.Span, pos int) int {
	at := 0
	for k, sp := range spans {
		n := len([]rune(sp.Text))
		if pos < at+n {
			return k
		}
		at += n
	}
	return -1
}

// finder is a find bar's state, as an app keeps it, and the reader of it
// a view follows.
type finder struct {
	query  *ui.Signal[string]
	sel    *ui.Signal[int]
	reveal *ui.Signal[uint64]
}

func newFinder(q string, sel int) *finder {
	return &finder{ui.NewSignal(q), ui.NewSignal(sel), ui.NewSignal(uint64(0))}
}

func (f *finder) find() Find {
	return Find{Query: f.query.Get(), Selected: f.sel.Get(), Reveal: f.reveal.Get()}
}

const findDoc = "# A Needle heading\n\n" +
	"Some needle in **bold NEEDLE** text, and a [needle link](https://go.dev).\n\n" +
	"- an item with a needle\n\n" +
	"| col | needle |\n|---|---|\n| a needle here | x |\n\n" +
	"```go\nvar needle = 1 // needle\n```\n\n" +
	"A note.[^n]\n\n" +
	"[^n]: The needle of the note.\n"

// TestFindAcrossBlocks highlights matches in a heading, a paragraph (its
// bold and a link), a list, a table's cells, code and a footnote, in the
// view's order, with the selected one apart, and counts them as Matches
// does.
func TestFindAcrossBlocks(t *testing.T) {
	f := newFinder("needle", 4)
	var v *ViewElement
	tt := ui.NewTester(func() { v = View(findDoc, &Options{Find: f.find}) }, 600, 900)
	tt.Frame()
	got := hits(t, v)
	want := []hit{
		{"Needle", false},                    // heading
		{"needle", false}, {"NEEDLE", false}, // paragraph, bold
		{"needle", false},                    // the link
		{"needle", true},                     // the list item
		{"needle", false}, {"needle", false}, // table: header, cell
		{"needle", false}, {"needle", false}, // code
		{"needle", false}, // the footnote, last
	}
	if !slices.Equal(got, want) {
		t.Errorf("highlights\n %v\nwant\n %v", got, want)
	}
	if n := v.Matches().Get(); n != len(want) {
		t.Errorf("Matches() = %d, want %d", n, len(want))
	}
	if n := Matches(findDoc, 0, "NEEDLE"); n != len(want) {
		t.Errorf("Matches = %d, want %d", n, len(want))
	}
	// The selected one moves: two runs change.
	f.sel.Set(9)
	tt.Frame()
	got = hits(t, v)
	for k, h := range got {
		if h.sel != (k == 9) {
			t.Errorf("after selecting 9, match %d selected=%v", k, h.sel)
		}
	}
	// None selected.
	f.sel.Set(-1)
	tt.Frame()
	for k, h := range hits(t, v) {
		if h.sel {
			t.Errorf("none selected, match %d is", k)
		}
	}
}

// TestFindMatchesAsTheView counts with Matches what views highlight, for
// texts of every kind of block.
func TestFindMatchesAsTheView(t *testing.T) {
	var long strings.Builder
	long.WriteString("```\n")
	for i := range 70 {
		fmt.Fprintf(&long, "line %d of the code, an x\n", i)
	}
	long.WriteString("```\n")
	for _, c := range []struct{ src, q string }{
		{findDoc, "needle"},
		{findDoc, "e"},
		{sample, "o"},
		{long.String(), "x"},
		{long.String(), "line 3"},
		{"> quoted x\n>\n> - a x\n\n1. x\n2. x x\n", "x"},
		{"| a | b |\n|---|---|\n| x | x | x |\n", "x"},
		{"A[^1] and[^2].\n\n[^1]: x one.\n\n[^1]: x again.\n\n[^2]: x.\n", "x"},
		{"A[^1].\n\n[^1]: n.\n", "1"},
	} {
		var v *ViewElement
		ui.NewTester(func() { v = View(c.src, &Options{Find: func() Find { return Find{Query: c.q, Selected: -1} }}) }, 600, 900).Frame()
		if got, want := Matches(c.src, 0, c.q), v.Matches().Get(); got != want {
			t.Errorf("Matches(%q, %q) = %d, the view highlights %d", c.src, c.q, got, want)
		}
	}
}

// TestFindQueryChange changes the query: the highlights follow, and only
// the texts whose matches changed are shaped again.
func TestFindQueryChange(t *testing.T) {
	var b strings.Builder
	for i := range 60 {
		switch i {
		case 10, 40:
			fmt.Fprintf(&b, "Paragraph %d has alpha in it, with **bold** words.\n\n", i)
		case 25:
			fmt.Fprintf(&b, "Paragraph %d has beta in it, and a [link](https://go.dev).\n\n", i)
		default:
			fmt.Fprintf(&b, "Paragraph %d is plain, with **bold** words and `code`.\n\n", i)
		}
	}
	src := b.String()
	f := newFinder("alpha", 0)
	var v *ViewElement
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			v = View(src, &Options{Find: f.find})
		})
	}, 600, 6000)
	tt.Frame()
	if got := hits(t, v); !slices.Equal(got, []hit{{"alpha", true}, {"alpha", false}}) {
		t.Fatalf("alpha: %v", got)
	}
	before := tt.Stats()
	f.query.Set("beta")
	tt.Frame()
	d := tt.Stats()
	if got := hits(t, v); !slices.Equal(got, []hit{{"beta", true}}) {
		t.Errorf("beta: %v", got)
	}
	// The two paragraphs with alpha, the one with beta: 57 others stay.
	if n := d.Shaped - before.Shaped; n > 3 {
		t.Errorf("a query change shaped %d texts, want at most 3", n)
	}
	t.Logf("alpha → beta: shaped %d, bindings %d, made %d", d.Shaped-before.Shaped, d.Bindings-before.Bindings, d.Made-before.Made)
	if n := d.Made - before.Made; n != 0 {
		t.Errorf("a query change made %d nodes", n)
	}
	// A query of more of the same: the paragraph's highlight changes.
	before = tt.Stats()
	f.query.Set("beta in")
	tt.Frame()
	d = tt.Stats()
	if got := hits(t, v); !slices.Equal(got, []hit{{"beta in", true}}) {
		t.Errorf("beta in: %v", got)
	}
	if n := d.Shaped - before.Shaped; n > 1 {
		t.Errorf("refining the query shaped %d texts, want at most 1", n)
	}
	// Moving the selected match between paragraphs shapes those two.
	f.query.Set("alpha")
	tt.Frame()
	before = tt.Stats()
	f.sel.Set(1)
	tt.Frame()
	d = tt.Stats()
	if got := hits(t, v); !slices.Equal(got, []hit{{"alpha", false}, {"alpha", true}}) {
		t.Errorf("alpha, the second selected: %v", got)
	}
	if n := d.Shaped - before.Shaped; n > 2 {
		t.Errorf("selecting another match shaped %d texts, want at most 2", n)
	}
	// Clearing it shapes the two again, as they were.
	before = tt.Stats()
	f.query.Set("")
	tt.Frame()
	d = tt.Stats()
	if got := hits(t, v); len(got) != 0 || v.Matches().Get() != 0 {
		t.Errorf("no query: %v, %d", got, v.Matches().Get())
	}
	if n := d.Shaped - before.Shaped; n > 2 {
		t.Errorf("clearing the query shaped %d texts, want at most 2", n)
	}
}

// TestFindNoMatches: a query found nowhere highlights nothing, counts 0,
// and sets no text's spans.
func TestFindNoMatches(t *testing.T) {
	f := newFinder("", 0)
	var v *ViewElement
	tt := ui.NewTester(func() { v = View(findDoc, &Options{Find: f.find}) }, 600, 900)
	tt.Frame()
	before := tt.Stats()
	f.query.Set("zebra")
	f.reveal.Set(1)
	tt.Frame()
	d := tt.Stats()
	if got := hits(t, v); len(got) != 0 {
		t.Errorf("zebra: %v", got)
	}
	if n := v.Matches().Get(); n != 0 {
		t.Errorf("Matches() = %d", n)
	}
	if n := Matches(findDoc, 0, "zebra"); n != 0 {
		t.Errorf("Matches = %d", n)
	}
	if n := d.Shaped - before.Shaped; n != 0 {
		t.Errorf("a query found nowhere shaped %d texts", n)
	}
	// Nor does a view without Find count any.
	var plain *ViewElement
	ui.NewTester(func() { plain = View(findDoc, nil) }, 600, 900).Frame()
	if n := plain.Matches().Get(); n != 0 {
		t.Errorf("a view without Find: %d", n)
	}
}

// TestFindStreaming streams a reply while a query is active: new text is
// searched as it comes, a match cut across tokens shows once whole, the
// count follows, and the paragraphs before the one growing are neither
// searched again nor shaped.
func TestFindStreaming(t *testing.T) {
	var b strings.Builder
	for i := range 30 {
		fmt.Fprintf(&b, "Paragraph %d, a needle here.\n\n", i)
	}
	b.WriteString("The last")
	text := ui.NewSignal(b.String())
	f := newFinder("needle", 0)
	var v *ViewElement
	o := &Options{Reveal: &Reveal{Unit: AtOnce}, Find: f.find}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			v = Stream(text, false, o)
		})
	}, 600, 4000)
	tt.Frame()
	if n := v.Matches().Get(); n != 30 {
		t.Fatalf("%d matches before streaming", n)
	}
	// What the paragraphs before searched: none of them again.
	firsts := map[*findUnit]string{}
	for _, u := range v.st.find.units[:30] {
		firsts[u.r.fu] = u.r.fu.text
	}
	// The same stream without a find, to compare the work with.
	plainText := ui.NewSignal(text.Peek())
	plain := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			Stream(plainText, false, &Options{Reveal: &Reveal{Unit: AtOnce}})
		})
	}, 600, 4000)
	plain.Frame()
	for i, tok := range []string{" one has a nee", "dle", " and", " another needle", ".\n\nA new needle", " paragraph", "\n\n```\nneedle()\n```\n"} {
		before, pb := tt.Stats(), plain.Stats()
		text.Update(func(s string) string { return s + tok })
		plainText.Update(func(s string) string { return s + tok })
		tt.Frame()
		plain.Frame()
		if got, want := v.Matches().Get(), Matches(text.Peek(), 0, f.query.Peek()); got != want {
			t.Fatalf("delta %d: count %d, want %d", i, got, want)
		}
		if i == 0 {
			f.query.Set("one")
			tt.Frame()
			if v.Matches().Get() != 1 {
				t.Fatal("query change missed growing paragraph")
			}
			f.query.Set("needle")
		}
		n, pn := tt.Stats().Shaped-before.Shaped, plain.Stats().Shaped-pb.Shaped
		t.Logf("token %d: shaped %d, %d without a find", i, n, pn)
		if i > 1 && n > pn {
			t.Errorf("token %d shaped %d texts, %d without a find", i, n, pn)
		}
	}
	want := 30 + 2 + 1 + 1
	if n := v.Matches().Get(); n != want {
		t.Errorf("%d matches after streaming, want %d", n, want)
	}
	if n := Matches(text.Peek(), 0, "needle"); n != want {
		t.Errorf("Matches = %d, want %d", n, want)
	}
	got := hits(t, v)
	if len(got) != want || !got[0].sel || got[30].text != "needle" || got[31].text != "needle" {
		t.Errorf("highlights after streaming: %v", got)
	}
	for _, u := range v.st.find.units[:30] {
		if u.r.fu.stale || firsts[u.r.fu] != u.r.fu.text {
			t.Errorf("a paragraph before was searched again")
		}
	}
	// Selecting the last, in the code streamed in, and revealing it.
	f.sel.Set(want - 1)
	f.reveal.Set(1)
	tt.Frame()
	if got := hits(t, v); !got[want-1].sel {
		t.Errorf("the last match is not selected: %v", got[want-3:])
	}
}

// TestFindReveal scrolls the selected match into view as Reveal changes,
// and not as the query alone does.
func TestFindReveal(t *testing.T) {
	var b strings.Builder
	for i := range 80 {
		if i == 70 {
			b.WriteString("Far below, the target sits.\n\n")
			continue
		}
		fmt.Fprintf(&b, "Paragraph %d of filler.\n\n", i)
	}
	src := b.String()
	f := newFinder("target", 0)
	var v *ViewElement
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll)).Children(func() {
			v = View(src, &Options{Find: f.find})
		})
	}, 600, 300)
	tt.Frame()
	if r, ok := tt.Find("Far below, the target sits."); ok && r.Y < 300 {
		t.Fatalf("the target shows before Reveal: %v", r)
	}
	f.reveal.Set(1)
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("Far below, the target sits.")
	if !ok || r.Y < 0 || r.Y+r.H > 300 {
		t.Errorf("Reveal left the target at %v (shown %v)", r, ok)
	}
	// Resetting the token permits the same first step in a new search.
	f.reveal.Set(0)
	tt.Frame()
	if v.st.find.revealed != 0 {
		t.Fatal("zero did not reset the reveal sequence")
	}

}

func TestFindVirtualRowLifetime(t *testing.T) {
	items := make([]int, 100)
	for i := range items {
		items[i] = i
	}
	var list *ui.ListElement[int, int]
	var view *ViewElement
	f := newFinder("target", 0)
	reads := 0
	tt := ui.NewTester(func() {
		list = ui.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			if i != 80 {
				ui.Text("filler")
				return
			}
			ui.Column().Style(style.Height(120), style.Overflow(style.Scroll)).Children(func() {
				view = View(strings.Repeat("filler paragraph\n\n", 18)+"virtual target", &Options{Find: func() Find { reads++; return f.find() }})
			})
		}).RowHeight(120)
	}, 400, 200)
	f.reveal.Set(1)
	if view != nil {
		t.Fatal("target mounted outside viewport")
	}
	list.ScrollTo(80, style.Center)
	tt.Frame()
	tt.Frame()
	if r, ok := tt.Find("virtual target"); !ok || r.Y < 0 || r.Y+r.H > 200 || view.Matches().Get() != 1 {
		t.Fatalf("target missing at %v", r)
	}
	list.ScrollTo(0, style.Start)
	tt.Frame()
	before := reads
	f.query.Set("other")
	tt.Frame()
	if reads != before {
		t.Fatal("unmounted row still observes find")
	}
}

func TestFindDropsRemovedRows(t *testing.T) {
	text := ui.NewSignal("one\n\ntwo\n\nthree")
	var v *ViewElement
	tt := ui.NewTester(func() {
		v = Stream(text, false, &Options{Find: newFinder("one", 0).find, Reveal: &Reveal{Unit: AtOnce}})
	}, 300, 200)
	old := v.st.find.units
	text.Set("one")
	tt.Frame()
	for _, u := range old[len(v.st.find.units):] {
		if u != (findRef{}) {
			t.Fatal("find retains a removed row")
		}
	}
}

func TestFindAcrossMultibyteSpans(t *testing.T) {
	f := &finding{found: style.Background(style.RGB(200, 100, 20)), selected: style.Background(style.RGB(240, 40, 20))}
	st := viewState{find: f}
	u := findUnit{ms: TextMatches("é猫xé猫é猫!", "é猫"), sel: 1}
	marks := u.marksIn(1, 7)
	if !slices.Equal(marks, [][3]int{{0, 1, 0}, {2, 4, 1}, {4, 6, 0}}) {
		t.Fatalf("marks %v", marks)
	}
	got := st.lit([]ui.Span{{Text: "猫xé"}, {Text: "猫é猫!"}}, marks)
	want := []ui.Span{{Text: "猫", Style: f.found}, {Text: "x"}, {Text: "é", Style: f.selected}, {Text: "猫", Style: f.selected}, {Text: "é猫", Style: f.found}, {Text: "!"}}
	if !slices.EqualFunc(got, want, sameSpan) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func BenchmarkFindDenseHighlights(b *testing.B) {
	st := viewState{find: &finding{found: style.Background(style.RGB(200, 100, 20)), selected: style.Background(style.RGB(240, 40, 20))}}
	for _, n := range []int{1000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			text := strings.Repeat("a ", n)
			spans := []ui.Span{{Text: text}}
			u := findUnit{ms: TextMatches(text, "a")}
			marks := u.marksIn(0, len(text))
			b.ReportAllocs()
			for b.Loop() {
				st.lit(spans, marks)
			}
		})
	}
}
