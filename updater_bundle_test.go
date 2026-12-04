//go:build !js

package mygo

import (
	"os"
	"path/filepath"
	"testing"
)

// An app bundle in a full update is installed only when its own version (signed, inside the archive) is newer than
// the running app's: an older release served under a newer manifest version is refused.
func TestUpdateBundleMustBeNewer(t *testing.T) {
	bundle := func(v string) string {
		dir := t.TempDir()
		c := filepath.Join(dir, "Hive.app", "Contents")
		os.MkdirAll(c, 0o755)
		os.WriteFile(filepath.Join(c, "Info.plist"), []byte("<plist><dict>\n\t<key>CFBundleShortVersionString</key>\n\t<string>"+v+"</string>\n</dict></plist>"), 0o644)
		return dir
	}
	if err := checkBundle(bundle("0.20.0"), "0.24.4"); err == nil {
		t.Fatal("an older bundle was taken")
	}
	if err := checkBundle(bundle("0.24.4"), "0.24.4"); err == nil {
		t.Fatal("the same version was taken")
	}
	if err := checkBundle(bundle("0.25.0"), "0.24.4"); err != nil {
		t.Fatal(err)
	}
	if err := checkBundle(t.TempDir(), "0.24.4"); err != nil {
		t.Fatalf("no bundle (another platform's update): %v", err)
	}
}
