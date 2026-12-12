package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestTesterKeyLookupsAndClick(t *testing.T) {
	clicks := 0
	rowClicks := map[string]int{}
	showHidden := NewSignal(false)
	items := NewSignalFunc([]string{"alpha", "beta"}, nil)

	tt := NewTester(func() {
		Column().Children(func() {
			Column().Key("region-card").Children(func() {
				Button("Approve").Key("^101#0").OnClick(func() { clicks++ })
				Button("Unkeyed").OnClick(func() {})
			})
			Show(showHidden.Get, func() {
				Button("Secret").Key("secret").OnClick(func() { clicks += 100 })
			}, nil)
			For(items, func(s string) string { return s }, func(s string) {
				Row().Children(func() {
					Button("Row " + s).OnClick(func() { rowClicks[s]++ })
				})
			})
		})
	}, 400, 320)

	// AccessInfo.Key is populated on AccessAll and AccessByKey.
	info, ok := tt.AccessByKey("^101#0")
	if !ok || info.Name != "Approve" || info.Key != "^101#0" {
		t.Fatalf("AccessByKey(^101#0) = (%+v, %v)", info, ok)
	}
	if _, ok := tt.AccessByKey("secret"); ok {
		t.Fatal("hidden element should not be returned by AccessByKey")
	}
	if _, ok := tt.AccessByKey(nil); ok {
		t.Fatal("nil key should return false")
	}

	// FindKey locates both controls and layout containers.
	box, ok := tt.FindKey("region-card")
	if !ok || box.W <= 0 || box.H <= 0 {
		t.Fatalf("FindKey(region-card) = (%v, %v)", box, ok)
	}
	if _, ok := tt.FindKey("missing"); ok {
		t.Fatal("missing key should return false")
	}

	// AccessInKey scopes to the container and does NOT leak the container's
	// own key onto unkeyed children.
	in := tt.AccessInKey("region-card")
	if len(in) != 2 {
		t.Fatalf("AccessInKey(region-card) returned %d nodes, want 2: %+v", len(in), in)
	}
	if in[0].Name != "Approve" || in[0].Key != "^101#0" {
		t.Errorf("first child = (%q, key=%v), want (Approve, ^101#0)", in[0].Name, in[0].Key)
	}
	if in[1].Name != "Unkeyed" || in[1].Key != nil {
		t.Errorf("second child = (%q, key=%v), want (Unkeyed, nil)", in[1].Name, in[1].Key)
	}

	// ClickKey clicks a keyed button and a keyed For row's button.
	if err := tt.ClickKey("^101#0"); err != nil {
		t.Fatalf("ClickKey(^101#0): %v", err)
	}
	if clicks != 1 {
		t.Errorf("clicks = %d, want 1", clicks)
	}
	if err := tt.ClickKey("beta"); err != nil {
		t.Fatalf("ClickKey(beta): %v", err)
	}
	if rowClicks["beta"] != 1 || rowClicks["alpha"] != 0 {
		t.Errorf("rowClicks = %v, want beta=1 alpha=0", rowClicks)
	}
	if err := tt.ClickKey("nope"); err == nil {
		t.Error("ClickKey(nope) should fail")
	}
}

func TestTesterClickKeyBlockedByModalLayer(t *testing.T) {
	open := NewSignal(true)
	bgClicks, fgClicks := 0, 0
	tt := NewTester(func() {
		Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
			Button("Behind").Key("behind").OnClick(func() { bgClicks++ })
		})
		Dialog(open, func(panel Element) {
			panel.Children(func() {
				Button("Front").Key("front").OnClick(func() { fgClicks++ })
			})
		})
	}, 400, 300)

	if err := tt.ClickKey("behind"); err == nil {
		t.Error("ClickKey(behind) should fail while covered by Dialog")
	}
	if bgClicks != 0 {
		t.Errorf("bgClicks = %d, want 0", bgClicks)
	}
	if err := tt.ClickKey("front"); err != nil {
		t.Fatalf("ClickKey(front): %v", err)
	}
	if fgClicks != 1 {
		t.Errorf("fgClicks = %d, want 1", fgClicks)
	}
}
