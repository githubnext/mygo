package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Find is a search of a view's text, as an app's find bar runs it: the
// view highlights each match of Query in the text it shows (paragraphs,
// headings, table cells and code blocks), the Selected one apart, and
// scrolls that one into view when Reveal changes. Matches counts them
// without a view, off the main thread, as a find bar's "3 of 12" needs
// of text not built yet.
type Find struct {
	// Query is the text to find, ignoring case (TextMatches); "" finds
	// nothing.
	Query string
	// Selected is the match shown as selected (Theme.FoundSelected),
	// counted from 0 in the order the view shows its text; -1 for none.
	Selected int
	// Reveal scrolls the selected match into view whenever it changes,
	// but to 0, which never scrolls: an app gives it while it wants the
	// view to go to the match, as views are built anew in a list.
	Reveal uint64
}

// TextMatches returns the matches of query in text, as rune offsets
// [start, end), left to right and not overlapping. Case is ignored, rune
// by rune (unicode.ToLower), so a match is as long as the query.
func TextMatches(text, query string) [][2]int {
	if query == "" || text == "" {
		return nil
	}
	q := []rune(strings.ToLower(query))
	if len(q) == 0 {
		return nil
	}
	t := make([]rune, 0, len(text))
	for _, r := range text {
		t = append(t, unicode.ToLower(r))
	}
	var out [][2]int
	for i := 0; i+len(q) <= len(t); {
		if t[i] == q[0] && runesEqual(t[i:i+len(q)], q) {
			out = append(out, [2]int{i, i + len(q)})
			i += len(q)
			continue
		}
		i++
	}
	return out
}

func runesEqual(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Matches counts the matches of query in the text src shows, as a view
// with Options.Find highlights them, its syntax read as ext says
// (parser.Default when zero). It needs no window: call it off the main
// thread for a long text.
func Matches(src string, ext parser.Extensions, query string) int {
	if query == "" || src == "" {
		return 0
	}
	if ext == 0 {
		ext = parser.Default
	}
	d := parser.New(ext)
	d.Set(src)
	th := DefaultTheme(ui.LightTheme())
	sb := spanBuilder{d: d, th: th}
	var p para
	var b strings.Builder
	n := 0
	for i := 1; i < d.Len(); i++ {
		blk := d.Block(i)
		switch blk.Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			if blk.Kind == parser.Paragraph && (d.LineCount(i) == 0 || imagesOnly(d.Inlines(i))) {
				continue
			}
			sb.block = i
			sb.build(&p, spanStyle{})
			b.Reset()
			for _, pc := range p.pieces {
				for _, sp := range pc.spans {
					b.WriteString(sp.Text)
				}
			}
			n += len(TextMatches(b.String(), query))
		case parser.CodeBlock:
			for k := range d.LineCount(i) {
				line, _ := d.Line(i, k)
				n += len(TextMatches(strings.TrimRight(line, "\n"), query))
			}
		}
	}
	return n
}

// findSpans returns spans, whose first rune is at rune offset at of
// their paragraph, with the matches ms of the paragraph highlighted: the
// k-th of them in color(k). It returns spans themselves when none falls
// in them.
func findSpans(spans []ui.Span, at int, ms [][2]int, color func(k int) ui.Color) []ui.Span {
	end := at
	for _, sp := range spans {
		end += utf8.RuneCountInString(sp.Text)
	}
	hit := false
	for _, m := range ms {
		if m[0] < end && m[1] > at {
			hit = true
			break
		}
	}
	if !hit {
		return spans
	}
	out := make([]ui.Span, 0, len(spans)+2*len(ms))
	pos := at
	for _, sp := range spans {
		n := utf8.RuneCountInString(sp.Text)
		s0, s1 := pos, pos+n
		pos = s1
		cut := s0 // runes of sp before cut are out already
		text := sp.Text
		for k, m := range ms {
			a, z := max(m[0], s0), min(m[1], s1)
			if a >= z {
				continue
			}
			if a > cut {
				piece := sp
				piece.Text = runeSlice(text, cut-s0, a-s0)
				out = append(out, piece)
			}
			piece := sp
			piece.Text = runeSlice(text, a-s0, z-s0)
			piece.Background = color(k)
			out = append(out, piece)
			cut = z
		}
		if cut < s1 {
			piece := sp
			piece.Text = runeSlice(text, cut-s0, n)
			out = append(out, piece)
		}
	}
	return out
}

// findIn highlights the matches of the view's search in paragraph p:
// its pieces with their spans highlighted, nil without a match. It counts
// them, and says whether to scroll the paragraph to the selected one
// (revealing).
func (st *viewState) findIn(p *para) (pieces []piece, reveal bool) {
	f := st.o.Find
	if f == nil || f.Query == "" {
		return nil, false
	}
	var b strings.Builder
	for _, pc := range p.pieces {
		for _, sp := range pc.spans {
			b.WriteString(sp.Text)
		}
	}
	ms := TextMatches(b.String(), f.Query)
	if len(ms) == 0 {
		return nil, false
	}
	first := st.found
	st.found += len(ms)
	color := st.foundColor(first)
	out := make([]piece, len(p.pieces))
	at := 0
	for k, pc := range p.pieces {
		out[k] = pc
		out[k].spans = findSpans(pc.spans, at, ms, color)
		for _, sp := range pc.spans {
			at += utf8.RuneCountInString(sp.Text)
		}
	}
	return out, st.revealing(first, len(ms))
}

// foundColor colors the k-th match of a paragraph whose first is the
// view's first-th.
func (st *viewState) foundColor(first int) func(k int) ui.Color {
	sel := st.o.Find.Selected
	return func(k int) ui.Color {
		if first+k == sel {
			return st.th.FoundSelected
		}
		return st.th.Found
	}
}

// revealing says whether to scroll a run of n matches from the view's
// first-th into view: the selected match is among them, and Reveal
// changed since the view last did.
func (st *viewState) revealing(first, n int) bool {
	f := st.o.Find
	if f.Reveal != 0 && f.Selected >= first && f.Selected < first+n && f.Reveal != st.revealed {
		st.revealed = f.Reveal
		return true
	}
	return false
}

// findCode highlights the matches of the view's search in a chunk of a
// code block's spans, as findIn does a paragraph's.
func (st *viewState) findCode(spans []ui.Span) ([]ui.Span, bool) {
	f := st.o.Find
	if f == nil || f.Query == "" {
		return spans, false
	}
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	ms := TextMatches(b.String(), f.Query)
	if len(ms) == 0 {
		return spans, false
	}
	first := st.found
	st.found += len(ms)
	return findSpans(spans, 0, ms, st.foundColor(first)), st.revealing(first, len(ms))
}
