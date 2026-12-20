package fullscreen

import "testing"

func rect(x, y, w, h float64) Rect { return Rect{X: x, Y: y, W: w, H: h} }

// screens is a primary and a secondary display; the primary has a visible
// Dock, so its work area stops above the display's bottom edge.
func screens() []Display {
	return []Display{
		{Bounds: rect(0, 0, 1440, 900), Work: rect(0, 25, 1440, 855)},
		{Bounds: rect(1440, 0, 1920, 1080), Work: rect(1440, 25, 1920, 1055)},
	}
}

func TestFullscreenIn(t *testing.T) {
	displays := screens()
	// A browser video fullscreen on the primary display: the content window
	// runs from the menu bar to the display's bottom edge.
	browserContent := window{layer: 0, pid: 50, rect: rect(0, 25, 1440, 875), hasRect: true}
	// The browser's toolbar helper window in front of the content window.
	browserBar := window{layer: 0, pid: 50, rect: rect(0, 25, 1440, 109), hasRect: true}
	full := window{layer: 0, pid: 42, rect: rect(1440, 0, 1920, 1080), hasRect: true}
	// A zoomed window stops at the work area and is not fullscreen.
	maximized := window{layer: 0, pid: 43, rect: rect(0, 25, 1440, 855), hasRect: true}
	normal := window{layer: 0, pid: 43, rect: rect(1500, 100, 1200, 800), hasRect: true}
	small := window{layer: 0, pid: 44, rect: rect(0, 0, 60, 20), hasRect: true}
	bar := window{layer: 25, pid: 45, rect: rect(0, 0, 1440, 900), hasRect: true}
	self := window{layer: 0, pid: 7, rect: rect(0, 0, 1440, 900), hasRect: true}
	noBounds := window{layer: 0, pid: 46}

	tests := []struct {
		name    string
		windows []window
		want    bool
	}{
		{"frontmost fullscreen", []window{full}, true},
		{"fullscreen on the other display", []window{full}, true},
		{"browser video fullscreen below the menu bar", []window{browserBar, browserContent}, true},
		{"maximized window is not fullscreen", []window{maximized}, false},
		{"frontmost normal, fullscreen behind", []window{normal, full}, false},
		{"frontmost normal, browser fullscreen behind", []window{normal, browserBar, browserContent}, false},
		{"tiny helper skipped", []window{small, full}, true},
		{"menu bar layer skipped", []window{bar, full}, true},
		{"own window skipped", []window{self, full}, true},
		{"no bounds skipped", []window{noBounds, full}, true},
		{"nothing", nil, false},
	}
	for _, tc := range tests {
		if got := fullscreenIn(tc.windows, displays, 7); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestFullscreenWithoutDockReservation covers a hidden Dock: the work area
// then reaches the display's bottom edge, so the band below the menu bar is
// also what a maximized window looks like. Only a full-display window counts.
func TestFullscreenWithoutDockReservation(t *testing.T) {
	displays := []Display{{Bounds: rect(0, 0, 1440, 900), Work: rect(0, 25, 1440, 875)}}
	content := window{layer: 0, pid: 50, rect: rect(0, 25, 1440, 875), hasRect: true}
	full := window{layer: 0, pid: 50, rect: rect(0, 0, 1440, 900), hasRect: true}

	if fullscreenIn([]window{content}, displays, 7) {
		t.Error("a maximized window counted as fullscreen without a reserved Dock")
	}
	if !fullscreenIn([]window{full}, displays, 7) {
		t.Error("a full-display window was not detected")
	}
}

func TestMatchesRectTolerance(t *testing.T) {
	d := rect(0, 0, 1440, 900)
	if !matchesRect(rect(1.5, -1, 1441, 899), d) {
		t.Error("a window within tolerance does not match")
	}
	if matchesRect(rect(20, 0, 1440, 900), d) {
		t.Error("a window outside tolerance matches")
	}
}
