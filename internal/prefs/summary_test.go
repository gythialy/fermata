package prefs

import (
	"strings"
	"testing"

	"github.com/gythialy/fermata/internal/settings"
)

// The rhythm summary must state the whole rhythm for each arrangement of the
// two break kinds, not only for the default one.

func TestRhythmTextBothKinds(t *testing.T) {
	s := settings.Default()
	line, mini, long := rhythmText(&s)
	for _, part := range []string{"25", "5", "15"} {
		if !strings.Contains(line, part) {
			t.Errorf("summary %q is missing %q", line, part)
		}
	}
	if mini == "" || long == "" {
		t.Errorf("both kinds are on but a chip is empty: %q / %q", mini, long)
	}
}

func TestRhythmTextMiniOnly(t *testing.T) {
	s := settings.Default()
	s.Schedule.Long.Enabled = false
	line, mini, long := rhythmText(&s)
	if !strings.Contains(line, "off") {
		t.Errorf("mini-only summary %q does not say long breaks are off", line)
	}
	if mini == "" {
		t.Error("mini-only summary has no mini chip")
	}
	if long != "" {
		t.Errorf("mini-only summary shows a long chip: %q", long)
	}
}

func TestRhythmTextLongOnly(t *testing.T) {
	s := settings.Default()
	s.Schedule.Mini.Enabled = false
	line, mini, long := rhythmText(&s)
	if line == "" {
		t.Fatal("long-only summary is empty")
	}
	if !strings.Contains(line, "100") {
		t.Errorf("long-only summary %q does not use the long interval", line)
	}
	if mini != "" {
		t.Errorf("long-only summary shows a mini chip: %q", mini)
	}
	if long == "" {
		t.Error("long-only summary has no long chip")
	}
}
