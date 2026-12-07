package capture

import (
	"github.com/sorokin-vladimir/vicus/internal/clock"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// Moment is a named hour a capture is taken at.
type Moment struct {
	Name string
	Hour float64
}

// Moments are the hours of a scene's captures.
var Moments = []Moment{{"noon", 12}, {"dusk", 20}, {"night", 23}}

// Day is the date of every capture, 2026-11-21 as days since 1970-01-01,
// fixed so captures do not change from day to day. That night a waxing
// gibbous moon is up, and at noon it is below the horizon.
const Day = 20778

// Time is the scene time of the moment, at the very start of a run: no
// event has happened yet.
func (m Moment) Time() scene.Time {
	return scene.Time{Days: Day + m.Hour/24, Hour: m.Hour, Daylight: clock.Daylight(m.Hour)}
}
