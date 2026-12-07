package grid_test

import (
	"math"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/grid"
)

func TestMixLab(t *testing.T) {
	a, b := grid.RGB{R: 20, G: 30, B: 90}, grid.RGB{R: 240, G: 150, B: 110}
	if got := grid.MixLab(a, b, 0); got != a {
		t.Errorf("t=0: %+v, want %+v", got, a)
	}
	if got := grid.MixLab(a, b, 1); got != b {
		t.Errorf("t=1: %+v, want %+v", got, b)
	}
	if got := grid.MixLab(a, b, -0.5); got != a {
		t.Errorf("t below 0 should clamp: %+v", got)
	}
	// Halfway between black and white in OKLab is mid lightness, which in
	// sRGB is a grey near 99, not the 128 of a plain average.
	mid := grid.MixLab(grid.RGB{}, grid.RGB{R: 255, G: 255, B: 255}, 0.5)
	if mid.R != mid.G || mid.G != mid.B || mid.R < 95 || mid.R > 103 {
		t.Errorf("black-white midpoint: %+v, want a grey near 99", mid)
	}
	if l := mid.Lightness(); math.Abs(l-0.5) > 0.01 {
		t.Errorf("midpoint lightness %.3f, want 0.5", l)
	}
}
