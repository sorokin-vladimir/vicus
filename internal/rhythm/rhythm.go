// Package rhythm schedules a scene's ambient events: small ones often, large
// ones rarely, with quiet windows between large ones. The schedule grows from
// the seed and real time only, so it does not depend on how often the loop
// asks.
package rhythm

import (
	"hash/fnv"
	"math"
)

// Size of an ambient event.
type Size int

const (
	Small Size = iota
	Large
)

// Event is one kind of ambient event a scene declares.
type Event struct {
	Name  string
	Size  Size
	Every float64 // mean seconds between starts; each gap is 0.5 to 1.5 of it
	// From and To limit the event to scene hours, To excluded; a window may
	// cross midnight (21 to 1). Equal values mean any hour.
	From, To float64
}

// Start is an event that begins: its name and the time it was due.
type Start struct {
	Name string
	At   float64
}

type slot struct {
	ev   Event
	key  uint64
	n    uint64  // starts scheduled so far
	next float64 // seconds
}

// Rhythm is the schedule of one scene's events.
type Rhythm struct {
	seed      uint64
	quiet     float64
	slots     []slot
	lastLarge float64 // when the last large event started
}

// New schedules events from seed; quiet is the least time between two large
// events, in seconds.
func New(seed uint64, events []Event, quiet float64) *Rhythm {
	r := &Rhythm{seed: seed, quiet: quiet, lastLarge: math.Inf(-1)}
	for _, ev := range events {
		h := fnv.New64a()
		_, _ = h.Write([]byte(ev.Name))
		s := slot{ev: ev, key: h.Sum64()}
		s.next = r.gap(&s)
		r.slots = append(r.slots, s)
	}
	return r
}

// gap draws the slot's next interval: 0.5 to 1.5 of its mean.
func (r *Rhythm) gap(s *slot) float64 {
	s.n++
	return s.ev.Every * (0.5 + unit(r.seed, s.key, s.n))
}

// Due returns the events that start by now, at the scene hour hour, in time
// order. Starts missed while the loop slept collapse into one: the latest. A
// large event due inside a quiet window waits for the window's end.
func (r *Rhythm) Due(now, hour float64) []Start {
	var out []Start
	for {
		s := r.soonest(now)
		if s == nil {
			return out
		}
		if s.ev.Size == Large && s.next < r.lastLarge+r.quiet {
			s.next = r.lastLarge + r.quiet
			continue
		}
		at := s.next
		for s.next <= now {
			at = s.next
			s.next += r.gap(s)
		}
		if inWindow(s.ev, hour) {
			out = append(out, Start{s.ev.Name, at})
			if s.ev.Size == Large {
				r.lastLarge = at
			}
		}
	}
}

// Trigger starts the soonest event the scene plays now, past quiet windows
// and clock windows, for --dev. It returns the zero Start when there is none.
func (r *Rhythm) Trigger(now float64, plays func(name string) bool) Start {
	var s *slot
	for i := range r.slots {
		if c := &r.slots[i]; plays(c.ev.Name) && (s == nil || c.next < s.next) {
			s = c
		}
	}
	if s == nil {
		return Start{}
	}
	s.next = now + r.gap(s)
	if s.ev.Size == Large {
		r.lastLarge = now
	}
	return Start{s.ev.Name, now}
}

// soonest is the slot due earliest by now, or nil.
func (r *Rhythm) soonest(now float64) *slot {
	var best *slot
	for i := range r.slots {
		if s := &r.slots[i]; s.next <= now && (best == nil || s.next < best.next) {
			best = s
		}
	}
	return best
}

func inWindow(ev Event, hour float64) bool {
	switch {
	case ev.From == ev.To:
		return true
	case ev.From < ev.To:
		return hour >= ev.From && hour < ev.To
	default: // across midnight
		return hour >= ev.From || hour < ev.To
	}
}

// Next is when the soonest event is due; the loop wakes for it.
func (r *Rhythm) Next() float64 {
	next := math.MaxFloat64
	for _, s := range r.slots {
		next = math.Min(next, s.next)
	}
	return next
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

func unit(vals ...uint64) float64 {
	h := uint64(0x9e3779b97f4a7c15)
	for _, v := range vals {
		h = mix64(h ^ (v + 0x9e3779b97f4a7c15))
	}
	return float64(h>>11) / (1 << 53)
}
