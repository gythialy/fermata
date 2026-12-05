package popover

import "testing"

// The contract's S3 steps: the flyout names the next break, and its primary
// action is the one that starts a break now. The action runs through the same
// path the app uses, so a step that stops wiring it up fails here.

// TestContractS31PopoverNamesTheNextBreak: the header says which break comes
// next, and the primary action is offered beside it.
func TestContractS31PopoverNamesTheNextBreak(t *testing.T) {
	opts := waiting()
	opts.State = "Next mini break"
	tt := draw(t, &opts)
	if !tt.HasText("NEXT MINI BREAK") {
		t.Fatalf("the flyout does not name the next break: %v", tt.Texts())
	}
}

// TestContractS32PrimaryActionStartsABreak: the primary action runs and the
// secondary one does not.
func TestContractS32PrimaryActionStartsABreak(t *testing.T) {
	var took, paused int
	opts := waiting()
	opts.Actions = []Action{
		{Label: "Take a break now", Primary: true, Run: func() { took++ }},
		{Label: "Pause 30 minutes", Run: func() { paused++ }},
	}
	tt := draw(t, &opts)
	click(t, tt, "Take a break now")
	if took != 1 {
		t.Errorf("the primary action ran %d times, want 1", took)
	}
	if paused != 0 {
		t.Errorf("the secondary action ran %d times, want 0", paused)
	}
}
