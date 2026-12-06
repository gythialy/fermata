package prefs

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/icons"
	"github.com/gythialy/fermata/internal/settings"
	"github.com/gythialy/fermata/internal/skiptime"
	"github.com/gythialy/fermata/internal/theme"
	"github.com/gythialy/fermata/locales"
)

// The lengths Schedule will accept, in minutes. They are exported so a
// screenshot can be checked against the same numbers the steppers use: a still
// that shows a break no setting can produce is a still of an app that does not
// exist. Two of those shipped (a 20-second mini break, a five-minute long one)
// before the shots were compared with these bounds.
const (
	MiniDurationMin, MiniDurationMax = 1, 10
	MiniIntervalMin, MiniIntervalMax = 5, 65
	LongDurationMin, LongDurationMax = 1, 60
	LongIntervalMin, LongIntervalMax = 10, 120
	LongEveryMin, LongEveryMax       = 1, 30
)

// schedulePage draws the rhythms and their exceptions.
func (w *Window) schedulePage(c *ui.Context, t *ui.Theme) {
	s := w.opts.Settings()
	pageHeader(c, t, locales.SettingsSchedule(), locales.SettingsScheduleSubtitle())

	ui.Row(c).Gap(24).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Gap(0).Children(func() { w.breakColumn(c, t, s, true) })
		ui.Column(c).Grow(1).Gap(0).Children(func() { w.breakColumn(c, t, s, false) })
	})

	w.strictSection(c, t, s)
	w.healthRow(c, t, s)
	w.exceptionsSection(c, t, s)
	w.rhythmRow(c, t, s)

	if w.error != "" {
		ui.Text(c, w.error).FontSize(theme.Px(c, 12)).FixedLineHeight(theme.Px(c, 17)).TextColor(t.Danger).Margin(8, 0, 0, 0)
	}
}

// breakColumn draws the short or long breaks' settings.
func (w *Window) breakColumn(c *ui.Context, t *ui.Theme, s *settings.Settings, mini bool) {
	enabled := s.Schedule.Mini.Enabled
	label := locales.SettingsMiniBreaks()
	if !mini {
		enabled = s.Schedule.Long.Enabled
		label = locales.SettingsLongBreaks()
	}
	ui.Row(c).MinHeight(minRow).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold().Grow(1)
		on := enabled
		sw := ui.Switch(c, &on).Label(label)
		if sw.Changed() {
			w.setBreakEnabled(s, mini, on)
		}
	})

	if mini {
		w.durationRow(c, t, s, enabled)
		w.intervalRow(c, t, s, enabled)
		w.notifyRow(c, t, s, enabled, true)
		w.postponeRow(c, t, s, enabled, true)
		w.waitFinishRow(c, t, s, enabled, true)
		return
	}
	w.longDurationRow(c, t, s, enabled)
	w.longEveryRow(c, t, s, enabled)
	w.notifyRow(c, t, s, enabled, false)
	w.postponeRow(c, t, s, enabled, false)
	w.waitFinishRow(c, t, s, enabled, false)
}

// setBreakEnabled turns one rhythm on or off, keeping at least one on.
func (w *Window) setBreakEnabled(s *settings.Settings, mini, on bool) {
	if mini {
		if !on && !s.Schedule.Long.Enabled {
			w.setError(locales.SettingsKeepOne())
			return
		}
		s.Schedule.Mini.Enabled = on
	} else {
		if !on && !s.Schedule.Mini.Enabled {
			w.setError(locales.SettingsKeepOne())
			return
		}
		s.Schedule.Long.Enabled = on
	}
	w.clearError()
	w.opts.Touched()
}

func (w *Window) durationRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled bool) {
	columnRow(c, t, enabled, locales.SettingsBreakFor(), "", func() {
		w.editableMinutes(c, t, "mini-duration", float64(s.Schedule.Mini.DurationMs)/60_000,
			MiniDurationMin, MiniDurationMax, 1,
			!enabled, func(v float64) {
				s.Schedule.Mini.DurationMs = int(v) * 60_000
				w.opts.Touched()
			})
	})
}

func (w *Window) intervalRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled bool) {
	columnRow(c, t, enabled, locales.SettingsEvery(), "", func() {
		w.editableMinutes(c, t, "mini-interval", float64(s.Schedule.Mini.IntervalMs)/60_000,
			MiniIntervalMin, MiniIntervalMax, 5,
			!enabled, func(v float64) {
				s.Schedule.Mini.IntervalMs = int(v) * 60_000
				w.opts.Touched()
			})
	})
}

func (w *Window) longDurationRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled bool) {
	columnRow(c, t, enabled, locales.SettingsBreakFor(), "", func() {
		w.editableMinutes(c, t, "long-duration", float64(s.Schedule.Long.DurationMs)/60_000,
			LongDurationMin, LongDurationMax, 1,
			!enabled, func(v float64) {
				s.Schedule.Long.DurationMs = int(v) * 60_000
				w.opts.Touched()
			})
	})
}

func (w *Window) longEveryRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled bool) {
	if !s.Schedule.Mini.Enabled {
		// With short breaks off, the long break has its own wait.
		columnRow(c, t, enabled, locales.SettingsEvery(), "", func() {
			w.editableMinutes(c, t, "long-interval", float64(s.Schedule.Long.IntervalMs)/60_000,
				LongIntervalMin, LongIntervalMax, 10,
				!enabled, func(v float64) {
					s.Schedule.Long.IntervalMs = int(v) * 60_000
					w.opts.Touched()
				})
		})
		return
	}
	every := float64(s.Schedule.Long.EveryNBreaks)
	// "mini breaks" is the row's second line, not a suffix after the stepper:
	// a suffix would push the stepper left and break the column's right edge.
	columnRow(c, t, enabled, locales.SettingsEvery(), locales.SettingsEveryMiniBreaks(), func() {
		out, changed := stepper(c, t, every, LongEveryMin, LongEveryMax, 1, func(v float64) string {
			return locales.UnitCount(int(v))
		}, !enabled)
		if changed {
			s.Schedule.Long.EveryNBreaks = max(int(out), 1)
			w.opts.Touched()
		}
	})
}

// editableMinutes draws a stepper whose value is also a text field, in
// whole minutes. Typing a number applies it, clamped to lo..hi.
func (w *Window) editableMinutes(c *ui.Context, t *ui.Theme, id string, value, lo, hi, step float64, disabled bool, apply func(float64)) {
	if w.texts == nil {
		w.texts = map[string]*string{}
	}
	field, ok := w.texts[id]
	if !ok {
		if value < lo {
			value = lo
		}
		text := strconv.Itoa(int(value + 0.5))
		field = &text
		w.texts[id] = field
	}
	out := value
	box := ui.Row(c).Height(32).MinWidth(132).Radius(8).Border(1, t.Border).Background(t.Surface)
	if disabled {
		box.Disabled(true)
	}
	box.Children(func() {
		minus := arrowButton(c, t, icons.Minus, locales.ActionDecrease())
		minus.Disabled(disabled || value <= lo)
		if minus.Clicked() {
			out = max(value-step, lo)
			*field = strconv.Itoa(int(out))
			apply(out)
		}
		input := ui.TextInputBase(c, field).Width(44).Height(24).Radius(5).
			Padding(0, 4).Background(t.SurfaceHover).FontSize(theme.Px(c, 12)).
			TextAlign(ui.Center).Disabled(disabled)
		if input.Changed() {
			n, err := strconv.ParseFloat(strings.TrimSpace(*field), 64)
			if err == nil && n >= lo && n <= hi {
				out = n
				apply(out)
			}
		}
		parts := strings.Fields(locales.UnitMinutes(1))
		unit := parts[len(parts)-1]
		ui.Text(c, unit).Width(30).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted)
		plus := arrowButton(c, t, icons.Plus, locales.ActionIncrease())
		plus.Disabled(disabled || value >= hi)
		if plus.Clicked() {
			out = min(value+step, hi)
			*field = strconv.Itoa(int(out))
			apply(out)
		}
	})
}
func (w *Window) notifyRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled, mini bool) {
	lead := s.Schedule.Mini.NotifyLeadMs
	notify := s.Schedule.Mini.Notify
	if !mini {
		lead = s.Schedule.Long.NotifyLeadMs
		notify = s.Schedule.Long.Notify
	}
	columnRow(c, t, enabled, locales.SettingsNotifyBefore(), locales.DurationSeconds(lead/1000), func() {
		on := notify
		sw := ui.Switch(c, &on).Label(locales.SettingsNotifyBefore())
		sw.Disabled(!enabled)
		if sw.Changed() {
			if mini {
				s.Schedule.Mini.Notify = on
			} else {
				s.Schedule.Long.Notify = on
			}
			w.opts.Touched()
		}
	})
}

func (w *Window) postponeRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled, mini bool) {
	postpone := s.Schedule.Mini.Postpone
	strict := s.Schedule.Mini.Strict
	if !mini {
		postpone = s.Schedule.Long.Postpone
		strict = s.Schedule.Long.Strict
	}
	desc := locales.SettingsPostponeOnce(postpone.TimeMs / 60_000)
	if strict {
		// Strict mode is the absence of an exit, not an error: the switch
		// grays out and the row says why.
		desc = locales.SettingsStrictCannotPostpone()
	}
	columnRow(c, t, enabled, locales.SettingsAllowPostpone(), desc, func() {
		on := postpone.Enabled
		sw := ui.Switch(c, &on).Label(locales.SettingsAllowPostpone())
		sw.Disabled(!enabled || strict)
		if sw.Changed() {
			if mini {
				s.Schedule.Mini.Postpone.Enabled = on
			} else {
				s.Schedule.Long.Postpone.Enabled = on
			}
			w.opts.Touched()
		}
	})
}

func (w *Window) waitFinishRow(c *ui.Context, t *ui.Theme, s *settings.Settings, enabled, mini bool) {
	columnRowLast(c, t, enabled, locales.SettingsWaitFinish(), locales.SettingsManualFinish(), func() {
		on := s.Schedule.Mini.ManualFinish
		if !mini {
			on = s.Schedule.Long.ManualFinish
		}
		sw := ui.Switch(c, &on).Label(locales.SettingsWaitFinish())
		sw.Disabled(!enabled)
		if sw.Changed() {
			if mini {
				s.Schedule.Mini.ManualFinish = on
			} else {
				s.Schedule.Long.ManualFinish = on
			}
			w.opts.Touched()
		}
	})
}

// strictSection draws strict mode: one help line and a switch per kind.
func (w *Window) strictSection(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	section(c, t, locales.SettingsStrictMode(), func() {
		ui.Row(c).Gap(20).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, locales.SettingsStrictMode()).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold()
				ui.Text(c, locales.SettingsStrictHelp()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
					TextColor(t.TextMuted).Margin(2, 0, 0, 0)
			})
			ui.Row(c).Gap(18).AlignItems(ui.Center).Children(func() {
				w.strictSwitch(c, t, s, true)
				w.strictSwitch(c, t, s, false)
			})
		})
	})
}

func (w *Window) strictSwitch(c *ui.Context, t *ui.Theme, s *settings.Settings, mini bool) {
	ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
		label := locales.ShortMini()
		on := s.Schedule.Mini.Strict
		if !mini {
			label = locales.ShortLong()
			on = s.Schedule.Long.Strict
		}
		ui.Text(c, label).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted)
		sw := ui.Switch(c, &on).Label(label)
		if sw.Changed() {
			if mini {
				s.Schedule.Mini.Strict = on
			} else {
				s.Schedule.Long.Strict = on
			}
			w.opts.Touched()
		}
	})
}

// healthRow is the break health switch.
func (w *Window) healthRow(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	section(c, t, locales.SettingsHealth(), func() {
		row(c, t, locales.SettingsHealth(), locales.SettingsHealthHelp(), func() {
			on := s.Health.Mode
			sw := ui.Switch(c, &on).Label(locales.SettingsHealth())
			if sw.Changed() {
				s.Health.Mode = on
				w.opts.Touched()
			}
		})
	})
}

const maxSkipPeriods = 4

// skipSection edits the periods that hold breaks back.
func (w *Window) skipSection(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	periods := s.Schedule.SkipPeriods
	enabled := s.Schedule.SkipPeriodsEnabled
	ui.Column(c).Children(func() {
		ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, locales.SettingsSkipPeriods()).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold()
				ui.Text(c, locales.SettingsSkipPeriodsHelp()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
					TextColor(t.TextMuted).Margin(2, 0, 0, 0)
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, locales.SettingsSkipEnable()).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
					TextColor(t.TextMuted)
				on := enabled
				sw := ui.Switch(c, &on).Label(locales.SettingsSkipEnablePeriods())
				if sw.Changed() {
					s.Schedule.SkipPeriodsEnabled = on
					w.opts.Touched()
				}
				add := addButton(c, t, locales.SettingsSkipAdd())
				add.Disabled(!enabled || len(periods) >= maxSkipPeriods)
				if add.Clicked() && enabled && len(periods) < maxSkipPeriods {
					s.Schedule.SkipPeriods = append(periods, settings.SkipPeriod{
						Enabled: true, Start: "09:00", End: "10:00",
					})
					w.clearSkipDrafts()
					w.opts.Touched()
				}
			})
		})

		remove := -1
		for i := range periods {
			w.skipPeriodRow(c, t, &periods[i], i, !enabled, &remove)
		}
		if remove >= 0 && remove < len(periods) {
			s.Schedule.SkipPeriods = slices.Delete(periods, remove, remove+1)
			w.clearSkipDrafts()
			w.opts.Touched()
		}
		w.skipStatus(c, t, s)
	})
}

// skipPeriodRow draws the times, weekdays and controls of one period.
func (w *Window) skipPeriodRow(c *ui.Context, t *ui.Theme, p *settings.SkipPeriod, i int, disabled bool, remove *int) {
	e := ui.Column(c).FillWidth().MinHeight(72).Gap(6).Padding(8, 0).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border)
	if disabled {
		e.Disabled(true)
	}
	e.Children(func() {
		ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).Gap(8).AlignItems(ui.Center).Children(func() {
				w.timePicker.View(c, t, fmt.Sprintf("skip-%d-start", i), locales.SettingsSkipStart(),
					p.Start, p.End, disabled, func(value string) {
						p.Start = value
						w.opts.Touched()
					})
				ui.Text(c, "–").FontSize(theme.Px(c, 12)).FixedLineHeight(theme.Px(c, 17)).TextColor(t.TextMuted)
				w.timePicker.View(c, t, fmt.Sprintf("skip-%d-end", i), locales.SettingsSkipEnd(),
					p.End, p.Start, disabled, func(value string) {
						p.End = value
						w.opts.Touched()
					})
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				for day := 1; day <= 7; day++ {
					w.skipDayToggle(c, t, p, day, disabled)
				}
			})
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				on := p.Enabled
				sw := ui.Switch(c, &on).Label(locales.SettingsSkipPeriodSwitch(p.Start, p.End))
				sw.Disabled(disabled)
				if sw.Changed() && !disabled {
					p.Enabled = on
					w.opts.Touched()
				}
				button := removeButton(c, t, locales.SettingsSkipRemove()).
					Description(locales.SettingsSkipRemovePeriod(p.Start, p.End))
				button.Disabled(disabled)
				if button.Clicked() && !disabled {
					*remove = i
				}
			})
		})
		ui.Text(c, skipPeriodDescription(p)).FontSize(theme.Px(c, 11)).
			FixedLineHeight(theme.Px(c, 16)).TextColor(t.TextMuted).Margin(2, 0, 0, 0)
	})
}

// clearSkipDrafts drops edits that no longer name the same row.
func (w *Window) clearSkipDrafts() {
	w.timePicker.Clear()
	for key := range w.texts {
		if strings.HasPrefix(key, "skip-") {
			delete(w.texts, key)
		}
	}
}

// skipDayToggle is one weekday dot of a period.
func (w *Window) skipDayToggle(c *ui.Context, t *ui.Theme, p *settings.SkipPeriod, day int, disabled bool) {
	on := slices.Contains(skipEffectiveDays(p.Days), day)
	fg, bg, border := t.TextMuted, t.Background, t.Border
	if on {
		fg, bg, border = t.Accent, t.Selection, t.Accent.Alpha(0.35)
	}
	toggle := ui.ToggleBase(c, &on).Size(24, 24).Radius(6).Border(1, border).
		Background(bg).Label(skipDayLabel(day))
	if disabled {
		toggle.Disabled(true)
	}
	toggle.Children(func() {
		ui.Text(c, skipDayLabel(day)).FontSize(theme.Px(c, 10)).
			FixedLineHeight(theme.Px(c, 14)).TextColor(fg)
	})
	if toggle.Changed() && !disabled {
		setSkipDay(p, day, on)
		w.opts.Touched()
	}
}

// skipEffectiveDays treats an empty day list as every day.
func skipEffectiveDays(days []int) []int {
	if len(days) == 0 {
		return []int{1, 2, 3, 4, 5, 6, 7}
	}
	return days
}

// setSkipDay applies one dot, keeping all seven days as the empty list.
func setSkipDay(p *settings.SkipPeriod, day int, on bool) {
	current := skipEffectiveDays(p.Days)
	next := make([]int, 0, 7)
	for d := 1; d <= 7; d++ {
		selected := slices.Contains(current, d)
		if d == day {
			selected = on
		}
		if selected {
			next = append(next, d)
		}
	}
	if len(next) == 7 {
		next = nil
	}
	p.Days = next
}

func skipDayLabel(day int) string {
	switch day {
	case 1:
		return locales.SettingsSkipDayMon()
	case 2:
		return locales.SettingsSkipDayTue()
	case 3:
		return locales.SettingsSkipDayWed()
	case 4:
		return locales.SettingsSkipDayThu()
	case 5:
		return locales.SettingsSkipDayFri()
	case 6:
		return locales.SettingsSkipDaySat()
	default:
		return locales.SettingsSkipDaySun()
	}
}

// skipDaysText names the days of one period.
func skipDaysText(days []int) string {
	if len(days) == 0 {
		return locales.SettingsSkipEveryDay()
	}
	names := make([]string, 0, len(days))
	for d := 1; d <= 7; d++ {
		if slices.Contains(days, d) {
			names = append(names, skipDayLabel(d))
		}
	}
	if len(names) == 0 {
		return locales.SettingsSkipEveryDay()
	}
	return strings.Join(names, locales.SettingsSkipDaySeparator())
}

// skipPeriodDescription says when the period starts and ends.
func skipPeriodDescription(p *settings.SkipPeriod) string {
	start, ok := skipClockMinutes(p.Start)
	if !ok {
		return locales.SettingsSkipClockHint()
	}
	end, ok := skipClockMinutes(p.End)
	if !ok {
		return locales.SettingsSkipClockHint()
	}
	if start > end {
		return locales.SettingsSkipOvernight(skipClockLabel(start), skipClockLabel(end))
	}
	return skipDaysText(p.Days)
}

// skipWindow is one enabled period as skiptime sees it.
type skipWindow struct {
	period skiptime.Period
	end    int
}

// enabledSkipWindows converts the saved periods for skiptime.
func enabledSkipWindows(s *settings.Settings) []skipWindow {
	out := make([]skipWindow, 0, len(s.Schedule.SkipPeriods))
	for _, p := range s.Schedule.SkipPeriods {
		if !p.Enabled {
			continue
		}
		start, ok := skipClockMinutes(p.Start)
		if !ok {
			continue
		}
		end, ok := skipClockMinutes(p.End)
		if !ok || start == end {
			continue
		}
		var days uint8
		for _, d := range p.Days {
			if d >= 1 && d <= 7 {
				days |= 1 << (d - 1)
			}
		}
		out = append(out, skipWindow{
			period: skiptime.Period{StartMin: start, EndMin: end, Days: days},
			end:    end,
		})
	}
	return out
}

// skipStatus draws what the periods do at the current time.
func (w *Window) skipStatus(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	title, hint := w.skipStatusText(s)
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Margin(6, 0, 0, 0).Children(func() {
		ui.Text(c, title).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
			TextColor(t.Text).Grow(1)
		ui.Text(c, hint).FontSize(theme.Px(c, 11)).FixedLineHeight(theme.Px(c, 16)).
			TextColor(t.TextMuted)
	})
}

// skipStatusText uses skiptime for both the active and the next boundary.
func (w *Window) skipStatusText(s *settings.Settings) (string, string) {
	if !s.Schedule.SkipPeriodsEnabled {
		return locales.SettingsSkipStatusOff(), locales.SettingsSkipStatusOffHint()
	}
	windows := enabledSkipWindows(s)
	if len(windows) == 0 {
		return locales.SettingsSkipStatusEmpty(), locales.SettingsSkipStatusEmptyHint()
	}
	periods := make([]skiptime.Period, 0, len(windows))
	for _, win := range windows {
		periods = append(periods, win.period)
	}
	now := w.now()
	next := skiptime.NextChange(periods, now)
	if skiptime.Active(periods, now) {
		return locales.SettingsSkipStatusActive(skipClockAt(next)), locales.SettingsSkipStatusActiveHint()
	}
	if next.IsZero() {
		return locales.SettingsSkipStatusEmpty(), locales.SettingsSkipStatusEmptyHint()
	}
	end := locales.SettingsSkipNoTime()
	for i, win := range windows {
		if skiptime.NextChange(periods[i:i+1], now).Equal(next) {
			end = skipClockLabel(win.end)
			break
		}
	}
	return locales.SettingsSkipStatusNext(skipClockAt(next)), locales.SettingsSkipStatusNextHint(end)
}

func skipClockAt(t time.Time) string {
	if t.IsZero() {
		return locales.SettingsSkipNoTime()
	}
	return t.Format("15:04")
}
