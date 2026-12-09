package weather

import "math"

// Source is where a scene's weather comes from.
type Source interface {
	// At is the weather at days: days since 1970-01-01, local time.
	// spellDays is the time its spells run on: days itself, except with a
	// fast clock, where it runs slower than the date (ADR 0007).
	At(days, spellDays float64) Weather
}

// Fixed is a source that always gives the same weather, for --weather presets.
type Fixed Weather

// At returns the fixed weather.
func (f Fixed) At(_, _ float64) Weather { return Weather(f) }

// Generated is weather grown from a seed: a pure function of the seed and
// the date (ADR 0006). Time is cut into spells of 40 to 90 minutes; each
// spell draws its sky from the climate shares, and neighbouring spells blend
// over a quarter of an hour. Temperature follows the season and the hour, and
// some mornings bring fog.
type Generated struct{ seed uint64 }

// NewGenerated returns the weather of seed.
func NewGenerated(seed uint64) Generated { return Generated{seed} }

// The generated climate. Shares of time: clear, cloudy, overcast; the rest
// has precipitation.
const (
	shareClear    = 0.30
	shareCloudy   = 0.30
	shareOvercast = 0.25

	spellMinutes  = 65.0 // a spell's mean length
	spellJitter   = 12.5 // boundaries move this far either way: spells of 40 to 90 minutes
	blendMinutes  = 15.0 // neighbouring spells blend over this
	fogMornings   = 0.25 // share of mornings with fog
	meanTemp      = 7.0  // °C over the year
	seasonSwing   = 12.0 // °C from the year's mean to mid-July or mid-January
	daySwing      = 4.0  // °C from the day's mean to 15:00 or 3:00
	spellSwing    = 3.0  // °C a spell may add or take
	coldestDay    = 15   // of the year, mid-January
	daysInYear    = 365.2425
	minutesPerDay = 1440
)

type spell struct{ cloud, precip, wind, warmth float64 }

func (g Generated) spell(k int64) spell {
	u := func(n uint64) float64 { return unit(g.seed, uint64(k), n) }
	var s spell
	switch r := u(1); {
	case r < shareClear:
		s.cloud = 0.02 + 0.18*u(2)
	case r < shareClear+shareCloudy:
		s.cloud = 0.3 + 0.35*u(2)
	case r < shareClear+shareCloudy+shareOvercast:
		s.cloud = 0.75 + 0.2*u(2)
	default:
		s.cloud = 0.93 + 0.07*u(2)
		s.precip = 0.2 + 0.8*u(3)
	}
	s.wind = (2*u(4) - 1) * (0.25 + 0.75*s.precip)
	s.warmth = (2*u(5) - 1) * spellSwing
	return s
}

// boundary is where spell k begins, in minutes since 1970-01-01.
func (g Generated) boundary(k int64) float64 {
	return float64(k)*spellMinutes + (2*unit(g.seed, uint64(k), 9)-1)*spellJitter
}

// At is the weather at days. The spells are read off spellDays, the season,
// the daily course of temperature and the morning fog off days.
func (g Generated) At(days, spellDays float64) Weather {
	m := spellDays * minutesPerDay
	k := int64(math.Floor(m / spellMinutes))
	if m < g.boundary(k) {
		k--
	} else if m >= g.boundary(k+1) {
		k++
	}
	s := g.spell(k)
	// Within half a blend of a boundary, mix with the neighbour across it.
	if d := m - g.boundary(k); d < blendMinutes/2 {
		s = mixSpell(g.spell(k-1), s, smooth(0.5+d/blendMinutes))
	} else if d := g.boundary(k+1) - m; d < blendMinutes/2 {
		s = mixSpell(g.spell(k+1), s, smooth(0.5+d/blendMinutes))
	}

	hour := (days - math.Floor(days)) * 24
	doy := math.Mod(days, daysInYear)
	temp := meanTemp - seasonSwing*math.Cos(2*math.Pi*(doy-coldestDay)/daysInYear) +
		daySwing*math.Cos(2*math.Pi*(hour-15)/24) + s.warmth - 2*s.precip
	return Weather{Cloud: s.cloud, Precip: s.precip, Temp: temp, Fog: g.fog(days, hour), Wind: s.wind}
}

// fog is the morning fog: on some days it gathers before dawn, holds through
// the early morning and lifts by late morning.
func (g Generated) fog(days, hour float64) float64 {
	day := uint64(math.Floor(days))
	if unit(g.seed, day, 20) >= fogMornings {
		return 0
	}
	peak := 0.6 + 0.3*unit(g.seed, day, 21)
	return peak * math.Min(smooth((hour-3)/2), 1-smooth((hour-8)/2.5))
}

func mixSpell(a, b spell, t float64) spell {
	f := func(x, y float64) float64 { return x + (y-x)*t }
	return spell{f(a.cloud, b.cloud), f(a.precip, b.precip), f(a.wind, b.wind), f(a.warmth, b.warmth)}
}

func smooth(x float64) float64 {
	x = math.Max(0, math.Min(1, x))
	return x * x * (3 - 2*x)
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

// unit is a number in [0, 1) that depends only on vals.
func unit(vals ...uint64) float64 {
	h := uint64(0x9e3779b97f4a7c15)
	for _, v := range vals {
		h = mix64(h ^ (v + 0x9e3779b97f4a7c15))
	}
	return float64(h>>11) / (1 << 53)
}
