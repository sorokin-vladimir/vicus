package run

import (
	"math"
	"slices"

	"github.com/sorokin-vladimir/vicus/internal/rhythm"
)

// PacedEvents adapts a scene's events to a clock running pace times faster
// than real time: an event bound to an hour window comes √pace times as
// often, since its window shrinks by pace while its interval is in real
// seconds; other events keep their real-time frequency (ADR 0007).
func PacedEvents(events []rhythm.Event, pace float64) []rhythm.Event {
	out := slices.Clone(events)
	if pace <= 1 {
		return out
	}
	for i := range out {
		if out[i].From != out[i].To {
			out[i].Every /= math.Sqrt(pace)
		}
	}
	return out
}
