package main

import (
	"math"
	"time"

	"github.com/sorokin-vladimir/vicus/internal/run"
)

// sceneClock is a stand-in until internal/clock exists: real, fast or fixed
// hour, and daylight with the sunrise, sunset and twilight of locus.
func sceneClock(spec ClockSpec, dayMinutes float64, start time.Time) run.Clock {
	return func(now time.Time) (float64, float64) {
		var h float64
		switch spec.Mode {
		case ClockFixed:
			h = spec.Hour
		case ClockFast:
			h = math.Mod(hourOf(start)+now.Sub(start).Minutes()*24/dayMinutes, 24)
		case ClockReal:
			h = hourOf(now)
		}
		return h, daylight(h)
	}
}

func hourOf(t time.Time) float64 {
	return float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600
}

func smoothstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

func daylight(h float64) float64 {
	const sunrise, sunset, twilight = 6.5, 20.0, 1.0
	dawn := smoothstep(sunrise-twilight/2, sunrise+twilight/2, h)
	dusk := 1 - smoothstep(sunset-twilight/2, sunset+twilight/2, h)
	return math.Min(dawn, dusk)
}
