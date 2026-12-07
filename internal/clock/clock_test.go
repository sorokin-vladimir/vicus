package clock_test

import (
	"math"
	"testing"
	"time"

	"github.com/sorokin-vladimir/vicus/internal/clock"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func at(h, m, s int) time.Time { return time.Date(2026, 12, 7, h, m, s, 0, time.Local) }

func TestFastDay(t *testing.T) {
	start := at(22, 0, 0)
	c := clock.New(clock.Spec{Mode: clock.Fast}, 24, start) // a day in 24 minutes: an hour a minute
	cases := []struct {
		after time.Duration
		want  float64
	}{
		{0, 22},
		{30 * time.Second, 22.5},
		{2 * time.Minute, 0}, // past midnight
		{3*time.Minute + 15*time.Second, 1.25},
		{26 * time.Minute, 0}, // a whole day and two hours later: midnight again
	}
	for _, tc := range cases {
		got := c.Hour(start.Add(tc.after))
		if !near(got, tc.want) {
			t.Errorf("after %v: %v, want %v", tc.after, got, tc.want)
		}
	}
}

func TestPause(t *testing.T) {
	start := at(10, 0, 0)

	fast := clock.New(clock.Spec{Mode: clock.Fast}, 24, start)
	fast.TogglePause(start.Add(time.Minute)) // paused at 11:00
	if !fast.Paused() {
		t.Error("not paused")
	}
	if got := fast.Hour(start.Add(5 * time.Minute)); !near(got, 11) {
		t.Errorf("fast paused: %v, want 11", got)
	}
	fast.TogglePause(start.Add(5 * time.Minute)) // resumes from 11:00
	if got := fast.Hour(start.Add(6 * time.Minute)); !near(got, 12) {
		t.Errorf("fast resumed: %v, want 12 (an hour after resuming at 11)", got)
	}

	real := clock.New(clock.Spec{Mode: clock.Real}, 24, start)
	real.TogglePause(at(10, 30, 0))
	if got := real.Hour(at(11, 0, 0)); !near(got, 10.5) {
		t.Errorf("real paused: %v, want 10.5", got)
	}
	real.TogglePause(at(11, 0, 0))
	if got := real.Hour(at(11, 15, 0)); !near(got, 11.25) {
		t.Errorf("real resumed: %v, want the real 11.25", got)
	}
}

func TestDaylight(t *testing.T) {
	// Sunrise 6:30, sunset 20:00, twilight one hour centred on each.
	cases := map[float64]float64{
		0:     0,
		5.9:   0, // before dawn
		6:     0, // dawn begins
		6.5:   0.5,
		7:     1, // full day
		12:    1,
		19.5:  1, // dusk begins
		20:    0.5,
		20.5:  0,
		23.99: 0,
	}
	for h, want := range cases {
		if got := clock.Daylight(h); !near(got, want) {
			t.Errorf("Daylight(%v) = %v, want %v", h, got, want)
		}
	}
	if a, b := clock.Daylight(6.2), clock.Daylight(6.3); !(a > 0 && a < b && b < 0.5) {
		t.Errorf("dawn should brighten steadily: %v then %v", a, b)
	}
}

func TestRealAndFixed(t *testing.T) {
	start := at(9, 0, 0)
	real := clock.New(clock.Spec{Mode: clock.Real}, 24, start)
	if got := real.Hour(at(14, 30, 36)); !near(got, 14.51) {
		t.Errorf("real at 14:30:36 = %v, want 14.51", got)
	}
	fixed := clock.New(clock.Spec{Mode: clock.Fixed, Hour: 18.5}, 24, start)
	if got := fixed.Hour(at(3, 0, 0)); got != 18.5 {
		t.Errorf("fixed = %v, want 18.5", got)
	}
}
