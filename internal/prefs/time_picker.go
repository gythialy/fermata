package prefs

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/icons"
	"github.com/gythialy/fermata/internal/theme"
	"github.com/gythialy/fermata/locales"
)

// TimePicker is a reusable exact-time control. Its zero value is ready to use.
type TimePicker struct {
	drafts map[string]*time.Time
	states map[string]*timePickerState
}

type timePickerState struct {
	key           string
	open          bool
	dirty         bool
	invalid       bool
	hourInvalid   bool
	minuteInvalid bool
	lastValid     string
	active        string
	hourText      string
	minuteText    string
}

// View opens the approved two-column time picker and reports changed values
// only when the user confirms them with Done.
func (p *TimePicker) View(c *ui.Context, t *ui.Theme, key, label, value, other string, disabled bool, commit func(string)) {
	tm := p.draft(key, value)
	state := p.popoverState(key, value, tm)

	button := ui.ButtonBase(c).Width(88).Height(32).Padding(0, t.Space(2)).Gap(6).
		Radius(t.Space(1.5)).Label(label).Tooltip(label)
	button.Background(t.Surface).Border(1, t.Border)
	button.Disabled(disabled)
	button.Children(func() {
		ui.Text(c, value).Grow(1).FontSize(theme.Px(c, 12)).
			FixedLineHeight(theme.Px(c, 17)).TextColor(t.Text)
		ui.Box(c).Size(12, 12).Role(ui.RoleNone).Draw(func(painter *ui.Painter, r ui.Rect) {
			icons.Clock(painter, r, t.TextMuted)
		})
	})
	if button.Clicked() && !disabled {
		for otherKey, otherState := range p.states {
			if otherKey != key {
				p.reset(otherState)
				otherState.open = false
			}
		}
		if state.dirty || state.invalid || state.hourInvalid || state.minuteInvalid {
			p.reset(state)
		}
		if !state.open {
			state.active = locales.SettingsTimeHour()
			p.syncText(state, tm)
		}
		state.open = !state.open
	}

	popover := ui.PopoverBase(c, button, &state.open, func(panel ui.Element) {
		panelColor := t.Surface
		if t.Dark {
			panelColor = t.SurfaceHover
		}
		panel.Width(280).Margin(6, 0, 0, 0).Padding(16).Radius(16).
			Background(panelColor).Border(1, t.Border).Role(ui.RoleDialog).Label(label)
		panel.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, label).FontSize(theme.Px(c, 14)).FixedLineHeight(theme.Px(c, 20)).
						TextColor(t.Text).Bold()
					ui.Text(c, locales.SettingsTimeExact()).FontSize(theme.Px(c, 11)).
						FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted).Margin(2, 0, 0, 0)
				})
				close := ui.ButtonBase(c).Size(32, 32).Radius(8).Label(locales.SettingsTimeClose()).
					Tooltip(locales.SettingsTimeClose())
				if close.Hovered() {
					close.Background(t.SurfaceHover)
				}
				close.Children(func() {
					ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
						icons.Close(p, icons.Box(r, 16), t.TextMuted)
					})
				})
				close.OnClick(func() {
					p.reset(state)
					state.open = false
				})
			})

			hour, minute := tm.Hour(), tm.Minute()
			apply := func() {
				*tm = skipClockDate(hour*60 + minute)
				p.apply(state, tm, other)
			}
			numberColumn := func(name string, value int, selected bool, text *string, upLabel, downLabel string, choose func(), step func(int), edit func(string)) ui.Element {
				foreground, background, border := t.Text, t.SurfaceHover, t.Border
				if selected {
					foreground, background, border = t.AccentHover, t.Selection, t.Accent
				} else if t.Dark {
					background = t.Surface
				}
				column := ui.Column(c).Size(104, 120).AlignItems(ui.Center).Radius(12).Background(background).
					Border(1, border).Role(ui.RoleGroup).Label(name)
				column.Children(func() {
					up := timeArrowButton(c, t, upLabel, true, foreground)
					up.OnClick(func() { step(1) })
					input := ui.TextInputBase(c, text).Size(88, 40).Padding(0, 0, 0, 3).Label(name).MaxLength(2).
						Placeholder(fmt.Sprintf("%02d", value)).TextAlign(ui.Center).
						FontSize(theme.Px(c, 28)).FixedLineHeight(theme.Px(c, 36)).
						TextColor(foreground).FontFeatures("tnum")
					input.OnClick(choose)
					input.OnChange(func() {
						choose()
						edit(*text)
					})
					input.OnTextKey(func(k ui.TextKey) bool {
						switch k.Key {
						case ui.KeyUp:
							step(1)
							return true
						case ui.KeyDown:
							step(-1)
							return true
						default:
							return false
						}
					})
					down := timeArrowButton(c, t, downLabel, false, foreground)
					down.OnClick(func() { step(-1) })
				})
				return column
			}

			ui.Row(c).Gap(12).AlignItems(ui.Center).Margin(14, 0, 0, 0).Children(func() {
				numberColumn(locales.SettingsTimeHour(), hour, state.active == locales.SettingsTimeHour(), &state.hourText,
					locales.SettingsTimeIncreaseHour(), locales.SettingsTimeDecreaseHour(),
					func() { state.active = locales.SettingsTimeHour() },
					func(delta int) {
						hour = (hour + delta + 24) % 24
						state.hourInvalid = false
						state.active = locales.SettingsTimeHour()
						apply()
						p.syncText(state, tm)
					},
					func(text string) {
						n, err := strconv.Atoi(strings.TrimSpace(text))
						if err != nil || n < 0 || n > 23 {
							state.hourInvalid = true
							return
						}
						hour = n
						state.hourInvalid = false
						apply()
					})
				ui.Text(c, ":").FontSize(theme.Px(c, 24)).FixedLineHeight(theme.Px(c, 32)).
					TextColor(t.TextMuted).FontFeatures("tnum")
				numberColumn(locales.SettingsTimeMinute(), minute, state.active == locales.SettingsTimeMinute(), &state.minuteText,
					locales.SettingsTimeIncreaseMinute(), locales.SettingsTimeDecreaseMinute(),
					func() { state.active = locales.SettingsTimeMinute() },
					func(delta int) {
						minute = (minute + delta + 60) % 60
						state.minuteInvalid = false
						state.active = locales.SettingsTimeMinute()
						apply()
						p.syncText(state, tm)
					},
					func(text string) {
						n, err := strconv.Atoi(strings.TrimSpace(text))
						if err != nil || n < 0 || n > 59 {
							state.minuteInvalid = true
							return
						}
						minute = n
						state.minuteInvalid = false
						apply()
					})
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(14, 0, 0, 0).Children(func() {
				ui.Text(c, locales.SettingsTimeQuickSet()).FontSize(theme.Px(c, 11)).
					FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted)
				for _, preset := range []string{"00:00", "08:00", "20:00"} {
					selected := skipClockLabel(hour*60+minute) == preset
					presetButton := ui.ButtonBase(c).Height(32).Padding(0, 10).Radius(8).Label(preset)
					foreground, background, border := t.Text, t.Surface, t.Border
					if selected {
						foreground, background, border = t.AccentHover, t.Selection, t.Accent
					}
					presetButton.Background(background).Border(1, border)
					presetButton.Children(func() {
						ui.Text(c, preset).FontSize(theme.Px(c, 12)).FixedLineHeight(theme.Px(c, 16)).
							TextColor(foreground).FontFeatures("tnum")
					})
					presetButton.OnClick(func() {
						if value, ok := skipClockMinutes(preset); ok {
							hour, minute = value/60, value%60
							state.hourInvalid, state.minuteInvalid = false, false
							apply()
							p.syncText(state, tm)
						}
					})
				}
			})

			invalid := state.invalid || state.hourInvalid || state.minuteInvalid
			if invalid {
				message := locales.SettingsTimeSame()
				if state.hourInvalid || state.minuteInvalid {
					message = locales.SettingsTimeRange()
				}
				errorRow := ui.Row(c).FillWidth().Gap(8).Padding(10).Radius(8).
					Background(t.Danger.Alpha(0.12)).Margin(12, 0, 0, 0)
				errorRow.Children(func() {
					ui.Box(c).Size(16, 16).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
						icons.Alert(p, r, t.Danger)
					})
					ui.Text(c, message).Grow(1).FontSize(theme.Px(c, 12)).
						FixedLineHeight(theme.Px(c, 16)).TextColor(t.Danger)
				})
			}

			done := ui.ButtonBase(c).FillWidth().Height(40).Radius(10).Label(locales.SettingsTimeDone())
			if invalid {
				done.Margin(12, 0, 0, 0)
			} else {
				done.Margin(14, 0, 0, 0)
			}
			done.Background(t.Accent)
			done.Disabled(invalid)
			done.Children(func() {
				ui.Text(c, locales.SettingsTimeDone()).FontSize(theme.Px(c, 14)).
					FixedLineHeight(theme.Px(c, 20)).TextColor(t.AccentText).Bold()
			})
			done.OnClick(func() {
				if invalid {
					return
				}
				text := tm.Format("15:04")
				if text != value && commit != nil {
					commit(text)
				}
				state.lastValid = text
				state.dirty = false
				state.open = false
			})
			ui.Text(c, locales.SettingsTimeHint()).FontSize(theme.Px(c, 11)).
				FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted).TextAlign(ui.Center).Margin(8, 0, 0, 0)
		})
	})
	if popover.Dismissed() && (state.dirty || state.invalid || state.hourInvalid || state.minuteInvalid) {
		p.reset(state)
	}
	if !state.open && (state.dirty || state.invalid || state.hourInvalid || state.minuteInvalid) {
		p.reset(state)
	}
}

func timeArrowButton(c *ui.Context, t *ui.Theme, label string, up bool, foreground ui.Color) ui.Element {
	button := ui.ButtonBase(c).Size(40, 32).Radius(8).Label(label).Tooltip(label)
	if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			icons.Chevron(p, icons.Box(r, 16), foreground, up)
		})
	})
	return button
}

func (p *TimePicker) apply(state *timePickerState, tm *time.Time, other string) {
	state.dirty = true
	state.invalid = tm.Format("15:04") == other
}

func (p *TimePicker) reset(state *timePickerState) {
	if !state.dirty && !state.invalid && !state.hourInvalid && !state.minuteInvalid {
		return
	}
	if tm := p.drafts[state.key]; tm != nil {
		if minute, ok := skipClockMinutes(state.lastValid); ok {
			*tm = skipClockDate(minute)
		}
		p.syncText(state, tm)
	}
	state.dirty = false
	state.invalid = false
	state.hourInvalid = false
	state.minuteInvalid = false
}

func (p *TimePicker) syncText(state *timePickerState, tm *time.Time) {
	state.hourText = fmt.Sprintf("%02d", tm.Hour())
	state.minuteText = fmt.Sprintf("%02d", tm.Minute())
}

func (p *TimePicker) popoverState(key, value string, tm *time.Time) *timePickerState {
	if p.states == nil {
		p.states = map[string]*timePickerState{}
	}
	state := p.states[key]
	if state == nil {
		state = &timePickerState{key: key, lastValid: value, active: locales.SettingsTimeHour()}
		p.syncText(state, tm)
		p.states[key] = state
	}
	return state
}

// draft keeps a chosen clock across rebuilds, seeded from HH:MM.
func (p *TimePicker) draft(key, value string) *time.Time {
	if p.drafts == nil {
		p.drafts = map[string]*time.Time{}
	}
	tm, ok := p.drafts[key]
	if !ok {
		minute, valid := skipClockMinutes(value)
		if !valid {
			minute = 0
		}
		tm = new(time.Time)
		*tm = skipClockDate(minute)
		p.drafts[key] = tm
	}
	return tm
}

// Draft returns the current draft for key, or nil if it has not been rendered
// or was cleared.
func (p *TimePicker) Draft(key string) *time.Time {
	return p.drafts[key]
}

// Clear drops all drafts and popover state.
func (p *TimePicker) Clear() {
	clear(p.drafts)
	clear(p.states)
}

// skipClockDate places a minute of the day on a fixed local date.
func skipClockDate(minute int) time.Time {
	return time.Date(2000, 1, 1, minute/60, minute%60, 0, 0, time.Local)
}

func skipClockMinutes(value string) (int, bool) {
	clock, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, false
	}
	return clock.Hour()*60 + clock.Minute(), true
}

func skipClockLabel(minute int) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}
