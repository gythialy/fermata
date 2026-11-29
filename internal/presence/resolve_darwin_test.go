//go:build darwin

package presence

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDarwinAppProcess(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "Example.app")
	if err := os.MkdirAll(filepath.Join(bundle, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleExecutable</key><string>Example App</string></dict></plist>`
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ResolveAppProcess(InstalledApp{Name: "Example", ID: "com.example.app", Path: bundle})
	if err != nil {
		t.Fatal(err)
	}
	if got != "Example App" {
		t.Errorf("process = %q, want Example App", got)
	}
}
