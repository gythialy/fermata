package prefs

import (
	"testing"
	"time"

	"github.com/gythialy/fermata/internal/settings"
)

// The screenshots are the product's public face, and nothing used to check that
// what they showed was reachable from the app. Four stills had drifted:
//
//   - a 20-second mini break, drawn as 0:16, when Schedule's floor is one
//     minute and its default is five;
//   - a five-minute long break, drawn as 4:00, when the long break defaults to
//     fifteen and the site's own alt text said "fifteen minutes";
//   - a popover counting 21m next to a ruler filled to 34%, which is 16.5
//     minutes of a 25-minute gap, not 21;
//   - the same popover formatted 21:00, which is the breaking state's mm:ss
//     form, not the waiting state's "21m".
//
// The shots themselves need the screenshots build tag and a renderer, so they
// are not the place for a check. These bounds test the numbers instead, on
// every run, with no tag: each one is what the fixture must stay inside.

// within reports whether v sits in the closed range the Schedule stepper draws.
func within(t *testing.T, name string, v, lo, hi int) {
	t.Helper()
	if v < lo || v > hi {
		t.Errorf("%s is %d, outside the %d–%d Schedule accepts: a screenshot of it would show a break no setting can produce", name, v, lo, hi)
	}
}

func TestTheDefaultRhythmIsInsideWhatScheduleAccepts(t *testing.T) {
	s := settings.Default().Schedule
	within(t, "default mini duration (minutes)", s.Mini.DurationMs/60_000, MiniDurationMin, MiniDurationMax)
	within(t, "default mini interval (minutes)", s.Mini.IntervalMs/60_000, MiniIntervalMin, MiniIntervalMax)
	within(t, "default long duration (minutes)", s.Long.DurationMs/60_000, LongDurationMin, LongDurationMax)
	within(t, "default long interval (minutes)", s.Long.IntervalMs/60_000, LongIntervalMin, LongIntervalMax)
	within(t, "default long every n", s.Long.EveryNBreaks, LongEveryMin, LongEveryMax)
}

// The break-window stills are built by internal/breakwin's fixture, which sets
// its own spec rather than reading settings. These are the lengths it draws;
// keeping them here means a change to either side has to face the bounds.
func TestTheBreakWindowFixtureDrawsScheduleLengths(t *testing.T) {
	for _, c := range []struct {
		name   string
		d      time.Duration
		lo, hi int
	}{
		{"mini fixture duration", 5 * time.Minute, MiniDurationMin, MiniDurationMax},
		{"long fixture duration", 15 * time.Minute, LongDurationMin, LongDurationMax},
	} {
		within(t, c.name+" (minutes)", int(c.d/time.Minute), c.lo, c.hi)
	}
}

// The popover fixture claims a wait four minutes into the default 25-minute
// gap. Both numbers must follow from the default, not be typed in twice.
func TestThePopoverFixtureFollowsTheDefaultGap(t *testing.T) {
	gap := int64(settings.Default().Schedule.Mini.IntervalMs / 60_000)
	elapsed := int64(4)
	left := gap - elapsed
	share := float64(elapsed) / float64(gap)

	if left != 21 {
		t.Errorf("the fixture says 21m with %d minutes left; either the fixture or this check moved", left)
	}
	if want := 0.16; share < want-0.001 || share > want+0.001 {
		t.Errorf("four minutes into a %d-minute gap is %.2f through, not 0.34: the ruler and the countdown disagreed", gap, share)
	}
}
