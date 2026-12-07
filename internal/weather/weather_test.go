package weather_test

import (
	"math"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// 2026-01-01 as days since 1970-01-01.
const year2026 = 20454.0

// class groups weather into the climate shares the generator aims at.
func class(w weather.Weather) string {
	switch {
	case w.Precip >= 0.1:
		return "precip"
	case w.Cloud < 0.25:
		return "clear"
	case w.Cloud < 0.7:
		return "cloudy"
	}
	return "overcast"
}

// sample runs a source over n days from day, every step minutes.
func sample(src weather.Source, day, n, step float64, f func(d float64, w weather.Weather)) {
	for d := day; d < day+n; d += step / 1440 {
		f(d, src.At(d))
	}
}

func TestGeneratedClimate(t *testing.T) {
	src := weather.NewGenerated(42)
	count := map[string]int{}
	total := 0
	runs, runMinutes := 0, 0.0
	last, lastCloud := "", -1.0
	var steepest float64
	sample(src, year2026, 365, 5, func(_ float64, w weather.Weather) {
		c := class(w)
		count[c]++
		total++
		if c != last {
			runs++
			last = c
		}
		runMinutes += 5
		if lastCloud >= 0 {
			steepest = math.Max(steepest, math.Abs(w.Cloud-lastCloud)/5)
		}
		lastCloud = w.Cloud
	})
	want := map[string]float64{"clear": 0.30, "cloudy": 0.30, "overcast": 0.25, "precip": 0.15}
	for c, share := range want {
		if got := float64(count[c]) / float64(total); math.Abs(got-share) > 0.06 {
			t.Errorf("%s %.0f%% of the year, want about %.0f%%", c, got*100, share*100)
		}
	}
	if mean := runMinutes / float64(runs); mean < 40 || mean > 150 {
		t.Errorf("weather holds %.0f minutes on average, want 40 to 150", mean)
	}
	if steepest > 0.12 {
		t.Errorf("cloud cover changes up to %.3f a minute, want a smooth change under 0.12", steepest)
	}
}

func TestGeneratedSeasonsAndFog(t *testing.T) {
	src := weather.NewGenerated(42)
	names := func(day, n float64) map[string]int {
		m := map[string]int{}
		sample(src, day, n, 10, func(_ float64, w weather.Weather) { m[w.Name()]++ })
		return m
	}
	jan, jul := names(year2026, 31), names(year2026+181, 31)
	if jan["snow"]+jan["wet-snow"]+jan["blizzard"] == 0 {
		t.Error("no snow in January")
	}
	if n := jul["snow"] + jul["wet-snow"] + jul["blizzard"]; n > 0 {
		t.Errorf("snow in July: %d samples", n)
	}
	if jul["storm"] == 0 {
		t.Error("no storm in July")
	}
	if jan["storm"] > 0 {
		t.Errorf("a storm in January: %d samples", jan["storm"])
	}

	var morning, afternoon, mornings, afternoons int
	sample(src, year2026, 365, 15, func(d float64, w weather.Weather) {
		h := (d - math.Floor(d)) * 24
		switch {
		case h >= 5 && h < 9:
			mornings++
			if w.Fog >= 0.5 {
				morning++
			}
		case h >= 13 && h < 18:
			afternoons++
			if w.Fog >= 0.5 {
				afternoon++
			}
		}
	})
	m, a := float64(morning)/float64(mornings), float64(afternoon)/float64(afternoons)
	if m < 0.05 || a > m/5 {
		t.Errorf("fog in %.0f%% of mornings and %.0f%% of afternoons, want it mostly in the morning", m*100, a*100)
	}
}

func TestGeneratedIsAFunctionOfSeedAndDate(t *testing.T) {
	a, b := weather.NewGenerated(42), weather.NewGenerated(42)
	other := weather.NewGenerated(43)
	differs := false
	for d := year2026; d < year2026+10; d += 0.1 {
		if a.At(d) != b.At(d) {
			t.Fatalf("seed 42 gave two weathers at %.1f", d)
		}
		if a.At(d) != other.At(d) {
			differs = true
		}
	}
	if !differs {
		t.Error("seeds 42 and 43 gave the same weather for ten days")
	}
}

func TestPresetsAndNames(t *testing.T) {
	for _, name := range weather.PresetNames {
		w, ok := weather.Preset(name)
		if !ok {
			t.Errorf("preset %q missing", name)
			continue
		}
		if got := w.Name(); got != name {
			t.Errorf("preset %q reads as %q", name, got)
		}
	}
	if _, ok := weather.Preset("hail"); ok {
		t.Error("unknown preset accepted")
	}
}
