package run_test

import (
	"math"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/run"
)

const none = math.MaxFloat64 // no event scheduled

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

type step struct {
	now        float64
	moving     bool
	dirty      bool
	nextEvent  float64
	draw       bool
	tick, wake float64
}

func check(t *testing.T, s *run.Schedule, steps []step) {
	t.Helper()
	for _, st := range steps {
		ev := st.nextEvent
		if ev == 0 {
			ev = none
		}
		p := s.Plan(st.now, st.moving, st.dirty, ev)
		if p.Draw != st.draw || !near(p.Tick, st.tick) || !near(p.Wake, st.wake) {
			t.Errorf("at %.3f (moving %v, dirty %v): got %+v, want draw %v tick %.3f wake %.3f",
				st.now, st.moving, st.dirty, p, st.draw, st.tick, st.wake)
		}
	}
}

func TestMotionDirtAndEvents(t *testing.T) {
	s := run.NewSchedule(2, 10)
	check(t, s, []step{
		{now: 0, draw: true, tick: 0, wake: 0.5},
		// Something moves: every frame draws, the next one at the frame rate.
		{now: 0.1, moving: true, draw: true, tick: 0, wake: 0.2},
		{now: 0.2, moving: true, draw: true, tick: 0, wake: 0.3},
		// The frame rate never sleeps past the next tick.
		{now: 0.45, moving: true, draw: true, tick: 0, wake: 0.5},
		// A key or a resize asks for a frame at rest.
		{now: 0.6, draw: true, tick: 0.5, wake: 1},
		{now: 0.7, dirty: true, draw: true, tick: 0.5, wake: 1},
		// An event due before the tick wakes the loop for it.
		{now: 0.8, nextEvent: 0.9, draw: false, tick: 0.5, wake: 0.9},
		// An event in the past or after the tick does not.
		{now: 0.8, nextEvent: 0.7, draw: false, tick: 0.5, wake: 1},
		{now: 0.8, nextEvent: 3, draw: false, tick: 0.5, wake: 1},
	})
}

func TestAtRestDrawsOnlyOnTheTick(t *testing.T) {
	s := run.NewSchedule(2, 15)
	check(t, s, []step{
		{now: 0, draw: true, tick: 0, wake: 0.5},    // the first frame always draws
		{now: 0.1, draw: false, tick: 0, wake: 0.5}, // same tick: nothing to draw
		{now: 0.5, draw: true, tick: 0.5, wake: 1},  // a new tick
		{now: 1.37, draw: true, tick: 1, wake: 1.5}, // ticks are quantized
		{now: 1.4, draw: false, tick: 1, wake: 1.5},
	})
}
