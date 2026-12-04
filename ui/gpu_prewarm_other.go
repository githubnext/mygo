//go:build !darwin

package ui

// PrewarmGPU starts making what a window's first frames draw with on the
// GPU; on this platform, nothing yet.
func PrewarmGPU() {}
