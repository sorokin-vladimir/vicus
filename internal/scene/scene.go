// Package scene is the contract between the core and a scene. It is informal
// until a third scene exists.
package scene

import "github.com/sorokin-vladimir/vicus/internal/grid"

// Time is what a scene is told about time on every update and draw.
type Time struct {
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
