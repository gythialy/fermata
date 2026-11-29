package prefs

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/settings"
)

type fake struct {
	settings *settings.Settings
	touched  int
	resets   int
	previews []string
}

func newWindow(t *testing.T) (*Window, *fake) {
	t.Helper()
	f := &fake{settings: func() *settings.Settings { s := settings.Default(); s.FirstRun = false; return &s }()}
	w := New(Options{
		Settings:          func() *settings.Settings { return f.settings },
		Touched:           func() { f.touched++ },
		Reset:             func() { f.resets++ },
		PreviewSound:      func(name string) { f.previews = append(f.previews, name) },
		Dark:              func() bool { return false },
		Clock:             func(time.Time) string { return "14:32" },
		Now:               func() time.Time { return time.Date(2025, 6, 2, 10, 7, 0, 0, time.Local) },
		FocusAvailable:    func() bool { return true },
		ProcessesReadable: func() bool { return true },
		Version:           func() (string, string) { return "0.1.0", "1" },
		Update:            func() (string, string) { return "", "" },
		Website:           "https://example.com",
		Source:            "https://example.com",
		Issues:            "https://example.com",
		PreviewText:       func() string { return "Look out a window until your eyes relax." },
	})
	return w, f
}

// click presses the control whose accessible name is name.
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == name {
			tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			tt.Frame()
			return
		}
	}
	t.Fatalf("%q is not a button in %v", name, tt.Texts())
}

func TestGeneralPage(t *testing.T) {
	w, f := newWindow(t)
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	want := []string{
		"General", "Start at login", "Language",
		"Pause when away", "Wait while typing",
		"Show on all displays", "Fill the screen", "App exclusions",
	}
	// The tray offers no title on Windows, and the row says so.
	if runtime.GOOS == "windows" {
		want = append(want, "Tray icon")
	} else {
		want = append(want, "Menu bar")
	}
	if runtime.GOOS == "darwin" {
		// Only macOS reads the foreground window's bounds.
		want = append(want, "Wait for fullscreen apps")
	}
	for _, text := range want {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %v", text, tt.Texts())
		}
	}
	_ = f
}

// TestEverySwitchIsNamed: assistive technology announces a switch by its
// name; unnamed, it reads "switch" with no subject, and automation has
// nothing to address but an ID that changes with the frame.
func TestEverySwitchIsNamed(t *testing.T) {
	for _, section := range []string{SectionGeneral, SectionSchedule, SectionAppearance, SectionAbout} {
		w, _ := newWindow(t)
		w.section = section
		tt := ui.NewTester(w.view, 800, 720)
		tt.Frame()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleSwitch && a.Name == "" {
				t.Errorf("%s: a switch at %v has no name", section, a.Bounds)
			}
		}
	}
}

// TestExclusionsHiddenWhenProcessesUnreadable: a rule that can never match is
// worse than no rule, so the section goes away where the app cannot list
// processes.
func TestExclusionsHiddenWhenProcessesUnreadable(t *testing.T) {
	w, _ := newWindow(t)
	w.opts.ProcessesReadable = func() bool { return false }
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if tt.HasText("App exclusions") {
		t.Errorf("exclusions are offered although processes cannot be listed: %v", tt.Texts())
	}
}

func TestFocusRowIsHiddenWhenUnreadable(t *testing.T) {
	w, _ := newWindow(t)
	w.opts.FocusAvailable = func() bool { return false }
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if tt.HasText("Pause during Focus") {
		t.Errorf("Focus is offered although it cannot be read: %v", tt.Texts())
	}
}

func TestSchedulePage(t *testing.T) {
	w, f := newWindow(t)
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	click(t, tt, "Schedule")
	for _, text := range []string{
		"Mini breaks", "Long breaks", "Break for", "Every",
		"Notify before", "Allow postpone", "Wait for me to finish",
		"Strict mode", "Break health",
	} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %v", text, tt.Texts())
		}
	}
	if !tt.HasText("min") {
		t.Errorf("the time fields do not show their unit: %v", tt.Texts())
	}
	_ = f
}

func TestAppearancePage(t *testing.T) {
	w, _ := newWindow(t)
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	click(t, tt, "Appearance")
	for _, text := range []string{
		"BREAK FIELD", "Pine", "Ink", "Oxblood", "Slate", "Sand", "Paper",
		"Custom…", "SOUNDS", "Start", "End", "Volume", "Mute all sounds",
	} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %v", text, tt.Texts())
		}
	}
	if !tt.HasText("Look out a window until your eyes relax.") {
		t.Errorf("the preview is missing: %v", tt.Texts())
	}
}

func TestSoundControlsShareFixedColumn(t *testing.T) {
	w, _ := newWindow(t)
	w.section = SectionAppearance
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()

	heading, ok := tt.Find("SOUNDS")
	if !ok {
		t.Fatal("Sounds heading is missing")
	}
	startLabel, ok := tt.Find("Start")
	if !ok {
		t.Fatal("Start label is missing")
	}
	if d := heading.X - startLabel.X; d < -0.5 || d > 0.5 {
		t.Errorf("Sounds heading is offset from Start by %.1f pt", d)
	}

	startSelect := namedAccess(t, tt, ui.RolePopUpButton, "Start")
	endSelect := namedAccess(t, tt, ui.RolePopUpButton, "End")
	startPreview := namedAccess(t, tt, ui.RoleButton, "Preview start sound")
	endPreview := namedAccess(t, tt, ui.RoleButton, "Preview end sound")
	near := func(got, want float32) bool {
		d := got - want
		return d >= -0.5 && d <= 0.5
	}

	if !near(startSelect.Bounds.X, endSelect.Bounds.X) {
		t.Errorf("sound selects start at different edges: %v and %v", startSelect.Bounds, endSelect.Bounds)
	}
	if !near(startPreview.Bounds.X, endPreview.Bounds.X) || !near(startPreview.Bounds.W, endPreview.Bounds.W) ||
		!near(startPreview.Bounds.H, endPreview.Bounds.H) {
		t.Errorf("preview bounds differ: %v and %v", startPreview.Bounds, endPreview.Bounds)
	}
	for _, pair := range []struct {
		name       string
		selectBox  ui.Rect
		previewBox ui.Rect
	}{
		{"Start", startSelect.Bounds, startPreview.Bounds},
		{"End", endSelect.Bounds, endPreview.Bounds},
	} {
		if !near(pair.selectBox.W, 132) {
			t.Errorf("%s select width = %.1f, want 132", pair.name, pair.selectBox.W)
		}
		if !near(pair.previewBox.W, 40) || !near(pair.previewBox.H, 40) {
			t.Errorf("%s preview size = %.1f×%.1f, want 40×40", pair.name, pair.previewBox.W, pair.previewBox.H)
		}
		if gap := pair.previewBox.X - (pair.selectBox.X + pair.selectBox.W); !near(gap, 8) {
			t.Errorf("%s preview gap = %.1f, want 8", pair.name, gap)
		}
		if width := pair.previewBox.X + pair.previewBox.W - pair.selectBox.X; !near(width, 180) {
			t.Errorf("%s control column = %.1f, want 180", pair.name, width)
		}
		if !near(pair.previewBox.Y+pair.previewBox.H/2, pair.selectBox.Y+pair.selectBox.H/2) {
			t.Errorf("%s preview is not centered with its select", pair.name)
		}
	}

	columnLeft := startSelect.Bounds.X
	columnRight := startPreview.Bounds.X + startPreview.Bounds.W
	volume := namedAccess(t, tt, ui.RoleSlider, "Volume")
	value := namedAccess(t, tt, ui.RoleText, "100%")
	if !near(volume.Bounds.X, columnLeft) || !near(volume.Bounds.W, 126) {
		t.Errorf("volume slider bounds = %v, want x %.1f and width 126", volume.Bounds, columnLeft)
	}
	if !near(value.Bounds.W, 44) {
		t.Errorf("volume value width = %.1f, want 44", value.Bounds.W)
	}
	if gap := value.Bounds.X - (volume.Bounds.X + volume.Bounds.W); !near(gap, 10) {
		t.Errorf("volume value gap = %.1f, want 10", gap)
	}
	if !near(value.Bounds.X+value.Bounds.W, columnRight) {
		t.Errorf("volume value right edge = %.1f, want %.1f", value.Bounds.X+value.Bounds.W, columnRight)
	}
	mute := namedAccess(t, tt, ui.RoleSwitch, "Mute all sounds")
	if !near(mute.Bounds.X+mute.Bounds.W, columnRight) {
		t.Errorf("mute switch right edge = %.1f, want %.1f", mute.Bounds.X+mute.Bounds.W, columnRight)
	}
}

func TestSoundPreviewsUseSelectedMiniSounds(t *testing.T) {
	w, f := newWindow(t)
	f.settings.Sound.MiniStart = settings.SoundWindChime
	f.settings.Sound.LongStart = settings.SoundTicToc
	f.settings.Sound.MiniEnd = settings.SoundReverie
	f.settings.Sound.LongEnd = settings.SoundSilence
	w.section = SectionAppearance
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()

	press(t, tt, namedAccess(t, tt, ui.RoleButton, "Preview start sound"))
	press(t, tt, namedAccess(t, tt, ui.RoleButton, "Preview end sound"))
	want := []string{settings.SoundWindChime, settings.SoundReverie}
	if !slices.Equal(f.previews, want) {
		t.Errorf("previewed sounds = %v, want %v", f.previews, want)
	}
}

func TestSoundPreviewsAreDisabledWhenMuted(t *testing.T) {
	w, f := newWindow(t)
	f.settings.Sound.Muted = true
	w.section = SectionAppearance
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()

	for _, name := range []string{"Preview start sound", "Preview end sound"} {
		preview := namedAccess(t, tt, ui.RoleButton, name)
		if !preview.Disabled {
			t.Errorf("%s is enabled while muted", name)
		}
		press(t, tt, preview)
	}
	if len(f.previews) != 0 {
		t.Errorf("muted previews played %v", f.previews)
	}
}

func TestSoundPreviewTooltips(t *testing.T) {
	w, _ := newWindow(t)
	w.section = SectionAppearance
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()

	for _, name := range []string{"Preview start sound", "Preview end sound"} {
		preview := namedAccess(t, tt, ui.RoleButton, name)
		tt.Move(preview.Bounds.X+preview.Bounds.W/2, preview.Bounds.Y+preview.Bounds.H/2)
		tt.Advance(700 * time.Millisecond)
		if !tt.HasText(name) {
			t.Errorf("%s has no tooltip", name)
		}
		tt.Move(0, 0)
		tt.Advance(time.Second)
	}
}

func TestAboutPage(t *testing.T) {
	w, f := newWindow(t)
	w.opts.Website = "https://gythialy.github.io/fermata/"
	w.opts.Source = "https://github.com/gythialy/fermata"
	w.opts.Issues = "https://github.com/gythialy/fermata/issues/new"
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	click(t, tt, "About")
	for _, text := range []string{
		"Fermata", "A held note in the workday.", "Version 0.1.0 (build 1)",
		"Inspired by Stretchly. Fermata is MIT licensed.", "Website", "Source code",
		"Report an issue", "Restore Defaults…",
	} {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %v", text, tt.Texts())
		}
	}
	for i, link := range []struct {
		name string
		url  string
	}{
		{"Website", "https://gythialy.github.io/fermata/"},
		{"Source code", "https://github.com/gythialy/fermata"},
		{"Stretchly", "https://github.com/hovancik/stretchly"},
		{"Report an issue", "https://github.com/gythialy/fermata/issues/new"},
	} {
		press(t, tt, namedAccess(t, tt, ui.RoleLink, link.name))
		urls := tt.OpenedURLs()
		if len(urls) != i+1 || urls[i] != link.url {
			t.Errorf("after clicking %s, opened URLs = %v, want %s at index %d", link.name, urls, link.url, i)
		}
	}
	_ = f
}

func TestAboutStretchlyLinkPreservesLocalization(t *testing.T) {
	w, _ := newWindow(t)
	w.section = SectionAbout
	tt := ui.NewTester(w.view, 800, 720)
	useLocale(t, tt, "zh-Hans")
	tt.Frame()

	if !containsText(tt, "灵感来自 Stretchly。停琴以 MIT 许可发布。") {
		t.Errorf("the localized About sentence is wrong: %v", tt.Texts())
	}
	press(t, tt, namedAccess(t, tt, ui.RoleLink, "Stretchly"))
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{"https://github.com/hovancik/stretchly"}) {
		t.Errorf("opened URLs = %v, want the Stretchly repository", got)
	}
}

func TestPagesFitTheSmallestWindow(t *testing.T) {
	w, _ := newWindow(t)
	tt := ui.NewTester(w.view, 760, 560)
	tt.Frame()
	for _, page := range []string{"General", "Schedule", "Appearance", "About"} {
		click(t, tt, page)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("%s keeps asking for frames", page)
		}
	}
}

func TestMinimizeColumns(t *testing.T) {
	// The page must not clip its title even at the minimum size.
	w, _ := newWindow(t)
	tt := ui.NewTester(w.view, 760, 560)
	tt.Frame()
	box, ok := tt.Find("General")
	if !ok {
		t.Fatal("the title is missing")
	}
	if box.Y+box.H > 560 {
		t.Errorf("the title is below the window: %+v", box)
	}
}

// TestScheduleSteppersAlign guards the long break's "Every N mini breaks"
// row: its stepper must end at the same right edge as the row above, while
// the words "mini breaks" sit under the label.
func TestScheduleSteppersAlign(t *testing.T) {
	w, _ := newWindow(t)
	w.section = SectionSchedule
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	var right []float32
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Description == "Increase" {
			right = append(right, a.Bounds.X+a.Bounds.W)
		}

	}
	if len(right) != 4 {
		t.Fatalf("found %d steppers, want 4: %v", len(right), right)
	}
	slices.Sort(right)
	for i := 0; i < len(right); i += 2 {
		if d := right[i+1] - right[i]; d > 0.5 {
			t.Errorf("stepper right edges differ by %.1f pt: %v", d, right)
		}
	}
}

func TestStrictModeExplainsWhyPostponeIsOff(t *testing.T) {
	w, f := newWindow(t)
	f.settings.Schedule.Mini.Strict = true
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	click(t, tt, "Schedule")
	if text := strings.Join(tt.Texts(), "\n"); !strings.Contains(text, "Strict mode cannot postpone.") {
		t.Errorf("the postpone row does not explain strict mode: %v", tt.Texts())
	}
}

// namedAccess finds one control by its accessible role and name.
func namedAccess(t *testing.T, tt *ui.Tester, role ui.Role, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("%v %q is missing from %v", role, name, tt.Texts())
	}
	return a
}

// press clicks the center of a control and settles the frame it rebuilds.
func press(t *testing.T, tt *ui.Tester, a ui.AccessInfo) {
	t.Helper()
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	tt.Frame()
}

// useLocale switches both the catalogs and the tester's text shaping.
func useLocale(t *testing.T, tt *ui.Tester, tag string) {
	t.Helper()
	i18n.SetLocaleFunc(func() string { return tag })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
	tt.SetLocale(tag)
}

func containsText(tt *ui.Tester, parts ...string) bool {
	text := strings.Join(tt.Texts(), "\n")
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}

// TestSkipPeriodsDisabledWhenMasterOff keeps the saved data but takes every
// period control away while the master switch is off.
func TestSkipPeriodsDisabledWhenMasterOff(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "Skip periods", "Enable", "+ Add period",
		"Skip periods are off", "Your settings are kept and apply when enabled") {
		t.Errorf("the off state is not explained: %v", tt.Texts())
	}
	for _, ctl := range []struct {
		role ui.Role
		name string
	}{
		{ui.RoleButton, "+ Add period"},
		{ui.RoleStepper, "Start time hours"},
		{ui.RoleStepper, "Start time minutes"},
		{ui.RoleStepper, "End time hours"},
		{ui.RoleStepper, "End time minutes"},
		{ui.RoleToggleButton, "Mon"},
		{ui.RoleToggleButton, "Sun"},
		{ui.RoleSwitch, "Enable 09:00 to 10:00 period"},
		{ui.RoleButton, "Remove"},
	} {
		if a := namedAccess(t, tt, ctl.role, ctl.name); !a.Disabled {
			t.Errorf("%v %q is enabled while skip periods are off", ctl.role, ctl.name)
		}
	}
	master := namedAccess(t, tt, ui.RoleSwitch, "Enable skip periods")
	if master.Disabled || master.Checked {
		t.Errorf("the master switch should be on and enabled: %+v", master)
	}
	press(t, tt, master)
	if !f.settings.Schedule.SkipPeriodsEnabled {
		t.Error("the master switch did not turn skip periods on")
	}
	if len(f.settings.Schedule.SkipPeriods) != 1 {
		t.Errorf("the saved period was lost: %+v", f.settings.Schedule.SkipPeriods)
	}
	if a := namedAccess(t, tt, ui.RoleButton, "+ Add period"); a.Disabled {
		t.Error("Add stays disabled after enabling skip periods")
	}
}

// TestSkipPeriodsEmptyAndLimit covers the empty state and the four-period cap.
func TestSkipPeriodsEmptyAndLimit(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "No enabled skip periods", "Add a period to turn this on") {
		t.Errorf("the empty state is missing: %v", tt.Texts())
	}
	add := namedAccess(t, tt, ui.RoleButton, "+ Add period")
	if add.Disabled {
		t.Fatal("Add is disabled with no periods")
	}
	press(t, tt, add)
	if len(f.settings.Schedule.SkipPeriods) != 1 {
		t.Fatalf("Add did not append a period: %+v", f.settings.Schedule.SkipPeriods)
	}
	if f.touched == 0 {
		t.Error("Add did not touch the settings")
	}

	for i := 1; i < maxSkipPeriods; i++ {
		f.settings.Schedule.SkipPeriods = append(f.settings.Schedule.SkipPeriods,
			settings.SkipPeriod{Enabled: true, Start: "10:00", End: "11:00"})
	}
	tt.Frame()
	if a := namedAccess(t, tt, ui.RoleButton, "+ Add period"); !a.Disabled {
		t.Error("Add is still enabled at the four-period limit")
	}
	if got := len(tt.AccessAll()); got < 4 {
		t.Errorf("the fourth period is missing: %d controls", got)
	}
}

// TestSkipPeriodsActiveStatus uses skiptime's active window for its copy.
func TestSkipPeriodsActiveStatus(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	w.opts.Now = func() time.Time { return time.Date(2025, 6, 2, 9, 30, 0, 0, time.Local) }
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "Skipping now · until 10:00", "Breaks restart afterwards") {
		t.Errorf("the active status is missing: %v", tt.Texts())
	}
}

// TestSkipPeriodsNextStatus uses skiptime's next boundary for both times.
func TestSkipPeriodsNextStatus(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{
		{Enabled: true, Start: "12:00", End: "13:00"},
		{Enabled: true, Start: "15:00", End: "16:00"},
	}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "Next skip 12:00", "Until 13:00") {
		t.Errorf("the next status is missing: %v", tt.Texts())
	}
}

// TestSkipPeriodsWeekdayToggle checks the dots and the stored day numbers.
func TestSkipPeriodsWeekdayToggle(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{
		{Enabled: true, Start: "09:00", End: "10:00", Days: []int{1, 3}},
	}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	for _, day := range []struct {
		name    string
		checked bool
	}{
		{"Mon", true}, {"Tue", false}, {"Wed", true}, {"Thu", false},
		{"Fri", false}, {"Sat", false}, {"Sun", false},
	} {
		if a := namedAccess(t, tt, ui.RoleToggleButton, day.name); a.Checked != day.checked {
			t.Errorf("%s: checked %v, want %v", day.name, a.Checked, day.checked)
		}
	}
	press(t, tt, namedAccess(t, tt, ui.RoleToggleButton, "Tue"))
	days := f.settings.Schedule.SkipPeriods[0].Days
	if !slices.Equal(days, []int{1, 2, 3}) {
		t.Errorf("days after adding Tuesday: %v", days)
	}
	if a := namedAccess(t, tt, ui.RoleToggleButton, "Tue"); !a.Checked {
		t.Error("Tuesday did not stay selected")
	}
	press(t, tt, namedAccess(t, tt, ui.RoleToggleButton, "Mon"))
	if days := f.settings.Schedule.SkipPeriods[0].Days; !slices.Equal(days, []int{2, 3}) {
		t.Errorf("days after removing Monday: %v", days)
	}
}

// TestSkipPeriodsOvernightCopy says which day each end belongs to.
func TestSkipPeriodsOvernightCopy(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{
		{Enabled: true, Start: "22:00", End: "08:00", Days: []int{1, 2, 3, 4, 5}},
	}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "From 22:00 on the start day · until 08:00 the next day") {
		t.Errorf("the overnight span is not explained: %v", tt.Texts())
	}
	if strings.Contains(strings.Join(tt.Texts(), "\n"), "workday") {
		t.Errorf("the day label should not say workday: %v", tt.Texts())
	}
	useLocale(t, tt, "zh-Hans")
	tt.Frame()
	if !containsText(tt, "按开始日 22:00 起 · 次日 08:00 止") {
		t.Errorf("the Chinese overnight span is wrong: %v", tt.Texts())
	}
}

// TestSkipPeriodsChineseStatusCopy pins the four states in the app's Chinese.
func TestSkipPeriodsChineseStatusCopy(t *testing.T) {
	period := settings.SkipPeriod{Enabled: true, Start: "09:00", End: "10:00"}
	for _, tc := range []struct {
		name    string
		on      bool
		periods []settings.SkipPeriod
		now     time.Time
		want    []string
	}{
		{
			name: "off", periods: []settings.SkipPeriod{period},
			now:  time.Date(2025, 6, 2, 9, 30, 0, 0, time.Local),
			want: []string{"跳过时段已关闭", "设置已保留，开启后生效"},
		},
		{
			name: "on but empty", on: true,
			now:  time.Date(2025, 6, 2, 9, 30, 0, 0, time.Local),
			want: []string{"暂无启用的跳过时段", "添加时段后生效"},
		},
		{
			name: "active", on: true, periods: []settings.SkipPeriod{period},
			now:  time.Date(2025, 6, 2, 9, 30, 0, 0, time.Local),
			want: []string{"正在跳过 · 至 10:00", "结束后重新计时"},
		},
		{
			name: "next", on: true,
			periods: []settings.SkipPeriod{{Enabled: true, Start: "12:00", End: "13:00"}},
			now:     time.Date(2025, 6, 2, 10, 7, 0, 0, time.Local),
			want:    []string{"下次跳过 12:00", "持续至 13:00"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, f := newWindow(t)
			w.section = SectionSchedule
			f.settings.Schedule.SkipPeriodsEnabled = tc.on
			f.settings.Schedule.SkipPeriods = tc.periods
			w.opts.Now = func() time.Time { return tc.now }
			tt := ui.NewTester(w.view, 800, 720)
			useLocale(t, tt, "zh-Hans")
			tt.Frame()
			if !containsText(tt, tc.want...) {
				t.Errorf("status copy %v is missing: %v", tc.want, tt.Texts())
			}
		})
	}
}

// TestSkipPeriodsTimeInput saves a time chosen in the segmented field.
func TestSkipPeriodsTimeInput(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.Frame()
	hours := namedAccess(t, tt, ui.RoleStepper, "Start time hours")
	press(t, tt, hours)
	for _, key := range []ui.Key{ui.Key1, ui.Key1, ui.Key3, ui.Key0} {
		tt.Key(0, key)
	}
	tt.Frame()
	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "11:30" {
		t.Errorf("start time: %q, want 11:30", got)
	}
	if f.touched == 0 {
		t.Error("choosing a time did not touch the settings")
	}
}

// TestSkipPeriodsTimeInputKeepsEndDifferent rejects a zero-length period.
func TestSkipPeriodsTimeInputKeepsEndDifferent(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.Frame()
	hours := namedAccess(t, tt, ui.RoleStepper, "End time hours")
	press(t, tt, hours)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := f.settings.Schedule.SkipPeriods[0].End; got != "10:00" {
		t.Errorf("end time: %q, want 10:00", got)
	}
	if f.touched != 0 {
		t.Error("a zero-length period touched the settings")
	}
}

// TestNowFallsBackToClock keeps a view working when no clock was injected.
func TestNowFallsBackToClock(t *testing.T) {
	w, _ := newWindow(t)
	w.opts.Now = nil
	before := time.Now()
	got := w.now()
	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("now: %v, want a time between %v and now", got, before)
	}
}
