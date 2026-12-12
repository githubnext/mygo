//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"image"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A hidden title defaults to auto-hide (#730). Opting out moves the whole
// content, including GTK's controls, below the menu exactly once.
func TestHiddenTitleMenuLinux(t *testing.T) {
	onX11(t)
	buttons := mygo.Theme.WindowButtons()
	if buttons.Empty() {
		t.Skip("the desktop layout has no window controls")
	}
	defer mygo.App.SetMenu(mygo.App.Menu())
	keys := make(chan string, 8)
	menu := func(name string) *mygo.Menu {
		return mygo.NewMenu([]*mygo.MenuItem{
			{Label: name, Submenu: []*mygo.MenuItem{
				{Label: "Action", Accelerator: "Ctrl+J", Click: func(*mygo.MenuItem, *mygo.Window) { keys <- name }},
			}},
			{Label: "Extra", ID: "extra", Submenu: []*mygo.MenuItem{{Label: "More"}}},
		})
	}
	mygo.App.SetMenu(menu("First"))
	var bar ui.Reader[ui.TitleBar]
	var size ui.Size
	hits := make(chan struct{}, 2)
	const strip = 50
	w := newWindow(t, mygo.WindowOptions{Width: 480, Height: 260,
		UseContentSize: true, MaxHeight: 1600,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: strip,
		Content: ui.View(func() {
			bar = ui.Current().TitleBar()
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).
				OnSize(func(s ui.Size) { size = s }).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(strip)).
					OnClick(func() { hits <- struct{}{} }).Children(func() { ui.Text("Title") })
				ui.Text("Content")
			})
		}),
	})
	layout := func(t *testing.T, shown, full bool) linux.MenuLayout {
		t.Helper()
		if got, _ := menuBarShown(w); got != shown {
			t.Fatalf("menu shown = %v, want %v (full screen %v)", got, shown, full)
		}
		var l linux.MenuLayout
		var room ui.TitleBar
		var outer, content mygo.Rectangle
		var view ui.Size
		if !wait.Poll(func() bool {
			mygo.RunOnMain(func() {
				l = linux.TestMenuLayout(w.NativeHandle())
				outer, content = w.Bounds(), w.ContentBounds()
				if bar != nil {
					room = bar.Peek()
				}
				view = size
			})
			return !l.Content.Empty() && l.Menu.Empty() != shown && l.Content.Size() == image.Pt(content.Width, content.Height) &&
				int(view.Width) == content.Width && int(view.Height) == content.Height && (room == ui.TitleBar{}) == full
		}) {
			t.Fatalf("GTK %+v, content %+v, view %+v, title %+v", l, content, view, room)
		}
		y := l.Menu.Dy()
		if shown && l.Menu != image.Rect(0, 0, outer.Width, y) ||
			l.Content != image.Rect(0, y, outer.Width, outer.Height) ||
			content != (mygo.Rectangle{X: outer.X, Y: outer.Y + y, Width: outer.Width, Height: outer.Height - y}) {
			t.Fatalf("GTK %+v, window %+v, content %+v, view %+v", l, outer, content, view)
		}
		if full {
			if len(l.Buttons) != 0 {
				t.Fatalf("full screen buttons %v", l.Buttons)
			}
		} else {
			if room.Height != strip || room.Bottom != strip || len(l.Buttons) == 0 {
				t.Fatalf("title %+v for %v", room, l.Buttons)
			}
			for name, r := range l.Buttons {
				if r.Empty() || !r.In(image.Rect(0, y, outer.Width, y+strip)) ||
					(r.Max.X > int(room.Left) && r.Min.X < outer.Width-int(room.Right)) {
					t.Fatalf("%s %v outside title %+v below menu %v", name, r, room, l.Menu)
				}
			}
		}
		mappedHints(t, w, "maximum height including the visible menu", func(h linux.X11Hints) bool {
			return h.MaxSize[1] == (1600+y)*h.Scale
		})
		t.Logf("GTK %+v, title %+v, view %+v", l, room, view)
		return l
	}
	shortcut := func(name string) {
		t.Helper()
		if !pressKeys("Control_L", "j") {
			t.Fatal("XTEST unavailable")
		}
		if got := wait.For(t, "Ctrl+J", keys); got != name {
			t.Fatalf("Ctrl+J ran %s, want %s", got, name)
		}
		t.Logf("Ctrl+J ran %s", name)
	}
	before := layout(t, false, false)
	if !click(w, 100, 110) {
		t.Fatal("XTEST click unavailable")
	}
	w.Focus()
	wait.Until(t, "window focused", w.IsFocused)
	shortcut("First")
	w.SetAutoHideMenuBar(false)
	l := layout(t, true, false)
	for _, name := range append(buttons.Start, buttons.End...) {
		if r := before.Buttons[name]; r.Empty() || l.Buttons[name] != r.Add(l.Content.Min) {
			t.Fatalf("%s did not move with the strip: %v to %v", name, r, l.Buttons[name])
		}
	}
	shortcut("First")
	// Even the first pixels of the strip are content, not a resize edge.
	if !click(w, 240, 2) {
		t.Fatal("strip click unavailable")
	}
	wait.For(t, "click in title strip", hits)
	if r, ok := l.Buttons["close"]; ok {
		closing := make(chan struct{}, 1)
		w.OnClose(func(e *mygo.CloseEvent) { e.PreventDefault(); closing <- struct{}{} })
		center := r.Min.Add(r.Max).Div(2).Sub(l.Content.Min)
		if !click(w, float64(center.X), float64(center.Y)) {
			t.Fatal("close click unavailable")
		}
		wait.For(t, "native close button", closing)
		t.Log("XTEST clicks reached the top of the strip and the native close button")
	}
	mygo.App.SetMenu(menu("Second"))
	layout(t, true, false)
	shortcut("Second")
	own := menu("Window")
	w.SetMenu(own)
	mygo.App.SetMenu(menu("Third"))
	layout(t, true, false)
	shortcut("Window")
	own.ItemByID("extra").SetVisible(false)
	if l := layout(t, true, false); l.Items != 1 {
		t.Fatalf("after hiding Extra: %+v", l)
	}
	own.ItemByID("extra").SetVisible(true)
	if l := layout(t, true, false); l.Items != 2 {
		t.Fatalf("after showing Extra: %+v", l)
	}
	shortcut("Window")
	w.SetMenu(nil)
	layout(t, true, false)
	shortcut("Third")
	w.SetAutoHideMenuBar(true)
	layout(t, false, false)
	for _, key := range []string{"Alt_L", "F10"} {
		if !pressKeys(key) {
			t.Fatalf("could not press %s", key)
		}
		wait.Until(t, key+" opens the menu", func() (open bool) {
			mygo.RunOnMain(func() { _, open = linux.TestMenuBarState(w.NativeHandle()) })
			return open
		})
		layout(t, true, false)
		if !pressKeys("Escape") {
			t.Fatal("could not press Escape")
		}
		wait.Until(t, "Escape hides the bar", func() bool { shown, _ := menuBarShown(w); return !shown })
		layout(t, false, false)
		t.Logf("%s opened the menu and Escape hid it", key)
	}
	w.SetAutoHideMenuBar(false)
	layout(t, true, false)
	t.Run("FullScreen", func(t *testing.T) {
		var wm bool
		mygo.RunOnMain(func() { wm = linux.TestXWindowManager() })
		if !wm {
			t.Skip("full screen requires an X window manager")
		}
		normal := w.Bounds()
		screen := mygo.Screen.DisplayMatching(normal).Bounds
		for _, hide := range []bool{false, true} {
			w.SetFullScreen(true)
			wait.Until(t, "entered full screen", func() bool { return w.IsFullScreen() && w.Bounds() == screen })
			layout(t, false, true)
			if hide {
				w.SetAutoHideMenuBar(true)
			}
			mygo.App.SetMenu(menu("Full"))
			layout(t, false, true)
			w.SetFullScreen(false)
			wait.Until(t, "left full screen", func() bool { return !w.IsFullScreen() && w.Bounds() == normal })
			layout(t, !hide, false)
		}
	})
}

func TestHiddenInsetLateMenuLinux(t *testing.T) {
	defer mygo.App.SetMenu(mygo.App.Menu())
	mygo.App.SetMenu(nil)
	w := newWindow(t, mygo.WindowOptions{Hidden: true, TitleBarStyle: mygo.TitleBarHiddenInset,
		Content: ui.View(func() { ui.Text("Late") })})
	w.SetAutoHideMenuBar(false)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "File", Submenu: []*mygo.MenuItem{{Label: "Open"}}}}))
	w.Show()
	if shown, _ := menuBarShown(w); !shown {
		t.Fatal("explicit false before installation lost")
	}
	wait.Until(t, "late menu above the content", func() (ok bool) {
		mygo.RunOnMain(func() {
			l := linux.TestMenuLayout(w.NativeHandle())
			ok = !l.Menu.Empty() && !l.Content.Empty() && l.Menu.Max.Y == l.Content.Min.Y
		})
		return ok
	})
}

// A role shortcut runs once when native content leaves it to the menu.
// Use Close for a synchronous, cancellable role even without a window
// manager. Quit would stop the whole test process.
func TestHiddenTitleRoleShortcutsLinux(t *testing.T) {
	onX11(t)
	defer mygo.App.SetMenu(mygo.App.Menu())
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{{ID: "close", Role: mygo.RoleClose}}},
		{Label: "View", Submenu: []*mygo.MenuItem{{Role: mygo.RoleToggleFullScreen}}},
	}))
	var presses, closes int
	w := newWindow(t, mygo.WindowOptions{Width: 480, Height: 260, TitleBarStyle: mygo.TitleBarHidden,
		Content: ui.View(func() {
			ui.Box().Style(fill).Focusable().OnKey(func(k ui.KeyEvent) bool {
				if k.Mods == ui.Ctrl && k.Key == ui.KeyW {
					presses++
					return presses == 1 // The content takes the first Ctrl+W.
				}
				return false
			}).Children(func() { ui.Text("Shortcuts") }).Focus()
		}),
	})
	w.SetAutoHideMenuBar(false)
	w.OnClose(func(e *mygo.CloseEvent) { e.PreventDefault(); closes++ })
	if !click(w, 100, 100) {
		t.Fatal("XTEST click unavailable")
	}
	item := mygo.App.Menu().ItemByID("close")
	for i, step := range []struct {
		enabled    bool
		wantCloses int
	}{{true, 0}, {false, 0}, {true, 1}} {
		item.SetEnabled(step.enabled)
		if !pressKeys("Control_L", "w") {
			t.Fatal("could not press Ctrl+W")
		}
		// pressKeys drains the input queue. Close runs synchronously.
		var keys, requests int
		mygo.RunOnMain(func() { keys, requests = presses, closes })
		if keys != i+1 || requests != step.wantCloses {
			t.Fatalf("Ctrl+W #%d (enabled=%v): %d presses, %d close requests, want %d", i+1, step.enabled, keys, requests, step.wantCloses)
		}
	}
	t.Run("F11", func(t *testing.T) {
		if !onMain(linux.TestXWindowManager) {
			t.Skip("full screen requires an X window manager")
		}
		normal := w.Bounds()
		screen := mygo.Screen.DisplayMatching(normal).Bounds
		for _, full := range []bool{true, false} {
			if !pressKeys("F11") {
				t.Fatal("could not press F11")
			}
			want := normal
			if full {
				want = screen
			}
			wait.Until(t, "F11 toggles full screen", func() bool {
				return w.IsFullScreen() == full && w.Bounds() == want &&
					slices.Contains(x11Hints(w).States, "_NET_WM_STATE_FULLSCREEN") == full
			})
		}
	})
}
