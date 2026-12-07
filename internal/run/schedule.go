// Package run is the loop that paces a scene: slow life on a shared ambient
// tick, the full frame rate only while something moves (ADR 0003).
package run

import "math"

// Schedule decides, at each wake, whether to draw and when to wake next.
// It holds no clock: the caller passes the time.
type Schedule struct {
	tickHz   float64
	fps      float64
	lastTick float64
	started  bool
}

// Plan is what to do at one wake.
type Plan struct {
	Draw bool
	Tick float64 // the ambient tick's time, for slow life
	Wake float64 // when to wake next
}

// NewSchedule returns a schedule with an ambient tick of tickHz and a frame
// rate of fps while something moves.
func NewSchedule(tickHz float64, fps int) *Schedule {
	return &Schedule{tickHz: tickHz, fps: float64(fps)}
}

// Plan is asked at time now, in seconds. fps is the frame rate the scene asks
// for, 0 at rest; it is capped at the schedule's own.
func (s *Schedule) Plan(now, fps float64, dirty bool, nextEvent float64) Plan {
	idx := math.Floor(now * s.tickHz)
	p := Plan{Tick: idx / s.tickHz, Wake: (idx + 1) / s.tickHz}
	moving := fps > 0
	p.Draw = !s.started || idx != s.lastTick || moving || dirty
	s.started, s.lastTick = true, idx
	if moving {
		p.Wake = math.Min(p.Wake, now+1/math.Min(fps, s.fps))
	}
	if nextEvent > now {
		p.Wake = math.Min(p.Wake, nextEvent)
	}
	return p
}
