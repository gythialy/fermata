package prefs

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/presence"
	"github.com/gythialy/fermata/internal/settings"
	"github.com/gythialy/fermata/internal/theme"
)

func appPickerWindow(t *testing.T) (*Window, *fake) {
	t.Helper()
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "20:00", End: "08:00"}}
	f.settings.Presence.AppExclusions = []settings.AppExclusion{{
		Name: "Safari", Commands: []string{"Safari"}, Rule: settings.RulePause, Active: true,
	}}
	return w, f
}

func TestAppPickerLoadingState(t *testing.T) {
	w, _ := appPickerWindow(t)
	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	updates := make(chan func(), 1)
	w.opts.InstalledApps = func() ([]presence.InstalledApp, error) {
		close(started)
		<-release
		return nil, nil
	}
	w.opts.Publish = func(fn func()) { updates <- fn }
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()
	press(t, tt, namedAccess(t, tt, ui.RoleMenuButton, "Choose app"))

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("the app picker did not start loading installed apps")
	}
	if !tt.HasText("Loading installed apps…") {
		t.Fatalf("the loading state is missing: %v", tt.Texts())
	}
	if item := namedAccess(t, tt, ui.RoleMenuItem, "Loading installed apps…"); !item.Disabled {
		t.Error("the loading item can be chosen")
	}

	close(release)
	nextPublish(t, updates)()
	tt.Frame()
	if !tt.HasText("No installed apps found. Enter a process manually.") {
		t.Errorf("the empty state did not replace loading: %v", tt.Texts())
	}
}

func TestAppPickerErrorAndEmptyStates(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{
			name: "error",
			err:  errors.New("launcher unavailable"),
			want: "Installed apps are unavailable. Enter a process manually.",
		},
		{
			name: "empty",
			want: "No installed apps found. Enter a process manually.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := appPickerWindow(t)
			updates := make(chan func(), 1)
			w.opts.InstalledApps = func() ([]presence.InstalledApp, error) { return nil, tc.err }
			w.opts.Publish = func(fn func()) { updates <- fn }
			tt := ui.NewTester(w.view, 800, 1200)
			tt.Frame()
			nextPublish(t, updates)()
			tt.Frame()
			press(t, tt, namedAccess(t, tt, ui.RoleMenuButton, "Choose app"))

			if !tt.HasText(tc.want) {
				t.Fatalf("missing %q in %v", tc.want, tt.Texts())
			}
			if item := namedAccess(t, tt, ui.RoleMenuItem, tc.want); !item.Disabled {
				t.Errorf("%q can be chosen", tc.want)
			}
		})
	}
}

func TestAppIconFailuresUseFallbackWithoutRetry(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		err  error
	}{
		{name: "read error", err: errors.New("icon unavailable")},
		{name: "invalid image", data: []byte("not an image")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, _ := newWindow(t)
			const path = "/Applications/Example.app"
			var calls atomic.Int32
			updates := make(chan func(), 1)
			w.opts.AppIcon = func(string, int) ([]byte, error) {
				calls.Add(1)
				return tc.data, tc.err
			}
			w.opts.Publish = func(fn func()) { updates <- fn }

			w.ensureAppIcon(path)
			assertFallbackAppIcon(t, w, path)
			nextPublish(t, updates)()
			assertFallbackAppIcon(t, w, path)
			if !w.apps.failedIcons[path] {
				t.Error("the failed icon was not remembered")
			}
			w.ensureAppIcon(path)
			if got := calls.Load(); got != 1 {
				t.Errorf("AppIcon called %d times, want one cached failure", got)
			}
		})
	}
}

func TestLoadedAppIconReplacesFallback(t *testing.T) {
	w, _ := newWindow(t)
	const path = "/Applications/Example.app"
	var data bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			img.SetRGBA(x, y, color.RGBA{R: 240, G: 70, B: 50, A: 255})
		}
	}
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	updates := make(chan func(), 1)
	w.opts.AppIcon = func(string, int) ([]byte, error) { return data.Bytes(), nil }
	w.opts.Publish = func(fn func()) { updates <- fn }

	before := appIconImage(t, w, path)
	w.ensureAppIcon(path)
	nextPublish(t, updates)()
	if w.appImage(path) == nil {
		t.Fatal("the decoded app icon was not cached")
	}
	after := appIconImage(t, w, path)
	if bytes.Equal(before.Pix, after.Pix) {
		t.Error("the loaded app icon did not replace the fallback")
	}
	if !hasVisiblePixels(after) {
		t.Error("the loaded app icon was not drawn")
	}
}

func TestCloseResetsAppLoadState(t *testing.T) {
	w, _ := newWindow(t)
	w.apps.state = appLoading
	w.apps.loadingIcons = map[string]bool{"/Applications/Example.app": true}
	w.Close()
	if w.apps.state != appIdle {
		t.Errorf("state after Close = %v, want idle", w.apps.state)
	}
	if len(w.apps.loadingIcons) != 0 {
		t.Errorf("icon loads survived Close: %v", w.apps.loadingIcons)
	}
	request := w.apps.generation
	w.applyInstalledApps(request-1, []presence.InstalledApp{{Name: "Stale"}}, nil)
	if len(w.apps.apps) != 0 {
		t.Errorf("a stale app list survived Close: %v", w.apps.apps)
	}
}

func TestNewDefaultsPublishCallback(t *testing.T) {
	w := New(Options{})
	if w.opts.Publish == nil {
		t.Fatal("New did not provide the UI publish callback")
	}
}

func TestPublishUsesDedicatedCallback(t *testing.T) {
	updateCalls := 0
	publishCalls := 0
	w := New(Options{
		Update: func() (string, string) {
			updateCalls++
			return "1.2.4", "https://example.com/release"
		},
		Publish: func(fn func()) {
			publishCalls++
			fn()
		},
	})
	w.publish(nil, func() {})
	if updateCalls != 0 {
		t.Error("publishing a UI update called the release checker")
	}
	if publishCalls != 1 {
		t.Errorf("Publish called %d times, want once", publishCalls)
	}
	if version, url := w.opts.Update(); version != "1.2.4" || url != "https://example.com/release" {
		t.Errorf("release callback = %q, %q", version, url)
	}
}

func nextPublish(t *testing.T, updates <-chan func()) func() {
	t.Helper()
	select {
	case fn := <-updates:
		return fn
	case <-time.After(2 * time.Second):
		t.Fatal("the asynchronous result was not published")
		return nil
	}
}

func assertFallbackAppIcon(t *testing.T, w *Window, path string) {
	t.Helper()
	actual := appIconImage(t, w, path)
	expected := ui.NewTester(func(c *ui.Context) {
		t := theme.Apply(c)
		ui.Icon(c, fallbackAppIcon).Size(18, 18).TextColor(t.TextMuted).Role(ui.RoleNone)
	}, 24, 24)
	expected.Frame()
	if !hasVisiblePixels(expected.Image()) {
		t.Fatal("the fallback icon did not render")
	}
	if !bytes.Equal(actual.Pix, expected.Image().Pix) {
		t.Error("the app picker did not draw its fallback icon")
	}
}

func appIconImage(t *testing.T, w *Window, path string) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		w.appIconView(c, theme.Apply(c), path, 18)
	}, 24, 24)
	tt.Frame()
	return tt.Image()
}

func hasVisiblePixels(img *image.RGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return true
		}
	}
	return false
}
