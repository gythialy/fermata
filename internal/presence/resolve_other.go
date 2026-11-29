//go:build !darwin && !linux && !windows

package presence

import "errors"

// ResolveAppProcess requires a manual process on unsupported platforms.
func ResolveAppProcess(InstalledApp) (string, error) {
	return "", errors.New("automatic app resolution is not supported on this system")
}
