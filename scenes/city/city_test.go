package city_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/capture"
	"github.com/sorokin-vladimir/vicus/internal/capture/capturetest"
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/scenes/city"
)

const seed = 42

func TestGolden(t *testing.T) {
	for _, m := range capture.Moments {
		for _, mode := range []struct {
			suffix string
			mode   grid.Mode
		}{{"", grid.Truecolor}, {"-mono", grid.Mono}} {
			got := capture.Render(city.New(), 120, 36, seed, m.Time(), mode.mode)
			capturetest.Golden(t, filepath.Join("testdata", "city-"+m.Name+mode.suffix+".ans"), got)
		}
	}
}

// A wider window shows the same city, only more of it.
func TestResizeKeepsTheCity(t *testing.T) {
	noon := capture.Moments[0].Time()
	narrow := strings.Split(string(capture.Render(city.New(), 80, 36, seed, noon, grid.Mono)), "\n")
	wide := strings.Split(string(capture.Render(city.New(), 120, 36, seed, noon, grid.Mono)), "\n")
	if len(narrow) != len(wide) {
		t.Fatalf("%d rows narrow, %d wide", len(narrow), len(wide))
	}
	for y := range narrow {
		n, w := []rune(narrow[y]), []rune(wide[y])
		if len(w) < len(n) || string(w[:len(n)]) != string(n) {
			t.Errorf("row %d differs in the first 80 columns:\n narrow %q\n wide   %q", y, string(n), string(w[:min(len(w), len(n))]))
		}
	}
}
