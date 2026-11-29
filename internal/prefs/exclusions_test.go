package prefs

import (
	"testing"

	"github.com/gythialy/fermata/internal/settings"
)

func TestExclusionProcessDraftSurvivesRebuild(t *testing.T) {
	st := &settings.Settings{}
	w := New(Options{Settings: func() *settings.Settings { return st }})
	rule := &settings.AppExclusion{Commands: []string{"Safari"}}

	first := w.exclusionProcessDraft(0, rule)
	*first = "Safari, Mail"
	second := w.exclusionProcessDraft(0, rule)

	if second != first {
		t.Fatal("the process draft was replaced on rebuild")
	}
	if got := *second; got != "Safari, Mail" {
		t.Fatalf("process draft = %q, want %q", got, "Safari, Mail")
	}
}

func TestClearExclusionProcessDrafts(t *testing.T) {
	w := New(Options{Settings: func() *settings.Settings { return &settings.Settings{} }})
	w.texts = map[string]*string{
		exclusionProcessKey(0): new("Safari"),
		exclusionProcessKey(1): new("Mail"),
		"skip-0-start":         new("20:00"),
	}

	w.clearExclusionProcessDrafts()

	if len(w.texts) != 1 || w.texts["skip-0-start"] == nil {
		t.Fatalf("unrelated drafts were cleared: %v", w.texts)
	}
}
