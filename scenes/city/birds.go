package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// Birds cross the day sky now and then: a small ambient event. Most of the
// year it is a loose flock whose birds drift about within it; in the spring
// and autumn migrations it is mostly a V. Each bird is three Braille dots
// whose wings beat through four poses, on its own phase. A flock asks for a
// few frames a second, not the full rate: it moves under a dot a frame.
//
// From October to February a murmuration may gather at dusk: a large event,
// a cloud of single dots that stretches, turns and ripples as it drifts
// slowly over the city.
const (
	birdsEvery   = 150.0 // mean seconds between flocks by day
	birdFPS      = 8.0   // frames a second while a flock is out
	birdSpeed    = 6.0   // dots a second
	birdBob      = 0.8   // dots a bird rises and falls in the flock
	birdBobHz    = 0.3   // bobs a second
	birdFlapHz   = 2.5   // wing beats a second
	birdTop      = 0.20  // share of the sky's height flocks fly in, from
	birdBottom   = 0.45  // to
	birdDarkness = 0.75  // how far a bird turns from the sky to its colour

	// The V of a migration.
	veeShare  = 0.7 // share of migration flocks that fly in a V
	veeMin    = 6
	veeMax    = 12
	veeSpaceX = 7.0 // dots back per rank
	veeSpaceY = 3.0 // dots aside per rank
	veeJitter = 2.0 // dots a bird strays from its place

	// A loose flock.
	looseMin    = 5
	looseMax    = 12
	looseW      = 30.0 // dots: how wide the flock spreads
	looseH      = 10.0 // and how tall
	looseSpread = 2.2  // noise sits mostly near its middle: stretch it over the area
	looseWander = 0.12 // how fast birds drift about within it
	looseWave   = 3.0  // dots the whole flock rises and falls
	looseWaveHz = 0.05

	// The murmuration.
	murmurEvery  = 1500.0 // mean seconds between murmurations in the season
	murmurFPS    = 12.0
	murmurLife   = 80.0 // seconds over the window
	murmurMin    = 160
	murmurMax    = 260
	murmurW      = 16.0 // dots: the cloud's half width, on average
	murmurH      = 6.0  // and half height
	murmurMorph  = 0.07 // how fast the cloud changes shape
	murmurRipple = 4.0  // dots a wave pushes the birds aside
	murmurTop    = 0.15 // share of the sky's height the cloud's centre flies in, from
	murmurBottom = 0.35 // to
)

var birdColor = grid.RGB{R: 30, G: 30, B: 36}

// birdPoses are the wing beat, dots around the body: raised, level,
// lowered, level.
var birdPoses = [4][3]struct{ dx, dy int }{
	{{-1, -1}, {0, 0}, {1, -1}},
	{{-1, 0}, {0, 0}, {1, 0}},
	{{-1, 1}, {0, 0}, {1, 1}},
	{{-1, 0}, {0, 0}, {1, 0}},
}

type flock struct {
	on  bool
	vee bool
	t0  float64
	dir int
	y   float64 // dots: the flock's height
	n   int
	key uint64
}

type murmuration struct {
	on  bool
	t0  float64
	dir int
	y   float64 // dots: the cloud centre's height
	n   int
	key uint64
}

// dayOfYear counts from 1 January, near enough: the clock's days start at
// 1970-01-01.
func dayOfYear(days float64) float64 {
	return math.Mod(days, daysInYear)
}

const daysInYear = 365.2425

// migrating reports whether birds are on their way: March to mid-May and
// September to mid-November.
func migrating(days float64) bool {
	d := dayOfYear(days)
	return (d >= 59 && d < 135) || (d >= 243 && d < 319)
}

// murmurSeason is October to February, when starlings gather.
func murmurSeason(days float64) bool {
	d := dayOfYear(days)
	return d >= 273 || d < 59
}

// birdWeather reports whether birds fly: not in rain, snow or thick fog.
func birdWeather(w weather.Weather) bool {
	if _, snow := snowKindOf(w); snow || raining(w) {
		return false
	}
	return w.Name() != "fog"
}

func (s *Scene) startBirds(t scene.Time, k uint64) {
	if t.Daylight <= 0.5 || !birdWeather(t.Weather) {
		return
	}
	f := flock{
		on:  true,
		vee: migrating(t.Days) && unit(s.seed, k, 33) < veeShare,
		t0:  t.Now,
		dir: side(s.seed, k, 30),
		y:   float64(s.h*4) * (birdTop + (birdBottom-birdTop)*unit(s.seed, k, 31)),
		key: k,
	}
	lo, hi := looseMin, looseMax
	if f.vee {
		lo, hi = veeMin, veeMax
	}
	f.n = lo + int(unit(s.seed, k, 32)*float64(hi-lo+1))
	s.flock = f
}

func (s *Scene) startMurmuration(t scene.Time, k uint64) {
	if t.Daylight <= 0.1 || !birdWeather(t.Weather) || !murmurSeason(t.Days) {
		return
	}
	s.murmur = murmuration{
		on:  true,
		t0:  t.Now,
		dir: side(s.seed, k, 40),
		y:   float64(s.h*4) * (murmurTop + (murmurBottom-murmurTop)*unit(s.seed, k, 41)),
		n:   murmurMin + int(unit(s.seed, k, 42)*float64(murmurMax-murmurMin+1)),
		key: k,
	}
}

// flockLead is where the flock's front is, in dots.
func (s *Scene) flockLead(now float64) float64 {
	start := -2.0
	if s.flock.dir < 0 {
		start = float64(s.w*2) + 2
	}
	return start + float64(s.flock.dir)*birdSpeed*(now-s.flock.t0)
}

// birdAt is bird i's body in dots at now.
func (s *Scene) birdAt(i int, now float64) (x, y float64) {
	f := s.flock
	lead := s.flockLead(now)
	bob := birdBob * math.Sin(2*math.Pi*(birdBobHz*now+unit(f.key, uint64(i), 3)))
	if f.vee {
		// The leader is bird 0; the others fall back in ranks to either side.
		rank := float64((i + 1) / 2)
		aside := 1.0
		if i%2 == 0 {
			aside = -1
		}
		jx := veeJitter * (unit(f.key, uint64(i), 1) - 0.5) * 2
		jy := veeJitter * (unit(f.key, uint64(i), 2) - 0.5)
		return lead - float64(f.dir)*(rank*veeSpaceX+jx), f.y + aside*rank*veeSpaceY + jy + bob
	}
	// Each bird wanders over the flock's area along its own smooth path.
	t := looseWander * (now - f.t0)
	spread := func(n float64) float64 { return math.Max(-0.5, math.Min(0.5, (n-0.5)*looseSpread)) }
	u := spread(valueNoise(f.key, uint64(i), t+float64(i)*7.3, 0))
	v := spread(valueNoise(f.key, uint64(i), t+float64(i)*3.1, 5))
	wave := looseWave * math.Sin(2*math.Pi*(looseWaveHz*now+unit(f.key, 9)))
	return lead - float64(f.dir)*(u+0.5)*looseW, f.y + v*looseH + wave + bob
}

// flockSpan is how far behind the front the flock reaches, in dots.
func (s *Scene) flockSpan() float64 {
	if s.flock.vee {
		return float64(s.flock.n/2+1)*veeSpaceX + veeJitter
	}
	return looseW
}

// updateBirds ends a flock once it has left the window, and a murmuration
// once its time is up.
func (s *Scene) updateBirds(now float64) {
	if s.flock.on {
		tail := s.flockLead(now) - float64(s.flock.dir)*s.flockSpan()
		if (s.flock.dir > 0 && tail > float64(s.w*2)+2) || (s.flock.dir < 0 && tail < -2) {
			s.flock.on = false
		}
	}
	if s.murmur.on && now-s.murmur.t0 > murmurLife {
		s.murmur.on = false
	}
}

func (s *Scene) drawBirds(c *grid.Canvas, lk *look) {
	s.drawMurmuration(c, lk)
	if !s.flock.on {
		return
	}
	l := c.Layer("birds", grid.Dots, ' ')
	for i := range s.flock.n {
		x, y := s.birdAt(i, lk.t.Now)
		bx, by := int(math.Round(x)), int(math.Round(y))
		col := grid.Mix(lk.sky[min(max(by/2, 0), len(lk.sky)-1)], birdColor, birdDarkness)
		pose := int(math.Floor(4*(birdFlapHz*lk.t.Now+unit(s.flock.key, uint64(i), 4)))) % 4
		for _, d := range birdPoses[pose] {
			c.Dot(l, bx+d.dx, by+d.dy, col)
		}
	}
}

// drawMurmuration draws the cloud. Each bird keeps a place in a unit disc;
// the disc is stretched, turned and sheared by slow noise, a wave runs
// through it, and its centre crosses the window slowing down over the
// city. Birds are single dots here: from afar a starling is a speck.
func (s *Scene) drawMurmuration(c *grid.Canvas, lk *look) {
	m := s.murmur
	if !m.on {
		return
	}
	l := c.Layer("murmuration", grid.Dots, ' ')
	age := lk.t.Now - m.t0
	u := age / murmurLife
	// The centre: fast in, slow over the middle, fast out.
	f := u + 0.8*math.Sin(2*math.Pi*u)/(2*math.Pi)
	span := float64(s.w*2) + 4*murmurW
	cx := -2*murmurW + f*span
	if m.dir < 0 {
		cx = float64(s.w*2) + 2*murmurW - f*span
	}
	t := murmurMorph * age
	n := func(k uint64) float64 { return valueNoise(m.key, k, t, float64(k)) }
	sx := murmurW * (0.5 + n(1))
	sy := murmurH * (0.5 + n(2))
	turn := (n(3) - 0.5) * 1.2
	shear := (n(4) - 0.5) * 1.5
	cy := m.y + (n(5)-0.5)*murmurH
	sin, cos := math.Sincos(turn)
	for i := range m.n {
		// A place in the disc, denser towards the middle.
		r := math.Sqrt(unit(m.key, uint64(i), 1))
		a := 2 * math.Pi * unit(m.key, uint64(i), 2)
		px, py := r*math.Cos(a), r*math.Sin(a)
		px += murmurRipple / murmurW * math.Sin(3*py+2*math.Pi*t*3)
		x, y := px*sx, py*sy+shear*px*sy
		bx := cx + x*cos - y*sin
		by := cy + x*sin + y*cos
		col := grid.Mix(lk.sky[min(max(int(by)/2, 0), len(lk.sky)-1)], birdColor, birdDarkness)
		c.Dot(l, int(math.Round(bx)), int(math.Round(by)), col)
	}
}
