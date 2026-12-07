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

// Time is the scene time of the moment, at the very start of a run: no
// event has happened yet.
func (m Moment) Time() scene.Time {
	return scene.Time{Hour: m.Hour, Daylight: clock.Daylight(m.Hour)}
}
