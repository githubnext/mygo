//go:build !(darwin && !ios) && !mygo_noinspector

package automation

import "github.com/egoist/mygo"

// performClose closes w as its close button does. Main thread only.
func performClose(w *mygo.Window) { w.Close() }

// reopenApp has no Dock to reopen the app from on other platforms.
func reopenApp() error {
	return errorf(codeUnsupported, "this platform has no Dock icon to reopen the app from")
}
