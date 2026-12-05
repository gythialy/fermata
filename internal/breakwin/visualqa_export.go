//go:build visualqa

package breakwin

import (
	"github.com/egoist/mygo/ui"
	"github.com/gythialy/fermata/internal/planner"
	"github.com/gythialy/fermata/internal/settings"
)

// FrameForEvidence renders the break window at (w, h) in the given appearance
// for 07-check-visual's side-by-side evidence. It is built only with the
// visualqa tag: it exists so the evidence frames come from the real view
// instead of a mock-up, and it changes nothing the app ships.
func FrameForEvidence(opts Options, spec planner.BreakSpec, phase planner.Phase, bw settings.BreakWindow, w, h int, dark bool) *ui.Tester {
	m := New(opts)
	m.bw = bw
	m.spec = spec
	m.phase = phase
	m.idea = opts.Idea(spec.Kind)
	tt := ui.NewTester(func(c *ui.Context) { m.view(c, true) }, w, h)
	tt.SetDark(dark)
	now := tt.Now()
	m.spec.StartAt = now
	m.spec.EndAt = now.Add(spec.Duration)
	tt.Frame()
	return tt
}
