package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/gythialy/fermata/internal/planner"
	"github.com/gythialy/fermata/internal/settings"
)

func TestHoldDecision(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	due := now.Add(-time.Second)
	soon := now.Add(time.Minute)
	on := settings.Presence{Fullscreen: true, WaitWhileTyping: true}
	off := settings.Presence{}

	tests := []struct {
		name       string
		phase      planner.Phase
		breakAt    time.Time
		notifyAt   time.Time
		presence   settings.Presence
		fullscreen bool
		typing     bool
		want       string
	}{
		{"waiting, not due", planner.Waiting, soon, soon, on, true, true, ""},
		{"paused", planner.Paused, due, due, on, true, true, ""},
		{"fullscreen at the notice", planner.Waiting, soon, due, on, true, false, holdFullscreen},
		{"fullscreen at the break", planner.Waiting, due, due, on, true, false, holdFullscreen},
		{"typing at the break", planner.Waiting, due, due, on, false, true, holdTyping},
		{"typing only waits for the break", planner.Waiting, soon, due, on, false, true, ""},
		{"fullscreen wins over typing", planner.Waiting, due, due, on, true, true, holdFullscreen},
		{"settings off", planner.Waiting, due, due, off, true, true, ""},
		{"notified, fullscreen", planner.Notified, due, due, on, true, false, holdFullscreen},
		{"notified, typing", planner.Notified, due, due, on, false, true, holdTyping},
	}
	for _, tc := range tests {
		got := holdDecision(tc.phase, tc.breakAt, tc.notifyAt, now, tc.presence, tc.fullscreen, tc.typing)
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestHoldStill(t *testing.T) {
	on := settings.Presence{Fullscreen: true, WaitWhileTyping: true}
	if !holdStill(holdFullscreen, on, true, false) {
		t.Error("fullscreen should still hold")
	}
	if holdStill(holdFullscreen, on, false, false) {
		t.Error("fullscreen should not hold after leaving fullscreen")
	}
	if !holdStill(holdTyping, on, false, true) {
		t.Error("typing should still hold")
	}
	if holdStill(holdTyping, on, false, false) {
		t.Error("typing should not hold after a pause")
	}
	if holdStill(holdTyping, settings.Presence{}, false, true) {
		t.Error("typing should not hold when the setting is off")
	}
	if holdStill("", on, true, true) {
		t.Error("no reason should hold")
	}
}

func TestTypingGate(t *testing.T) {
	a := &App{}
	a.idle = func() time.Duration { return 1500 * time.Millisecond }
	if !a.typing() {
		t.Error("1.5 s of quiet is still typing")
	}
	a.idle = func() time.Duration { return 2500 * time.Millisecond }
	if a.typing() {
		t.Error("2.5 s of quiet is a pause")
	}
}

// TestHoldNeededWiresTyping: a due break is held only while the idle source
// says the user is typing, which is the half that a unit test of the rule
// alone cannot see.
func TestHoldNeededWiresTyping(t *testing.T) {
	s := settings.Default()
	s.Schedule.Long.Enabled = false
	s.Presence.WaitWhileTyping = true
	store := settings.New(filepath.Join(t.TempDir(), settings.FileName), s)
	t.Cleanup(func() { _ = store.Close() })

	a := &App{store: store, idle: func() time.Duration { return time.Second }}
	a.pl = planner.New(configFromSettings(store.Get()))
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	a.pl.Step(planner.Reset{Now: t0})
	st, _ := a.pl.Snapshot()
	if st.BreakAt.IsZero() {
		t.Fatal("no break was scheduled")
	}

	if got := a.holdNeeded(st.BreakAt); got != holdTyping {
		t.Errorf("typing at the break: got %q, want %q", got, holdTyping)
	}
	a.idle = func() time.Duration { return 5 * time.Second }
	if got := a.holdNeeded(st.BreakAt); got != "" {
		t.Errorf("a pause must not hold: got %q", got)
	}
	a.idle = func() time.Duration { return time.Second }
	store.Get().Presence.WaitWhileTyping = false
	if got := a.holdNeeded(st.BreakAt); got != "" {
		t.Errorf("the switch off must not hold: got %q", got)
	}
}
