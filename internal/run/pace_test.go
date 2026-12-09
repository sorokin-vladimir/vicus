package run_test

import (
	"math"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/rhythm"
	"github.com/sorokin-vladimir/vicus/internal/run"
)

// With a fast clock, events bound to an hour window come √pace times as
// often, so a shrunken evening still sees about as many; the rest keep their
// real-time frequency (ADR 0007).
func TestPacedEvents(t *testing.T) {
	events := []rhythm.Event{
		{Name: "train", Size: rhythm.Large, Every: 240},
		{Name: "fireworks", Size: rhythm.Large, Every: 1800, From: 21, To: 1},
	}
	got := run.PacedEvents(events, 64)
	if got[0].Every != 240 {
		t.Errorf("train every %v s, want 240: it has no hour window", got[0].Every)
	}
	if want := 1800 / math.Sqrt(64); !near(got[1].Every, want) {
		t.Errorf("fireworks every %v s, want %v", got[1].Every, want)
	}
	if events[1].Every != 1800 {
		t.Error("PacedEvents changed the scene's own list")
	}
	if same := run.PacedEvents(events, 1); same[1].Every != 1800 {
		t.Errorf("at pace 1 fireworks every %v s, want 1800", same[1].Every)
	}
}
