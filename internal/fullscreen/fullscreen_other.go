//go:build !darwin && !windows && !linux

package fullscreen

// Active reports that this system has no fullscreen watcher.
func Active([]Display, int) (bool, error) { return false, nil }
