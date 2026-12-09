package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// Snow is two fields of soft Braille flakes, like the rain: a far one behind
// the near row, slower, calmer and veiled by haze, and a near one in front of
// everything. Each flake is a pure function of its index and the time. The
// three kinds differ in how they move: wet snow falls fairly straight in
// heavy clumps, powdery snow drifts down slowly and sways, and a blizzard
// drives fine flakes nearly sideways and hides the city in white.
const (
	snowDensity = 0.2 // flakes per cell at full precipitation, near field
	snowCurve   = 1.2 // density grows as precipitation to this power
)

// snowKind is how the flakes look and move in one kind of snow.
type snowKind struct {
	fps    float64 // frames a second: about one dot of travel a frame
	speed  float64 // dots a second down
	drift  float64 // dots sideways per dot down at full wind
	sway   float64 // dots a flake swings from side to side
	swayHz float64 // swings a second
	dense  float64 // flake count multiplier
	clump  float64 // share of flakes two dots wide
	wet    float64 // how far the colour leans to the grey of rain
	haze   float64 // fog the snow adds at full precipitation
}

var (
	wetSnow    = snowKind{fps: 10, speed: 14, drift: 0.25, sway: 0.6, swayHz: 0.3, dense: 0.6, clump: 0.5, wet: 0.35, haze: 0.3}
	powderSnow = snowKind{fps: 6, speed: 6, drift: 0.6, sway: 2.5, swayHz: 0.2, dense: 1, haze: 0.2}
	blizzard   = snowKind{fps: 12, speed: 20, drift: 2.2, sway: 0.8, swayHz: 0.6, dense: 1.6, haze: 0.7}
)

// snowKindOf reads the kind of snow off the weather; false when it does not
// snow.
func snowKindOf(w weather.Weather) (snowKind, bool) {
	switch w.Name() {
	case "wet-snow":
		return wetSnow, true
	case "snow":
		return powderSnow, true
	case "blizzard":
		return blizzard, true
	}
	return snowKind{}, false
}

// snowField is one of the two fields.
type snowField struct {
	name    string
	key     uint64
	density float64 // share of the near field's flakes
	speed   float64 // share of the near field's speed, drift and sway
	clumps  bool    // far flakes are too small to clump
	haze    float64 // how much the flakes fade into the fog colour
}

var (
	snowFar  = snowField{name: "snow-far", key: 501, density: 0.9, speed: 0.6, haze: 0.5}
	snowNear = snowField{name: "snow-near", key: 502, density: 1, speed: 1, clumps: true}
)

// Flakes are near white by day; at night a dim grey lit from below by the
// city.
var (
	snowDay   = grid.RGB{R: 232, G: 236, B: 244}
	snowNight = grid.RGB{R: 170, G: 172, B: 188}
)

// Against a bright sky a flake shows dark, as snow does against the light:
// when the background comes within snowContrast of the flake's lightness,
// the flake turns towards the background darkened by snowDarken.
const (
	snowContrast = 0.15 // Oklab lightness
	snowDarken   = 0.18
)

var snowShadow = grid.RGB{R: 60, G: 64, B: 76}

// flakeOn is the colour of a flake of colour col, of lightness colL, over the
// background bg; colL comes in worked out, being the same for every flake.
func flakeOn(bg, col grid.RGB, colL float64) grid.RGB {
	gap := colL - bg.Lightness()
	if gap >= snowContrast {
		return col
	}
	dark := grid.MixLab(bg, snowShadow, snowDarken)
	return grid.MixLab(col, dark, math.Min(1, (snowContrast-gap)/snowContrast))
}

// drawSnow paints one field of flakes at the frame's motion time.
func (s *Scene) drawSnow(c *grid.Canvas, lk *look, f snowField) {
	w := lk.t.Weather
	kind, ok := snowKindOf(w)
	if !ok {
		return
	}
	l := c.Layer(f.name, grid.Dots, grid.NoMono) // as with rain, flakes would ripple the shades
	col := grid.MixLab(snowNight, snowDay, lk.light)
	col = grid.MixLab(col, grid.MixLab(rainNight, rainDay, lk.light), kind.wet)
	col = grid.MixLab(col, lk.fogColor, f.haze)
	colL := col.Lightness()
	drift := kind.drift * w.Wind
	span := float64(s.h*4 + 1) // a flake falls through the whole height, then starts over
	width := float64(s.w * 2)
	n := int(snowDensity * kind.dense * f.density * math.Pow(w.Precip, snowCurve) * float64(s.w*s.h))
	for i := range n {
		k := hash(s.seed, f.key, uint64(i))
		speed := kind.speed * f.speed * (0.7 + 0.6*unit(k, 1))
		fall := lk.t.Now * speed
		y := math.Mod(unit(k, 2)*span+fall, span) - 1
		swing := kind.sway * f.speed * math.Sin(2*math.Pi*(kind.swayHz*lk.t.Now+unit(k, 4)))
		x := math.Mod(unit(k, 3)*width+drift*fall+swing, width)
		if x < 0 {
			x += width
		}
		fc := flakeOn(c.Behind(int(x), int(y)), col, colL)
		c.DotSoft(l, int(x), int(y), fc)
		switch {
		case math.Abs(drift) > 1: // driven sideways: a short streak behind the flake
			c.DotSoft(l, int(x)-int(math.Copysign(1, drift)), int(y), fc)
		case f.clumps && unit(k, 5) < kind.clump:
			c.DotSoft(l, int(x)+1, int(y), fc)
		}
	}
}
