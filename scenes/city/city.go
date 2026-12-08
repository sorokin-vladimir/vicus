// Package city is the night city: a layered skyline whose windows live on
// their own schedules, a viaduct with a train, a plane now and then, and
// fireworks on some nights.
package city

import (
	"math"

	"github.com/sorokin-vladimir/vicus/internal/rhythm"
	"github.com/sorokin-vladimir/vicus/internal/scene"
	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// windowGlyph is how a window looks, one every other column; one constant so
// it is easy to swap (the quadrant '▘' was the runner-up).
const windowGlyph = '▪'

const (
	trainSpeed  = 40.0 // dots per second
	carLen      = 26   // dots, the last two a gap
	planeSpeed  = 2.5  // cells per second
	burstLife   = 2.4  // seconds a burst of sparks lasts
	burstSparks = 48
	quietWindow = 300.0 // seconds between two large events
	lampEvery   = 9     // cells between the viaduct's lamps
	haloRadius  = 2.6   // half-block pixels a lamp's halo reaches
	haloBase    = 0.07  // halo strength in clear air
	haloFog     = 0.18  // added in thick fog
	fullFPS     = 60.0  // ask for as much as the loop allows: smooth motion
)

// building is one block; its height is a share of the scene height, so the
// city keeps its shape when the window changes.
type building struct {
	x, w    int
	h       float64
	antenna bool
}

// row is one depth of buildings, generated left to right from the seed.
type row struct {
	id                 uint64
	minW, maxW, maxGap int
	minH, maxH         float64
	windows            bool
	seq                []building
}

func (r *row) generate(seed uint64, upto int) {
	r.seq = r.seq[:0]
	for x, i := -3, uint64(0); x < upto; i++ {
		u := func(k uint64) float64 { return unit(seed, r.id, i, k) }
		gap := int(u(1) * float64(r.maxGap+1))
		w := r.minW + int(u(2)*float64(r.maxW-r.minW+1))
		b := building{x: x + gap, w: w, h: r.minH + u(3)*(r.maxH-r.minH), antenna: r.windows && w >= 5 && u(4) < 0.18}
		r.seq = append(r.seq, b)
		x = b.x + b.w
	}
}

type train struct {
	on     bool
	t0     float64
	dir    int
	length int // dots
}

type plane struct {
	on    bool
	t0    float64
	dir   int
	y     int
	trail bool // leaves a contrail, which outlives the plane
}

type burst struct {
	x, y, t0 float64 // dots, dots, seconds
	color    int
	key      uint64
}

// Scene is the city.
type Scene struct {
	w, h   int
	seed   uint64
	rows   [3]*row // far, mid, near
	train  train
	plane  plane
	bursts []burst
	strike strike
	flock  flock
	murmur murmuration
	// weather and date as of the last update, for FPS (rain and snow need
	// frames) and Plays (birds and murmurations depend on them).
	weather weather.Weather
	days    float64
}

// New returns the city.
func New() *Scene {
	return &Scene{rows: [3]*row{
		{id: 1, minW: 3, maxW: 9, maxGap: 1, minH: 0.30, maxH: 0.62},
		{id: 2, minW: 4, maxW: 10, maxGap: 2, minH: 0.22, maxH: 0.50, windows: true},
		{id: 3, minW: 5, maxW: 13, maxGap: 3, minH: 0.12, maxH: 0.40, windows: true},
	}}
}

// Layout generates the skyline for a window of w x h; the same seed gives the
// same buildings at the same columns, whatever the width.
func (s *Scene) Layout(w, h int, seed uint64) {
	s.w, s.h, s.seed = w, h, seed
	for _, r := range s.rows {
		r.generate(seed, w+4)
	}
}

// Events: a train and a plane now and then, fireworks on some nights, flocks
// of birds by day, lightning in a storm.
func (s *Scene) Events() ([]rhythm.Event, float64) {
	return []rhythm.Event{
		{Name: "train", Size: rhythm.Large, Every: 240},
		{Name: "plane", Size: rhythm.Large, Every: 330},
		{Name: "fireworks", Size: rhythm.Large, Every: 1800, From: 21, To: 1},
		{Name: "lightning", Size: rhythm.Small, Every: lightningEvery}, // only in a storm
		{Name: "birds", Size: rhythm.Small, Every: birdsEvery, From: 7, To: 18},
		{Name: "murmuration", Size: rhythm.Large, Every: murmurEvery, From: 15, To: 19}, // autumn and winter dusk
	}, quietWindow
}

// Start begins an event.
func (s *Scene) Start(name string, t scene.Time) {
	k := uint64(t.Now * 1000)
	switch name {
	case "train":
		s.train = train{on: true, t0: t.Now, dir: side(s.seed, k, 1), length: carLen * (3 + int(unit(s.seed, k, 2)*4))}
	case "plane":
		s.plane = plane{on: true, t0: t.Now, dir: side(s.seed, k, 3), y: 1 + int(unit(s.seed, k, 4)*float64(s.h)*0.2), trail: contrailWeather(t)}
	case "fireworks":
		n := 3 + int(unit(s.seed, k, 5)*4)
		for i := 0; i < n; i++ {
			bk := mix64(k ^ uint64(i+1)*0x9e3779b97f4a7c15)
			s.bursts = append(s.bursts, burst{
				x:     (0.15 + 0.7*unit(s.seed, bk, 1)) * float64(s.w*2),
				y:     (0.12 + 0.25*unit(s.seed, bk, 2)) * float64(s.h*4),
				t0:    t.Now + 1 + unit(s.seed, bk, 3)*4,
				color: int(unit(s.seed, bk, 4) * float64(len(sparks))),
				key:   bk,
			})
		}
	case "lightning":
		s.startLightning(t, k)
	case "birds":
		s.startBirds(t, k)
	case "murmuration":
		s.startMurmuration(t, k)
	}
}

// Plays: every event but lightning, which needs a storm, and birds, which
// stay in out of rain, snow and fog; a murmuration also needs its season.
func (s *Scene) Plays(name string) bool {
	switch name {
	case "lightning":
		return s.weather.Storm()
	case "birds":
		return birdWeather(s.weather)
	case "murmuration":
		return birdWeather(s.weather) && murmurSeason(s.days)
	}
	return true
}

// Update ends events that have left the window.
func (s *Scene) Update(t scene.Time) {
	s.weather, s.days = t.Weather, t.Days
	if s.train.on {
		tail := s.trainHead(t.Now) - float64(s.train.dir*s.train.length)
		if (s.train.dir > 0 && tail > float64(s.w*2)) || (s.train.dir < 0 && tail < 0) {
			s.train.on = false
		}
	}
	if s.plane.on {
		if x := s.planeX(t.Now); x < -4 || x > float64(s.w+4) { // the day silhouette is three cells long
			s.plane.on = false
		}
	}
	if s.strike.on && t.Now-s.strike.t0 > s.strikeLife() {
		s.strike.on = false
	}
	s.updateBirds(t.Now)
	live := s.bursts[:0]
	for _, b := range s.bursts {
		if t.Now < b.t0+burstLife {
			live = append(live, b)
		}
	}
	s.bursts = live
}

// FPS asks for the full frame rate while a train, a plane, fireworks or a
// lightning strike are out, a few frames for a flock of birds or for falling
// rain or snow, and rests otherwise.
func (s *Scene) FPS() float64 {
	if s.train.on || s.plane.on || len(s.bursts) > 0 || s.strike.on {
		return fullFPS
	}
	fps := 0.0
	if s.flock.on {
		fps = birdFPS
	}
	if s.murmur.on {
		fps = math.Max(fps, murmurFPS)
	}
	if raining(s.weather) {
		fps = math.Max(fps, rainFPS)
	}
	if kind, ok := snowKindOf(s.weather); ok {
		fps = math.Max(fps, kind.fps)
	}
	return fps
}

// trainHead is the head of the train in dots.
func (s *Scene) trainHead(now float64) float64 {
	start := 0.0
	if s.train.dir < 0 {
		start = float64(s.w * 2)
	}
	return start + float64(s.train.dir)*trainSpeed*(now-s.train.t0)
}

// planeX is the plane's column.
func (s *Scene) planeX(now float64) float64 {
	start := -1.0
	if s.plane.dir < 0 {
		start = float64(s.w)
	}
	return start + float64(s.plane.dir)*planeSpeed*(now-s.plane.t0)
}

func side(vals ...uint64) int {
	if unit(vals...) < 0.5 {
		return -1
	}
	return 1
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

func hash(vals ...uint64) uint64 {
	h := uint64(0x9e3779b97f4a7c15)
	for _, v := range vals {
		h = mix64(h ^ (v + 0x9e3779b97f4a7c15))
	}
	return h
}

// unit is a number in [0, 1) that depends only on vals.
func unit(vals ...uint64) float64 { return float64(hash(vals...)>>11) / (1 << 53) }
