package rhythm_test

import (
	"slices"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/rhythm"
)

// collect polls r from 0 to until every step seconds at a fixed hour and
// returns every start it reports.
func collect(r *rhythm.Rhythm, until, step, hour float64) []rhythm.Start {
	var out []rhythm.Start
	for now := 0.0; now <= until; now += step {
		out = append(out, r.Due(now, hour)...)
	}
	return out
}

func times(starts []rhythm.Start, name string) []float64 {
	var out []float64
	for _, s := range starts {
		if s.Name == name {
			out = append(out, s.At)
		}
	}
	return out
}

var bird = rhythm.Event{Name: "bird", Size: rhythm.Small, Every: 30}

func TestTrigger(t *testing.T) {
	night := rhythm.Event{Name: "fireworks", Size: rhythm.Large, Every: 600, From: 21, To: 1}
	r := rhythm.New(7, []rhythm.Event{bird, night}, 300)
	any := func(string) bool { return true }
	if got := r.Trigger(10, any); got != (rhythm.Start{Name: "bird", At: 10}) {
		t.Errorf("first trigger: %+v, want the bird (due soonest) at 10", got)
	}
	if n := r.Next(); n <= 10 {
		t.Errorf("after a trigger the bird is due again at %.1f, want after 10", n)
	}
	if got := r.Trigger(11, any); got.Name != "bird" {
		t.Errorf("second trigger: %+v", got)
	}

	empty := rhythm.New(7, nil, 300)
	if got := empty.Trigger(5, any); got != (rhythm.Start{}) {
		t.Errorf("a scene with no events: %+v, want nothing", got)
	}
}

// A trigger passes over events the scene would not play now, such as
// lightning outside a storm.
func TestTriggerSkipsUnplayable(t *testing.T) {
	night := rhythm.Event{Name: "fireworks", Size: rhythm.Large, Every: 600, From: 21, To: 1}
	r := rhythm.New(7, []rhythm.Event{bird, night}, 300)
	noBirds := func(name string) bool { return name != "bird" }
	if got := r.Trigger(10, noBirds); got.Name != "fireworks" {
		t.Errorf("trigger with birds unplayable: %+v, want the fireworks", got)
	}
	if got := r.Trigger(11, func(string) bool { return false }); got != (rhythm.Start{}) {
		t.Errorf("trigger with nothing playable: %+v, want nothing", got)
	}
}

func TestQuietWindow(t *testing.T) {
	train := rhythm.Event{Name: "train", Size: rhythm.Large, Every: 60}
	plane := rhythm.Event{Name: "plane", Size: rhythm.Large, Every: 60}
	starts := collect(rhythm.New(7, []rhythm.Event{bird, train, plane}, 300), 3600, 0.25, 12)

	var large []float64
	for _, s := range starts {
		if s.Name != "bird" {
			large = append(large, s.At)
		}
	}
	postponed := false
	for i := 1; i < len(large); i++ {
		gap := large[i] - large[i-1]
		if gap < 300-1e-9 {
			t.Errorf("large events %.1f s apart at %.1f, want at least 300", gap, large[i])
		}
		if gap < 300+1e-9 {
			postponed = true
		}
	}
	if !postponed {
		t.Error("no large event was postponed to the end of a quiet window")
	}
	if n := len(large); n < 10 || n > 12 {
		t.Errorf("%d large events in an hour with a 5 min quiet window, want 10 to 12", n)
	}

	// Small events ignore quiet windows.
	alone := times(collect(rhythm.New(7, []rhythm.Event{bird}, 300), 3600, 0.25, 12), "bird")
	if got := times(starts, "bird"); !slices.Equal(got, alone) {
		t.Error("large events changed the birds' schedule")
	}
}

func TestClockWindow(t *testing.T) {
	night := rhythm.Event{Name: "fireworks", Size: rhythm.Small, Every: 30, From: 21, To: 1}
	cases := []struct {
		hour float64
		fire bool
	}{
		{12, false}, {20.9, false}, {21, true}, {23.5, true}, {0.5, true}, {1, false}, {3, false},
	}
	for _, c := range cases {
		got := len(collect(rhythm.New(7, []rhythm.Event{night}, 300), 600, 0.5, c.hour)) > 0
		if got != c.fire {
			t.Errorf("at %v h: fired %v, want %v", c.hour, got, c.fire)
		}
	}

	// Outside its window an event is skipped, not saved for later.
	r := rhythm.New(7, []rhythm.Event{night}, 300)
	collect(r, 600, 0.5, 12)
	if got := r.Due(600.5, 22); len(got) != 0 {
		t.Errorf("a skipped event fired late when the window opened: %v", got)
	}
}

func TestMissedStartsDoNotPileUp(t *testing.T) {
	r := rhythm.New(7, []rhythm.Event{bird}, 300)
	r.Due(0, 12)
	got := r.Due(600, 12) // the machine slept for ten minutes
	if len(got) != 1 {
		t.Fatalf("after a long sleep: %d starts, want 1", len(got))
	}
	if got[0].At > 600 {
		t.Errorf("the start is due at %.1f, after now", got[0].At)
	}
	if n := r.Next(); n <= 600 || n > 645 {
		t.Errorf("next start at %.1f, want within one gap after now", n)
	}
}

func TestIntervalsAndDeterminism(t *testing.T) {
	a := times(collect(rhythm.New(7, []rhythm.Event{bird}, 300), 3600, 0.1, 12), "bird")
	if n := len(a); n < 90 || n > 150 {
		t.Fatalf("%d birds in an hour, want about 120", n)
	}
	prev := 0.0
	for _, at := range a {
		if gap := at - prev; gap < 15-1e-9 || gap > 45+1e-9 {
			t.Errorf("gap %.2f s before the bird at %.2f, want 15 to 45", gap, at)
		}
		prev = at
	}

	// The schedule does not depend on how often the loop asks.
	b := times(collect(rhythm.New(7, []rhythm.Event{bird}, 300), 3600, 0.37, 12), "bird")
	if !slices.Equal(a, b) {
		t.Error("polling every 0.37 s gave another schedule than every 0.1 s")
	}
	// Another seed, another schedule.
	c := times(collect(rhythm.New(8, []rhythm.Event{bird}, 300), 3600, 0.1, 12), "bird")
	if slices.Equal(a, c) {
		t.Error("seeds 7 and 8 gave the same schedule")
	}
}
