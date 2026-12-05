//go:build visualqa

package prefs

import (
	"github.com/egoist/mygo/ui"
)

// FrameForEvidence renders the settings window's section at (w, h) in the given
// appearance for 07-check-visual's evidence. Built only with the visualqa tag;
// it changes nothing the app ships.
//
// The caller supplies Options, so the frame shows a state it chose (for example
// skip periods on with one saved period) rather than whatever the machine
// happens to be configured as.
func FrameForEvidence(opts Options, section string, w, h int, dark bool) *ui.Tester {
	w2 := New(opts)
	w2.section = section
	tt := ui.NewTester(w2.view, w, h)
	tt.SetDark(dark)
	tt.Frame()
	return tt
}
