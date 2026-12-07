package capture_test

import (
	"path/filepath"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/capture"
	"github.com/sorokin-vladimir/vicus/internal/capture/capturetest"
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// stub is a tiny scene with every layer kind: sky, a house placed by the
// seed, stars at night and a window lit at night.
type stub struct {
	w, h   int
	houseX int
}

func (s *stub) Layout(w, h int, seed uint64) {
	s.w, s.h = w, h
	s.houseX = int(seed % uint64(w-6))
}

func (s *stub) Update(scene.Time) {}
func (s *stub) Moving() bool      { return false }

func (s *stub) Draw(c *grid.Canvas, t scene.Time) {
	sky := c.Layer("sky", grid.Field, ' ')
	house := c.Layer("house", grid.Field, '▓')
	stars := c.Layer("stars", grid.Dots, ' ')
	windows := c.Layer("windows", grid.Glyphs, ' ')

	day := uint8(t.Daylight * 200)
	for py := 0; py < s.h*2; py++ {
		for x := 0; x < s.w; x++ {
			c.Fill(sky, x, py, grid.RGB{R: 10 + day/4, G: 20 + day/2, B: 40 + day - uint8(py*2)})
		}
	}
	if t.Daylight < 0.5 {
		for i := 0; i < s.w; i += 3 {
			c.Dot(stars, i*2+i%2, (i*5)%(s.h*2), grid.RGB{R: 230, G: 230, B: 255})
		}
	}
	wall := grid.RGB{R: 40 + day/5, G: 36 + day/5, B: 48 + day/5}
	for py := s.h; py < s.h*2; py++ {
		for x := s.houseX; x < s.houseX+6; x++ {
			c.Fill(house, x, py, wall)
		}
	}
	lit := wall
	if t.Daylight < 0.5 {
		lit = grid.RGB{R: 255, G: 196, B: 110}
	}
	c.Glyph(windows, s.houseX+1, s.h-2, '▪', lit)
	c.Glyph(windows, s.houseX+3, s.h-2, '▪', wall)
}

var moments = []struct {
	name string
	t    scene.Time
}{
	{"noon", scene.Time{Hour: 12, Daylight: 1}},
	{"dusk", scene.Time{Hour: 20, Daylight: 0.5}},
	{"night", scene.Time{Hour: 23, Daylight: 0}},
}

func TestStubGolden(t *testing.T) {
	for _, m := range moments {
		for _, mode := range []struct {
			suffix string
			mode   grid.Mode
		}{{"", grid.Truecolor}, {"-mono", grid.Mono}} {
			got := capture.Render(&stub{}, 24, 8, 7, m.t, mode.mode)
			capturetest.Golden(t, filepath.Join("testdata", "stub-"+m.name+mode.suffix+".ans"), got)
		}
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	a := capture.Render(&stub{}, 24, 8, 7, moments[2].t, grid.Truecolor)
	b := capture.Render(&stub{}, 24, 8, 7, moments[2].t, grid.Truecolor)
	if string(a) != string(b) {
		t.Error("two renders of the same moment differ")
	}
}
