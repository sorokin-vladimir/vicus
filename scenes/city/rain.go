package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// Rain is two fields of short Braille streaks slanted by the wind: a far one
// between the viaduct and the near row, finer, dimmer and veiled by haze, and
// a near one in front of everything. Each drop is a pure function of its
// index and the time, so nothing is stored. Drizzle, rain and a storm differ
// in how dense, long, fast and slanted the streaks are: density grows faster
// than the precipitation, so a storm is a wall of water and plain rain stays
// light.
const (
	rainFPS     = 8.0  // frames a second while it rains: streaks blur the step
	rainDensity = 0.3  // drops per cell at full precipitation, near field
	rainCurve   = 1.6  // density grows as precipitation to this power
	rainSlant   = 0.8  // dots sideways per dot down at full wind
	rainLean    = 0.12 // the slant rain keeps with no wind
	rainHaze    = 0.35 // fog that heavy rain adds
)

// rainKind is how the drops look at a given precipitation.
type rainKind struct {
	speed  float64 // dots a second
	streak int     // dots in a streak, near field
	dense  float64 // drop count multiplier: drizzle is many small drops
}

// kindOf: drizzle is many fine short streaks, a little slower than rain;
// rain falls in streaks; a downpour in long fast ones.
func kindOf(precip float64) rainKind {
	switch {
	case precip < 0.3:
		return rainKind{speed: 36, streak: 2, dense: 3.5} // fast enough to read as water, not snow
	case precip < 0.75:
		return rainKind{speed: 40, streak: 3, dense: 1}
	}
	return rainKind{speed: 55, streak: 5, dense: 1}
}

// rainField is one of the two fields.
type rainField struct {
	name    string
	key     uint64
	density float64 // share of the near field's drops
	speed   float64 // share of the near field's speed
	shorter int     // dots off the near field's streak
	haze    float64 // how much the drops fade into the fog colour
}

var (
	rainFar  = rainField{name: "rain-far", key: 401, density: 0.8, speed: 0.75, shorter: 1, haze: 0.55}
	rainNear = rainField{name: "rain-near", key: 402, density: 1, speed: 1}
)

// Drops are a blue grey: darker than a light day sky, lighter than the
// walls; at night a dim one.
var (
	rainDay   = grid.RGB{R: 138, G: 152, B: 176}
	rainNight = grid.RGB{R: 108, G: 116, B: 140}
)

// raining reports whether the weather is drizzle, rain or a storm rather
// than snow or dry.
func raining(w weather.Weather) bool {
	switch w.Name() {
	case "drizzle", "rain", "storm":
		return true
	}
	return false
}

// drawRain paints one field of drops at the frame's motion time.
func (s *Scene) drawRain(c *grid.Canvas, lk *look, f rainField) {
	w := lk.t.Weather
	if !raining(w) {
		return
	}
	l := c.Layer(f.name, grid.Dots, grid.NoMono) // in mono drops would turn the shades to ripple
	kind := kindOf(w.Precip)
	col := grid.MixLab(grid.MixLab(rainNight, rainDay, lk.light), lk.fogColor, f.haze)
	slant := rainSlant * w.Wind
	if w.Wind >= 0 {
		slant += rainLean
	} else {
		slant -= rainLean
	}
	streak := max(1, kind.streak-f.shorter)
	span := float64(s.h*4 + streak) // a drop falls through the whole height, then starts over
	width := float64(s.w * 2)
	n := int(rainDensity * kind.dense * f.density * math.Pow(w.Precip, rainCurve) * float64(s.w*s.h))
	for i := range n {
		k := hash(s.seed, f.key, uint64(i))
		speed := kind.speed * f.speed * (0.8 + 0.4*unit(k, 1))
		fall := lk.t.Now * speed
		y := math.Mod(unit(k, 2)*span+fall, span) - float64(streak)
		// The drop drifts sideways by the slant for every dot it falls;
		// wrap it around the width so the field stays even.
		x := math.Mod(unit(k, 3)*width+slant*fall, width)
		if x < 0 {
			x += width
		}
		for j := range streak {
			c.DotSoft(l, int(x-slant*float64(j)), int(y-float64(j)), col)
		}
	}
}
