package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// The moon follows the real sky, simplified: its phase comes from the date,
// and it crosses the sky east to west, left to right as the city faces south,
// up for twelve hours around its transit. A new moon transits at noon, a
// first quarter at 18:00, a full moon at midnight, a last quarter at 6:00, so
// a full moon is up all night and a new moon not at all.
const (
	synodicMonth = 29.530588853 // days from new moon to new moon
	newMoonDay   = 10962.76     // a new moon, 2000-01-06 18:14 UTC, in days since 1970-01-01
	moonRadius   = 3.2          // in half-block pixels, which are about square
	moonHorizon  = 0.62         // share of the sky's height where it rises and sets, behind the skyline
	moonZenith   = 0.10         // share at its highest
	moonSpan     = 0.45         // half the share of the width it crosses
	earthshine   = 0.07         // how much of the moon's light the dark part shows at night
	moonGlare    = 2.5          // half-block pixels around the disc with no stars
	dayMoonLit   = 0.4          // the least lit share of the disc that shows by day
)

// moonPhase is 0 at new moon, 0.5 at full, and runs towards 1 at the next.
func moonPhase(days float64) float64 {
	p := math.Mod((days-newMoonDay)/synodicMonth, 1)
	if p < 0 {
		p++
	}
	return p
}

// moonPlace is the moon's centre in half-block pixels, or false while it is
// below the horizon.
func (s *Scene) moonPlace(t scene.Time) (x, y float64, up bool) {
	transit := math.Mod(12+moonPhase(t.Days)*24, 24)
	ha := math.Mod(t.Hour-transit+36, 24) - 12 // hours from transit
	if math.Abs(ha) >= 6 {
		return 0, 0, false
	}
	f := ha / 6
	ph := float64(s.h * 2)
	alt := math.Cos(f * math.Pi / 2)
	return float64(s.w) * (0.5 + moonSpan*f), ph * (moonHorizon - (moonHorizon-moonZenith)*alt), true
}

// drawMoon paints the lit part of the disc by phase, the right side while
// waxing and the left while waning, and the dark part with a faint
// earthshine at night. Buildings painted later hide it near the horizon.
func (s *Scene) drawMoon(c *grid.Canvas, lk *look) {
	mx, my, up := s.moonPlace(lk.t)
	if !up {
		return
	}
	p := moonPhase(lk.t.Days)
	// By day only a moon from about a quarter to full shows, as a whitish
	// disc; a thin crescent near the sun is lost in its glare.
	if lit := (1 - math.Cos(2*math.Pi*p)) / 2; lk.t.Daylight > 0.5 && lit < dayMoonLit {
		return
	}
	// Snap the centre to a pixel corner, so the disc keeps one symmetric
	// shape as it moves instead of shimmering.
	mx, my = math.Round(mx), math.Round(my)
	moon := c.Layer("moon", grid.Field, '█')
	sky := c.Layer("sky", grid.Field, ' ')
	k := math.Cos(2 * math.Pi * p)
	// By day the moon is a whitish disc; fog blurs it into the sky.
	pale := math.Min(0.95, lk.t.Daylight*0.45+lk.fog*0.7)
	ph := s.h * 2
	for py := int(my - moonRadius - 1); py <= int(my+moonRadius+1); py++ {
		if py < 0 || py >= ph {
			continue
		}
		for px := int(mx - moonRadius - 1); px <= int(mx+moonRadius+1); px++ {
			nx := (float64(px) + 0.5 - mx) / moonRadius
			ny := (float64(py) + 0.5 - my) / moonRadius
			if nx*nx+ny*ny > 1 {
				continue
			}
			edge := math.Sqrt(1-ny*ny) * k // the terminator at this row
			switch lit := (p < 0.5 && nx > edge) || (p >= 0.5 && nx < -edge); {
			case lit:
				c.Fill(moon, px, py, grid.Mix(moonColor, lk.sky[py], pale))
			case lk.t.Daylight < 0.3:
				c.Fill(sky, px, py, grid.Mix(lk.sky[py], moonColor, earthshine))
			}
		}
	}
}
