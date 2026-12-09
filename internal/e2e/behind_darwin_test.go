//go:build darwin && !ios

package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// TestStaysBehindAnotherApp checks this fork's patch #2 (PATCHES.md),
// which the other GUI tests run without (comeForward): while another app
// is in front, nothing the app does by itself brings it forward. A window
// it shows is ordered in behind that app's frontmost window without
// activating the app, and a window it focuses is the one it makes key as
// the user brings it back, the app still behind.
//
// It runs in a process of its own, launched to stay behind
// (MYGO_BACKGROUND=1, as Hive's tests launch it), which asks for no
// activation as it launches: one that does gets it with its first window,
// as #2 means it to (darwin's mayFront), whatever this process showed
// before.
func TestStaysBehindAnotherApp(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "MYGO_E2E_STAYS_BEHIND=1", "MYGO_BACKGROUND=1")
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	if err := wait.For(t, "the app behind another app to finish", done); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if msg, ok := strings.CutPrefix(line, "fail: "); ok {
			t.Error(msg)
		} else if msg, ok := strings.CutPrefix(line, "skip: "); ok {
			t.Skip(msg)
		}
	}
	if !strings.Contains(out.String(), "done") {
		t.Errorf("the app behind did not finish: %s", out.String())
	}
}

// staysBehindApp is TestStaysBehindAnotherApp's process: it puts another
// app in front, shows and focuses a window, and prints what failed.
func staysBehindApp() {
	darwin.TestSetStaysBehind(true)
	mygo.App.WhenReady(func() {
		go func() {
			defer mygo.App.Quit()
			fail := func(format string, args ...any) { fmt.Printf("fail: "+format+"\n", args...) }
			frontmost := func() bool { active, _ := appActive(); return active }
			on := func(cond func() bool) bool { return wait.Poll(cond) }
			if exec.Command("open", "-a", "Finder").Run() != nil {
				fmt.Println("skip: no other app to bring in front")
				return
			}
			if !on(func() bool { return !frontmost() }) {
				fmt.Println("skip: Finder never came in front")
				return
			}
			w := mygo.NewWindow(mygo.WindowOptions{Title: "Behind", Width: 300, Height: 200, Content: ui.View(func() {})})
			defer w.Destroy()
			if !on(func() bool {
				var in bool
				mygo.RunOnMain(func() { in = darwin.TestOrderedIn(w.NativeHandle()) })
				return in
			}) {
				fail("the window was never ordered in")
				return
			}
			// Checks that nothing happens: an activation, which the window
			// server makes after the call asking for it, comes by then.
			time.Sleep(300 * time.Millisecond)
			if frontmost() {
				fail("showing a window brought the app in front of another app")
			}
			over := func(what string) {
				var over, ok bool
				mygo.RunOnMain(func() { over, ok = darwin.TestOverFrontApp(w.NativeHandle()) })
				if ok && over {
					fail("%s is ordered over the front app's window", what)
				}
			}
			over("the window")

			w.Focus()
			time.Sleep(300 * time.Millisecond)
			if frontmost() {
				fail("focusing a window brought the app in front of another app")
			}
			over("the focused window")
			var key bool
			mygo.RunOnMain(func() { key = darwin.TestKeyOnActivate(w.NativeHandle()) })
			if !key {
				fail("the focused window is not the one made key as the app comes back")
			}
			fmt.Println("done")
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println("fail:", err)
	}
}
