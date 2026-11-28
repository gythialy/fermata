// Package trayicon draws the menu bar icon: the cool moon by default, pause
// bars inside its opening while breaks are paused, and a progress ring for
// the rhythm. The images are template images: black with alpha only, which
// the system tints to match the menu bar and its selected state. The 32-unit
// mark maps into a 24.5 pt span centered in the 18 pt canvas, drawing about
// 13.5 pt of ink.
package trayicon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	markpkg "github.com/gythialy/fermata/internal/mark"
)

// canvas is the design's 18-point menu bar canvas.
const canvas = 18.0

// markSpan is the point span the 32-unit mark is drawn into. The crescent
// occupies about 17.6 of those units, so this leaves ~13.5 pt of visible ink.
const markSpan = 24.5

// markScale converts points in the canvas to units of the mark's geometry.
const markScale = markpkg.Canvas / markSpan

// shots is how many samples each pixel gets on a side, for smooth edges.
const shots = 6

type kind uint8

const (
	kindMark kind = iota
	kindPaused
	kindRing
)

type key struct {
	kind     kind
	size     int
	progress int // percent, so that a cache entry covers one step
}

var cache struct {
	sync.Mutex
	images map[key][]byte
}

// Mark returns the cool moon.
func Mark(size int) []byte { return cached(kindMark, size, 0) }

// Paused returns the cool moon with pause bars inside its opening.
func Paused(size int) []byte { return cached(kindPaused, size, 0) }

// Ring returns a progress ring, with progress from 0 to 1 drawn in full ink
// over a faint track.
func Ring(size int, progress float64) []byte {
	p := min(max(int(math.Round(progress*100)), 0), 100)
	return cached(kindRing, size, p)
}

func cached(k kind, size, progress int) []byte {
	ck := key{kind: k, size: size, progress: progress}
	cache.Lock()
	defer cache.Unlock()
	if cache.images == nil {
		cache.images = map[key][]byte{}
	}
	if data, ok := cache.images[ck]; ok {
		return data
	}
	data := encode(ck)
	cache.images[ck] = data
	return data
}

func encode(k key) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, draw(k)); err != nil {
		return nil
	}
	return buf.Bytes()
}

func draw(k key) image.Image {
	size := max(k.size, 1)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) / canvas
	used := 2 * math.Pi * float64(k.progress) / 100
	for y := range size {
		for x := range size {
			alpha := 0.0
			for sy := range shots {
				for sx := range shots {
					px := (float64(x) + (float64(sx)+0.5)/shots) / scale
					py := (float64(y) + (float64(sy)+0.5)/shots) / scale
					alpha += alphaAt(k, px, py, used)
				}
			}
			alpha /= shots * shots
			if alpha <= 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{A: uint8(math.Round(min(alpha, 1) * 255))})
		}
	}
	return img
}

func alphaAt(k key, x, y, used float64) float64 {
	switch k.kind {
	case kindMark:
		if markAt(x, y) {
			return 1
		}
	case kindPaused:
		if markAt(x, y) {
			return 1
		}
		// The bars sit in the crescent's cutout, clear of the moon and spark.
		for _, cx := range []float64{11.0, 13.2} {
			if roundedRect(x, y, cx, 8.3, 0.55, 3.2, 0.3) {
				return 1
			}
		}
	case kindRing:
		r := math.Hypot(x-9, y-9)
		switch {
		case r >= 6.5-0.8 && r <= 6.5+0.8:
			angle := math.Atan2(x-9, -(y - 9)) // clockwise from the top
			if angle < 0 {
				angle += 2 * math.Pi
			}
			if angle <= used {
				return 1
			}
			return 0.25
		case r <= 1.3:
			return 1
		}
	}
	return 0
}

func markAt(x, y float64) bool {
	// Scale around the canvas center; the ink lands near 13.5 pt.
	mx := markpkg.Canvas/2 + (x-canvas/2)*markScale
	my := markpkg.Canvas/2 + (y-canvas/2)*markScale
	return markpkg.Raster(mx, my, markpkg.Canvas, markpkg.CutRadius, markpkg.SparkRadius)
}

// roundedRect reports whether (x, y) is inside a rounded rectangle centered
// at (cx, cy) with half extents hw and hh.
func roundedRect(x, y, cx, cy, hw, hh, r float64) bool {
	qx := math.Abs(x-cx) - (hw - r)
	qy := math.Abs(y-cy) - (hh - r)
	d := math.Hypot(max(qx, 0), max(qy, 0)) + min(max(qx, qy), 0) - r
	return d <= 0
}
