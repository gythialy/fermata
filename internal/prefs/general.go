package prefs

import (
	"os"
	"runtime"
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/settings"
	"github.com/gythialy/fermata/internal/theme"
	"github.com/gythialy/fermata/locales"
)

// generalPage draws what decides when the app goes quiet.
func (w *Window) generalPage(c *ui.Context, t *ui.Theme) {
	s := w.opts.Settings()
	pageHeader(c, t, locales.SettingsGeneral(), locales.SettingsGeneralSubtitle())

	row(c, t, locales.SettingsOpenAtLogin(), "", func() {
		on := s.General.OpenAtLogin
		sw := ui.Switch(c, &on).Label(locales.SettingsOpenAtLogin())
		if sw.Changed() {
			s.General.OpenAtLogin = on
			w.opts.Touched()
		}
	})

	row(c, t, locales.SettingsLanguage(), "", func() {
		tags := []string{settings.LanguageSystem, settings.LanguageEnglish, settings.LanguageChinese}
		labels := []string{locales.LanguageSystem(), locales.LanguageEnglish(), locales.LanguageChineseSimplified()}
		if tag, changed := choiceSelect(c, s.General.Language, tags, labels); changed {
			s.General.Language = tag
			if w.opts.Language != nil {
				w.opts.Language(tag)
			}
			w.opts.Touched()
		}
	})

	divider(c, t)

	row(c, t, barStyleLabel(), "", func() {
		tags := []string{settings.StyleMark, settings.StyleTime, settings.StyleProgress}
		labels := []string{locales.StyleMark(), locales.StyleTime(), locales.StyleRing()}
		if runtime.GOOS == "windows" {
			// Windows tray icons have no title: the time style is not offered.
			tags = []string{settings.StyleMark, settings.StyleProgress}
			labels = []string{locales.StyleMark(), locales.StyleRing()}
		}
		idx := 0
		for i, tag := range tags {
			if tag == s.General.MenuBarStyle {
				idx = i
			}
		}
		seg := segmented(c, t, &idx, labels...)
		if seg.Changed() && idx < len(tags) {
			s.General.MenuBarStyle = tags[idx]
			w.opts.Touched()
		}
	}).MinHeight(52)

	divider(c, t)

	row(c, t, locales.SettingsPauseAway(), "", func() {
		on := s.Presence.Idle.Enabled
		sw := ui.Switch(c, &on).Label(locales.SettingsPauseAway())
		if sw.Changed() {
			s.Presence.Idle.Enabled = on
			w.opts.Touched()
		}
	})
	subRow(c, t, locales.SettingsAfterMinutes(s.Presence.Idle.ResetAfterMs/60_000), func() {
		minutes := float64(s.Presence.Idle.ResetAfterMs / 60_000)
		out, changed := listStepper(c, t, minutes, []float64{5, 10, 15, 30}, func(v float64) string {
			return locales.UnitMinutes(int(v))
		}, false)
		if changed {
			s.Presence.Idle.ResetAfterMs = int(out) * 60_000
			w.opts.Touched()
		}
	})

	if runtime.GOOS == "darwin" && w.focusAvailable() {
		row(c, t, locales.SettingsPauseFocus(), "", func() {
			on := s.Presence.DND.Enabled
			sw := ui.Switch(c, &on).Label(locales.SettingsPauseFocus())
			if sw.Changed() {
				s.Presence.DND.Enabled = on
				w.opts.Touched()
			}
		})
	}

	row(c, t, locales.SettingsPauseLock(), "", func() {
		on := s.Presence.PauseOnLock
		sw := ui.Switch(c, &on).Label(locales.SettingsPauseLock())
		if sw.Changed() {
			s.Presence.PauseOnLock = on
			w.opts.Touched()
		}
	})

	// Wayland without XWayland has no window list to read.
	if runtime.GOOS != "linux" || os.Getenv("DISPLAY") != "" {
		row(c, t, locales.SettingsWaitFullscreen(), locales.SettingsWaitFullscreenHelp(), func() {
			on := s.Presence.Fullscreen
			sw := ui.Switch(c, &on).Label(locales.SettingsWaitFullscreen())
			if sw.Changed() {
				s.Presence.Fullscreen = on
				w.opts.Touched()
			}
		})
	}

	row(c, t, locales.SettingsWaitTyping(), locales.SettingsWaitTypingHelp(), func() {
		on := s.Presence.WaitWhileTyping
		sw := ui.Switch(c, &on).Label(locales.SettingsWaitTyping())
		if sw.Changed() {
			s.Presence.WaitWhileTyping = on
			w.opts.Touched()
		}
	})

	divider(c, t)

	row(c, t, locales.SettingsAllDisplays(), "", func() {
		on := s.BreakWindow.AllScreens
		sw := ui.Switch(c, &on).Label(locales.SettingsAllDisplays())
		if sw.Changed() {
			s.BreakWindow.AllScreens = on
			w.opts.Touched()
		}
	})

	if s.BreakWindow.AllScreens {
		subRow(c, t, locales.SettingsContentOn(), func() {
			tags, labels := w.displayChoices(true)
			if tag, changed := choiceSelect(c, s.BreakWindow.ContentScreen, tags, labels); changed {
				s.BreakWindow.ContentScreen = tag
				w.opts.Touched()
			}
		})
	} else {
		subRow(c, t, locales.SettingsScreen(), func() {
			tags, labels := w.displayChoices(false)
			if tag, changed := choiceSelect(c, s.BreakWindow.Screen, tags, labels); changed {
				s.BreakWindow.Screen = tag
				w.opts.Touched()
			}
		})
	}

	row(c, t, locales.SettingsFillScreen(), "", func() {
		on := s.BreakWindow.FillScreen
		sw := ui.Switch(c, &on).Label(locales.SettingsFillScreen())
		if sw.Changed() {
			s.BreakWindow.FillScreen = on
			w.opts.Touched()
		}
	})
}

// processesReadable reports whether app exclusion rules are offered: they
// need the system's list of running processes to match against.
func (w *Window) processesReadable() bool {
	return w.opts.ProcessesReadable != nil && w.opts.ProcessesReadable()
}

// focusAvailable reports whether the Focus row is offered.
func (w *Window) focusAvailable() bool {
	return w.opts.FocusAvailable != nil && w.opts.FocusAvailable()
}

func barStyleLabel() string {
	if runtime.GOOS == "windows" {
		return locales.SettingsTrayIcon()
	}
	return locales.SettingsMenuBar()
}

// choiceSelect draws a select and returns the chosen tag.
func choiceSelect(c *ui.Context, current string, tags, labels []string) (string, bool) {
	index := 0
	for i, tag := range tags {
		if tag == current {
			index = i
		}
	}
	if len(labels) == 0 {
		return current, false
	}
	pick := labels[index]
	sel := ui.Select(c, &pick, labels)
	if !sel.Changed() {
		return current, false
	}
	for i, label := range labels {
		if label == pick && i < len(tags) {
			return tags[i], true
		}
	}
	return current, false
}

// displayChoices names the displays the break window may target.
func (w *Window) displayChoices(includeAll bool) (tags, labels []string) {
	if includeAll {
		tags = append(tags, settings.ScreenAll)
		labels = append(labels, locales.DisplayAll())
	}
	tags = append(tags, settings.ScreenPrimary)
	labels = append(labels, locales.DisplayPrimary())
	tags = append(tags, settings.ScreenCursor)
	labels = append(labels, locales.DisplayCursor())
	for i := range w.displays() {
		tags = append(tags, strconv.Itoa(i))
		labels = append(labels, locales.DisplayNumbered(i+1))
	}
	return tags, labels
}

func (w *Window) displays() []mygo.Display {
	if w.opts.Displays == nil {
		return nil
	}
	return w.opts.Displays()
}

// textButton draws a quiet text action.
func textButton(c *ui.Context, t *ui.Theme, label string, danger bool) ui.Element {
	button := ui.ButtonBase(c).Padding(2, 6).Gap(0).Radius(6)
	color := t.Accent
	if danger {
		color = t.Danger
	}
	button.Children(func() {
		text := ui.Text(c, label).FontSize(theme.Px(c, 12)).FixedLineHeight(theme.Px(c, 17)).TextColor(color)
		if button.Hovered() {
			text.Underline().UnderlineOffset(3)
		}
	})
	return button
}
