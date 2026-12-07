package capture

import (
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
)

// Render lays out a scene in a w x h window, moves it to t and returns the
// frame as .ans.
func Render(s scene.Scene, w, h int, seed uint64, t scene.Time, m grid.Mode) []byte {
	s.Layout(w, h, seed)
	s.Update(t)
	c := grid.NewCanvas(w, h)
	s.Draw(c, t)
	return Encode(c.Compose(m))
}
