package prefs

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/settings"
)

// The contract's S4 steps: the skip periods' master switch decides whether the
// saved periods apply, and the page says which of the three states it is in.
// Each test builds the real Schedule page and reads its controls.

// scheduleWindow is the Schedule page of a settings snapshot.
func scheduleWindow(t *testing.T, s *settings.Settings) (*Window, *fake) {
	t.Helper()
	w, f := newWindow(t)
	f.settings = s
	w.section = SectionSchedule
	return w, f
}

// TestContractS41OffStateExplainsItself: with the master switch off the page
// says so instead of looking like an empty list.
func TestContractS41OffStateExplainsItself(t *testing.T) {
	s := settings.Default()
	s.FirstRun = false
	s.Schedule.SkipPeriodsEnabled = false
	s.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	w, _ := scheduleWindow(t, &s)
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !tt.HasText("Skip periods are off") {
		t.Fatalf("the off state does not say it is off: %v", tt.Texts())
	}
	if !containsText(tt, "Your settings are kept and apply when enabled") {
		t.Errorf("the off state does not say the saved periods are kept: %v", tt.Texts())
	}
}

// TestContractS42PeriodControlsComeBackWithTheMaster: turning the master switch
// on re-enables the saved period's controls and keeps the period.
func TestContractS42PeriodControlsComeBackWithTheMaster(t *testing.T) {
	s := settings.Default()
	s.FirstRun = false
	s.Schedule.SkipPeriodsEnabled = false
	s.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	w, f := scheduleWindow(t, &s)
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()

	remove := namedAccess(t, tt, ui.RoleButton, "Remove skip period")
	if !remove.Disabled {
		t.Fatal("the period's controls are live while skip periods are off")
	}
	press(t, tt, namedAccess(t, tt, ui.RoleSwitch, "Enable skip periods"))
	if !f.settings.Schedule.SkipPeriodsEnabled {
		t.Fatal("the master switch did not turn skip periods on")
	}
	if len(f.settings.Schedule.SkipPeriods) != 1 {
		t.Fatalf("the saved period was dropped: %+v", f.settings.Schedule.SkipPeriods)
	}
	if a := namedAccess(t, tt, ui.RoleButton, "Remove skip period"); a.Disabled {
		t.Error("the period's controls are still disabled after enabling skip periods")
	}
}

// TestContractS43ActivePeriodSaysSo: inside an enabled period the page names
// the state and when it ends.
func TestContractS43ActivePeriodSaysSo(t *testing.T) {
	s := settings.Default()
	s.FirstRun = false
	s.Schedule.SkipPeriodsEnabled = true
	s.Schedule.SkipPeriods = []settings.SkipPeriod{{Enabled: true, Start: "09:00", End: "10:00"}}
	w, _ := scheduleWindow(t, &s)
	w.opts.Now = func() time.Time { return time.Date(2025, 6, 2, 9, 30, 0, 0, time.Local) }
	tt := ui.NewTester(w.view, 800, 720)
	tt.Frame()
	if !containsText(tt, "Skipping now · until 10:00", "Breaks restart afterwards") {
		t.Fatalf("an active period does not say it is active: %v", tt.Texts())
	}
}

// TestContractS44RhythmSummaryStatesTheWhole: the page states the rhythm as a
// whole, so the user does not have to combine ten steppers in their head.
func TestContractS44RhythmSummaryStatesTheWhole(t *testing.T) {
	s := settings.Default()
	s.FirstRun = false
	w, _ := scheduleWindow(t, &s)
	tt := ui.NewTester(w.view, 800, 1200)
	tt.Frame()
	line, _, _ := rhythmText(&s)
	if !tt.HasText(line) {
		t.Fatalf("the rhythm summary %q is not on the page: %v", line, tt.Texts())
	}
	if !containsText(tt, "5 min", "25", "15 min") {
		t.Errorf("the summary does not carry the rhythm's numbers: %v", tt.Texts())
	}
}
