package terminal

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/gofont/goregular"
)

// A family the system lacks falls back to the system's monospaced font,
// as Ghostty does, not its proportional one, whose widest letter sized the
// cells and left every other one alone in a wide cell.
func TestMissingFamilyFallsBackToMonospace(t *testing.T) {
	for in, want := range map[string]string{
		"":                           "monospace",
		"Not Installed Mono":         "Not Installed Mono, monospace",
		"A, B":                       "A, B, monospace",
		"Not Installed, monospace":   "Not Installed, monospace",
		"Not Installed, sans-serif":  "Not Installed, sans-serif",
		`"Not Installed", Monospace`: `"Not Installed", Monospace`,
	} {
		if got := (&Font{Family: in}).key(1).family; got != want {
			t.Errorf("family %q is %q, want %q", in, got, want)
		}
	}

	loadLib(t)
	cells := func(family string) (int, int) {
		term, err := New(Options{Conn: newPipe(), Font: Font{Family: family, Size: 14}, NoBlink: true})
		if err != nil {
			t.Fatal(err)
		}
		defer term.Close()
		term.Feed([]byte("Wim"))
		newTester(func() { show(term) }, 640, 240)
		return term.v.cellW, term.v.cellH
	}
	mw, mh := cells("monospace")
	if w, h := cells("MyGo Not Installed Mono"); w != mw || h != mh {
		t.Errorf("a family the system lacks has %dx%d cells, the monospaced font %dx%d", w, h, mw, mh)
	}
}

// A family that arrives while a terminal shows, as one the user installs,
// takes over from the fallback: the grid is measured in it anew.
func TestFamilyInstalledLaterRemeasures(t *testing.T) {
	loadLib(t)
	const family = "MyGo Late Font"
	term, err := New(Options{Conn: newPipe(), Font: Font{Family: family, Size: 14}, NoBlink: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte("Wim"))
	tt := newTester(func() { show(term) }, 640, 240)
	before := term.v.cellW
	// Go Regular is proportional: its widest letter makes cells wider than
	// the monospaced font's.
	if err := ui.RegisterFont(goregular.TTF, family); err != nil {
		t.Fatal(err)
	}
	tt.FontsChanged()
	tt.Frame()
	if after := term.v.cellW; after <= before {
		t.Errorf("cells stayed %d pixels wide once the family arrived (%d before)", after, before)
	}
}
