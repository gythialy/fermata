//go:build windows

package presence

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// ResolveAppProcess derives an image name, resolving Start menu shortcuts when
// the launcher supplies a link rather than an executable.
func ResolveAppProcess(app InstalledApp) (string, error) {
	if name, err := windowsExecutableName(app.Path); err == nil {
		return name, nil
	}
	if name, err := windowsExecutableName(app.ID); err == nil {
		return name, nil
	}
	link := strings.Trim(strings.TrimSpace(app.ID), `"`)
	if !strings.EqualFold(filepath.Ext(link), ".lnk") {
		return "", errors.New("the installed app does not expose an executable; enter its process name manually")
	}
	const script = "$s=New-Object -ComObject WScript.Shell; $t=$s.CreateShortcut($args[0]).TargetPath; [Console]::Write($t)"
	out, err := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script, link).Output()
	if err != nil {
		return "", errors.New("resolve app shortcut: " + err.Error())
	}
	name, err := windowsExecutableName(string(out))
	if err != nil {
		return "", errors.New("the app shortcut has no executable; enter its process name manually")
	}
	return name, nil
}
