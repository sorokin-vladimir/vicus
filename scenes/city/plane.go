package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// The plane: at night a blinking light, by day a small silhouette of Braille
// dots that leaves a contrail in a clear or cloudy sky. The contrail stays
// after the plane has gone, thins, spreads and fades over a few minutes. It
// is slow life: it changes only every contrailStep seconds of the ambient
// tick, so a fading trail costs a redraw now and then, not a frame rate.
const (
	contrailLife   = 240.0 // seconds a stretch of contrail lasts
	contrailStep   = 8.0   // seconds between two looks of a fading contrail
	contrailGap    = 0.0   // seconds the trail keeps clear behind the plane's tail cell
	contrailAlpha  = 0.6   // how far a fresh trail turns its pixels white
	contrailFade   = 0.3   // extra fading with age, on top of the plain linear one
	contrailSpread = 0.8   // how much of the trail an old stretch spreads into the row below
	contrailThin   = 1.2   // how deep the patches of an old trail break it
	contrailPatch  = 6.0   // cells per patch of an old trail
	contrailDrift  = 0.02  // cells a second the trail drifts at full wind
)

var (
	planeDay      = grid.RGB{R: 40, G: 40, B: 50} // the silhouette leans to it from the sky
	contrailColor = grid.RGB{R: 246, G: 248, B: 252}
)

// planeShape is the day silhouette in dots, seen from the side: dx counts
// back from the nose, dy down from the fin's top.
var planeShape = []struct{ dx, dy int }{
	{5, 0},                                         // the tail fin
	{0, 1}, {1, 1}, {2, 1}, {3, 1}, {4, 1}, {5, 1}, // the fuselage
	{2, 2}, {3, 2}, // the wing
}

const planeLen = 5 // dots from the nose to the tail fin, the largest dx above

// contrailWeather reports whether a plane leaves a visible trail: by day,
// in a clear or cloudy sky.
func contrailWeather(t scene.Time) bool {
	if t.Daylight <= 0.5 {
		return false
	}
	switch t.Weather.Name() {
	case "clear", "cloudy":
		return true
	}
	return false
}

// planePassed is when the plane crossed the dot column x.
func (s *Scene) planePassed(x int) float64 {
	start := -1.0
	if s.plane.dir < 0 {
		start = float64(s.w)
	}
	return s.plane.t0 + (float64(x)/2-start)/(float64(s.plane.dir)*planeSpeed)
}

func (s *Scene) drawPlane(c *grid.Canvas, lk *look) {
	s.drawContrail(c, lk)
	if !s.plane.on {
		return
	}
	if lk.t.Daylight > 0.5 {
		dots := c.Layer("plane-day", grid.Dots, ' ')
		col := grid.Mix(lk.pal.skyTop, planeDay, 0.7)
		nose := int(s.planeX(lk.t.Now) * 2)
		for _, d := range planeShape {
			c.Dot(dots, nose-s.plane.dir*d.dx, s.plane.y*4+d.dy, col)
		}
		return
	}
	glyphs := c.Layer("plane", grid.Glyphs, ' ')
	x := int(s.planeX(lk.t.Now))
	if math.Mod(lk.t.Now*0.8, 1) < 0.12 { // the white strobe
		c.Glyph(glyphs, x, s.plane.y, '•', planeWhite)
	} else {
		c.Glyph(glyphs, x, s.plane.y, '·', planeRed)
	}
}

// drawContrail lays the trail into the sky along the fuselage's half-block
// row, from where the plane came in to a little behind it: a soft streak
// that, as it ages, fades, spreads into the row below and breaks into
// patches. Clouds drawn after it pass in front.
func (s *Scene) drawContrail(c *grid.Canvas, lk *look) {
	if !s.plane.trail || s.plane.dir == 0 {
		return
	}
	slow := math.Floor(lk.t.Tick/contrailStep) * contrailStep
	py := s.plane.y*2 + 1 // the fuselage's dot row, 4y+1, falls in this half
	shift := int(lk.t.Weather.Wind * contrailDrift * math.Max(0, slow-s.plane.t0))
	key := uint64(s.plane.t0 * 1000)
	// The cells the silhouette's dots sit in: a dot cell takes one
	// background for both halves, so a trail pixel there would stretch into
	// a tall block. The trail starts in the cell behind the tail.
	lo, hi := 1, 0
	if s.plane.on && lk.t.Daylight > 0.5 {
		nose := int(s.planeX(lk.t.Now) * 2)
		tail := nose - s.plane.dir*planeLen
		lo, hi = int(math.Floor(float64(min(nose, tail))/2)), int(math.Floor(float64(max(nose, tail))/2))
	}
	for x := range s.w {
		passed := s.planePassed(2*x + 1)
		if lk.t.Now-passed < contrailGap || (x+shift >= lo && x+shift <= hi) {
			continue // the plane is not there yet, or still there
		}
		age := math.Max(0, slow-passed)
		if age > contrailLife {
			continue
		}
		f := age / contrailLife
		patch := 1 - contrailThin*f*valueNoise(s.seed, key, float64(x)/contrailPatch, 0)
		a := contrailAlpha * (1 - contrailFade*f) * (1 - f) * patch
		c.Blend(x+shift, py, contrailColor, a)
		c.Blend(x+shift, py+1, contrailColor, a*contrailSpread*f)
	}
}
