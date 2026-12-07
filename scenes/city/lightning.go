package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// Lightning is a rhythm event that the city ignores outside a storm. A strike
// is one to three strokes in quick succession: each lights up the sky behind
// the city and, unless the strike stays inside the cloud, shows a zigzag bolt
// of Braille dots from the clouds down behind the skyline, with one branch.
// The bolt's path is a pure function of the strike's key, so restrikes follow
// the same channel, as real ones do.
const (
	lightningEvery = 25.0 // mean seconds between strikes in a storm
	strokeLen      = 0.07 // seconds a stroke burns
	strokeGap      = 0.14 // seconds from one stroke to the next, roughly
	afterglow      = 0.09 // seconds the sky takes to fade after a stroke
	flashSky       = 0.55 // how far the sky turns to the flash colour at night
	flashDay       = 0.6  // share of the flash the daylight takes away
	inCloud        = 0.4  // share of strikes that stay inside the cloud
	boltFrom       = 0.08 // the bolt starts this share of the height down
	boltTo         = 0.75 // and reaches down to this share, behind the city
	boltWander     = 0.45 // chance a step of the bolt turns sideways
)

var (
	flashColor = grid.RGB{R: 200, G: 204, B: 232}
	boltColor  = grid.RGB{R: 240, G: 240, B: 255}
	branchCol  = grid.RGB{R: 190, G: 194, B: 226}
)

type strike struct {
	on      bool
	t0      float64
	key     uint64
	strokes int
	x       float64 // dots: where the bolt leaves the cloud
	bolt    bool
}

// startLightning begins a strike, only in a storm.
func (s *Scene) startLightning(t scene.Time, k uint64) {
	if !t.Weather.Storm() {
		return
	}
	s.strike = strike{
		on:      true,
		t0:      t.Now,
		key:     k,
		strokes: 1 + int(unit(s.seed, k, 1)*3),
		x:       (0.1 + 0.8*unit(s.seed, k, 2)) * float64(s.w*2),
		bolt:    unit(s.seed, k, 3) >= inCloud,
	}
}

// strokeAt is the start of stroke i after the strike's beginning.
func (s *Scene) strokeAt(i int) float64 {
	if i == 0 {
		return 0
	}
	return float64(i)*strokeGap + 0.06*unit(s.seed, s.strike.key, 10, uint64(i))
}

// strikeLife is how long the strike lasts, its afterglow included.
func (s *Scene) strikeLife() float64 {
	return s.strokeAt(s.strike.strokes-1) + strokeLen + 3*afterglow
}

// flash is how bright the strike is at now: 1 while a stroke burns, fading
// after it; and whether a stroke burns.
func (s *Scene) flash(now float64) (float64, bool) {
	if !s.strike.on {
		return 0, false
	}
	t := now - s.strike.t0
	best := 0.0
	for i := range s.strike.strokes {
		d := t - s.strokeAt(i)
		switch {
		case d < 0:
		case d < strokeLen:
			return 1, true
		default:
			best = math.Max(best, math.Exp(-(d-strokeLen)/afterglow))
		}
	}
	return best, false
}

// drawFlash lights the sky and the clouds; the city drawn after it stays a
// silhouette against the light.
func (s *Scene) drawFlash(c *grid.Canvas, lk *look) {
	f, _ := s.flash(lk.t.Now)
	if f <= 0 {
		return
	}
	a := f * flashSky * (1 - flashDay*lk.light)
	for py := range s.h * 2 {
		for x := range s.w {
			c.Blend(x, py, flashColor, a)
		}
	}
}

// drawBolt draws the bolt while a stroke burns: a walk down from the cloud
// that steps sideways now and then, keeping its lean, and one branch that
// forks off partway and dies out sooner.
func (s *Scene) drawBolt(c *grid.Canvas, lk *look) {
	if _, burning := s.flash(lk.t.Now); !burning || !s.strike.bolt {
		return
	}
	l := c.Layer("lightning", grid.Dots, grid.NoMono)
	top := int(boltFrom * float64(s.h*4))
	bottom := int(boltTo * float64(s.h*4))
	fork := top + int((0.25+0.35*unit(s.seed, s.strike.key, 4))*float64(bottom-top))
	s.boltPath(c, l, s.strike.key, int(s.strike.x), top, bottom, boltColor, fork)
}

// boltPath walks one channel from x, y0 down to y1. At the row fork, if it
// is inside the walk, a branch leans off the other way for a share of what
// is left.
func (s *Scene) boltPath(c *grid.Canvas, l grid.Layer, key uint64, x, y0, y1 int, col grid.RGB, fork int) {
	lean := side(s.seed, key, 5)
	for y := y0; y < y1; y++ {
		u := unit(s.seed, key, 20, uint64(y))
		switch {
		case u < boltWander*0.3: // a sharp turn: the lean flips
			lean = -lean
			x += lean
		case u < boltWander:
			x += lean
		}
		c.Dot(l, x, y, col)
		if y == fork {
			end := y + int((0.2+0.25*unit(s.seed, key, 6))*float64(y1-y))
			s.boltPath(c, l, key^0x5bd1e995, x-lean, y+1, end, branchCol, -1)
		}
	}
}
