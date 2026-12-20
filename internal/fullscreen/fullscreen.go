// Package fullscreen reports whether an application is fullscreen on screen.
//
// macOS reads window bounds, owner and layer only, which needs no Screen
// Recording permission (titles or images would); Windows compares the
// foreground window with its monitor; Linux reads the X11 active window's
// EWMH state, so native Wayland windows are invisible.
package fullscreen

import "math"

// Rect is a screen rectangle in points, from the top left of the main display.
type Rect struct{ X, Y, W, H float64 }

// Display is one screen: all of it, and the part the system leaves to
// windows (menu bar and Dock excluded), from the top left.
type Display struct{ Bounds, Work Rect }

// tolerance is how far a window may be from a display's edge and still count,
// for rounded corners and window managers that inset a point.
const tolerance = 2.0

// minSide ignores status items, tooltips and other tiny helper windows.
const minSide = 100.0

// window is one window the platform listed, front to back.
type window struct {
	layer int
	pid   int
	rect  Rect
	// hasRect is false when the window's bounds could not be read.
	hasRect bool
}

// fullscreenIn decides whether the frontmost application is fullscreen. The
// list is ordered front to back; the first eligible window names the
// frontmost application, whose own windows then decide, because a browser
// keeps its chrome in helper windows that can sit in front of the content
// window. A fullscreen window behind another application does not count.
func fullscreenIn(windows []window, displays []Display, selfPID int) bool {
	app := 0
	for _, w := range windows {
		if eligible(w, selfPID) {
			app = w.pid
			break
		}
	}
	if app == 0 {
		return false
	}
	for _, w := range windows {
		if w.pid == app && eligible(w, selfPID) && coversDisplay(w.rect, displays) {
			return true
		}
	}
	return false
}

func eligible(w window, selfPID int) bool {
	if w.layer != 0 || w.pid == selfPID || !w.hasRect {
		return false
	}
	return w.rect.W >= minSide && w.rect.H >= minSide
}

// coversDisplay reports whether a window covers a display: all of it, or the
// band from the menu bar down to the display's bottom edge, the shape a
// non-native fullscreen window takes in any application. The band counts only
// when the work area stops above that bottom edge (a visible Dock), because a
// maximized window stops at the work area.
func coversDisplay(r Rect, displays []Display) bool {
	for _, d := range displays {
		if matchesRect(r, d.Bounds) {
			return true
		}
		if dockReserved(d) && matchesBelowMenuBar(r, d) {
			return true
		}
	}
	return false
}

// matchesBelowMenuBar reports whether a rectangle is the display's height
// minus its menu bar, from the menu bar's lower edge to the bottom.
func matchesBelowMenuBar(r Rect, d Display) bool {
	bar := d.Work.Y - d.Bounds.Y
	if bar <= tolerance {
		return false
	}
	return matchesRect(r, Rect{X: d.Bounds.X, Y: d.Work.Y, W: d.Bounds.W, H: d.Bounds.H - bar})
}

// dockReserved reports whether the work area stops above the display's
// bottom edge, as a visible Dock makes it.
func dockReserved(d Display) bool {
	return d.Work.Y+d.Work.H < d.Bounds.Y+d.Bounds.H-tolerance
}

func matchesRect(r, b Rect) bool {
	return math.Abs(r.X-b.X) <= tolerance &&
		math.Abs(r.Y-b.Y) <= tolerance &&
		math.Abs(r.W-b.W) <= tolerance &&
		math.Abs(r.H-b.H) <= tolerance
}
