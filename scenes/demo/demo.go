// Package demo is a small reference scene for checking the core: a sky,
// houses whose windows change on the ambient tick, and a bird that crosses
// now and then, so the loop switches between rest and motion.
package demo

import (
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/rhythm"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// windowGlyph is how a window looks; one constant so it is easy to swap.
const windowGlyph = '▪'

const birdSpeed = 12.0 // dots per second

type house struct{ x, w, h int }

// Scene is the demo scene.
type Scene struct {
	w, h      int
	seed      uint64
	houses    []house
	birdStart float64 // when the current bird set off; negative for none
	birdX     float64 // in dots; negative when no bird is out
}

// New returns the demo scene.
func New() *Scene { return &Scene{birdStart: -1, birdX: -1} }

// Events: a bird about every 30 seconds.
func (s *Scene) Events() ([]rhythm.Event, float64) {
	return []rhythm.Event{{Name: "bird", Size: rhythm.Small, Every: 30}}, 300
}

// Start sends a bird across.
func (s *Scene) Start(name string, t scene.Time) {
	if name == "bird" {
		s.birdStart = t.Now
	}
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

func unit(vals ...uint64) float64 {
	h := uint64(0x9e3779b97f4a7c15)
	for _, v := range vals {
		h = mix64(h ^ (v + 0x9e3779b97f4a7c15))
	}
	return float64(h>>11) / (1 << 53)
}

// Layout places the houses along the bottom; the same seed gives the same row.
func (s *Scene) Layout(w, h int, seed uint64) {
	s.w, s.h, s.seed = w, h, seed
	s.houses = s.houses[:0]
	for x, i := 1, uint64(0); x < w; i++ {
		hw := 6 + int(unit(seed, i, 1)*8)
		hh := h/4 + int(unit(seed, i, 2)*float64(h/3))
		s.houses = append(s.houses, house{x: x, w: hw, h: hh})
		x += hw + 1 + int(unit(seed, i, 3)*4)
	}
}

// Update moves the bird until it leaves the window.
func (s *Scene) Update(t scene.Time) {
	s.birdX = -1
	if s.birdStart < 0 {
		return
	}
	if x := (t.Now - s.birdStart) * birdSpeed; x <= float64(s.w*2) {
		s.birdX = x
		return
	}
	s.birdStart = -1
}

// Moving is true while the bird is out.
func (s *Scene) Moving() bool { return s.birdX >= 0 }

func lerp(a, b grid.RGB, t float64) grid.RGB {
	f := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return grid.RGB{R: f(a.R, b.R), G: f(a.G, b.G), B: f(a.B, b.B)}
}

var (
	nightTop = grid.RGB{R: 8, G: 10, B: 26}
	nightLow = grid.RGB{R: 30, G: 30, B: 62}
	dayTop   = grid.RGB{R: 86, G: 146, B: 222}
	dayLow   = grid.RGB{R: 188, G: 214, B: 236}
	wallDay  = grid.RGB{R: 90, G: 92, B: 104}
	wallNite = grid.RGB{R: 16, G: 16, B: 26}
	litWarm  = grid.RGB{R: 255, G: 194, B: 108}
)

// Draw paints sky, houses, windows and the bird, back to front.
func (s *Scene) Draw(c *grid.Canvas, t scene.Time) {
	sky := c.Layer("sky", grid.Field, ' ')
	houses := c.Layer("houses", grid.Field, '▒')
	windows := c.Layer("windows", grid.Glyphs, ' ')
	birds := c.Layer("birds", grid.Dots, ' ')

	top, low := lerp(nightTop, dayTop, t.Daylight), lerp(nightLow, dayLow, t.Daylight)
	ph := s.h * 2
	for py := 0; py < ph; py++ {
		col := lerp(top, low, float64(py)/float64(ph))
		for x := 0; x < s.w; x++ {
			c.Fill(sky, x, py, col)
		}
	}

	wall := lerp(wallNite, wallDay, t.Daylight)
	glass := lerp(wall, dayLow, 0.3*t.Daylight)
	lit := lerp(litWarm, glass, t.Daylight*0.85)
	for i, hs := range s.houses {
		for py := ph - hs.h*2; py < ph; py++ {
			for x := hs.x; x < hs.x+hs.w; x++ {
				c.Fill(houses, x, py, wall)
			}
		}
		// Each window keeps its state for its own number of ticks, so lights
		// change now and then, always on the shared tick.
		for y := s.h - hs.h + 1; y < s.h-1; y++ {
			for x := hs.x + 1; x < hs.x+hs.w-1; x += 2 {
				k := uint64(i)<<32 | uint64(x)<<16 | uint64(y)
				period := 10 + unit(s.seed, k, 1)*50
				on := unit(s.seed, k, uint64(t.Tick/period)) < 0.4
				col := glass
				if on && t.Daylight < 0.6 {
					col = lit
				}
				c.Glyph(windows, x, y, windowGlyph, col)
			}
		}
	}

	if s.birdX >= 0 {
		bx, by := int(s.birdX), s.h
		flap := int(t.Now*6) % 2
		col := lerp(grid.RGB{R: 220, G: 220, B: 230}, grid.RGB{R: 30, G: 30, B: 40}, t.Daylight)
		c.Dot(birds, bx, by+flap, col)
		c.Dot(birds, bx+1, by+1-flap, col)
		c.Dot(birds, bx+2, by+flap, col)
	}
}
