package prefs

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/theme"
)

type timePickerAPI interface {
	View(*ui.Context, *ui.Theme, string, string, string, string, bool, func(string))
	Clear()
	Draft(string) *time.Time
}

var _ timePickerAPI = (*TimePicker)(nil)

func TestTimePickerZeroValueAPI(t *testing.T) {
	var picker TimePicker
	picker.Clear()
	if got := picker.Draft("start"); got != nil {
		t.Fatalf("empty picker draft = %v, want nil", got)
	}

	value := "09:15"
	var committed []string
	tt := ui.NewTester(func(c *ui.Context) {
		picker.View(c, theme.Apply(c), "start", "Start time", value, "10:00", false, func(next string) {
			committed = append(committed, next)
			value = next
		})
	}, 400, 400)
	tt.Frame()
	draft := picker.Draft("start")
	if draft == nil {
		t.Fatal("View did not initialize a draft in the zero-value picker")
	}
	if got := draft.Format("15:04"); got != "09:15" {
		t.Fatalf("initial draft = %q, want 09:15", got)
	}

	click(t, tt, "Start time")
	click(t, tt, "Increase hour")
	if len(committed) != 0 {
		t.Fatalf("editing committed %v before Done", committed)
	}
	if !tt.HasText("09:15") || tt.HasText("10:15") {
		t.Fatalf("trigger changed before Done: %v", tt.Texts())
	}
	click(t, tt, "Done")
	if want := []string{"10:15"}; !slices.Equal(committed, want) {
		t.Fatalf("committed values = %v, want %v", committed, want)
	}
	if !tt.HasText("10:15") {
		t.Fatalf("trigger did not update after Done: %v", tt.Texts())
	}

	picker.Clear()
	if got := picker.Draft("start"); got != nil {
		t.Fatalf("Clear left draft %v", got)
	}
	tt.Frame()
	click(t, tt, "Start time")
	click(t, tt, "Done")
	if len(committed) != 1 {
		t.Fatalf("Done without changes committed %v", committed)
	}
}
