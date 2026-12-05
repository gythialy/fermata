//go:build visualqa

// Package visualqa renders 07-check-visual's evidence: one frame per contract
// step board, in both themes, and a side-by-side of each against the same board
// in the one canvas. It is read-only — it renders the real views through the
// packages' visualqa exports, drives the canvas boards through headless Chrome,
// and writes PNGs. It asserts nothing; 06 owns the assertions.
//
//	go test -tags visualqa -run TestImplementation ./tools/visualqa
//	tools/visualqa/compare.sh            # canvas halves + side-by-sides
package visualqa

import (
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/breakwin"
	"github.com/gythialy/fermata/internal/fonts"
	"github.com/gythialy/fermata/internal/ideas"
	"github.com/gythialy/fermata/internal/planner"
	"github.com/gythialy/fermata/internal/popover"
	"github.com/gythialy/fermata/internal/prefs"
	"github.com/gythialy/fermata/internal/settings"
)

const (
	contractPath = "../../docs/design/contract.json"
	canvasDir    = "../../artifacts/fermata-ui-ux-design/project"
	evidenceDir  = "../../docs/design/evidence/2026-12-05"
)

type contract struct {
	Artboards []struct {
		ID    string `json:"id"`
		File  string `json:"file"`
		Page  string `json:"page"`
		Size  []int  `json:"size"`
		Theme string `json:"theme"`
		Role  string `json:"role"`
	} `json:"artboards"`
	Flows []struct {
		ID    string `json:"id"`
		Steps []struct {
			ID    string `json:"id"`
			Board string `json:"board"`
		} `json:"steps"`
	} `json:"flows"`
}

func loadContract(t *testing.T) contract {
	t.Helper()
	raw, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	var c contract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// stepBoards maps each board a step points at to those steps, sorted.
func (c contract) stepBoards() (map[string][]string, []string) {
	by := map[string][]string{}
	for _, f := range c.Flows {
		for _, s := range f.Steps {
			by[s.Board] = append(by[s.Board], s.ID)
		}
	}
	ids := make([]string, 0, len(by))
	for id := range by {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return by, ids
}

func (c contract) artboard(id string) (file string, size []int, ok bool) {
	for _, a := range c.Artboards {
		if a.ID == id {
			return a.File, a.Size, true
		}
	}
	return "", nil, false
}

// TestImplementation renders the implementation half of the evidence.
func TestImplementation(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	c := loadContract(t)
	by, ids := c.stepBoards()
	if err := os.MkdirAll(filepath.Join(evidenceDir, "impl"), 0o755); err != nil {
		t.Fatal(err)
	}

	type frame struct {
		Board string   `json:"board"`
		File  string   `json:"file"`
		Steps []string `json:"steps"`
		Size  []int    `json:"size"`
		Light string   `json:"light"`
		Dark  string   `json:"dark"`
	}
	type gap struct {
		Board  string   `json:"board"`
		File   string   `json:"file"`
		Steps  []string `json:"steps"`
		Reason string   `json:"reason"`
	}
	var frames []frame
	var gaps []gap

	for _, id := range ids {
		file, size, ok := c.artboard(id)
		if !ok {
			t.Fatalf("step board %q is not in artboards", id)
		}
		draw, why := renderer(id)
		if draw == nil {
			gaps = append(gaps, gap{Board: id, File: file, Steps: by[id], Reason: why})
			continue
		}
		var light, dark string
		for _, th := range []struct {
			dark bool
			name string
		}{{false, "light"}, {true, "dark"}} {
			tt := draw(t, size[0], size[1], th.dark)
			name := filepath.Join("impl", id+"-"+th.name+".png")
			writePNG(t, tt, filepath.Join(evidenceDir, name))
			if th.dark {
				dark = name
			} else {
				light = name
			}
		}
		frames = append(frames, frame{Board: id, File: file, Steps: by[id], Size: size, Light: light, Dark: dark})
	}

	writeJSON(t, filepath.Join(evidenceDir, "frames.json"), map[string]any{
		"contract":    "docs/design/contract.json",
		"generatedBy": "go test -tags visualqa -run TestImplementation ./tools/visualqa",
		"frames":      frames,
		"gaps":        gaps,
	})
	t.Logf("%d board(s) framed ×2 themes; %d gap(s)", len(frames), len(gaps))
	for _, g := range gaps {
		t.Logf("gap %s (%s): %s", g.Board, g.File, g.Reason)
	}
}

// renderer maps a board id to the state that board shows, or says why no frame
// can be produced. Explicit on purpose: a new step whose board has no renderer
// is reported as a gap instead of being framed as some other state.
func renderer(board string) (func(t *testing.T, w, h int, dark bool) *ui.Tester, string) {
	switch board {
	case "break-mini":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return breakFrame(t, w, h, dark, false)
		}, ""
	case "break-states":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return breakFrame(t, w, h, dark, true)
		}, ""
	case "popover-waiting":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return popover.FrameForEvidence(popover.Options{
				State:     "Next mini break",
				Remaining: "21m",
				Detail:    "Long break after 4 more mini breaks",
				Share:     0.34,
				Actions: []popover.Action{
					{Label: "Take a break now", Primary: true},
					{Label: "Pause 30 minutes"},
				},
				Settings: func() {},
				Menu:     func() {},
				Close:    func() {},
			}, w, h, dark)
		}, ""
	case "popover-states":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return popover.FrameForEvidence(popover.Options{
				State:     "Mini break",
				Remaining: "0:14",
				Detail:    "Look out a window until your eyes relax.",
				Share:     0.3,
				Menu:      func() {},
				Close:     func() {},
			}, w, h, dark)
		}, ""
	case "settings-skip-on":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return prefs.FrameForEvidence(prefsOptions(t, true), prefs.SectionSchedule, w, h, dark)
		}, ""
	case "settings-skip-off":
		return func(t *testing.T, w, h int, dark bool) *ui.Tester {
			return prefs.FrameForEvidence(prefsOptions(t, false), prefs.SectionSchedule, w, h, dark)
		}, ""
	case "tray", "system-states":
		return nil, "the tray menu is a native mygo.Menu with no render surface: a frame would show something other than what the user sees. Its item set is asserted by internal/tray (06, L0); its look needs a human glance on the real menu bar."
	}
	return nil, "no renderer registered for this board: the step may be new, or the screen has no render surface."
}

// TestTall renders the Schedule page tall enough to show its whole content, so
// "it is below the fold at 800x720" can be told apart from "it does not exist".
func TestTall(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(evidenceDir, "tall")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	tt := prefs.FrameForEvidence(prefsOptions(t, true), prefs.SectionSchedule, 800, 1400, false)
	writePNG(t, tt, filepath.Join(out, "settings-schedule-tall.png"))
}

// TestPoemFrames renders the Chinese break window with the poem deck, so the
// wording change can be looked at instead of only asserted.
func TestPoemFrames(t *testing.T) {
	if err := fonts.Load(); err != nil {
		t.Fatal(err)
	}
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	defer i18n.SetLocaleFunc(nil)

	deck := ideas.NewDeck("zh-Hans")
	out := filepath.Join(evidenceDir, "poems")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []struct {
		name string
		k    planner.Kind
		file string
	}{{"mini", planner.Mini, "poem-mini.png"}, {"long", planner.Long, "poem-long.png"}} {
		idea := deck.Next(kind.k)
		bw := settings.Default().BreakWindow
		spec := planner.BreakSpec{
			Kind: kind.k, Duration: 20 * time.Second,
			Postpone: planner.PostponeConfig{Enabled: true, Limit: 1, Percent: 30, Time: 2 * time.Minute},
		}
		opts := breakwin.Options{
			Settings:    func() settings.BreakWindow { return bw },
			Idea:        func(planner.Kind) ideas.Idea { return idea },
			Clock:       func(time.Time) string { return "22:50" },
			Action:      func(breakwin.Action) {},
			Label:       breakLabel,
			ActionLabel: breakActionLabel,
			Dark:        func() bool { return false },
		}
		tt := breakwin.FrameForEvidence(opts, spec, planner.Breaking, bw, 1440, 900, false)
		writePNG(t, tt, filepath.Join(out, kind.file))
		t.Logf("%s: %+v", kind.name, idea)
	}
}

func breakFrame(t *testing.T, w, h int, dark, strict bool) *ui.Tester {
	t.Helper()
	bw := settings.Default().BreakWindow
	spec := planner.BreakSpec{
		Kind:     planner.Mini,
		Duration: 20 * time.Second,
		Strict:   strict,
		Postpone: planner.PostponeConfig{Enabled: true, Limit: 1, Percent: 30, Time: 2 * time.Minute},
	}
	opts := breakwin.Options{
		Settings:    func() settings.BreakWindow { return bw },
		Idea:        func(planner.Kind) ideas.Idea { return ideas.Idea{Text: "Look out a window until your eyes relax."} },
		Clock:       func(time.Time) string { return "21:50" },
		Action:      func(breakwin.Action) {},
		Label:       breakLabel,
		ActionLabel: breakActionLabel,
		Dark:        func() bool { return dark },
	}
	return breakwin.FrameForEvidence(opts, spec, planner.Breaking, bw, w, h, dark)
}

func breakLabel(kind planner.Kind, strict bool) string {
	switch {
	case strict && kind == planner.Long:
		return "STRICT LONG BREAK"
	case strict:
		return "STRICT MINI BREAK"
	case kind == planner.Long:
		return "LONG BREAK"
	default:
		return "MINI BREAK"
	}
}

func breakActionLabel(a breakwin.Action) string {
	switch a {
	case breakwin.Postpone:
		return "Postpone"
	case breakwin.Finish:
		return "Finish"
	default:
		return "Skip"
	}
}

// prefsOptions is the Schedule page in the state the board shows, so the frame
// can be compared with it rather than with some other state: the board has two
// saved periods, a weekday-only one and an every-day one.
func prefsOptions(t *testing.T, skipOn bool) prefs.Options {
	t.Helper()
	s := settings.Default()
	s.FirstRun = false
	s.Schedule.SkipPeriodsEnabled = skipOn
	s.Schedule.SkipPeriods = []settings.SkipPeriod{
		{Enabled: true, Start: "22:00", End: "08:00", Days: []int{1, 2, 3, 4, 5}},
		{Enabled: true, Start: "12:00", End: "13:00"},
	}
	now := time.Date(2026, 12, 5, 21, 50, 0, 0, time.Local)
	return prefs.Options{
		Settings:          func() *settings.Settings { return &s },
		Touched:           func() {},
		Reset:             func() {},
		PreviewSound:      func(string) {},
		Dark:              func() bool { return false },
		Clock:             func(time.Time) string { return "21:50" },
		Now:               func() time.Time { return now },
		FocusAvailable:    func() bool { return true },
		ProcessesReadable: func() bool { return true },
		Version:           func() (string, string) { return "1.2.5", "1" },
		Update:            func() (string, string) { return "", "" },
		Website:           "https://gythialy.github.io/fermata/",
		Source:            "https://github.com/gythialy/fermata",
		Issues:            "https://github.com/gythialy/fermata/issues/new",
		PreviewText:       func() string { return "Look out a window until your eyes relax." },
	}
}

func writePNG(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	tt.SetScale(2)
	tt.Frame()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

var _ = image.Rect
var _ = canvasDir
