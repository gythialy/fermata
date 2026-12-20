package app

import (
	"os"
	"time"

	"github.com/egoist/mygo"

	"github.com/gythialy/fermata/internal/fullscreen"
	"github.com/gythialy/fermata/internal/planner"
	"github.com/gythialy/fermata/internal/settings"
)

const (
	// holdTyping names why a due break waits.
	holdTyping = "typing"

	// typingQuiet is how long without input counts as a pause in typing.
	//
	// Not half a second: CGEventSourceSecondsSinceLastEventType reports about
	// 0.4 s more than the hardware's own idle time (1160 samples here never
	// went below 0.502 s), so a 500 ms gate only opened for hardware idle under
	// 100 ms and no break was ever held.
	typingQuiet = 2 * time.Second
	// typingHoldLast is the longest a break waits for typing to stop.
	typingHoldLast = 30 * time.Second
	// holdPoll is how often a held break checks whether it may start, and
	// how often the fullscreen watch looks while it is on.
	holdPoll = 2 * time.Second
)

// TypingHoldLimit is the landing page's "up to 30 seconds". It is exported so
// a test compares the copy with the behaviour.
const TypingHoldLimit = typingHoldLast

// holdNeeded reports why a due break should wait, if it should.
func (a *App) holdNeeded(now time.Time) string {
	if a.pl == nil {
		return ""
	}
	st, _ := a.pl.Snapshot()
	return holdDecision(st.Phase, st.BreakAt, st.NotifyAt, now, a.store.Get().Presence, a.typing())
}

// holdDecision is holdNeeded's rule, without the app's moving parts.
func holdDecision(phase planner.Phase, breakAt, notifyAt, now time.Time,
	presence settings.Presence, typing bool) string {
	if phase != planner.Waiting && phase != planner.Notified {
		return ""
	}
	breakDue := !breakAt.IsZero() && !now.Before(breakAt)
	noticeDue := !notifyAt.IsZero() && !now.Before(notifyAt)
	if !breakDue && !noticeDue {
		return ""
	}
	if presence.WaitWhileTyping && breakDue && typing {
		return holdTyping
	}
	return ""
}

// typing reports whether the user typed or moved the mouse just now.
func (a *App) typing() bool {
	return a.idleTime() < typingQuiet
}

// idleTime is the system's idle time, replaceable so that a test can type.
func (a *App) idleTime() time.Duration {
	if a.idle != nil {
		return a.idle()
	}
	return mygo.Power.IdleTime()
}

// beginHold stops the break from starting and wakes up to look again.
func (a *App) beginHold(reason string, now time.Time) {
	a.holdReason = reason
	a.holdStart = now
	if a.notifier != nil {
		a.notifier.Close()
	}
	a.log.Info("break held", "reason", reason)
	a.drv.Arm(now.Add(holdPoll))
	a.refreshTray()
}

// holdTick decides whether a held break may start now.
func (a *App) holdTick(now time.Time) {
	limit := typingHoldLast
	if now.Sub(a.holdStart) >= limit {
		a.log.Info("break released", "reason", a.holdReason, "held", limit.String())
		a.releaseHold(now)
		return
	}
	if a.holdStillNeeded() {
		a.drv.Arm(now.Add(holdPoll))
		a.refreshTray()
		return
	}
	a.log.Info("break released", "reason", a.holdReason)
	a.releaseHold(now)
}

// holdStillNeeded reports whether the reason for holding is still there.
func (a *App) holdStillNeeded() bool {
	return holdStill(a.holdReason, a.store.Get().Presence, a.typing())
}

// holdStill is holdStillNeeded's rule, without the app's moving parts.
func holdStill(reason string, presence settings.Presence, typing bool) bool {
	switch reason {
	case holdTyping:
		return presence.WaitWhileTyping && typing
	}
	return false
}

// releaseHold starts the held break, which keeps its whole duration, or
// steps the planner when the break is not due yet.
func (a *App) releaseHold(now time.Time) {
	a.holdReason = ""
	st, _ := a.pl.Snapshot()
	if (st.Phase == planner.Waiting || st.Phase == planner.Notified) && !now.Before(st.BreakAt) {
		a.step(planner.Show{Now: now})
		return
	}
	a.step(planner.Tick{Now: now})
}

// startFullscreenWatch looks for a fullscreen app every few seconds.
func (a *App) startFullscreenWatch() {
	a.scheduleFullscreenCheck()
}

// scheduleFullscreenCheck arms the next look, slower when the setting is off.
func (a *App) scheduleFullscreenCheck() {
	if a.quitting {
		return
	}
	delay := holdPoll
	if !a.store.Get().Presence.Fullscreen {
		delay = 15 * time.Second
	}
	if a.fullscreenTimer != nil {
		a.fullscreenTimer.Stop()
	}
	a.fullscreenTimer = time.AfterFunc(delay, func() {
		mygo.RunOnMain(a.checkFullscreen)
	})
}

// checkFullscreen reads the window list and pauses or resumes the schedule.
func (a *App) checkFullscreen() {
	if a.quitting {
		return
	}
	defer a.scheduleFullscreenCheck()
	if !a.store.Get().Presence.Fullscreen {
		a.setFullscreen(false)
		return
	}
	var displays []fullscreen.Display
	for _, d := range mygo.Screen.Displays() {
		displays = append(displays, fullscreen.Display{
			Bounds: fullscreen.Rect{
				X: float64(d.Bounds.X),
				Y: float64(d.Bounds.Y),
				W: float64(d.Bounds.Width),
				H: float64(d.Bounds.Height),
			},
			Work: fullscreen.Rect{
				X: float64(d.WorkArea.X),
				Y: float64(d.WorkArea.Y),
				W: float64(d.WorkArea.Width),
				H: float64(d.WorkArea.Height),
			},
		})
	}
	active, err := fullscreen.Active(displays, os.Getpid())
	if err != nil {
		if !a.fullscreenBroken {
			a.fullscreenBroken = true
			a.log.Info("fullscreen watch is unavailable", "error", err)
		}
		active = false
	}
	a.setFullscreen(active)
}

// setFullscreen remembers whether a fullscreen app is in front, and pauses
// the schedule while one is: the whole countdown stops, so no notice, break
// or sound interrupts a film. Leaving fullscreen continues the kept wait.
func (a *App) setFullscreen(on bool) {
	if a.pl == nil {
		return
	}
	st := a.pl.State()
	running := st.Phase == planner.Breaking || st.Phase == planner.ManualAwait
	if on {
		// A strict break refuses the reason, and a reset drops it: re-assert
		// unless the pause is in effect or a break is running.
		if a.fullscreenActive && (running || st.Reasons.Has(planner.Fullscreen)) {
			return
		}
		a.fullscreenActive = true
		a.log.Info("fullscreen entered")
		a.step(planner.Pause{Now: time.Now(), Reason: planner.Fullscreen})
		return
	}
	if !a.fullscreenActive {
		return
	}
	a.fullscreenActive = false
	a.log.Info("fullscreen left")
	now := time.Now()
	a.step(planner.Resume{Now: now, Reason: planner.Fullscreen})
	a.step(planner.Tick{Now: now})
}
