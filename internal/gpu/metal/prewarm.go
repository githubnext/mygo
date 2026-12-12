//go:build darwin

package metal

import (
	"sync"
	"sync/atomic"
	"unsafe"
)

// The first frame of a window makes the general pipelines (makePipelines),
// which Metal compiles from the library for the GPU: some 0.5 s the first
// time a build runs on a Mac (after an update), as its shader cache has
// none of them, and a few ms after. Prewarm makes them sooner, as the
// program starts, on a goroutine, while it does what it does before its
// first window; the first renderer on that device takes them rather than
// make its own, waiting for what's left. Its worker (startPipelines) then
// makes the specialized pipelines frames warm, into the device's cache.

// warm is what Prewarm made: a renderer of the program's life (its device
// and library), whose BGRA8 pipelines the first renderer of the same
// device takes, once done is closed.
var warm struct {
	once   sync.Once
	done   chan struct{}
	r      *Renderer
	making *Renderer // the renderer Prewarm makes them with
	taken  bool
	mu     sync.Mutex
}

// Only Prewarm links the code that hands pipelines to a window.
// Publish it after initializing the channel and worker identity.
var takePrewarmed atomic.Pointer[func(*Renderer, *formatState) bool]

// Prewarm starts making the pipelines a window's frames of 8-bit color
// draw with, on a goroutine. Call it as the program starts, before its
// first window, and only in a program that shows windows.
func Prewarm() {
	warm.once.Do(func() {
		warm.done = make(chan struct{})
		r := &Renderer{}
		warm.making = r // before the goroutine: takeWarm reads it
		take := (*Renderer).takeWarm
		takePrewarmed.Store(&take)
		go func() {
			defer close(warm.done)
			// Metal and the runtime load first: pool calls objc_autoreleasePoolPush, which load looks up.
			if load() != nil {
				return
			}
			pool(func() {
				if r.init() != nil {
					release(&r.device)
					return
				}
				f := &r.formats[0]
				f.format = pixelFormatBGRA8Unorm
				if r.lib = r.compiledLibrary(); r.lib == 0 {
					var errObj id
					if r.lib = send(r.device, "newLibraryWithSource:options:error:", nsString(shaderSource), 0, uintptr(unsafe.Pointer(&errObj))); r.lib == 0 {
						return
					}
				}
				// The five at once: Metal's compiler service makes them side by side, in the time of the slowest.
				var wg sync.WaitGroup
				var failed atomic.Bool
				build := func(p *id, mk func() (id, error)) {
					wg.Add(1)
					go func() {
						defer wg.Done()
						pool(func() {
							var err error
							if *p, err = mk(); err != nil {
								failed.Store(true)
							}
						})
					}()
				}
				build(&f.pipeline, func() (id, error) { return r.newPipeline(r.lib, "ps", f.format, blendOver) })
				build(&f.holePipe, func() (id, error) { return r.newPipeline(r.lib, "ps", f.format, blendHole) })
				if !r.coresBlend(f.format) {
					build(&f.opaquePipe, func() (id, error) { return r.newPipeline(r.lib, "ps", f.format, blendNone) })
				}
				build(&f.downPipe, func() (id, error) { return r.passPipeline(r.lib, "down", f.format) })
				build(&f.blurPipe, func() (id, error) { return r.passPipeline(r.lib, "blur", f.format) })
				wg.Wait()
				if failed.Load() {
					for _, p := range []*id{&f.pipeline, &f.holePipe, &f.opaquePipe, &f.downPipe, &f.blurPipe} {
						release(p)
					}
					return // the window makes its own, and says why it can't
				}
				if r.coresBlend(f.format) {
					f.opaquePipe = send(f.pipeline, "retain")
				}
				warm.r = r
				// The specialized pipelines frames warm, into the device's cache, on the worker.
				r.startPipelines(f)
			})
		}()
	})
}

// takeWarm gives f, of a renderer on device, the general pipelines and
// library Prewarm made, retained, waiting for them; false when there are
// none to take (no Prewarm, another device or format, already taken).
func (r *Renderer) takeWarm(f *formatState) bool {
	if r == warm.making || r.source != "" || f.format != pixelFormatBGRA8Unorm {
		return false
	}
	<-warm.done
	warm.mu.Lock()
	defer warm.mu.Unlock()
	w := warm.r
	if w == nil || warm.taken || w.device != r.device {
		return false
	}
	warm.taken = true
	wf := &w.formats[0]
	retain := func(p id) id {
		if p == 0 {
			return 0
		}
		return send(p, "retain")
	}
	if r.lib == 0 {
		r.lib = retain(w.lib)
	}
	f.pipeline, f.holePipe, f.opaquePipe = retain(wf.pipeline), retain(wf.holePipe), retain(wf.opaquePipe)
	f.downPipe, f.blurPipe = retain(wf.downPipe), retain(wf.blurPipe)
	return f.pipeline != 0
}
