//go:build linux

package presence

import (
	"fmt"
	"os"
	"strings"
)

// ResolveAppProcess reads the executable from the installed desktop entry.
func ResolveAppProcess(app InstalledApp) (string, error) {
	data, err := os.ReadFile(strings.TrimSpace(app.Path))
	if err != nil {
		return "", fmt.Errorf("read desktop entry: %w", err)
	}
	return parseDesktopExec(data)
}
