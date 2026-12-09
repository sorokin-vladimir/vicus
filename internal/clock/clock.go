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

// Clock tells the scene's date and hour at a moment.
type Clock struct {
	spec       Spec
	dayMinutes float64
	// In Fast mode the days run from baseDays at baseTime, and the weather's
	// spells from baseSpell.
	baseDays  float64
	baseSpell float64
	baseTime  time.Time
	paused    bool
	frozen    float64 // the days shown while paused
	frozenSp  float64 // and the spell days
}

// New returns a clock; dayMinutes is the length of a day in Fast mode.
func New(spec Spec, dayMinutes float64, start time.Time) *Clock {
	d := daysOf(start)
	return &Clock{spec: spec, dayMinutes: dayMinutes, baseDays: d, baseSpell: d, baseTime: start}
}

// Pace is how many times faster than real time the clock runs: 1440 over
// the day's minutes in Fast mode, 1 otherwise (ADR 0007).
func (c *Clock) Pace() float64 {
	if c.spec.Mode == Fast {
		return minutesPerDay / c.dayMinutes
	}
	return 1
}

const minutesPerDay = 1440

// SpellDays is the time the weather's spells run on, in days like Days: the
// date itself, except in Fast mode, where it runs at the square root of the
// pace, so the weather changes a few times a fast day instead of every
// minute (ADR 0007).
func (c *Clock) SpellDays(now time.Time) float64 {
	if c.paused {
		return c.frozenSp
	}
	if c.spec.Mode == Fast {
		return c.baseSpell + now.Sub(c.baseTime).Minutes()*math.Sqrt(c.Pace())/minutesPerDay
	}
	return c.Days(now)
}

// Days is the scene's date and time at now: days since 1970-01-01 in local
// time, with the hour as the fraction. A fast clock runs through dates too,
// so slow cycles such as the moon's phases go by faster.
func (c *Clock) Days(now time.Time) float64 {
	if c.paused {
		return c.frozen
	}
	switch c.spec.Mode {
	case Fixed:
		return math.Floor(daysOf(now)) + c.spec.Hour/24
	case Fast:
		return c.baseDays + now.Sub(c.baseTime).Minutes()/c.dayMinutes
	case Real:
	}
	return daysOf(now)
}

// Hour is the scene hour at now, from 0 up to 24.
func (c *Clock) Hour(now time.Time) float64 {
	if c.spec.Mode == Fixed {
		return c.spec.Hour
	}
	d := c.Days(now)
	return wrap((d - math.Floor(d)) * 24)
}

// Paused reports whether the clock stands still.
func (c *Clock) Paused() bool { return c.paused }

// TogglePause stops the clock at now, or starts it again. A fast day goes on
// from where it stopped; the real clock goes back to the real time.
func (c *Clock) TogglePause(now time.Time) {
	if !c.paused {
		c.frozen, c.frozenSp = c.Days(now), c.SpellDays(now)
		c.paused = true
		return
	}
	c.paused = false
	c.baseDays, c.baseSpell, c.baseTime = c.frozen, c.frozenSp, now
}

// daysOf is t as days since 1970-01-01 in t's own time zone.
func daysOf(t time.Time) float64 {
	_, offset := t.Zone()
	return (float64(t.Unix()+int64(offset)) + float64(t.Nanosecond())/1e9) / 86400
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
