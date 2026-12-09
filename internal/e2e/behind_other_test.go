//go:build !(darwin && !ios) && !js

package e2e

// staysBehindApp has nothing to run: only macOS's backend keeps the app
// behind another app in front (behind_darwin_test.go).
func staysBehindApp() {}
