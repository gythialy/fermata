package prefs

import (
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/icons"
	"github.com/gythialy/fermata/internal/presence"
	"github.com/gythialy/fermata/internal/settings"
	"github.com/gythialy/fermata/internal/theme"
	"github.com/gythialy/fermata/locales"
)

var fallbackAppIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 18 18"><rect x="1.5" y="1.5" width="15" height="15" rx="4" fill="currentColor" opacity=".12" stroke="currentColor"/><path d="M5 6.5h8M5 9.5h8M5 12.5h5" fill="none" stroke="currentColor" stroke-linecap="round"/></svg>`))

type appResolveState uint8

const (
	appResolvePending appResolveState = iota + 1
	appResolveReady
	appResolveFailed
)

// exceptionsSection groups skip periods and app exclusions under one rule.
func (w *Window) exceptionsSection(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	var iconPaths []string
	if w.processesReadable() {
		for _, rule := range s.Presence.AppExclusions {
			if rule.AppPath != "" {
				iconPaths = append(iconPaths, rule.AppPath)
			}
		}
	}
	section(c, t, locales.SettingsExceptions(), func() {
		ui.Column(c).Grow(1).Children(func() {
			ui.Text(c, locales.SettingsExceptions()).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold()
			ui.Text(c, locales.SettingsExceptionsHelp()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
				TextColor(t.TextMuted).Margin(2, 0, 0, 0)
		})
		ui.Column(c).Margin(12, 0, 0, 0).Children(func() { w.skipSection(c, t, s) })
		if w.processesReadable() {
			ui.Column(c).Margin(12, 0, 0, 0).Children(func() { w.exclusionsSection(c, t, s) })
		}
	})
	if w.processesReadable() {
		w.ensureInstalledApps()
		for _, path := range iconPaths {
			w.ensureAppIcon(path)
		}
	}
}

// exclusionsSection edits the app exclusion rules.
func (w *Window) exclusionsSection(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			ui.Text(c, locales.SettingsExclusions()).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold()
			ui.Text(c, locales.SettingsExclusionsHelp()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
				TextColor(t.TextMuted).Margin(2, 0, 0, 0)
		})
		add := addButton(c, t, locales.SettingsAddRule())
		if add.Clicked() {
			s.Presence.AppExclusions = append(s.Presence.AppExclusions, settings.AppExclusion{
				Rule: settings.RulePause, Active: true,
			})
			clear(w.appResolutions)
			w.Refresh()
		}
	})

	rules := s.Presence.AppExclusions
	if len(rules) == 0 {
		ui.Text(c, locales.SettingsExclusionsEmpty()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
			TextColor(t.TextMuted).Margin(8, 0, 4, 0)
	}
	remove := -1
	for i := range rules {
		w.appExclusionRow(c, t, &rules[i], i, i == len(rules)-1, &remove)
	}
	if remove >= 0 {
		s.Presence.AppExclusions = slices.Delete(rules, remove, remove+1)
		w.clearExclusionProcessDrafts()
		clear(w.appResolutions)
		w.opts.Touched()
	}
}

func (w *Window) appExclusionRow(c *ui.Context, t *ui.Theme, rule *settings.AppExclusion, index int, last bool, remove *int) {
	showProcess := w.showAppProcessField(index, rule)
	column := ui.Column(c).Gap(4).Padding(10, 0)
	if !last {
		column.BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
	}
	column.Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			w.appPicker(c, t, rule, index, !showProcess)
			if showProcess {
				processes := w.exclusionProcessDraft(index, rule)
				field := ui.TextInput(c, processes).Placeholder(locales.SettingsRuleProcessesHint()).
					Label(locales.SettingsRuleProcess()).Grow(1).MinWidth(0).Height(32).Radius(8)
				field.Disabled(!rule.Active)
				field.OnChange(func() {
					if !rule.Active {
						return
					}
					rule.Commands = splitList(*processes)
					if rule.Name == "" && len(rule.Commands) > 0 {
						rule.Name = rule.Commands[0]
					}
					if len(rule.Commands) > 0 || rule.AppID != "" && rule.AppPath != "" {
						w.opts.Touched()
					}
				})
			}
			idx := 0
			if !rule.Active {
				idx = 2
			} else if rule.Rule == settings.RuleResume {
				idx = 1
			}
			seg := segmented(c, t, &idx, locales.SettingsRulePause(), locales.SettingsRuleResume(), locales.SettingsRuleOff()).
				Label(locales.SettingsRuleState())
			if seg.Changed() {
				rule.Active = idx < 2
				if idx == 1 {
					rule.Rule = settings.RuleResume
				} else {
					rule.Rule = settings.RulePause
				}
				w.opts.Touched()
			}
			removeRule := removeButton(c, t, locales.SettingsRuleRemove())
			removeRule.Disabled(!rule.Active)
			if removeRule.Clicked() && rule.Active {
				*remove = index
			}
		})
		if rule.Active && showProcess && rule.AppPath != "" && len(rule.Commands) == 0 {
			ui.Text(c, locales.SettingsRuleProcessResolveFailed()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
				TextColor(t.Danger).Role(ui.RoleAlert)
		}
	})
}

func appResolutionKey(index int, rule *settings.AppExclusion) string {
	return strconv.Itoa(index) + "\x00" + rule.AppID + "\x00" + rule.AppPath
}

func (w *Window) showAppProcessField(index int, rule *settings.AppExclusion) bool {
	if rule.AppPath == "" {
		return true
	}
	if len(rule.Commands) > 0 {
		return false
	}
	return w.appResolutions[appResolutionKey(index, rule)] != appResolvePending
}

func (w *Window) appPicker(c *ui.Context, t *ui.Theme, rule *settings.AppExclusion, index int, expand bool) {
	name := rule.Name
	if name == "" {
		name = locales.SettingsChooseApp()
	}
	button := ui.ButtonBase(c).Width(132).Height(32).Padding(0, 8).Gap(8).Radius(8).
		Border(1, t.Border).Background(t.Surface).Label(locales.SettingsChooseApp()).Description(name).Tooltip(name)
	if expand {
		button.Grow(1)
	}
	button.Disabled(!rule.Active)
	button.Children(func() {
		w.appIconView(c, t, rule.AppPath, 18)
		ui.Text(c, name).Grow(1).MinWidth(0).SingleLine().TruncateStart().
			FontSize(theme.Px(c, 12)).FixedLineHeight(theme.Px(c, 18)).TextColor(t.Text)
		ui.Box(c).Size(12, 12).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
			icons.Chevron(p, r, t.TextMuted, false)
		})
	})
	button.PopoverMenuButton(func(m *ui.Menu) { w.appMenu(c, t, rule, index, m) })
}

func (w *Window) appMenu(c *ui.Context, t *ui.Theme, rule *settings.AppExclusion, index int, m *ui.Menu) {
	m.MaxWidth(280)
	switch w.apps.state {
	case appLoading:
		m.Item(locales.SettingsAppsLoading()).Disabled(true)
		return
	case appError:
		m.Item(locales.SettingsAppsError()).Disabled(true)
		return
	case appReady:
		if len(w.apps.apps) == 0 {
			m.Item(locales.SettingsAppsEmpty()).Disabled(true)
			return
		}
	default:
		return
	}
	var highlighted []string
	for _, app := range w.apps.apps {
		item := m.Item(app.Name).ID(app.ID + "\x00" + app.Path).
			Radio(rule.AppID == app.ID && rule.AppPath == app.Path)
		if item.Highlighted() {
			highlighted = append(highlighted, app.Path)
		}
		item.Content(func(content ui.MenuItemContent) {
			ui.Row(content.Context).Gap(8).AlignItems(ui.Center).Children(func() {
				w.appIconView(content.Context, t, app.Path, 18)
				ui.Text(content.Context, app.Name).SingleLine().TextColor(content.Text)
			})
		})
		if item.Chosen() {
			w.selectApp(rule, index, app)
		}
	}
	for _, path := range highlighted {
		w.ensureAppIcon(path)
	}
}

func (w *Window) selectApp(rule *settings.AppExclusion, index int, app presence.InstalledApp) {
	rule.Name = app.Name
	rule.AppID = app.ID
	rule.AppPath = app.Path
	rule.Commands = nil
	delete(w.texts, exclusionProcessKey(index))
	if w.appResolutions == nil {
		w.appResolutions = map[string]appResolveState{}
	}
	resolutionKey := appResolutionKey(index, rule)
	w.appResolutions[resolutionKey] = appResolvePending
	w.opts.Touched()
	w.Refresh()
	w.ensureAppIcon(app.Path)
	request := w.apps.generation
	resolve := w.opts.ResolveApp
	win := w.win
	go func() {
		process, err := resolve(app)
		w.publish(win, func() {
			if request != w.apps.generation {
				return
			}
			rules := w.opts.Settings().Presence.AppExclusions
			if index >= len(rules) {
				return
			}
			target := &rules[index]
			if target.AppID != app.ID || target.AppPath != app.Path {
				return
			}
			if err == nil && process != "" {
				w.appResolutions[resolutionKey] = appResolveReady
				if len(target.Commands) == 0 {
					target.Commands = []string{process}
					w.opts.Touched()
				}
				return
			}
			w.appResolutions[resolutionKey] = appResolveFailed
		})
	}()
}

func (w *Window) appIconView(c *ui.Context, t *ui.Theme, path string, size float32) {
	if image := w.appImage(path); image != nil {
		ui.Image(c, image).Size(size, size).Fit(ui.Contain).Role(ui.RoleNone)
		return
	}
	ui.Icon(c, fallbackAppIcon).Size(size, size).TextColor(t.TextMuted).Role(ui.RoleNone)
}

func exclusionProcessKey(index int) string {
	return "exclusion-process-" + strconv.Itoa(index)
}

func (w *Window) exclusionProcessDraft(index int, rule *settings.AppExclusion) *string {
	if w.texts == nil {
		w.texts = map[string]*string{}
	}
	key := exclusionProcessKey(index)
	if draft, ok := w.texts[key]; ok {
		return draft
	}
	value := joinList(rule.Commands)
	draft := &value
	w.texts[key] = draft
	return draft
}

func (w *Window) clearExclusionProcessDrafts() {
	for key := range w.texts {
		if strings.HasPrefix(key, "exclusion-process-") {
			delete(w.texts, key)
		}
	}
}

func joinList(items []string) string {
	return strings.Join(items, ", ")
}

func splitList(text string) []string {
	var out []string
	for item := range strings.SplitSeq(text, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
