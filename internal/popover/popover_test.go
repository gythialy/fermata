package popover

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// waiting is the flyout of the default rhythm: a mini break in 21 minutes,
// with the two actions the waiting state offers. Four minutes into a 25-minute
// gap is 0.16 through, which is what app.progressShare reports for it.
func waiting() Options {
	return Options{
		State:     "Next mini break",
		Remaining: "21m",
		Detail:    "Long break after 4 more mini breaks",
		Share:     0.16,
		Actions: []Action{
			{Label: "Take a break now", Primary: true},
			{Label: "Pause 30 minutes"},
		},
		Settings: func() {},
		Menu:     func() {},
		Close:    func() {},
	}
}

// draw renders opts once and returns the tester.
func draw(t *testing.T, opts *Options) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) { Show(c, *opts) }, 320, 360)
	tt.Frame()
	return tt
}

func wantText(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	shown := strings.Join(tt.Texts(), "\n")
	for _, text := range texts {
		if !strings.Contains(shown, text) {
			t.Errorf("no %q in the flyout:\n%s", text, shown)
		}
	}
}

func TestWaitingShowsTheStateTheCountdownAndTheActions(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	wantText(t, tt,
		"NEXT MINI BREAK",
		"21m",
		"Long break after 4 more mini breaks",
		"Take a break now",
		"Pause 30 minutes",
		"Settings…",
	)
}

func TestThePrimaryActionRunsAndTheOtherDoesNot(t *testing.T) {
	var ran []string
	opts := waiting()
	opts.Actions = []Action{
		{Label: "Take a break now", Primary: true, Run: func() { ran = append(ran, "take") }},
		{Label: "Pause 30 minutes", Run: func() { ran = append(ran, "pause") }},
	}
	tt := draw(t, &opts)
	click(t, tt, "Take a break now")
	if len(ran) != 1 || ran[0] != "take" {
		t.Errorf("ran %v, want [take]", ran)
	}
}

func TestTheHeaderButtonsCarryTheirNames(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	for _, name := range []string{"Show menu", "Close"} {
		if _, ok := tt.Access(name); !ok {
			t.Errorf("no accessible %q", name)
		}
	}
}

func TestSettingsIsAnAccessibleFullWidthButton(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	settings, ok := tt.AccessByRole(ui.RoleButton, "Settings…")
	if !ok {
		t.Fatalf("no accessible Settings button: %v", tt.AccessAll())
	}
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause 30 minutes")
	if !ok {
		t.Fatalf("no secondary action to match: %v", tt.AccessAll())
	}
	if settings.Bounds.X != pause.Bounds.X || settings.Bounds.W != pause.Bounds.W {
		t.Errorf("Settings bounds %v do not fill the action width %v", settings.Bounds, pause.Bounds)
	}
	if settings.Bounds.H < 32 {
		t.Errorf("Settings height is %.1f, want at least 32", settings.Bounds.H)
	}
	if !settings.Focusable {
		t.Error("Settings does not take keyboard focus")
	}
}

func TestSettingsRunsWhenClicked(t *testing.T) {
	var runs int
	opts := waiting()
	opts.Settings = func() { runs++ }
	tt := draw(t, &opts)
	click(t, tt, "Settings…")
	if runs != 1 {
		t.Errorf("Settings ran %d times, want 1", runs)
	}
}

func TestSettingsFollowsTheActionsWithoutADivider(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	settings, ok := tt.AccessByRole(ui.RoleButton, "Settings…")
	if !ok {
		t.Fatalf("no accessible Settings button: %v", tt.AccessAll())
	}
	pause, ok := tt.AccessByRole(ui.RoleButton, "Pause 30 minutes")
	if !ok {
		t.Fatalf("no secondary action to measure from: %v", tt.AccessAll())
	}
	gap := settings.Bounds.Y - (pause.Bounds.Y + pause.Bounds.H)
	if gap < 11.5 || gap > 12.5 {
		t.Errorf("Settings sits %.1f px below the actions, want the 12 px footer gap", gap)
	}
}

func TestSettingsShowsItsTooltip(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	settings, ok := tt.AccessByRole(ui.RoleButton, "Settings…")
	if !ok {
		t.Fatalf("no accessible Settings button: %v", tt.AccessAll())
	}
	tt.Move(settings.Bounds.X+settings.Bounds.W/2, settings.Bounds.Y+settings.Bounds.H/2)
	tt.Frame()
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Settings…"); !ok {
		t.Errorf("no Settings tooltip: %v", tt.AccessAll())
	}
}

func TestStrictShowsNoActionsAndNoFooter(t *testing.T) {
	opts := Options{
		State:     "Strict · Mini break",
		Remaining: "0:12",
		Detail:    "No exit until it ends.",
		Share:     0.94,
	}
	tt := draw(t, &opts)
	wantText(t, tt, "STRICT · MINI BREAK", "0:12", "No exit until it ends.")
	shown := strings.Join(tt.Texts(), "\n")
	if strings.Contains(shown, "Settings") {
		t.Errorf("a strict break shows the settings row:\n%s", shown)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, ""); ok {
		t.Errorf("a strict break shows a button: %v", tt.AccessAll())
	}
}

func TestTheRulerReportsHowMuchPassed(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	if _, ok := tt.Access("16%"); !ok {
		t.Errorf("the ruler is not labelled with its share: %v", tt.AccessAll())
	}
}

func TestTheCountdownFollowsTheState(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	opts.Remaining = "12:04"
	opts.Share = 0.19
	tt.Frame()
	wantText(t, tt, "12:04")
	if !tt.HasText("12:04") {
		t.Errorf("the countdown did not change: %v", tt.Texts())
	}
}

func paused() Options {
	return Options{
		State:     "Paused",
		HideRuler: true,
		Share:     0.34,
		Pause: PauseBand{
			Title:   "Focus is on",
			Detail:  "2 more reasons; all must clear",
			Reasons: []string{"Focus is on", "You were away", "Screen is locked"},
			More:    "2 more",
		},
		Actions:  []Action{{Label: "Resume breaks", Primary: true}},
		Settings: func() {},
		Menu:     func() {},
		Close:    func() {},
	}
}

func TestPausedShowsTheReasonBandWithoutARuler(t *testing.T) {
	opts := paused()
	tt := draw(t, &opts)
	wantText(t, tt, "PAUSED", "Focus is on", "2 more reasons; all must clear", "Resume breaks")
	if _, ok := tt.Access("34%"); ok {
		t.Errorf("a paused flyout still draws the ruler: %v", tt.AccessAll())
	}
	if tt.HasText("You were away") {
		t.Errorf("collapsed reasons are visible: %v", tt.Texts())
	}
}

func TestTheReasonListOpensAndRunsTheToggle(t *testing.T) {
	var toggles int
	opts := paused()
	opts.Pause.OnToggle = func() { toggles++ }
	opts.Pause.Expanded = true
	tt := draw(t, &opts)
	wantText(t, tt, "You were away", "Screen is locked")
	click(t, tt, "2 more")
	if toggles != 1 {
		t.Errorf("toggle ran %d times, want 1", toggles)
	}
}

func TestDarkDrawsTheSameContent(t *testing.T) {
	opts := waiting()
	tt := draw(t, &opts)
	tt.SetDark(true)
	tt.Frame()
	wantText(t, tt, "21m", "Take a break now")
}

// click presses the button whose accessible name is name.
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == name {
			tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
			tt.Frame()
			return
		}
	}
	t.Fatalf("no button %q: %v", name, tt.AccessAll())
}
