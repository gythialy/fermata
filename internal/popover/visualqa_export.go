//go:build visualqa

package popover

import "github.com/egoist/mygo/ui"

// FrameForEvidence renders the flyout with opts at (w, h) in the given
// appearance for 07-check-visual's evidence. Built only with the visualqa tag.
func FrameForEvidence(opts Options, w, h int, dark bool) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) { Show(c, opts) }, w, h)
	tt.SetDark(dark)
	tt.Frame()
	return tt
}
