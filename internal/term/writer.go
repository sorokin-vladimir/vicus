// Package term owns the terminal: raw mode, the alternate screen, keys, and
// a writer that sends only what changed between frames (ADR 0005).
package term

import (
	"io"
	"strconv"

	"github.com/sorokin-vladimir/vicus/internal/grid"
)

// Writer sends frames to a terminal, writing only the cells that changed
// since the last frame. A frame with no change writes nothing: every write
// makes the terminal repaint its window, and that is what costs power.
type Writer struct {
	out   io.Writer
	front []grid.Cell
	w, h  int
	mono  bool
	valid bool
	buf   []byte
	cells int // cells in the last write, for the --dev status line
	bytes int
}

// LastWrite reports the cells and bytes of the last Write; zero when it
// wrote nothing.
func (w *Writer) LastWrite() (cells, bytes int) { return w.cells, w.bytes }

// NewWriter returns a writer to out.
func NewWriter(out io.Writer) *Writer {
	return &Writer{out: out}
}

// Invalidate makes the next frame go out whole, for when the screen may no
// longer show what the writer last sent.
func (w *Writer) Invalidate() { w.valid = false }

// Write sends what changed in f.
func (w *Writer) Write(f grid.Frame) error {
	if !w.valid || f.W != w.w || f.H != w.h || f.Mono != w.mono {
		w.front = make([]grid.Cell, len(f.Cells))
		w.w, w.h, w.mono, w.valid = f.W, f.H, f.Mono, false
	}
	b := w.buf[:0]
	b = append(b, "\x1b[?2026h"...)
	if f.Mono && !w.valid {
		b = append(b, "\x1b[0m"...)
	}
	start := len(b)
	w.cells = 0
	cx, cy := -1, -1
	var fg, bg grid.RGB
	haveFg, haveBg := false, false
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.W + x
			c := f.Cells[i]
			if w.valid && w.front[i] == c {
				continue
			}
			switch {
			case y == cy && x > cx: // along the row: skip ahead, shorter than an address
				b = append(b, "\x1b["...)
				b = strconv.AppendInt(b, int64(x-cx), 10)
				b = append(b, 'C')
			case x != cx || y != cy:
				b = append(b, "\x1b["...)
				b = strconv.AppendInt(b, int64(y+1), 10)
				b = append(b, ';')
				b = strconv.AppendInt(b, int64(x+1), 10)
				b = append(b, 'H')
			}
			if !f.Mono {
				// Both colours in one sequence when both change: most cells
				// of falling rain or snow change both.
				needFg := c.Ch != ' ' && (!haveFg || c.Fg != fg)
				needBg := !haveBg || c.Bg != bg
				if needFg || needBg {
					b = append(b, "\x1b["...)
					if needFg {
						b = rgb(b, 38, c.Fg)
						fg, haveFg = c.Fg, true
					}
					if needFg && needBg {
						b = append(b, ';')
					}
					if needBg {
						b = rgb(b, 48, c.Bg)
						bg, haveBg = c.Bg, true
					}
					b = append(b, 'm')
				}
			}
			b = append(b, string(c.Ch)...)
			cx, cy = x+1, y
			w.front[i] = c
			w.cells++
		}
	}
	w.valid = true
	w.buf = b
	if len(b) == start {
		w.cells, w.bytes = 0, 0
		return nil
	}
	b = append(b, "\x1b[?2026l"...)
	w.buf = b
	w.bytes = len(b)
	_, err := w.out.Write(b)
	return err
}

// rgb appends the SGR parameters code;2;r;g;b, code 38 for the foreground
// and 48 for the background.
func rgb(b []byte, code int, c grid.RGB) []byte {
	b = strconv.AppendInt(b, int64(code), 10)
	b = append(b, ";2;"...)
	b = strconv.AppendInt(b, int64(c.R), 10)
	b = append(b, ';')
	b = strconv.AppendInt(b, int64(c.G), 10)
	b = append(b, ';')
	return strconv.AppendInt(b, int64(c.B), 10)
}
