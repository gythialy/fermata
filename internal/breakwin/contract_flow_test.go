package breakwin

import (
	"testing"
	"time"

	"github.com/gythialy/fermata/internal/planner"
)

// The contract's S1 and S5 steps: the break window's exit is decided by the
// postpone window and strict mode, and the label says which break it is. Each
// test drives the real view through ui.Tester and reads the control it names,
// so a change that only reworded a string keeps passing and a change to what
// the user can do does not.

// TestContractS11BreakStartsWithItsLabel: a break that just started shows the
// break's own label.
func TestContractS11BreakStartsWithItsLabel(t *testing.T) {
	_, tt := newFixture(t)
	tt.Frame()
	if !tt.HasText("MINI BREAK") {
		t.Fatalf("a running break does not name itself: %v", tt.Texts())
	}
}

// TestContractS12PostponeIsTheOnlyExitAtFirst: inside the first 30% the exit is
// Postpone and Skip is not offered.
func TestContractS12PostponeIsTheOnlyExitAtFirst(t *testing.T) {
	f, tt := newFixture(t)
	tt.Frame()
	action, ok := f.m.ActionAt(tt.Now())
	if !ok || action != Postpone {
		t.Fatalf("ActionAt at the start = %v, %v; want Postpone", action, ok)
	}
	if !tt.HasText("Postpone") {
		t.Errorf("no Postpone exit: %v", tt.Texts())
	}
	if tt.HasText("Skip") {
		t.Errorf("Skip is offered inside the postpone window: %v", tt.Texts())
	}
}

// TestContractS13SkipReplacesPostponeAfterTheWindow: past the 30% the only exit
// is Skip.
func TestContractS13SkipReplacesPostponeAfterTheWindow(t *testing.T) {
	f, tt := newFixture(t)
	tt.Frame()
	tt.Advance(7 * time.Second)
	tt.Frame()
	action, ok := f.m.ActionAt(tt.Now())
	if !ok || action != Skip {
		t.Fatalf("ActionAt past the window = %v, %v; want Skip", action, ok)
	}
	if !tt.HasText("Skip") {
		t.Errorf("no Skip exit past the postpone window: %v", tt.Texts())
	}
}

// TestContractS14SkipClosesTheWindow: pressing the exit asks the app for that
// action, and the window offers nothing more once the break ended.
func TestContractS14SkipClosesTheWindow(t *testing.T) {
	f, tt := newFixture(t)
	tt.Frame()
	tt.Advance(7 * time.Second)
	tt.Frame()
	click(t, tt, "Skip")
	if len(f.actions) != 1 || f.actions[0] != Skip {
		t.Fatalf("the exit asked for %v, want [Skip]", f.actions)
	}
	f.m.phase = planner.Waiting
	tt.Frame()
	action, ok := f.m.ActionAt(tt.Now())
	if ok {
		t.Errorf("a closed break still offers action %v", action)
	}
}

// TestContractS51StrictBreakNamesItself: a strict break says so in its label.
func TestContractS51StrictBreakNamesItself(t *testing.T) {
	f, tt := newFixture(t)
	f.m.opts.Label = func(kind planner.Kind, strict bool) string {
		if strict {
			return "STRICT MINI BREAK"
		}
		return "MINI BREAK"
	}
	f.m.spec.Strict = true
	tt.Frame()
	if !tt.HasText("STRICT MINI BREAK") {
		t.Fatalf("a strict break does not say it is strict: %v", tt.Texts())
	}
}

// TestContractS52StrictBreakOffersNoExit: a strict break has no way out.
func TestContractS52StrictBreakOffersNoExit(t *testing.T) {
	f, tt := newFixture(t)
	f.m.spec.Strict = true
	tt.Frame()
	if action, ok := f.m.ActionAt(tt.Now()); ok {
		t.Errorf("a strict break offers action %v", action)
	}
	for _, label := range []string{"Postpone", "Skip", "Finish"} {
		if tt.HasText(label) {
			t.Errorf("a strict break offers %q: %v", label, tt.Texts())
		}
	}
}
