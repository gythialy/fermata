package prefs

import (
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/settings"
	"github.com/gythialy/fermata/internal/theme"
	"github.com/gythialy/fermata/locales"
)

// rhythmRow draws the one-line summary of the current rhythm under the
// Schedule page: what the user would otherwise have to work out from ten
// steppers. The canvas has it (`.summary` with two chips); without it the page
// states the parts but never the whole.
func (w *Window) rhythmRow(c *ui.Context, t *ui.Theme, s *settings.Settings) {
	line, miniChip, longChip := rhythmText(s)
	if line == "" {
		return
	}
	box := ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Padding(8, 0, 0, 0).Margin(8, 0, 0, 0)
	box.Children(func() {
		ui.Text(c, line).FontSize(theme.Px(c, 13)).FixedLineHeight(theme.Px(c, 19)).Bold().
			TextColor(t.Text).MaxLines(2).Grow(1)
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			if miniChip != "" {
				chip(c, t, miniChip, false)
			}
			// The canvas separates the two chips with one faint dot; it is the
			// summary's own way of saying "and then".
			if miniChip != "" && longChip != "" {
				ui.Text(c, "·").FontSize(theme.Px(c, 10)).FixedLineHeight(theme.Px(c, 14)).TextColor(t.TextMuted)
			}
			if longChip != "" {
				chip(c, t, longChip, true)
			}
		})
	})
}

// chip is one of the summary's two pills: the mini rhythm reads on the success
// colour, the long one on the break field's own pine.
func chip(c *ui.Context, t *ui.Theme, text string, long bool) {
	fg, bg := theme.SuccessLight, theme.ChipMiniLight
	if t.Dark {
		fg, bg = theme.SuccessDark, theme.ChipMiniDark
	}
	if long {
		fg, bg = theme.BackgroundLight, theme.ChipLongLight
		if t.Dark {
			fg, bg = theme.OnSurfaceDark, theme.ChipLongDark
		}
	}
	ui.Text(c, text).FontSize(theme.Px(c, 10)).FixedLineHeight(theme.Px(c, 14)).
		TextColor(fg).Background(bg).Radius(4).Padding(3, 5)
}

// rhythmText is the summary line and its chips for s. It is a pure function of
// the settings, so the three arrangements (both kinds, mini only, long only)
// are testable without a window.
func rhythmText(s *settings.Settings) (line, miniChip, longChip string) {
	mini, long := s.Schedule.Mini, s.Schedule.Long
	miniMin := mini.DurationMs / 60_000
	longMin := long.DurationMs / 60_000
	intervalMin := mini.IntervalMs / 60_000
	nth := long.EveryNBreaks + 1

	switch {
	case mini.Enabled && long.Enabled:
		line = locales.SettingsRhythmSummary(intervalMin, miniMin, locales.Ordinal(nth), longMin)
		miniChip = locales.SettingsRhythmChipMini(miniMin, long.EveryNBreaks)
		longChip = locales.SettingsRhythmChipLong(longMin)
	case mini.Enabled:
		line = locales.SettingsRhythmOnlyMini(intervalMin, miniMin)
		miniChip = locales.SettingsRhythmChipMini(miniMin, long.EveryNBreaks)
	case long.Enabled:
		line = locales.SettingsRhythmOnlyLong(longMin, long.IntervalMs/60_000)
		longChip = locales.SettingsRhythmChipLong(longMin)
	}
	return line, miniChip, longChip
}
