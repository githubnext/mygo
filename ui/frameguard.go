package ui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/surface"
)

// Builds and frames share the reactive graph and the glyph atlases across
// windows. A nested native loop must not start another frame until the
// outermost update returns. Like the current context, this is UI-thread
// state.
var (
	updateDepth int
	afterUpdate []func()
)

func init() { surface.ContentUpdating = contentUpdating }

func contentUpdating() bool { return updateDepth != 0 }

func beginUpdate() { updateDepth++ }

func endUpdate() {
	updateDepth--
	if updateDepth != 0 || len(afterUpdate) == 0 {
		return
	}
	fns := afterUpdate
	afterUpdate = nil
	for _, fn := range fns {
		fn()
	}
}

func (e *engine) postponeFrame() bool {
	if !contentUpdating() {
		return false
	}
	if inspectorBuilt {
		e.reportReentrantFrame()
	}
	if !e.framePostponed {
		e.framePostponed = true
		afterUpdate = append(afterUpdate, func() {
			e.framePostponed = false
			// The nested tick already consumed the original request.
			e.asked = false
			e.wake()
		})
	}
	return true
}

func (e *engine) reportReentrantFrame() {
	var pcs [48]uintptr
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs[:])])
	at := "unknown caller"
	for f, more := frames.Next(); ; f, more = frames.Next() {
		const module = "github.com/egoist/mygo"
		if strings.HasSuffix(f.File, "_test.go") || (!strings.HasPrefix(f.Function, module+".") &&
			!strings.HasPrefix(f.Function, module+"/") && !strings.HasPrefix(f.Function, "runtime.")) {
			at = fmt.Sprintf("%s:%d", f.File, f.Line)
			break
		}
		if !more {
			break
		}
	}
	if len(e.reentrantFrames) < 10 && !slices.Contains(e.reentrantFrames, at) {
		e.reentrantFrames = append(e.reentrantFrames, at)
	}
}
