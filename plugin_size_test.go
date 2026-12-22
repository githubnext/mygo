package mygo

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// An app that uses a plugin without a service links no method that nothing
// calls. Listing methods with reflect, as binding a service does, makes the
// linker keep them all: 8 MB in Hive, whose only plugin, the updater, has none.
func TestPluginSize(t *testing.T) {
	if testing.Short() {
		t.Skip("links two apps")
	}
	keeps := func(tags string) bool {
		t.Helper()
		out := filepath.Join(t.TempDir(), "app")
		if runtime.GOOS == "windows" {
			out += ".exe"
		}
		cmd := exec.Command("go", "build", "-tags="+tags, "-o", out, "./testdata/pluginsize")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, b)
		}
		b, err := exec.Command("go", "tool", "nm", out).CombinedOutput()
		if err != nil {
			t.Fatalf("go tool nm: %v\n%s", err, b)
		}
		return strings.Contains(string(b), "NobodyCallsThis")
	}
	if !keeps("service") {
		t.Error("a method nothing calls is gone from an app whose plugin has a service: this test no longer sees what it looks for")
	}
	if keeps("") {
		t.Error("an app that uses a plugin without a service keeps methods nothing calls: something Use reaches lists methods with reflect (go build -ldflags=-dumpdep prints <ReflectMethod> on it)")
	}
}
