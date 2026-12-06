//go:build screenshots

package welcome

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
)

// shotLocales are the languages the documentation shows. The first-run still
// is a reference image no page draws, so it goes to docs/media: GitHub Pages
// serves docs/ verbatim and the landing page never embeds it.
var shotLocales = []struct {
	locale string
	dir    []string
}{
	{"en", []string{"..", "..", "docs", "media"}},
	{"zh-Hans", []string{"..", "..", "docs", "media", "zh-Hans"}},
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

// TestScreenshots writes the first-run window used by the README and the
// documentation, once per language. It is only built with the screenshots tag:
//
//	go test -tags screenshots -run TestScreenshots ./internal/welcome
func TestScreenshots(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	for _, shot := range shotLocales {
		t.Run(shot.locale, func(t *testing.T) {
			useLocale(t, shot.locale)
			out := filepath.Join(shot.dir...)
			if err := os.MkdirAll(out, 0o755); err != nil {
				t.Fatal(err)
			}
			var started []bool
			w := newWindow(t, &started)
			w.opts.Idea = func() ideas.Idea { return shotPreviewIdeas[shot.locale] }
			tt := ui.NewTester(w.view, 800, 540)
			tt.SetScale(2)
			tt.Frame()
			writePNG(t, tt.Image(), filepath.Join(out, "welcome.png"))
		})
	}
}

// shotPreviewIdeas keep the narrow first-run and appearance previews on one
// line: the Chinese suggestion is shorter than the break window's draw.
var shotPreviewIdeas = map[string]ideas.Idea{
	"en":      {Text: "Look out a window until your eyes relax."},
	"zh-Hans": {Text: "停琴伫凉月，灭烛听归鸿。"},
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
