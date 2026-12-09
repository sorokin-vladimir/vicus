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

// A fast clock runs the weather's spells at √A, A being how much faster than
// real time it runs; the real and fixed clocks run them with the date.
func TestSpellDays(t *testing.T) {
	start := at(22, 0, 0)
	fast := clock.New(clock.Spec{Mode: clock.Fast}, 24, start) // A = 60
	if got := fast.Pace(); !near(got, 60) {
		t.Errorf("fast pace: %v, want 60", got)
	}
	d0 := fast.SpellDays(start)
	if !near(d0, fast.Days(start)) {
		t.Errorf("fast spell days at the start: %v, want the date %v", d0, fast.Days(start))
	}
	// Ten real minutes: the date runs 600 minutes, the spells √60 x 10.
	got := (fast.SpellDays(start.Add(10*time.Minute)) - d0) * 1440
	if want := math.Sqrt(60) * 10; !near(got, want) {
		t.Errorf("fast spell minutes after 10 real minutes: %v, want %v", got, want)
	}

	// Pausing holds the spells with the date; resuming goes on from there.
	fast.TogglePause(start.Add(10 * time.Minute))
	held := fast.SpellDays(start.Add(20 * time.Minute))
	fast.TogglePause(start.Add(20 * time.Minute))
	got = (fast.SpellDays(start.Add(21*time.Minute)) - held) * 1440
	if want := math.Sqrt(60); !near(got, want) {
		t.Errorf("fast spell minutes a real minute after resuming: %v, want %v", got, want)
	}

	for _, spec := range []clock.Spec{{Mode: clock.Real}, {Mode: clock.Fixed, Hour: 9}} {
		c := clock.New(spec, 24, start)
		now := start.Add(90 * time.Minute)
		if got, want := c.SpellDays(now), c.Days(now); !near(got, want) {
			t.Errorf("mode %v spell days: %v, want the date %v", spec.Mode, got, want)
		}
		if got := c.Pace(); got != 1 {
			t.Errorf("mode %v pace: %v, want 1", spec.Mode, got)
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

func TestDays(t *testing.T) {
	// 2026-12-07 is day 20794 since 1970-01-01: 20454 days to 2026-01-01,
	// and it is the year's 341st day.
	noon := at(12, 0, 0)
	real := clock.New(clock.Spec{Mode: clock.Real}, 24, noon)
	if got := real.Days(noon); !near(got, 20794.5) {
		t.Errorf("real at noon: %v, want 20794.5", got)
	}

	start := at(22, 0, 0)
	fast := clock.New(clock.Spec{Mode: clock.Fast}, 24, start)
	// Three minutes of a 24-minute day are three hours: 1:00 the next day.
	if got := fast.Days(start.Add(3 * time.Minute)); !near(got, 20795+1.0/24) {
		t.Errorf("fast after 3 min: %v, want 20795.0417", got)
	}
	if got := fast.Hour(start.Add(3 * time.Minute)); !near(got, 1) {
		t.Errorf("fast hour after 3 min: %v, want 1", got)
	}
	fast.TogglePause(start.Add(3 * time.Minute))
	if got := fast.Days(start.Add(time.Hour)); !near(got, 20795+1.0/24) {
		t.Errorf("paused: %v, want the days to stand still", got)
	}

	fixed := clock.New(clock.Spec{Mode: clock.Fixed, Hour: 18}, 24, noon)
	if got := fixed.Days(at(3, 0, 0)); !near(got, 20794.75) {
		t.Errorf("fixed: %v, want today at 18:00, 20794.75", got)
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
