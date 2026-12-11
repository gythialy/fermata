package tray

import (
	"testing"
	"time"

	"github.com/gythialy/fermata/internal/planner"
	"github.com/gythialy/fermata/internal/status"
)

// The contract's S2 and S5.3 steps: the tray menu is a pure function of the
// planner's state, so each step is checked by reading the menu the state
// builds rather than by looking at a screen.

// waiting is the state a fresh schedule sits in.
func waiting() Snapshot {
	return Snapshot{
		Phase: planner.Waiting, CanPause: true, CanReset: true, CanSkipTo: true,
		MiniEnabled: true, LongEnabled: true,
		PauseDurations: []time.Duration{30 * time.Minute},
		State:          status.Lines{Status: "Next mini break in about 9 minutes"},
	}
}

// TestContractS21MenuHidesResumeWhileWaiting: Resume is not an option while the
// schedule runs.
func TestContractS21MenuHidesResumeWhileWaiting(t *testing.T) {
	c := newController()
	c.applyItems(waiting())
	if visible(c, idResume) {
		t.Error("Resume is offered while the schedule is running")
	}
}

// TestContractS22PausedMenuOffersResume: a manual pause turns Resume on and
// takes the scheduling actions away.
func TestContractS22PausedMenuOffersResume(t *testing.T) {
	c := newController()
	c.applyItems(Snapshot{
		Phase: planner.Paused, CanResume: true,
		State: status.Lines{Status: "Paused — resuming in about 30 minutes"},
	})
	if !visible(c, idResume) {
		t.Fatal("a manual pause offers no Resume")
	}
	for _, id := range []string{idPause, idReset, idSkipTo} {
		if visible(c, id) {
			t.Errorf("%s is offered while paused", id)
		}
	}
}

// TestContractS24AutoPausedMenuOffersABreak: an automatic pause cannot be
// resumed by hand, so the menu offers a break instead.
func TestContractS24AutoPausedMenuOffersABreak(t *testing.T) {
	c := newController()
	c.applyItems(Snapshot{
		Phase: planner.Paused,
		State: status.Lines{Status: "Paused — an app is fullscreen"},
	})
	if visible(c, idResume) {
		t.Error("an automatic pause offers Resume, which would do nothing")
	}
	if !visible(c, idTakeBreak) {
		t.Error("an automatic pause offers no way to take a break")
	}
}

// TestContractS23ResumeReturnsToWaiting: after Resume the menu is the waiting
// one again.
func TestContractS23ResumeReturnsToWaiting(t *testing.T) {
	c := newController()
	c.applyItems(Snapshot{
		Phase: planner.Paused, CanResume: true,
		State: status.Lines{Status: "Paused — resuming in about 30 minutes"},
	})
	if !visible(c, idResume) {
		t.Fatal("no Resume to click")
	}
	c.applyItems(waiting())
	if visible(c, idResume) {
		t.Error("Resume is still offered after the schedule resumed")
	}
	if !visible(c, idPause) {
		t.Error("Pause is not offered after the schedule resumed")
	}
}

// TestContractS53StrictMenuHidesQuit: a strict break hides every way out,
// Quit included.
func TestContractS53StrictMenuHidesQuit(t *testing.T) {
	c := newController()
	c.applyItems(Snapshot{
		Phase: planner.Breaking, Strict: true,
		State: status.Lines{Status: "Strict mini break — 0:14 left"},
	})
	for _, id := range []string{idQuit, idPause, idResume, idReset, idSettings} {
		if visible(c, id) {
			t.Errorf("%s is offered during a strict break", id)
		}
	}
	if !visible(c, idStatus) {
		t.Error("the status line is hidden during a strict break")
	}
}
