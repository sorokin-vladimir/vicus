package grid

import "testing"

// The table behind srgbToLinear gives exactly what the formula gives.
func TestSRGBTable(t *testing.T) {
	for c := range 256 {
		if got, want := srgbToLinear(uint8(c)), srgbToLinearExact(uint8(c)); got != want {
			t.Errorf("srgbToLinear(%d) = %v, want %v", c, got, want)
		}
	}
}
