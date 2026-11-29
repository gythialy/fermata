package presence

import "github.com/egoist/mygo"

// InstalledApp is an application offered by the system launcher.
type InstalledApp = mygo.InstalledApp

// InstalledApps reads the launcher's applications off the UI thread.
func InstalledApps() ([]InstalledApp, error) {
	return mygo.Shell.InstalledApps()
}

// AppIcon returns the file manager's PNG icon for an installed app.
func AppIcon(path string, size int) ([]byte, error) {
	return mygo.Shell.FileIcon(path, size)
}
