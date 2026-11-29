package popover

import "github.com/egoist/mygo/ui"

// The footer outlines stay local while the shared icon set is owned elsewhere.
var (
	cogGlyph     = ui.MustParsePath(`M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2 .73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.73l-.15.08a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2 .73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2-.73l.22-.38a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.73v-.51a2 2 0 0 1 1-1.73l.15-.08a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z`).Circle(12, 12, 3)
	chevronGlyph = ui.MustParsePath("M4.5 3 L7.5 6 L4.5 9")
)

func settingsCog(p *ui.Painter, r ui.Rect, color ui.Color) {
	p.Transform(ui.Scaling(r.W/24, r.H/24).Then(ui.Translation(r.X, r.Y)), 0, 0, func() {
		p.StrokePath(cogGlyph, 1.6, color)
	})
}

func settingsChevron(p *ui.Painter, r ui.Rect, color ui.Color) {
	p.Transform(ui.Scaling(r.W/12, r.H/12).Then(ui.Translation(r.X, r.Y)), 0, 0, func() {
		p.StrokePath(chevronGlyph, 1.2, color)
	})
}
