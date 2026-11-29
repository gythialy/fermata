package prefs

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/presence"
)

type appLoadState uint8

const (
	appIdle appLoadState = iota
	appLoading
	appReady
	appError
)

type installedAppsCache struct {
	state        appLoadState
	apps         []presence.InstalledApp
	icons        map[string]ui.ImageSource
	failedIcons  map[string]bool
	loadingIcons map[string]bool
	generation   uint64
}

func (w *Window) ensureInstalledApps() {
	if w.apps.state != appIdle {
		return
	}
	w.apps.state = appLoading
	request := w.apps.generation
	list := w.opts.InstalledApps
	win := w.win
	go func() {
		apps, err := list()
		w.publish(win, func() { w.applyInstalledApps(request, apps, err) })
	}()
}

func (w *Window) applyInstalledApps(request uint64, apps []presence.InstalledApp, err error) {
	if request != w.apps.generation {
		return
	}
	w.apps.apps = slices.Clone(apps)
	if err != nil {
		w.apps.state = appError
		return
	}
	w.apps.state = appReady
}

func (w *Window) ensureAppIcon(path string) {
	if path == "" || w.appImage(path) != nil || w.apps.failedIcons[path] || w.apps.loadingIcons[path] {
		return
	}
	if w.apps.icons == nil {
		w.apps.icons = map[string]ui.ImageSource{}
	}
	if w.apps.failedIcons == nil {
		w.apps.failedIcons = map[string]bool{}
	}
	if w.apps.loadingIcons == nil {
		w.apps.loadingIcons = map[string]bool{}
	}
	w.apps.loadingIcons[path] = true
	request := w.apps.generation
	load := w.opts.AppIcon
	win := w.win
	go func() {
		data, err := load(path, 18)
		w.publish(win, func() { w.applyAppIcon(request, path, data, err) })
	}()
}

func (w *Window) applyAppIcon(request uint64, path string, data []byte, err error) {
	if request != w.apps.generation {
		return
	}
	delete(w.apps.loadingIcons, path)
	if err != nil {
		w.apps.failedIcons[path] = true
		return
	}
	image, err := ui.DecodeImage(data)
	if err != nil {
		w.apps.failedIcons[path] = true
		return
	}
	w.apps.icons[path] = image
}

func (w *Window) appImage(path string) ui.ImageSource {
	return w.apps.icons[path]
}

func (w *Window) publish(win *mygo.Window, fn func()) {
	if win != nil && !win.IsDestroyed() {
		win.Update(fn)
		return
	}
	w.opts.Publish(fn)
}
