//go:build darwin

package metal

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Drawables that lost their frame. A frame drawn in part (partIn) keeps
// what the drawable held of a frame some frames ago where nothing changed
// since. That holds only while the drawable's IOSurface keeps its pixels:
// Core Animation marks the drawables waiting in its pool volatile, and
// under memory pressure the kernel discards volatile surfaces, which come
// back empty. A part drawn over that shows what was around it in other
// frames, or nothing: words cut where the part ends, rows of another
// scroll position under the new ones, and what is behind the window
// through the gaps. So a drawable is drawn whole when:
//
//   - its IOSurface was discarded (IOSurfaceSetPurgeable, setting it
//     nonvolatile while it is drawn into, says it was empty), where Core
//     Animation did not take that state first;
//   - the system's memory came under pressure since the last frame, or
//     still is (a dispatch source of DISPATCH_SOURCE_TYPE_MEMORYPRESSURE):
//     the surfaces may have been discarded before Core Animation handed
//     them out, which made them nonvolatile again.

// pressure follows the system's memory pressure for every renderer.
var pressure struct {
	once sync.Once
	// events counts the changes of pressure since the process started;
	// high says it is above normal now.
	events atomic.Uint64
	high   atomic.Bool
}

// Memory pressure levels (DISPATCH_MEMORYPRESSURE_*), and IOSurface's
// purgeable states (kIOSurfacePurgeable*).
const (
	memoryNormal   = 0x1
	memoryWarn     = 0x2
	memoryCritical = 0x4

	surfaceNonVolatile = 0
	surfaceEmpty       = 2
)

var (
	// setPurgeable and getData are IOSurfaceSetPurgeable and
	// dispatch_source_get_data, called with SyscallN; pressureSource is
	// the dispatch source, kept for its handler to read.
	setPurgeable, getData, pressureSource uintptr
)

// ioSurfaceSetPurgeable sets the purgeable state of surface, storing the
// one it had in old, and returns IOSurface's kern_return_t.
func ioSurfaceSetPurgeable(surface uintptr, state uint32, old *uint32) int32 {
	r, _, _ := purego.SyscallN(setPurgeable, surface, uintptr(state), uintptr(unsafe.Pointer(old)))
	return int32(r)
}

// watchPressure starts following the system's memory pressure, once for
// the process, from the first renderer of a window: a dispatch source on
// the main queue, whose handler (one callback, made once) notes each
// change. It also binds IOSurface's purgeable state. Where either is
// missing, frames rely on the other.
func watchPressure() {
	pressure.once.Do(func() {
		if h, err := purego.Dlopen("/System/Library/Frameworks/IOSurface.framework/IOSurface", purego.RTLD_GLOBAL|purego.RTLD_NOW); err == nil {
			setPurgeable, _ = purego.Dlsym(h, "IOSurfaceSetPurgeable")
		}
		sym := func(name string) uintptr {
			p, _ := purego.Dlsym(purego.RTLD_DEFAULT, name)
			return p
		}
		kind, mainQ := sym("_dispatch_source_type_memorypressure"), sym("_dispatch_main_q")
		create, setHandler := sym("dispatch_source_create"), sym("dispatch_source_set_event_handler_f")
		resume := sym("dispatch_resume")
		getData = sym("dispatch_source_get_data")
		if kind == 0 || mainQ == 0 || create == 0 || setHandler == 0 || getData == 0 || resume == 0 {
			return
		}
		src, _, _ := purego.SyscallN(create, kind, 0, memoryNormal|memoryWarn|memoryCritical, mainQ)
		if src == 0 {
			return
		}
		pressureSource = src
		purego.SyscallN(setHandler, src, purego.NewCallback(func(uintptr) {
			level, _, _ := purego.SyscallN(getData, pressureSource)
			memoryPressured(level)
		}))
		purego.SyscallN(resume, src)
	})
}

// memoryPressured notes that the system's memory pressure changed to
// level: no drawable is trusted to hold its frame since.
func memoryPressured(level uintptr) {
	pressure.high.Store(level&(memoryWarn|memoryCritical) != 0)
	pressure.events.Add(1)
}

// trustFrames forgets what the drawables held, before a frame takes one,
// when memory came under pressure since the last frame: they may have
// been discarded. It reports whether drawables may be drawn in part,
// not while the pressure lasts.
func (r *Renderer) trustFrames() bool {
	if n := pressure.events.Load(); n != r.pressureSeen {
		r.pressureSeen = n
		r.ages.Reset()
	}
	return !pressure.high.Load()
}

// surfaceKept reports whether the IOSurface of the drawable's texture tex
// kept its pixels, and makes it nonvolatile while it is drawn into:
// false when the kernel discarded it.
func surfaceKept(tex id) bool {
	if setPurgeable == 0 {
		return true
	}
	s := send(tex, "iosurface")
	if s == 0 {
		return true
	}
	old := uint32(surfaceNonVolatile)
	if ioSurfaceSetPurgeable(uintptr(s), surfaceNonVolatile, &old) != 0 {
		return true
	}
	return old != surfaceEmpty
}
