// Package weather is the weather over a scene: smooth quantities that the
// core computes and a scene draws (ADR 0006).
package weather

import "math"

// Weather is the conditions at one moment.
type Weather struct {
	Cloud  float64 // cloud cover: 0 clear, 1 overcast
	Precip float64 // precipitation: 0 none, 1 heavy
	Temp   float64 // air temperature, °C: decides rain or snow
	Fog    float64 // 0 none, 1 thick
	Wind   float64 // -1 to 1: strength, the sign its direction (negative blows left)
}

// Thresholds that name the weather.
const (
	precipFrom   = 0.1  // precipitation below this is dry weather
	drizzleBelow = 0.3  // rain lighter than this is drizzle
	snowBelow    = 1.0  // °C: precipitation falls as snow at or below
	wetSnowAbove = -1.0 // °C: snow above this is wet
	stormPrecip  = 0.75 // heavy rain at stormTemp or warmer is a storm
	stormTemp    = 15.0
	blizzardFrom = 0.6 // snow and wind both at least this make a blizzard
	fogFrom      = 0.5
	overcastFrom = 0.7
	cloudyFrom   = 0.25
)

// Name reads the weather off its quantities, for the status line and later
// the corner label.
func (w Weather) Name() string {
	switch {
	case w.Precip >= precipFrom && w.Temp > snowBelow && w.Precip >= stormPrecip && w.Temp >= stormTemp:
		return "storm"
	case w.Precip >= precipFrom && w.Temp > snowBelow && w.Precip < drizzleBelow:
		return "drizzle"
	case w.Precip >= precipFrom && w.Temp > snowBelow:
		return "rain"
	case w.Precip >= precipFrom && w.Temp > wetSnowAbove:
		return "wet-snow"
	case w.Precip >= precipFrom && w.Precip >= blizzardFrom && math.Abs(w.Wind) >= blizzardFrom:
		return "blizzard"
	case w.Precip >= precipFrom:
		return "snow"
	case w.Fog >= fogFrom:
		return "fog"
	case w.Cloud >= overcastFrom:
		return "overcast"
	case w.Cloud >= cloudyFrom:
		return "cloudy"
	}
	return "clear"
}

// Storm reports whether lightning belongs in this weather.
func (w Weather) Storm() bool { return w.Name() == "storm" }

// PresetNames lists the fixed weathers --weather accepts, in the order the
// --dev key cycles through them.
var PresetNames = []string{"clear", "cloudy", "overcast", "fog", "drizzle", "rain", "wet-snow", "snow", "blizzard", "storm"}

var presets = map[string]Weather{
	"clear":    {Cloud: 0.05, Temp: 15, Wind: 0.1},
	"cloudy":   {Cloud: 0.45, Temp: 14, Wind: 0.3},
	"overcast": {Cloud: 0.9, Temp: 10, Wind: 0.2},
	"fog":      {Cloud: 0.6, Temp: 6, Fog: 0.8, Wind: 0.05},
	"drizzle":  {Cloud: 0.9, Precip: 0.18, Temp: 10, Wind: 0.1},
	"rain":     {Cloud: 0.95, Precip: 0.5, Temp: 9, Wind: 0.3},
	"wet-snow": {Cloud: 0.95, Precip: 0.6, Temp: 0.3, Wind: 0.2},
	"snow":     {Cloud: 0.9, Precip: 0.3, Temp: -6, Wind: 0.25},
	"blizzard": {Cloud: 1, Precip: 0.9, Temp: -10, Wind: -0.85},
	"storm":    {Cloud: 1, Precip: 0.95, Temp: 22, Wind: 0.85},
}

// Preset is a fixed weather by name.
func Preset(name string) (Weather, bool) {
	w, ok := presets[name]
	return w, ok
}
