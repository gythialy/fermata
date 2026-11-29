//go:build darwin

package presence

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// ResolveAppProcess reads the bundle executable used by the process list.
func ResolveAppProcess(app InstalledApp) (string, error) {
	plist := filepath.Join(strings.TrimSpace(app.Path), "Contents", "Info.plist")
	out, err := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print :CFBundleExecutable", plist).Output()
	if err != nil {
		out, err = exec.Command("/usr/bin/plutil", "-extract", "CFBundleExecutable", "raw", "-o", "-", plist).Output()
	}
	if err != nil {
		return "", errors.New("read CFBundleExecutable: " + err.Error())
	}
	name := strings.TrimSpace(string(out))
	if name == "" {
		return "", errors.New("CFBundleExecutable is empty")
	}
	return name, nil
}
