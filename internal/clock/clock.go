// Package clock is the scene clock: the hour a scene shows and how light it
// is. The hour comes from the real local time, an accelerated day, or stays
// fixed.
package clock

import (
	"math"
	"time"
)

// Mode says where the hour comes from.
type Mode int

const (
	Real  Mode = iota // the local time
	Fast              // an accelerated day, starting at the real hour
	Fixed             // one hour that does not move
)

// Spec is a parsed --time value.
type Spec struct {
	Mode Mode
	Hour float64 // for Fixed
}

// Clock tells the scene hour at a moment.
type Clock struct {
	spec       Spec
	dayMinutes float64
	// In Fast mode the hour runs from baseHour at baseTime.
	baseHour float64
	baseTime time.Time
	paused   bool
	frozen   float64 // the hour shown while paused
}

// New returns a clock; dayMinutes is the length of a day in Fast mode.
func New(spec Spec, dayMinutes float64, start time.Time) *Clock {
	return &Clock{spec: spec, dayMinutes: dayMinutes, baseHour: hourOf(start), baseTime: start}
}

// Hour is the scene hour at now, from 0 up to 24.
func (c *Clock) Hour(now time.Time) float64 {
	if c.paused {
		return c.frozen
	}
	switch c.spec.Mode {
	case Fixed:
		return c.spec.Hour
	case Fast:
		return wrap(c.baseHour + now.Sub(c.baseTime).Minutes()*24/c.dayMinutes)
	case Real:
	}
	return hourOf(now)
}

// Paused reports whether the clock stands still.
func (c *Clock) Paused() bool { return c.paused }

// TogglePause stops the clock at now, or starts it again. A fast day goes on
// from where it stopped; the real clock goes back to the real time.
func (c *Clock) TogglePause(now time.Time) {
	if !c.paused {
		c.frozen = c.Hour(now)
		c.paused = true
		return
	}
	c.paused = false
	c.baseHour, c.baseTime = c.frozen, now
}

// Sun times, as in locus.
const (
	Sunrise  = 6.5
	Sunset   = 20.0
	Twilight = 1.0 // hours over which light fades in at dawn and out at dusk
)

// Daylight is 0 at night, 1 in full day, with a smooth ramp across twilight.
func Daylight(h float64) float64 {
	dawn := smoothstep(Sunrise-Twilight/2, Sunrise+Twilight/2, h)
	dusk := 1 - smoothstep(Sunset-Twilight/2, Sunset+Twilight/2, h)
	return math.Min(dawn, dusk)
}

func smoothstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// wrap brings an hour into [0, 24).
func wrap(h float64) float64 {
	h = math.Mod(h, 24)
	if h < 0 {
		h += 24
	}
	if h >= 24-1e-9 {
		h = 0
	}
	return h
}

func hourOf(t time.Time) float64 {
	return float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600 + float64(t.Nanosecond())/3.6e12
}
