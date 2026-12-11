package prefs

import (
	"os"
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
		"Show on all displays", "Fill the screen",
	}
	// The tray offers no title on Windows, and the row says so.
	if runtime.GOOS == "windows" {
		want = append(want, "Tray icon")
	} else {
		want = append(want, "Menu bar")
	}
	if runtime.GOOS != "linux" || os.Getenv("DISPLAY") != "" {
		// Wayland without XWayland has no window list to read.
		want = append(want, "Pause when an app is fullscreen")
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

// TestExclusionsHiddenWhenProcessesUnreadable keeps skip periods available
// while hiding only the app rules that cannot match.
func TestExclusionsHiddenWhenProcessesUnreadable(t *testing.T) {
	w, _ := newWindow(t)
	w.section = SectionSchedule
	w.opts.ProcessesReadable = func() bool { return false }
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if tt.HasText("App exclusions") {
		t.Errorf("exclusions are offered although processes cannot be listed: %v", tt.Texts())
	}
	if !containsText(tt, "Exceptions", "Skip periods") {
		t.Errorf("skip periods disappeared with app exclusions: %v", tt.Texts())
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
		"Strict mode", "Break health", "Exceptions", "Skip periods", "App exclusions",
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

func TestGeneralSubrowsAlignWithParentLabels(t *testing.T) {
	w, f := newWindow(t)
	f.settings.BreakWindow.AllScreens = false
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	for _, pair := range [][2]string{
		{"Pause when away", "after 5 minutes"},
		{"Show on all displays", "Screen"},
	} {
		parent, ok := tt.Find(pair[0])
		if !ok {
			t.Fatalf("parent label %q is missing", pair[0])
		}
		child, ok := tt.Find(pair[1])
		if !ok {
			t.Fatalf("subrow label %q is missing", pair[1])
		}
		if d := child.X - parent.X; d < -0.5 || d > 0.5 {
			t.Errorf("%s starts %.1f pt from its parent label", pair[1], d)
		}
	}
}

func scheduleExceptionFixture(t *testing.T) (*Window, *fake, *ui.Tester) {
	t.Helper()
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "20:00", End: "08:00"}}
	f.settings.Presence.AppExclusions = []settings.AppExclusion{{
		Name: "Safari", Commands: []string{"Safari"}, Rule: settings.RulePause, Active: true,
	}}
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()
	return w, f, tt
}

func TestScheduleExceptionsInformationArchitecture(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	skip, ok := tt.Find("Skip periods")
	if !ok {
		t.Fatal("Skip periods is missing")
	}
	apps, ok := tt.Find("App exclusions")
	if !ok {
		t.Fatal("App exclusions is missing")
	}
	if skip.Y >= apps.Y {
		t.Errorf("App exclusions is not after Skip periods: %v and %v", skip, apps)
	}
	if text := strings.Join(tt.Texts(), "\n"); strings.Contains(text, "5 min every 25 min") {
		t.Errorf("the removed rhythm summary is still shown: %v", tt.Texts())
	}
}

func TestScheduleSectionsUseOneSeparatorAndConsistentSpacing(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	var separators []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSeparator {
			separators = append(separators, a)
		}
	}
	if len(separators) != 3 {
		t.Fatalf("found %d section separators, want 3: %v", len(separators), separators)
	}
	var previous ui.Rect
	for i, name := range []string{"Strict mode", "Break health", "Exceptions"} {
		group := namedAccess(t, tt, ui.RoleGroup, name)
		separator := separators[i]
		if separator.Bounds.H != 1 {
			t.Errorf("%s separator height = %.1f, want 1", name, separator.Bounds.H)
		}
		if separator.Bounds.X != group.Bounds.X || separator.Bounds.W != group.Bounds.W {
			t.Errorf("%s separator does not span its section: %v in %v", name, separator.Bounds, group.Bounds)
		}
		heading := namedAccess(t, tt, ui.RoleText, name)
		// The health row centers its two-line label inside the shared 44px
		// minimum row; the section's inner content still starts at 12px.
		if gap := heading.Bounds.Y - (separator.Bounds.Y + separator.Bounds.H); gap < 12 || gap > 16 {
			t.Errorf("%s inner top gap = %.1f, want 12–16", name, gap)
		}
		if i > 0 {
			if gap := group.Bounds.Y - (previous.Y + previous.H); gap != 32 {
				t.Errorf("gap before %s = %.1f, want 32", name, gap)
			}
		}
		previous = group.Bounds
	}
}

func TestScheduleExceptionButtonsShareIconGeometry(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	for _, name := range []string{
		"Add skip period", "Add app exclusion rule",
		"Remove skip period", "Remove app exclusion rule",
	} {
		button := namedAccess(t, tt, ui.RoleButton, name)
		if button.Bounds.W != 32 || button.Bounds.H != 32 {
			t.Errorf("%s size = %.1f×%.1f, want 32×32", name, button.Bounds.W, button.Bounds.H)
		}
	}
}

func TestSkipPeriodTimeButtonsMatchDesignGeometry(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	heading := namedAccess(t, tt, ui.RoleText, "Skip periods")
	for _, name := range []string{"Start time", "End time"} {
		button := namedAccess(t, tt, ui.RoleButton, name)
		if button.Bounds.W != 88 || button.Bounds.H != 32 {
			t.Errorf("%s size = %.1f×%.1f, want 88×32", name, button.Bounds.W, button.Bounds.H)
		}
		if name == "Start time" && button.Bounds.X != heading.Bounds.X {
			t.Errorf("Start time starts %.1f pt from the Skip periods label", button.Bounds.X-heading.Bounds.X)
		}
	}
	add := namedAccess(t, tt, ui.RoleButton, "Add skip period")
	remove := namedAccess(t, tt, ui.RoleButton, "Remove skip period")
	if add.Bounds.X+add.Bounds.W != remove.Bounds.X+remove.Bounds.W {
		t.Errorf("add/remove right edges differ: %.1f vs %.1f", add.Bounds.X+add.Bounds.W, remove.Bounds.X+remove.Bounds.W)
	}

	click(t, tt, "Start time")
	panel := namedAccess(t, tt, ui.RoleDialog, "Start time")
	if panel.Bounds.W != 280 {
		t.Errorf("time picker width = %.1f, want 280", panel.Bounds.W)
	}
	hour := namedAccess(t, tt, ui.RoleGroup, "Hour")
	minute := namedAccess(t, tt, ui.RoleGroup, "Minute")
	for name, bounds := range map[string]ui.Rect{"Hour": hour.Bounds, "Minute": minute.Bounds} {
		if bounds.W != 104 || bounds.H != 120 {
			t.Errorf("%s column size = %.1f×%.1f, want 104×120", name, bounds.W, bounds.H)
		}
	}
	if hour.Bounds.Y != minute.Bounds.Y {
		t.Errorf("hour/minute columns are not aligned: %.1f vs %.1f", hour.Bounds.Y, minute.Bounds.Y)
	}
	for _, tc := range []struct {
		group ui.Rect
		name  string
	}{
		{hour.Bounds, "Hour"},
		{minute.Bounds, "Minute"},
	} {
		input := namedAccess(t, tt, ui.RoleTextField, tc.name)
		if delta := (input.Bounds.X + input.Bounds.W/2) - (tc.group.X + tc.group.W/2); delta != 0 {
			t.Errorf("%s input center is %.1f pt from its column center", tc.name, delta)
		}
	}
	up := namedAccess(t, tt, ui.RoleButton, "Increase hour")
	if delta := (up.Bounds.X + up.Bounds.W/2) - (hour.Bounds.X + hour.Bounds.W/2); delta != 0 {
		t.Errorf("hour up arrow center is %.1f pt from its column center", delta)
	}
	img := tt.Image()
	for _, tc := range []struct {
		name  string
		input ui.Rect
	}{
		{"Hour", namedAccess(t, tt, ui.RoleTextField, "Hour").Bounds},
		{"Minute", namedAccess(t, tt, ui.RoleTextField, "Minute").Bounds},
	} {
		first, last := -1, -1
		for y := int(tc.input.Y); y < int(tc.input.Y+tc.input.H); y++ {
			for x := int(tc.input.X); x < int(tc.input.X+tc.input.W); x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				if r < 0xB000 && g < 0x8000 && b < 0x7000 {
					if first < 0 {
						first = x
					}
					last = x
				}
			}
		}
		if first < 0 {
			t.Errorf("%s ink was not found", tc.name)
			continue
		}
		if delta := float32(first+last)/2 - (tc.input.X + tc.input.W/2); delta > 0.5 || delta < -0.5 {
			t.Errorf("%s ink center is %.1f pt from its input center", tc.name, delta)
		}
	}
}

func TestSkipWeekdaysUseCompactSquareTargets(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	var previous ui.Rect
	for i, name := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
		day := namedAccess(t, tt, ui.RoleToggleButton, name)
		if day.Bounds.W != 24 || day.Bounds.H != 24 {
			t.Errorf("%s size = %.1f×%.1f, want 24×24", name, day.Bounds.W, day.Bounds.H)
		}
		if i > 0 {
			if gap := day.Bounds.X - (previous.X + previous.W); gap != 6 {
				t.Errorf("gap before %s = %.1f, want 6", name, gap)
			}
		}
		previous = day.Bounds
	}
}

func TestAppExclusionUsesThreeStateControlWithoutActiveSwitch(t *testing.T) {
	_, f, tt := scheduleExceptionFixture(t)
	rule := &f.settings.Presence.AppExclusions[0]
	rule.Name = "Calculator"
	rule.AppID = ""
	rule.AppPath = ""
	rule.Commands = []string{"Calculator"}
	tt.Frame()
	for _, name := range []string{"Pause", "Resume", "Off"} {
		namedAccess(t, tt, ui.RoleRadio, name)
	}
	press(t, tt, namedAccess(t, tt, ui.RoleRadio, "Off"))
	if f.settings.Presence.AppExclusions[0].Active {
		t.Error("Off left the rule active")
	}
	for _, ctl := range []struct {
		role ui.Role
		name string
	}{
		{ui.RoleMenuButton, "Choose app"},
		{ui.RoleTextField, "Process or bundle ID"},
		{ui.RoleButton, "Remove app exclusion rule"},
	} {
		if a := namedAccess(t, tt, ctl.role, ctl.name); !a.Disabled {
			t.Errorf("Off left %v %q enabled", ctl.role, ctl.name)
		}
	}
	for _, name := range []string{"Pause", "Resume", "Off"} {
		if a := namedAccess(t, tt, ui.RoleRadio, name); a.Disabled {
			t.Errorf("Off disabled the state control %q", name)
		}
	}
	press(t, tt, namedAccess(t, tt, ui.RoleRadio, "Resume"))
	if !rule.Active || rule.Rule != settings.RuleResume {
		t.Errorf("Resume produced %+v", rule)
	}
	for _, ctl := range []struct {
		role ui.Role
		name string
	}{
		{ui.RoleMenuButton, "Choose app"},
		{ui.RoleTextField, "Process or bundle ID"},
		{ui.RoleButton, "Remove app exclusion rule"},
	} {
		if a := namedAccess(t, tt, ctl.role, ctl.name); a.Disabled {
			t.Errorf("Resume left %v %q disabled", ctl.role, ctl.name)
		}
	}
}

func TestAppExclusionHidesProcessForResolvedApp(t *testing.T) {
	w, f, tt := scheduleExceptionFixture(t)
	rule := &f.settings.Presence.AppExclusions[0]
	rule.AppID = "com.apple.Safari"
	rule.AppPath = "/Applications/Safari.app"
	tt.Frame()
	if w.showAppProcessField(0, rule) {
		t.Fatal("a resolved app requested the manual process field")
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == "Process or bundle ID" {
			t.Fatal("a resolved app still shows the manual process field")
		}
	}
}

func TestAppExclusionProcessFallbackVisibility(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	rule := settings.AppExclusion{
		Name: "Example", AppID: "com.example.app", AppPath: "/Applications/Example.app",
		Rule: settings.RulePause, Active: true,
	}
	f.settings.Presence.AppExclusions = []settings.AppExclusion{rule}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !tt.HasText("Couldn't identify the app process. Enter it manually.") {
		t.Fatal("an unresolved saved app has no manual fallback hint")
	}
	namedAccess(t, tt, ui.RoleTextField, "Process or bundle ID")

	key := appResolutionKey(0, &rule)
	w.appResolutions = map[string]appResolveState{key: appResolvePending}
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == "Process or bundle ID" {
			t.Fatal("a pending app resolution still shows the manual process field")
		}
	}

	w.appResolutions[key] = appResolveFailed
	tt.Frame()
	namedAccess(t, tt, ui.RoleTextField, "Process or bundle ID")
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
	if !containsText(tt, "Skip periods", "Enable",
		"Skip periods are off", "Your settings are kept and apply when enabled") {
		t.Errorf("the off state is not explained: %v", tt.Texts())
	}
	for _, ctl := range []struct {
		role ui.Role
		name string
	}{
		{ui.RoleButton, "Add skip period"},
		{ui.RoleButton, "Start time"},
		{ui.RoleButton, "End time"},
		{ui.RoleToggleButton, "Mon"},
		{ui.RoleToggleButton, "Sun"},
		{ui.RoleSwitch, "Enable 09:00 to 10:00 period"},
		{ui.RoleButton, "Remove skip period"},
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
	if a := namedAccess(t, tt, ui.RoleButton, "Add skip period"); a.Disabled {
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
	add := namedAccess(t, tt, ui.RoleButton, "Add skip period")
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
	if a := namedAccess(t, tt, ui.RoleButton, "Add skip period"); !a.Disabled {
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

// TestSkipPeriodsTimePicker saves a time chosen with the mouse-friendly steppers.
func TestSkipPeriodsTimePicker(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()

	click(t, tt, "Start time")
	if !tt.HasText("Quick set") || !tt.HasText("24-hour · exact entry") {
		t.Errorf("the modern time picker header is missing: %v", tt.Texts())
	}
	for range 11 {
		click(t, tt, "Increase hour")
	}
	for range 30 {
		click(t, tt, "Increase minute")
	}

	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "09:00" {
		t.Errorf("unconfirmed draft changed start time to %q", got)
	}
	if f.touched != 0 {
		t.Error("an unconfirmed draft touched the settings")
	}
	click(t, tt, "Done")
	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "20:30" {
		t.Errorf("confirmed start time: %q, want 20:30", got)
	}
	if f.touched == 0 {
		t.Error("confirming a time did not touch the settings")
	}
	if tt.HasText("Minute") {
		t.Error("the time picker stayed open after Done")
	}

	click(t, tt, "Start time")
	click(t, tt, "Decrease hour")
	click(t, tt, "Close time picker")
	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "20:30" {
		t.Errorf("closing without Done kept %q, want 20:30", got)
	}
	if got := w.timePicker.Draft("skip-0-start").Format("15:04"); got != "20:30" {
		t.Errorf("closing without Done left draft %q, want 20:30", got)
	}
}

func TestSkipPeriodsTimePickerAllowsDirectEditing(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()

	click(t, tt, "Start time")
	press(t, tt, namedAccess(t, tt, ui.RoleTextField, "Hour"))
	tt.Command("selectAll")
	tt.Type("21")
	tt.Frame()
	press(t, tt, namedAccess(t, tt, ui.RoleTextField, "Minute"))
	tt.Command("selectAll")
	tt.Type("45")
	tt.Frame()
	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "09:00" {
		t.Errorf("unconfirmed direct edit changed start time to %q", got)
	}
	if f.touched != 0 {
		t.Error("an unconfirmed direct edit touched the settings")
	}
	click(t, tt, "Done")
	if got := f.settings.Schedule.SkipPeriods[0].Start; got != "21:45" {
		t.Errorf("confirmed direct edit = %q, want 21:45", got)
	}

	click(t, tt, "Start time")
	press(t, tt, namedAccess(t, tt, ui.RoleTextField, "Hour"))
	tt.Command("selectAll")
	tt.Type("99")
	tt.Frame()
	if done := namedAccess(t, tt, ui.RoleButton, "Done"); !done.Disabled {
		t.Error("Done is enabled for an out-of-range hour")
	}
	if !tt.HasText("Enter an hour from 00 to 23 or a minute from 00 to 59.") {
		t.Error("the out-of-range hour has no inline validation")
	}
	click(t, tt, "Close time picker")
	if got := w.timePicker.Draft("skip-0-start").Format("15:04"); got != "21:45" {
		t.Errorf("dismissing invalid input restored %q, want 21:45", got)
	}
}

func TestSkipPeriodsTimePickerAlternatesColumnsWithoutSticking(t *testing.T) {
	_, _, tt := scheduleExceptionFixture(t)
	click(t, tt, "Start time")
	for range 20 {
		press(t, tt, namedAccess(t, tt, ui.RoleTextField, "Hour"))
		press(t, tt, namedAccess(t, tt, ui.RoleTextField, "Minute"))
		click(t, tt, "Increase hour")
		click(t, tt, "Decrease hour")
		click(t, tt, "Increase minute")
		click(t, tt, "Decrease minute")
		if tt.FramePending() {
			t.Fatal("the time picker kept requesting frames after alternating columns")
		}
	}
	click(t, tt, "Done")
	if tt.HasText("Quick set") {
		t.Error("the time picker did not close after alternating columns")
	}
}

// TestSkipPeriodsTimePickerKeepsEndDifferent rejects a zero-length period.
func TestSkipPeriodsTimePickerKeepsEndDifferent(t *testing.T) {
	w, f := newWindow(t)
	w.section = SectionSchedule
	f.settings.Schedule.SkipPeriodsEnabled = true
	f.settings.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()

	click(t, tt, "End time")
	click(t, tt, "Decrease hour")
	if got := f.settings.Schedule.SkipPeriods[0].End; got != "10:00" {
		t.Errorf("end time: %q, want 10:00", got)
	}
	if f.touched != 0 {
		t.Error("a zero-length period touched the settings")
	}
	if !tt.HasText("Start and end times must be different.") {
		t.Error("the zero-length period has no inline validation")
	}
	if done := namedAccess(t, tt, ui.RoleButton, "Done"); !done.Disabled {
		t.Error("Done is enabled for an invalid time")
	}
	click(t, tt, "Done")
	if !tt.HasText("Hour") {
		t.Error("Done closed an invalid time picker")
	}
	click(t, tt, "Close time picker")
	if got := w.timePicker.Draft("skip-0-end").Format("15:04"); got != "10:00" {
		t.Errorf("dismissing an invalid picker restored %q, want 10:00", got)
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
