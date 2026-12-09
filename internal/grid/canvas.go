// Package grid is the character canvas scenes draw on: typed layers painted
// back to front, composed into a frame of terminal cells.
package grid

import (
	"fmt"
	"math"
	"slices"
)

// RGB is a 24-bit colour.
type RGB struct{ R, G, B uint8 }

// Kind says how a layer draws (ADR 0002).
type Kind uint8

const (
	Field  Kind = iota // flat colour, two half-block pixels per cell
	Dots               // Braille, 2x4 dots per cell, one colour per cell
	Glyphs             // one character per cell
)

// Layer is a handle to a declared layer. Depth is the order of painting.
type Layer struct{ id uint8 }

type layerInfo struct {
	name  string
	kind  Kind
	shade rune // what the layer's field pixels become in mono
}

// Mode selects how a frame is composed.
type Mode uint8

const (
	Truecolor Mode = iota
	Mono           // the terminal's own colours: density instead of colour
)

// Cell is one terminal cell.
type Cell struct {
	Ch     rune
	Fg, Bg RGB
}

// Frame is a composed screen, row by row.
type Frame struct {
	W, H  int
	Mono  bool
	Cells []Cell
}

// Canvas holds what a scene painted in one frame. Painting is back to front:
// a field pixel hides dots and glyphs under it, a glyph hides dots.
type Canvas struct {
	w, h   int
	layers []layerInfo
	field  []RGB   // w x 2h half-block pixels
	owner  []uint8 // w x 2h: the layer that painted each pixel, 0 for none
	dots   []uint8 // w x h Braille bits
	dotFg  []RGB   // w x h
	glyph  []rune  // w x h, 0 for none
	glyFg  []RGB   // w x h
	dotOf  []uint8 // w x h: the layer of the cell's last dot
	glyOf  []uint8 // w x h: the layer of the cell's glyph
	soft   []bool  // w x h: the cell's dots are soft particles (DotSoft)
}

// NoMono, as a dots or glyphs layer's shade, keeps the layer out of mono
// frames: its cells show what lies under it.
const NoMono rune = 0

// dotBit maps a dot's column and row in its cell to its Braille bit.
var dotBit = [2][4]uint8{{0x01, 0x02, 0x04, 0x40}, {0x08, 0x10, 0x20, 0x80}}

func avg(a, b RGB) RGB {
	return RGB{uint8((int(a.R) + int(b.R)) / 2), uint8((int(a.G) + int(b.G)) / 2), uint8((int(a.B) + int(b.B)) / 2)}
}

// NewCanvas returns an empty canvas of w x h cells.
func NewCanvas(w, h int) *Canvas {
	return &Canvas{
		w: w, h: h,
		layers: []layerInfo{{name: "", kind: Field, shade: ' '}},
		field:  make([]RGB, w*h*2),
		owner:  make([]uint8, w*h*2),
		dots:   make([]uint8, w*h),
		dotFg:  make([]RGB, w*h),
		glyph:  make([]rune, w*h),
		glyFg:  make([]RGB, w*h),
		dotOf:  make([]uint8, w*h),
		glyOf:  make([]uint8, w*h),
		soft:   make([]bool, w*h),
	}
}

// Glyph puts the character ch in cell x, y, over whatever was painted there.
func (c *Canvas) Glyph(l Layer, x, y int, ch rune, col RGB) {
	c.need(l, Glyphs)
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	i := y*c.w + x
	c.glyph[i] = ch
	c.glyFg[i] = col
	c.glyOf[i] = l.id
	c.dots[i] = 0
}

// Blend mixes col into the half-block pixel x, py by share a, over whatever
// is painted there: light, glow and haze. The pixel keeps its layer, so mono
// frames do not change.
func (c *Canvas) Blend(x, py int, col RGB, a float64) {
	if x < 0 || py < 0 || x >= c.w || py >= c.h*2 {
		return
	}
	i := py*c.w + x
	c.field[i] = Mix(c.field[i], col, a)
}

// DotSoft is Dot for background particles such as rain and snow: it leaves
// alone a cell that holds a glyph, another layer's dots, or two halves that
// differ, so a drop passes a window or a lightning bolt without breaking it.
func (c *Canvas) DotSoft(l Layer, dx, dy int, col RGB) {
	if dx < 0 || dy < 0 || dx >= c.w*2 || dy >= c.h*4 {
		return
	}
	x, y := dx/2, dy/4
	i := y*c.w + x
	if c.glyph[i] != 0 || (c.dots[i] != 0 && c.dotOf[i] != l.id) || distinct(c.field[2*y*c.w+x], c.field[(2*y+1)*c.w+x]) {
		return
	}
	c.Dot(l, dx, dy, col)
	c.soft[i] = true
}

// Pixel is the colour painted at the half-block pixel x, py so far; black
// outside the canvas.
func (c *Canvas) Pixel(x, py int) RGB {
	if x < 0 || py < 0 || x >= c.w || py >= c.h*2 {
		return RGB{}
	}
	return c.field[py*c.w+x]
}

// Behind is the background colour a dot at dx, dy would sit on: the average
// of its cell's two halves; black outside the canvas.
func (c *Canvas) Behind(dx, dy int) RGB {
	if dx < 0 || dy < 0 || dx >= c.w*2 || dy >= c.h*4 {
		return RGB{}
	}
	x, y := dx/2, dy/4
	return avg(c.field[2*y*c.w+x], c.field[(2*y+1)*c.w+x])
}

// distinct tells a drawn shape from a smooth gradient: two colours differ
// when their channels part by more than softDiff in all.
func distinct(a, b RGB) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) > softDiff
}

const softDiff = 24

// Dot sets the Braille dot dx, dy (2 x 4 dots per cell). A cell has one dot
// colour, the last dot's, and one dots layer: dots of a later layer replace
// those of an earlier one, dots of the same layer add up.
func (c *Canvas) Dot(l Layer, dx, dy int, col RGB) {
	c.need(l, Dots)
	if dx < 0 || dy < 0 || dx >= c.w*2 || dy >= c.h*4 {
		return
	}
	i := (dy/4)*c.w + dx/2
	if c.dots[i] != 0 && c.dotOf[i] != l.id {
		c.dots[i] = 0 // a cell has one colour, so one layer: the later takes it
	}
	c.dots[i] |= dotBit[dx%2][dy%4]
	c.dotFg[i] = col
	c.dotOf[i] = l.id
	c.glyph[i] = 0
	c.soft[i] = false
}

// Width and Height are the canvas size in cells.
func (c *Canvas) Width() int  { return c.w }
func (c *Canvas) Height() int { return c.h }

// Layer declares a layer, or returns the one already declared under name.
// The mono shade is one of ' ', '░', '▒', '▓', '█', or NoMono for a dots or
// glyphs layer that mono frames leave out. Declaring a name again
// with another kind or shade is a bug in the scene and panics.
func (c *Canvas) Layer(name string, kind Kind, shade rune) Layer {
	if shade == NoMono {
		if kind == Field {
			panic(fmt.Sprintf("grid: layer %q: a field layer always shows in mono", name))
		}
	} else if !slices.Contains(shades, shade) {
		panic(fmt.Sprintf("grid: layer %q: shade %q is not one of %q", name, shade, string(shades)))
	}
	for i, l := range c.layers {
		if i > 0 && l.name == name {
			if l.kind != kind || l.shade != shade {
				panic(fmt.Sprintf("grid: layer %q declared again with another kind or shade", name))
			}
			return Layer{uint8(i)}
		}
	}
	if len(c.layers) > math.MaxUint8 {
		panic("grid: too many layers")
	}
	c.layers = append(c.layers, layerInfo{name, kind, shade})
	return Layer{uint8(len(c.layers) - 1)}
}

func (c *Canvas) need(l Layer, kind Kind) {
	if info := c.layers[l.id]; info.kind != kind {
		panic(fmt.Sprintf("grid: layer %q is not of the kind this call paints", info.name))
	}
}

// Clear wipes what was painted and keeps the declared layers.
func (c *Canvas) Clear() {
	clear(c.field)
	clear(c.owner)
	clear(c.dots)
	clear(c.glyph)
}

// Fill paints the half-block pixel x, py; py counts half rows from the top.
func (c *Canvas) Fill(l Layer, x, py int, col RGB) {
	c.need(l, Field)
	if x < 0 || py < 0 || x >= c.w || py >= c.h*2 {
		return
	}
	i := py*c.w + x
	c.field[i] = col
	c.owner[i] = l.id
	// The pixel hides the dots in its half of the cell and the cell's glyph;
	// soft dots it hides in both halves, since a soft dot left in the other
	// half would give the cell one averaged background across a shape's edge.
	ci := (py/2)*c.w + x
	c.glyph[ci] = 0
	switch {
	case c.soft[ci]:
		c.dots[ci] = 0
	case py%2 == 0:
		c.dots[ci] &^= 0x01 | 0x02 | 0x08 | 0x10
	default:
		c.dots[ci] &^= 0x04 | 0x20 | 0x40 | 0x80
	}
}

// shades are the mono fills from empty to solid.
var shades = []rune{' ', '░', '▒', '▓', '█'}

// glyphContrast is how much lighter or darker than the field under it a
// glyph must be to show in mono; a dark window on a dark wall is wall.
const glyphContrast = 0.08

func density(shade rune) int {
	for i, s := range shades {
		if s == shade {
			return i
		}
	}
	return 0
}

// monoCell draws cell i without colour: glyphs that stand out, dots as they
// are, and otherwise the shade of the cell's denser half (ADR 0004).
func (c *Canvas) monoCell(i, top, bot int) Cell {
	if g := c.glyph[i]; g != 0 && c.layers[c.glyOf[i]].shade != NoMono &&
		math.Abs(c.glyFg[i].Lightness()-avg(c.field[top], c.field[bot]).Lightness()) > glyphContrast {
		return Cell{Ch: g}
	}
	if d := c.dots[i]; d != 0 && c.layers[c.dotOf[i]].shade != NoMono {
		return Cell{Ch: rune(0x2800 + int(d))}
	}
	st, sb := c.layers[c.owner[top]].shade, c.layers[c.owner[bot]].shade
	switch {
	case st == '█' && sb == ' ': // keep the half-block's shape
		return Cell{Ch: '▀'}
	case st == ' ' && sb == '█':
		return Cell{Ch: '▄'}
	case density(sb) > density(st):
		return Cell{Ch: sb}
	}
	return Cell{Ch: st}
}

// Compose turns the canvas into a frame.
func (c *Canvas) Compose(m Mode) Frame {
	f := Frame{W: c.w, H: c.h, Mono: m == Mono, Cells: make([]Cell, c.w*c.h)}
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			i := y*c.w + x
			ti, bi := 2*y*c.w+x, (2*y+1)*c.w+x
			if m == Mono {
				f.Cells[i] = c.monoCell(i, ti, bi)
				continue
			}
			top, bot := c.field[ti], c.field[bi]
			switch {
			case c.glyph[i] != 0:
				f.Cells[i] = Cell{c.glyph[i], c.glyFg[i], avg(top, bot)}
			case c.dots[i] != 0:
				f.Cells[i] = Cell{rune(0x2800 + int(c.dots[i])), c.dotFg[i], avg(top, bot)}
			case top == bot:
				f.Cells[i] = Cell{' ', top, top}
			default:
				f.Cells[i] = Cell{'▀', top, bot}
			}
		}
	}
	return f
}
