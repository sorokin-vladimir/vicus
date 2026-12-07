// Package capture renders scenes without a terminal into .ans files: still
// frames to look at with cat, and golden files for tests.
package capture

import (
	"strconv"

	"github.com/sorokin-vladimir/vicus/internal/grid"
)

// Encode writes a frame line by line, with no cursor movement: colours only
// where they change, reset at the end of every line. A mono frame is plain
// text.
func Encode(f grid.Frame) []byte {
	var b []byte
	for y := 0; y < f.H; y++ {
		if f.Mono {
			for _, c := range f.Cells[y*f.W : (y+1)*f.W] {
				b = append(b, string(c.Ch)...)
			}
			b = append(b, '\n')
			continue
		}
		var fg, bg grid.RGB
		haveFg, haveBg := false, false
		for _, c := range f.Cells[y*f.W : (y+1)*f.W] {
			if c.Ch != ' ' && (!haveFg || c.Fg != fg) {
				b = sgr(b, 38, c.Fg)
				fg, haveFg = c.Fg, true
			}
			if !haveBg || c.Bg != bg {
				b = sgr(b, 48, c.Bg)
				bg, haveBg = c.Bg, true
			}
			b = append(b, string(c.Ch)...)
		}
		b = append(b, "\x1b[0m\n"...)
	}
	return b
}

func sgr(b []byte, code int, c grid.RGB) []byte {
	b = append(b, "\x1b["...)
	b = strconv.AppendInt(b, int64(code), 10)
	b = append(b, ";2;"...)
	b = strconv.AppendInt(b, int64(c.R), 10)
	b = append(b, ';')
	b = strconv.AppendInt(b, int64(c.G), 10)
	b = append(b, ';')
	b = strconv.AppendInt(b, int64(c.B), 10)
	return append(b, 'm')
}
