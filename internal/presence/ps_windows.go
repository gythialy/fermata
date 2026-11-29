//go:build windows

package presence

import (
	"fmt"
	"os/exec"
)

// RunningProcesses matches image names reported by the Windows task list.
func RunningProcesses(needles []string) (bool, error) {
	if len(needles) == 0 {
		return false, nil
	}
	out, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false, fmt.Errorf("list processes: %w", err)
	}
	names, err := parseTasklist(out)
	if err != nil {
		return false, err
	}
	return processNameMatches(names, needles), nil
}

// ProcessesReadable reports whether the Windows process listing is available.
func ProcessesReadable() bool {
	_, err := exec.LookPath("tasklist")
	return err == nil
}
