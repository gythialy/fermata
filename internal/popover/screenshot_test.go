//go:build screenshots

package popover

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/fonts"
	"github.com/gythialy/fermata/locales"
)

// shotLocales are the languages the README and the documentation show: English
// writes docs/images and zh-Hans writes docs/images/zh-Hans.
var shotLocales = []struct {
	locale string
	dir    []string
}{
	{"en", []string{"..", "..", "docs", "images"}},
	{"zh-Hans", []string{"..", "..", "docs", "images", "zh-Hans"}},
}

// TestScreenshots writes the status popover used by the README and the
// documentation in both appearances, once per language. It is only built with
// the screenshots tag:
//
//	go test -tags screenshots -run TestScreenshots ./internal/popover
func TestScreenshots(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	for _, shot := range shotLocales {
		for _, dark := range []bool{false, true} {
			name, file := "light", "popover.png"
			if dark {
				name, file = "dark", "popover-dark.png"
			}
			t.Run(shot.locale+"/"+name, func(t *testing.T) {
				useLocale(t, shot.locale)
				out := filepath.Join(shot.dir...)
				if err := os.MkdirAll(out, 0o755); err != nil {
					t.Fatal(err)
				}
				opts := waitingLocalized()
				tt := ui.NewTester(func(c *ui.Context) { Show(c, opts) }, 320, 360)
				tt.SetScale(2)
				tt.SetDark(dark)
				tt.Frame()
				writePNG(t, tt.Image(), filepath.Join(out, file))
			})
		}
	}
}

// waitingLocalized is the waiting flyout in the current language, built the way
// internal/app builds it.
//
// waitingLocalized draws a flyout nobody would ever see. internal/app's
// remainingLabel writes a waiting break as minutes ("21m"); status.Duration is
// the breaking state's mm:ss form, so 21*time.Minute drew "21:00" here while
// every other waiting surface, including this package's own test, said "21m".
// The share was copied from that same test: 0.34 of a 25-minute gap leaves 16.5
// minutes, not the 21 the flyout claimed. Both are now the default rhythm four
// minutes in: 25-minute gap, 21 left, 0.16 through.
func waitingLocalized() Options {
	return Options{
		State:     locales.PopoverNextMini(),
		Remaining: "21m",
		Detail:    locales.MenuAfterMini(4),
		Share:     0.16,
		Actions: []Action{
			{Label: locales.PopoverTakeBreak(), Primary: true},
			{Label: locales.PopoverPause()},
		},
		Settings: func() {},
		Menu:     func() {},
		Close:    func() {},
	}
}

// useLocale draws the views in locale until the test ends.
func useLocale(t *testing.T, locale string) {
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
