//go:build screenshots

package prefs

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/fonts"
	"github.com/gythialy/fermata/internal/ideas"
	"github.com/gythialy/fermata/internal/settings"
)

// shotLocales are the languages the README and the documentation show. Each
// still goes into docs/images (the page's screenshots) or docs/media (reference
// stills nothing embeds), under the language's own subdirectory: English at the
// top, zh-Hans below it.
type shotLocale struct {
	locale string
	sub    []string
}

var shotLocales = []shotLocale{
	{"en", nil},
	{"zh-Hans", []string{"zh-Hans"}},
}

// dir is where one language's shots of one kind go: kind is "images" for a
// still the page draws, "media" for a reference still it does not.
func (s shotLocale) dir(kind string) string {
	return filepath.Join(append([]string{"..", "..", "docs", kind}, s.sub...)...)
}

// shotIdeas are fixed suggestions per language, so re-running the target does
// not churn the images with a different draw.
var shotIdeas = map[string]struct{ mini, long ideas.Idea }{
	"en": {
		mini: ideas.Idea{Text: "Look out a window until your eyes relax."},
		long: ideas.Idea{Title: "Step away", Text: "Walk to a window and look at something far away."},
	},
	"zh-Hans": {
		mini: ideas.Idea{Text: "望向窗外，直到眼睛放松。"},
		long: ideas.Idea{Title: "离开一下", Text: "走到窗边，看看很远的地方。"},
	},
}

// TestScreenshots writes the four settings pages used by the README and the
// documentation, once per language. It is only built with the screenshots tag:
//
//	go test -tags screenshots -run TestScreenshots ./internal/prefs
func TestScreenshots(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	for _, shot := range shotLocales {
		t.Run(shot.locale, func(t *testing.T) {
			useShotLocale(t, shot.locale)
			w, _ := newWindow(t)
			w.opts.PreviewText = func() string { return shotPreviewIdeas[shot.locale].Text }
			w.opts.Settings().Schedule.SkipPeriodsEnabled = true
			w.opts.Settings().Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "20:00", End: "08:00"}}
			const appPath = "/Applications/Safari.app"
			w.opts.Settings().Presence.AppExclusions = []settings.AppExclusion{{
				Name: "Safari", AppID: "com.apple.Safari", AppPath: appPath,
				Commands: []string{"Safari"}, Rule: settings.RulePause, Active: true,
			}}
			// A cached failure keeps the fixture deterministic and shows the
			// generic icon without launching a system icon request.
			w.apps.failedIcons = map[string]bool{appPath: true}
			tt := ui.NewTester(w.view, 800, 720)
			for _, page := range []struct {
				section, name, into string
			}{
				{SectionGeneral, "settings-general.png", "images"},
				{SectionSchedule, "settings-schedule.png", "images"},
				{SectionAppearance, "settings-appearance.png", "images"},
				// The About page is a reference still: nothing on the site embeds
				// it, and docs/ is published verbatim, so it lives in media/ where
				// it does not ship with the page.
				{SectionAbout, "settings-about.png", "media"},
			} {
				w.section = page.section
				height := 720
				if page.section == SectionSchedule {
					// Include both exception child sections in the documentation
					// fixture instead of cropping them below the normal window.
					height = 1200
				}
				tt.SetSize(800, height)
				tt.SetScale(2)
				tt.Frame()
				dest := shot.dir(page.into)
				if err := os.MkdirAll(dest, 0o755); err != nil {
					t.Fatal(err)
				}
				writePNG(t, tt.Image(), filepath.Join(dest, page.name))
			}
		})
	}
}

// shotPreviewIdeas keep the narrow first-run and appearance previews on one
// line: the Chinese suggestion is shorter than the break window's draw.
var shotPreviewIdeas = map[string]ideas.Idea{
	"en":      {Text: "Look out a window until your eyes relax."},
	"zh-Hans": {Text: "停琴伫凉月，灭烛听归鸿。"},
}

// useShotLocale draws the views in locale until the test ends.
func useShotLocale(t *testing.T, locale string) {
	t.Helper()
	i18n.SetLocaleFunc(func() string { return locale })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
}

// writePNG writes img to path.
func writePNG(t *testing.T, img image.Image, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
