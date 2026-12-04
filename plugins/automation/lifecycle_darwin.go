//go:build darwin && !ios && !mygo_noinspector

package automation

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
)

// performClose closes w as its close button does (performClose:). Main thread only.
func performClose(w *mygo.Window) { darwin.TestPerformClose(w.NativeHandle()) }

// reopenApp reopens the app as a click on its Dock icon does. Main thread only.
func reopenApp() error {
	darwin.TestReopen()
	return nil
}
