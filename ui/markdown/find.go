package markdown

import (
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// Find is a search of a view's text, as an app's find bar runs it: the
// view highlights each match of Query in the text it shows (paragraphs,
// headings, table cells, footnotes and code blocks), the Selected one
// apart, and scrolls that one into view when Reveal changes. A view
// follows it through Options.Find; Matches counts its matches without a
// view, off the main thread, as a find bar's "3 of 12" needs of text not
// shown yet, and ViewElement.Matches those a view highlights.
type Find struct {
	// Query is the text to find, ignoring case (TextMatches); "" finds
	// nothing.
	Query string
	// Selected is the match shown as selected (Theme.FoundSelected),
	// counted from 0 in the order the view shows its text, its footnotes
	// last; -1 for none.
	Selected int
	// Reveal scrolls the selected match into view whenever it changes,
	// but to 0, which never scrolls: an app counts it up as its find bar
	// goes to a match. A selected match the view does not show yet, as of
	// a reply streaming in, is scrolled to as it shows.
	Reveal uint64
}

// TextMatches returns the matches of query in text, as rune offsets
// [start, end), left to right and not overlapping. Case is ignored, rune
// by rune (unicode.ToLower), so a match is as long as the query.
func TextMatches(text, query string) [][2]int {
	return textMatches(text, query, nil)
}

// textMatches is TextMatches appending to out.
func textMatches(text, query string, out [][2]int) [][2]int {
	if query == "" || text == "" {
		return out
	}
	var qb [32]rune
	q := qb[:0]
	for _, r := range query {
		q = append(q, unicode.ToLower(r))
	}
	// Runes of text, lowered, as they are read: no copy of the text.
	var tb [64]rune
	t := tb[:0]
	for _, r := range text {
		t = append(t, unicode.ToLower(r))
	}
	for i := 0; i+len(q) <= len(t); {
		if t[i] == q[0] && slices.Equal(t[i:i+len(q)], q) {
			out = append(out, [2]int{i, i + len(q)})
			i += len(q)
			continue
		}
		i++
	}
	return out
}

// Matches counts the matches of query in the text src shows, as a view
// with Options.Find highlights them, its syntax read as ext says (Default
// when zero), without the hooks of Options (InlineMath, Resolve, Block,
// …) that change what text shows. It needs no window: call it off the
// main thread for a long text.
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
	st := &viewState{doc: d}
	st.numberNotes()
	sb := spanBuilder{d: d, th: th, base: th.FontSize, notes: st.noteNumber}
	var p para
	var ms [][2]int
	var lines []string
	n := 0
	for i := 1; i < d.Len(); i++ {
		b := d.Block(i)
		switch b.Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			if b.Kind == parser.Paragraph && (d.LineCount(i) == 0 || imagesOnly(d.Inlines(i))) {
				continue
			}
			if b.Kind == parser.TableCell && !cellShown(d, i) {
				continue
			}
			if hiddenNote(d, i) {
				continue
			}
			sb.block = i
			sb.build(&p, spanStyle{})
			ms = textMatches(spansText(p.spans), query, ms[:0])
			n += len(ms)
		case parser.CodeBlock:
			if hiddenNote(d, i) {
				continue
			}
			// As the view lays the code out: chunks of lines.
			lines = lines[:0]
			for k := range d.LineCount(i) {
				line, _ := d.Line(i, k)
				lines = append(lines, line)
			}
			for first := 0; first < len(lines) || first == 0; first += chunkLines {
				ms = textMatches(chunkText(lines[first:min(first+chunkLines, len(lines))]), query, ms[:0])
				n += len(ms)
			}
		}
	}
	return n
}

// cellShown reports whether table cell i shows: a row shows as many
// cells as its table has columns.
func cellShown(d *parser.Document, i int) bool {
	row := d.Block(i).Parent
	table := d.Block(row).Parent
	k := 0
	for c := row + 1; c < i; c = d.Block(c).Next {
		k++
	}
	return k < len(d.Block(table).Align)
}

// hiddenNote reports whether block i is in the definition of a footnote
// defined before, which the view does not show.
func hiddenNote(d *parser.Document, i int) bool {
	for p := d.Block(i).Parent; p > 0; p = d.Block(p).Parent {
		if b := d.Block(p); b.Kind == parser.FootnoteDefinition {
			first, _ := d.Footnote(b.Label())
			return first != p
		}
	}
	return false
}

// chunkText is the text of a chunk of a code block's lines, as its spans
// show it (highlight).
func chunkText(lines []string) string {
	if len(lines) == 0 {
		return " "
	}
	s := strings.Join(lines, "\n")
	if s == "" {
		return " "
	}
	return s
}

// findUnit is what the view's search keeps of a text it highlights in:
// a paragraph's, a heading's, a cell's or a chunk of code's.
type findUnit struct {
	// text is the text searched, stale when it changed since, and q the
	// query it was searched for.
	text  string
	stale bool
	q     string
	// ms are the matches of q in text, first the index in the view of the
	// first of them, and sel the one selected among them, -1 for none.
	ms    [][2]int
	first int
	sel   int
}

// litSpans are spans a text shows, as they were given (raw) and the
// matches highlighted in them (marks: start, end and whether it is the
// selected one, in runes of the spans): they are set again only as either
// changes.
type litSpans struct {
	raw   []ui.Span
	marks [][3]int
}

// findRef is a unit of the view's search: a text's row, or a chunk of
// code of row r.
type findRef struct {
	r  *blockRow
	ch *codeChunk
}

// finding is what a view with Options.Find keeps of its search.
type finding struct {
	// get reads Options.Find as the view was made, and cur is what it
	// gave last.
	get func() Find
	cur Find
	// units are the texts the last update showed, in order, and n counts
	// their matches as a pass goes through them.
	units []findRef
	n     int
	// passing says an update's pass is going, which notes the units.
	passing bool
	// count is the matches the view highlights.
	count *ui.Signal[int]
	// sel is the unit holding the selected match after a pass, and
	// revealed the Reveal last scrolled to.
	sel      findRef
	revealed uint64
	// found and selected are the backgrounds of matches.
	found, selected style.Attr
}

// startFind makes the view follow find, Options.Find as it was made.
func (st *viewState) startFind(find func() Find) {
	f := &finding{get: find, count: ui.NewSignal(0)}
	f.found, f.selected = style.Background(st.th.Found), style.Background(st.th.FoundSelected)
	st.find = f
	// A query, the selected match or Reveal changing searches the texts
	// shown again, which set the spans of those whose highlights changed.
	ui.Watch(find, func(v, _ Find) {
		f.cur = v
		st.refind()
	})
}

// findStart starts a pass of the search over the texts an update shows.
func (st *viewState) findStart() {
	f := st.find
	f.cur = f.get()
	clear(f.units)
	f.units, f.n, f.sel, f.passing = f.units[:0], 0, findRef{}, true
}

// findEnd ends a pass: the count, and the selected match scrolled to.
func (st *viewState) findEnd() {
	f := st.find
	f.passing = false
	f.count.Set(f.n)
	if f.cur.Reveal == 0 {
		f.revealed = 0
		return
	}
	if f.cur.Reveal == f.revealed || f.sel == (findRef{}) {
		return
	}
	f.revealed = f.cur.Reveal
	var el ui.Element
	if f.sel.ch != nil {
		el = f.sel.ch.el
	}
	if !el.Valid() {
		el = f.sel.r.textEl
	}
	if !el.Valid() {
		el = f.sel.r.el
	}
	reveal := func(el ui.Element) { el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center}) }
	if el.Valid() {
		reveal(el)
		return
	}
	// Its row is made as the batch ends.
	r, ch := f.sel.r, f.sel.ch
	request := f.cur
	st.c.After(0, func() {
		if f.cur != request || f.sel != (findRef{r, ch}) {
			return
		}
		switch {
		case ch != nil && ch.el.Valid():
			reveal(ch.el)
		case r.textEl.Valid():
			reveal(r.textEl)
		case r.el.Valid():
			reveal(r.el)
		}
	})
}

// refind searches the texts the last update showed for the search as it
// is now, setting the spans of those whose highlights changed.
func (st *viewState) refind() {
	f := st.find
	units := f.units
	f.n, f.sel = 0, findRef{}
	for _, u := range units {
		if u.ch != nil {
			st.searchChunk(u.r, u.ch)
		} else if st.search(u.r.fu, u.r, nil) {
			st.relight(u.r)
		}
	}
	st.findEnd()
}

// search searches unit u, of text row r or of chunk ch of r, as the pass
// reaches it, and reports whether its highlights changed.
func (st *viewState) search(u *findUnit, r *blockRow, ch *codeChunk) bool {
	f := st.find
	if f.passing {
		f.units = append(f.units, findRef{r, ch})
	}
	q := f.cur.Query
	changed := false
	if u.stale || u.q != q {
		if u.stale {
			if ch != nil {
				u.text = spansText(ch.raw)
			} else {
				u.text = spansText(r.para.spans)
			}
			u.stale = false
		}
		had := len(u.ms) > 0
		u.q = q
		u.ms = textMatches(u.text, q, u.ms[:0])
		changed = had || len(u.ms) > 0
	}
	u.first = f.n
	f.n += len(u.ms)
	sel := f.cur.Selected - u.first
	if sel < 0 || sel >= len(u.ms) {
		sel = -1
	} else {
		f.sel = findRef{r, ch}
	}
	if sel != u.sel {
		u.sel, changed = sel, true
	}
	return changed
}

// marksIn returns the matches of u within runes [at, at+n), relative to
// at, and whether each is the selected one.
func (u *findUnit) marksIn(at, n int) [][3]int {
	var out [][3]int
	// Pieces of a paragraph ask separately. Skip the matches in
	// earlier pieces, keeping one that crosses the boundary.
	start := sort.Search(len(u.ms), func(i int) bool { return u.ms[i][1] > at })
	for k := start; k < len(u.ms) && u.ms[k][0] < at+n; k++ {
		m := u.ms[k]
		sel := 0
		if k == u.sel {
			sel = 1
		}
		out = append(out, [3]int{max(m[0], at) - at, min(m[1], at+n) - at, sel})
	}
	return out
}

// show sets sig to spans, which start at rune at of unit u's text,
// highlighted as u's matches say, where the spans or their highlights
// changed since ls was given them.
func (st *viewState) show(ls *litSpans, sig *ui.Signal[[]ui.Span], spans []ui.Span, at int, u *findUnit) {
	var marks [][3]int
	if u != nil && len(u.ms) > 0 {
		marks = u.marksIn(at, runesOf(spans))
	}
	if slices.EqualFunc(spans, ls.raw, sameSpan) && slices.Equal(marks, ls.marks) {
		return
	}
	ls.raw, ls.marks = spans, marks
	if len(marks) > 0 {
		spans = st.lit(spans, marks)
	}
	sig.Set(spans)
}

// runesOf counts the runes of spans.
func runesOf(spans []ui.Span) int {
	n := 0
	for _, sp := range spans {
		n += utf8.RuneCountInString(sp.Text)
	}
	return n
}

// lit returns spans with the matches marks (relative to the spans' first
// rune) highlighted.
func (st *viewState) lit(spans []ui.Span, marks [][3]int) []ui.Span {
	f := st.find
	out := make([]ui.Span, 0, len(spans)+2*len(marks))
	pos := 0
	for _, sp := range spans {
		n := utf8.RuneCountInString(sp.Text)
		s0, s1 := pos, pos+n
		pos = s1
		cut := s0 // runes of sp before cut are out already
		// Marks are sorted and disjoint. Consume each prefix once,
		// keeping a mark that continues into the next span.
		rest := sp.Text
		for len(marks) > 0 && marks[0][1] <= s0 {
			marks = marks[1:]
		}
		for _, m := range marks {
			if m[0] >= s1 {
				break
			}
			a, z := max(m[0], s0), min(m[1], s1)
			if a >= z {
				continue
			}
			if a > cut {
				piece := sp
				piece.Text = runeSlice(rest, 0, a-cut)
				rest = rest[len(piece.Text):]
				out = append(out, piece)
			}
			piece := sp
			piece.Text = runeSlice(rest, 0, z-a)
			rest = rest[len(piece.Text):]
			bg := f.found
			if m[2] == 1 {
				bg = f.selected
			}
			piece.Style = style.Of(sp.Style, bg)
			out = append(out, piece)
			cut = z
		}
		if cut < s1 {
			piece := sp
			piece.Text = rest
			out = append(out, piece)
		}
	}
	return out
}

// relight sets the spans of the pieces of text row r whose highlights
// changed.
func (st *viewState) relight(r *blockRow) {
	if r.pieces == nil {
		return
	}
	rows := r.pieces.Peek()
	p := &r.para
	from, at := 0, 0
	for k, pc := range p.pieces {
		spans := p.spans[from:pc.end]
		if pc.obj == 0 && k < len(rows) {
			st.show(&rows[k].ls, rows[k].spans, spans, at, r.fu)
		}
		at += runesOf(spans)
		from = pc.end
	}
}

// searchChunk searches chunk ch of code row r as the pass reaches it,
// and sets its spans where they or their highlights changed.
func (st *viewState) searchChunk(r *blockRow, ch *codeChunk) {
	if ch.fu == nil {
		ch.fu = &findUnit{stale: true, sel: -1}
	}
	st.search(ch.fu, r, ch)
	st.show(&ch.ls, ch.spans, ch.raw, 0, ch.fu)
}
