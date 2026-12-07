// Package scene is the contract between the core and a scene. It is informal
// until a third scene exists.
package scene

import (
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/rhythm"
)

// Time is what a scene is told about time on every update and draw.
type Time struct {
	Days     float64 // scene date: days since 1970-01-01, local time, the hour as the fraction
	Hour     float64 // scene clock, 0 to 24
	Daylight float64 // 0 at night, 1 in full day
	Tick     float64 // seconds, quantized to the ambient tick: slow life reads only this
	Now      float64 // seconds, continuous: for motion only
}

// Scene is one miniature world.
type Scene interface {
	// Layout places everything for a window of w x h cells. It runs at start
	// and on every resize; the same seed gives the same place.
	Layout(w, h int, seed uint64)
	// Update moves actors forward.
	Update(t Time)
	// Draw paints the scene back to front.
	Draw(c *grid.Canvas, t Time)
	// Moving reports whether something needs the full frame rate now.
	Moving() bool
}

// Eventful is a scene with ambient events. The core schedules them; the
// scene only declares them and plays each one when told.
type Eventful interface {
	// Events lists the scene's events and its quiet window in seconds: the
	// least time between two large events.
	Events() (events []rhythm.Event, quiet float64)
	// Start begins the event called name at t.
	Start(name string, t Time)
}
