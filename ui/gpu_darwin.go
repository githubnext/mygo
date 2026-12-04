//go:build darwin

package ui

import (
	"errors"

	"github.com/egoist/mygo/internal/gpu/metal"
	"github.com/egoist/mygo/internal/platform"
)

func newGPURenderer(n platform.SurfaceNative) (gpuRenderer, error) {
	if n.Layer == 0 {
		return nil, errors.New("the surface has no layer")
	}
	return metal.New(n.Layer)
}

// PrewarmGPU starts making what a window's first frames draw with on the
// GPU (its pipelines, which Metal compiles in some 0.5 s the first time a
// build runs), on a goroutine, so the first frame doesn't wait for them.
// Call it as the program starts, only in a program that shows windows.
func PrewarmGPU() { metal.Prewarm() }
