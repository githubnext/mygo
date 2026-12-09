package markdown

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestTableFitToView: a wide table narrows its widest columns so they wrap
// to fit the view width, leaves narrow columns alone, expands back when the
// view widens, falls back to horizontal scrolling past the 6em floor, and
// settles without extra layout passes.
func TestTableFitToView(t *testing.T) {
	const src = "| Key | Description | Notes |\n" +
		"|---|---|---|\n" +
		"| a | A fairly long description column that would otherwise force horizontal scrolling in a narrow pane | Another wide column with enough words to overflow the viewport |\n" +
		"| b | Second row with a long description to test column fitting | More explanatory notes here |\n"

	tt := ui.NewTester(func() { View(src, nil) }, 360, 400)
	tt.Frame() // Element.Size delivers the scroll width; fitted updates the columns.

	table, ok := accessNamed(tt, ui.RoleTable, "")
	if !ok {
		t.Fatal("no RoleTable node")
	}
	if table.Bounds.W > 360+0.5 {
		t.Fatalf("table width = %v, want <= 360 (must fit the view)", table.Bounds.W)
	}

	// Narrow column ("a") stays narrower than the wide columns, which wrapped
	// to fit inside 360 DIPs.
	keyCell, ok := tt.Find("a")
	if !ok {
		t.Fatal("missing cell 'a'")
	}
	descCell, ok := tt.Find("A fairly long description column that would otherwise force horizontal scrolling in a narrow pane")
	if !ok {
		t.Fatal("missing description cell")
	}
	notesCell, ok := tt.Find("Another wide column with enough words to overflow the viewport")
	if !ok {
		t.Fatal("missing notes cell")
	}
	if descCell.W <= keyCell.W {
		t.Errorf("narrow column %v should stay narrower than wide column %v", keyCell.W, descCell.W)
	}
	// Wrapped cells are taller than a single-line header row.
	hdrCell, ok := tt.Find("Key")
	if !ok {
		t.Fatal("missing header cell 'Key'")
	}
	if descCell.H <= hdrCell.H*1.5 {
		t.Errorf("wide cell did not wrap: desc H=%v, header H=%v", descCell.H, hdrCell.H)
	}

	// After fitting, wrapping changed the table's height, not its width:
	// no further frame is requested and a steady frame does no restyling or
	// text shaping.
	if tt.FrameRequested() {
		t.Error("table requested another frame after fitting")
	}
	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if after.Restyled != before.Restyled || after.Shaped != before.Shaped {
		t.Errorf("steady frame did work: restyled +%d, shaped +%d", after.Restyled-before.Restyled, after.Shaped-before.Shaped)
	}

	// Widening the view lets the columns expand back toward their natural width.
	narrowDescW := descCell.W
	narrowNotesW := notesCell.W
	tt.Resize(900, 400)
	tt.Frame()
	descWide, _ := tt.Find("A fairly long description column that would otherwise force horizontal scrolling in a narrow pane")
	notesWide, _ := tt.Find("Another wide column with enough words to overflow the viewport")
	if descWide.W <= narrowDescW+20 || notesWide.W <= narrowNotesW+20 {
		t.Errorf("widened view did not expand columns: desc %v->%v, notes %v->%v", narrowDescW, descWide.W, narrowNotesW, notesWide.W)
	}
}

// TestTableFitFloorAndScroll: when too many wide columns cannot fit even at
// the 6em floor, none shrinks below the floor and the table scrolls sideways.
func TestTableFitFloorAndScroll(t *testing.T) {
	const src = "| C1 | C2 | C3 | C4 | C5 | C6 |\n" +
		"|---|---|---|---|---|---|\n" +
		"| Alpha long text here | Beta long text here | Gamma long text here | Delta long text here | Epsilon long text here | Zeta long text here |\n"

	tt := ui.NewTester(func() { View(src, nil) }, 300, 400)
	tt.Frame()

	table, ok := accessNamed(tt, ui.RoleTable, "")
	if !ok {
		t.Fatal("no RoleTable node")
	}
	// 6 columns * 6em (~84 DIPs each) + 2px border > 300: table overflows and scrolls.
	if table.Bounds.W <= 300 {
		t.Fatalf("table width = %v, want > 300 (must respect floor and scroll)", table.Bounds.W)
	}
	// Each cell is at least ~6em (with default 14px font, 6em = 84 DIPs).
	c1, ok := tt.Find("Alpha long text here")
	if !ok {
		t.Fatal("missing C1 cell")
	}
	if c1.W < 70 {
		t.Errorf("column shrank below floor: width = %v", c1.W)
	}
}

// TestTableFitAlreadyFitsDoesNoExtraWork: a narrow table that already fits
// the view does not restyle or reshape its cells when Size arrives.
func TestTableFitAlreadyFitsDoesNoExtraWork(t *testing.T) {
	const src = "| a | b |\n|---|---|\n| 1 | 2 |\n"
	tt := ui.NewTester(func() { View(src, nil) }, 600, 300)
	before := tt.Stats()
	tt.Frame()
	after := tt.Stats()
	if after.Restyled != before.Restyled || after.Shaped != before.Shaped {
		t.Errorf("narrow table restyled +%d / shaped +%d when Size arrived", after.Restyled-before.Restyled, after.Shaped-before.Shaped)
	}
}
