package grid_test

import (
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/grid"
)

var (
	black = grid.RGB{}
	red   = grid.RGB{R: 200, G: 40, B: 40}
	blue  = grid.RGB{R: 30, G: 60, B: 200}
	white = grid.RGB{R: 250, G: 250, B: 250}
)

func cell(t *testing.T, f grid.Frame, x, y int) grid.Cell {
	t.Helper()
	if f.W*f.H != len(f.Cells) {
		t.Fatalf("frame %dx%d has %d cells", f.W, f.H, len(f.Cells))
	}
	return f.Cells[y*f.W+x]
}

func TestDotsOverField(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	sky := c.Layer("sky", grid.Field, ' ')
	stars := c.Layer("stars", grid.Dots, ' ')
	c.Fill(sky, 0, 0, grid.RGB{R: 10, G: 20, B: 30})
	c.Fill(sky, 0, 1, grid.RGB{R: 30, G: 40, B: 50})
	c.Dot(stars, 0, 0, white) // left column, top row: dot 1
	c.Dot(stars, 1, 3, white) // right column, bottom row: dot 8
	c.Dot(stars, 2, 1, red)   // cell 1, left column, second row: dot 2

	f := c.Compose(grid.Truecolor)
	if got, want := cell(t, f, 0, 0), (grid.Cell{Ch: '⢁', Fg: white, Bg: grid.RGB{R: 20, G: 30, B: 40}}); got != want {
		t.Errorf("dots 1+8 over two colours: %+v (%U), want %+v (%U)", got, got.Ch, want, want.Ch)
	}
	if got, want := cell(t, f, 1, 0), (grid.Cell{Ch: '⠂', Fg: red, Bg: black}); got != want {
		t.Errorf("dot 2: %+v (%U), want %+v (%U)", got, got.Ch, want, want.Ch)
	}
}

func TestLaterDotsLayerTakesTheCell(t *testing.T) {
	c := grid.NewCanvas(1, 1)
	far := c.Layer("far-windows", grid.Dots, ' ')
	train := c.Layer("train", grid.Dots, ' ')
	c.Dot(far, 0, 0, red) // dot 1
	c.Dot(far, 1, 0, red) // dot 4: the same layer adds up
	if got := cell(t, c.Compose(grid.Truecolor), 0, 0).Ch; got != '⠉' {
		t.Fatalf("one layer: %q (%U), want dots 1 and 4", got, got)
	}
	// A later layer covers the cell: the far windows do not show through the
	// train, nor take its colour.
	c.Dot(train, 0, 3, white) // dot 7
	if got, want := cell(t, c.Compose(grid.Truecolor), 0, 0), (grid.Cell{Ch: '⡀', Fg: white}); got != want {
		t.Errorf("later layer: %+v (%U), want only its own dot 7 in white", got, got.Ch)
	}
}

func TestGlyphOverDots(t *testing.T) {
	c := grid.NewCanvas(1, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	sparks := c.Layer("sparks", grid.Dots, ' ')
	windows := c.Layer("windows", grid.Glyphs, ' ')
	c.Fill(wall, 0, 0, blue)
	c.Fill(wall, 0, 1, blue)
	c.Dot(sparks, 0, 0, white)
	c.Glyph(windows, 0, 0, '▪', red)

	if got, want := cell(t, c.Compose(grid.Truecolor), 0, 0), (grid.Cell{Ch: '▪', Fg: red, Bg: blue}); got != want {
		t.Errorf("glyph: %+v, want %+v", got, want)
	}

	// Painting order decides: a dot painted after the glyph replaces it, and
	// the dots hidden under the glyph do not come back.
	c.Dot(sparks, 1, 1, white)
	if got, want := cell(t, c.Compose(grid.Truecolor), 0, 0), (grid.Cell{Ch: '⠐', Fg: white, Bg: blue}); got != want {
		t.Errorf("dot after glyph: %+v (%U), want %+v (%U)", got, got.Ch, want, want.Ch)
	}
}

func TestFieldHidesWhatIsUnder(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	stars := c.Layer("stars", grid.Dots, ' ')
	moon := c.Layer("moon", grid.Glyphs, ' ')
	house := c.Layer("house", grid.Field, '▓')

	// Cell 0: dots in both halves, then a house covers only the bottom half.
	c.Dot(stars, 0, 0, white) // top half
	c.Dot(stars, 1, 3, white) // bottom half
	c.Fill(house, 0, 1, blue)
	// Cell 1: a glyph, then a house covers the bottom half.
	c.Glyph(moon, 1, 0, 'o', white)
	c.Fill(house, 1, 1, blue)

	f := c.Compose(grid.Truecolor)
	if got, want := cell(t, f, 0, 0), (grid.Cell{Ch: '⠁', Fg: white, Bg: grid.RGB{R: 15, G: 30, B: 100}}); got != want {
		t.Errorf("dots under a half: %+v (%U), want %+v (%U)", got, got.Ch, want, want.Ch)
	}
	if got, want := cell(t, f, 1, 0), (grid.Cell{Ch: '▀', Fg: black, Bg: blue}); got != want {
		t.Errorf("glyph under a half: %+v, want %+v", got, want)
	}
}

func TestOutOfBoundsIsIgnored(t *testing.T) {
	c := grid.NewCanvas(1, 1)
	f := c.Layer("f", grid.Field, ' ')
	d := c.Layer("d", grid.Dots, ' ')
	g := c.Layer("g", grid.Glyphs, ' ')
	// Each kind has its own resolution: 1x2 pixels, 2x4 dots, 1x1 glyphs per cell.
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 2}} {
		c.Fill(f, p[0], p[1], red)
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 4}} {
		c.Dot(d, p[0], p[1], red)
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}} {
		c.Glyph(g, p[0], p[1], 'x', red)
	}
	if got := cell(t, c.Compose(grid.Truecolor), 0, 0); got != (grid.Cell{Ch: ' '}) {
		t.Errorf("painting outside changed the cell: %+v", got)
	}
}

func TestMonoShades(t *testing.T) {
	c := grid.NewCanvas(5, 1)
	sky := c.Layer("sky", grid.Field, ' ')
	far := c.Layer("far", grid.Field, '░')
	wall := c.Layer("wall", grid.Field, '▒')
	near := c.Layer("near", grid.Field, '▓')
	stars := c.Layer("stars", grid.Dots, ' ')
	windows := c.Layer("windows", grid.Glyphs, ' ')
	fill := func(l grid.Layer, x int, col grid.RGB) { c.Fill(l, x, 0, col); c.Fill(l, x, 1, col) }

	fill(sky, 0, blue)                                          // cell 0: sky only
	c.Fill(far, 1, 0, blue)                                     // cell 1: far over near
	c.Fill(near, 1, 1, black)                                   //
	fill(wall, 2, blue)                                         // cell 2: a lit window
	c.Glyph(windows, 2, 0, '▪', white)                          //
	fill(wall, 3, blue)                                         // cell 3: a window like the wall
	c.Glyph(windows, 3, 0, '▪', grid.RGB{R: 32, G: 62, B: 198}) //
	fill(sky, 4, blue)                                          // cell 4: a star
	c.Dot(stars, 8, 0, white)

	f := c.Compose(grid.Mono)
	if !f.Mono {
		t.Error("frame not marked mono")
	}
	want := []rune{' ', '▓', '▪', '▒', '⠁'}
	for x, ch := range want {
		if got := cell(t, f, x, 0); got != (grid.Cell{Ch: ch}) {
			t.Errorf("cell %d: %+v (%q), want %q with no colours", x, got, got.Ch, ch)
		}
	}
}

// A soft dot leaves alone a cell that holds another layer's dots, such as a
// lightning bolt, and adds to its own layer's.
func TestDotSoftKeepsOtherDots(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	bolt := c.Layer("bolt", grid.Dots, ' ')
	rain := c.Layer("rain", grid.Dots, ' ')
	c.Dot(bolt, 0, 0, white)
	c.DotSoft(rain, 0, 1, blue)
	c.DotSoft(rain, 2, 0, blue)
	c.DotSoft(rain, 3, 1, blue)

	f := c.Compose(grid.Truecolor)
	if got := cell(t, f, 0, 0); got.Ch != '⠁' || got.Fg != white {
		t.Errorf("bolt cell: %q %+v, want the bolt's dot kept", got.Ch, got.Fg)
	}
	if got := cell(t, f, 1, 0).Ch; got != '⠑' {
		t.Errorf("rain cell: %q, want both drops", got)
	}
}

// A field painted later over half a cell takes the cell's soft dots with it,
// both halves: one left in the other half would give the whole cell one
// averaged background and break the shape. Hard dots keep the other half.
func TestFillClearsSoftDots(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	sky := c.Layer("sky", grid.Field, ' ')
	rain := c.Layer("rain", grid.Dots, ' ')
	bird := c.Layer("bird", grid.Dots, ' ')
	roof := c.Layer("roof", grid.Field, '▓')
	for x := range 2 {
		c.Fill(sky, x, 0, blue)
		c.Fill(sky, x, 1, blue)
	}
	c.DotSoft(rain, 0, 0, white) // top half of cell 0
	c.Dot(bird, 2, 0, white)     // top half of cell 1
	c.Fill(roof, 0, 1, red)      // the roof covers both bottom halves
	c.Fill(roof, 1, 1, red)

	f := c.Compose(grid.Truecolor)
	if got := cell(t, f, 0, 0); got.Ch != '▀' || got.Fg != blue || got.Bg != red {
		t.Errorf("soft dot under a roof edge: %q %+v, want a clean half-block", got.Ch, got)
	}
	if got := cell(t, f, 1, 0).Ch; got != '⠁' {
		t.Errorf("hard dot under a roof edge: %q, want the dot kept", got)
	}
}

func TestDotSoftKeepsShapes(t *testing.T) {
	c := grid.NewCanvas(3, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	windows := c.Layer("windows", grid.Glyphs, ' ')
	rain := c.Layer("rain", grid.Dots, ' ')
	for x := 0; x < 3; x++ {
		c.Fill(wall, x, 0, blue)
		c.Fill(wall, x, 1, grid.RGB{R: 30, G: 62, B: 204}) // a gradient's small step: still smooth
	}
	c.Fill(wall, 1, 0, red)            // cell 1: a half-block window
	c.Glyph(windows, 2, 0, '▪', white) // cell 2: a glyph window
	for x := 0; x < 6; x += 2 {
		c.DotSoft(rain, x, 1, white)
	}

	f := c.Compose(grid.Truecolor)
	if got := cell(t, f, 0, 0).Ch; got != '⠂' {
		t.Errorf("plain wall: %q, want the drop", got)
	}
	if got := cell(t, f, 1, 0).Ch; got != '▀' {
		t.Errorf("half-block window: %q, want it kept", got)
	}
	if got := cell(t, f, 2, 0).Ch; got != '▪' {
		t.Errorf("glyph window: %q, want it kept", got)
	}
}

// Pixel is the colour painted at a half-block pixel so far.
func TestPixel(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	c.Fill(wall, 1, 1, red)
	if got := c.Pixel(1, 1); got != red {
		t.Errorf("painted pixel: %+v, want %+v", got, red)
	}
	if got := c.Pixel(0, 0); got != (grid.RGB{}) {
		t.Errorf("unpainted pixel: %+v, want black", got)
	}
	if got := c.Pixel(2, 0); got != (grid.RGB{}) {
		t.Errorf("pixel outside: %+v, want black", got)
	}
}

// Behind is the background a dot would get: the average of its cell's halves.
func TestBehind(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	c.Fill(wall, 1, 0, grid.RGB{R: 100, G: 40, B: 0})
	c.Fill(wall, 1, 1, grid.RGB{R: 200, G: 60, B: 20})
	if got, want := c.Behind(3, 2), (grid.RGB{R: 150, G: 50, B: 10}); got != want {
		t.Errorf("behind a dot: %+v, want %+v", got, want)
	}
	if got := c.Behind(1, 0); got != (grid.RGB{}) {
		t.Errorf("behind an unfilled cell: %+v, want black", got)
	}
	if got := c.Behind(-1, 9); got != (grid.RGB{}) {
		t.Errorf("behind a dot outside: %+v, want black", got)
	}
}

func TestBlend(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	c.Fill(wall, 0, 0, grid.RGB{R: 100, G: 100, B: 100})
	c.Fill(wall, 0, 1, grid.RGB{R: 100, G: 100, B: 100})
	c.Blend(0, 0, grid.RGB{R: 200, G: 100, B: 0}, 0.5) // light over the top half
	c.Blend(5, 5, white, 1)                            // outside: ignored

	f := c.Compose(grid.Truecolor)
	if got, want := cell(t, f, 0, 0), (grid.Cell{Ch: '▀', Fg: grid.RGB{R: 150, G: 100, B: 50}, Bg: grid.RGB{R: 100, G: 100, B: 100}}); got != want {
		t.Errorf("blended half: %+v, want %+v", got, want)
	}
	// Blending keeps the pixel's layer: mono still shows the wall's shade.
	if got := cell(t, c.Compose(grid.Mono), 0, 0).Ch; got != '▓' {
		t.Errorf("mono after a blend: %q, want the wall's ▓", got)
	}
}

func TestMonoHalfBlocks(t *testing.T) {
	c := grid.NewCanvas(4, 1)
	sky := c.Layer("sky", grid.Field, ' ')
	solid := c.Layer("lit", grid.Field, '█')
	far := c.Layer("far", grid.Field, '░')
	c.Fill(sky, 0, 1, blue) // cell 0: solid over empty
	c.Fill(solid, 0, 0, white)
	c.Fill(solid, 1, 1, white) // cell 1: empty over solid
	c.Fill(sky, 1, 0, blue)
	c.Fill(solid, 2, 0, white) // cell 2: solid over a shade: the denser wins
	c.Fill(far, 2, 1, blue)
	c.Fill(solid, 3, 0, white) // cell 3: solid both halves
	c.Fill(solid, 3, 1, white)

	f := c.Compose(grid.Mono)
	for x, want := range []rune{'▀', '▄', '█', '█'} {
		if got := cell(t, f, x, 0).Ch; got != want {
			t.Errorf("cell %d: %q, want %q", x, got, want)
		}
	}
}

func TestLayerHiddenInMono(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	far := c.Layer("far", grid.Field, '░')
	lights := c.Layer("far-lights", grid.Dots, grid.NoMono)
	signs := c.Layer("signs", grid.Glyphs, grid.NoMono)
	for x := 0; x < 2; x++ {
		c.Fill(far, x, 0, blue)
		c.Fill(far, x, 1, blue)
	}
	c.Dot(lights, 0, 0, white)
	c.Glyph(signs, 1, 0, '+', white)

	if got := cell(t, c.Compose(grid.Truecolor), 0, 0).Ch; got != '⠁' {
		t.Errorf("truecolor: %q, the hidden-in-mono dots should show", got)
	}
	mono := c.Compose(grid.Mono)
	for x := 0; x < 2; x++ {
		if got := cell(t, mono, x, 0).Ch; got != '░' {
			t.Errorf("mono cell %d: %q, want the field's shade under the hidden layer", x, got)
		}
	}
	mustPanic(t, "a field layer cannot hide in mono", func() { c.Layer("odd", grid.Field, grid.NoMono) })
}

func mustPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: no panic", what)
		}
	}()
	f()
}

func TestLayerDeclaration(t *testing.T) {
	c := grid.NewCanvas(1, 1)
	a := c.Layer("far", grid.Field, '░')
	if b := c.Layer("far", grid.Field, '░'); b != a {
		t.Error("declaring the same layer again gave a new handle")
	}
	if c.Layer("near", grid.Field, '▓') == a {
		t.Error("two names, one handle")
	}
	mustPanic(t, "same name, other kind", func() { c.Layer("far", grid.Dots, '░') })
	mustPanic(t, "same name, other shade", func() { c.Layer("far", grid.Field, '▒') })
	mustPanic(t, "unknown shade", func() { c.Layer("odd", grid.Field, 'x') })

	dots := c.Layer("dots", grid.Dots, ' ')
	glyphs := c.Layer("glyphs", grid.Glyphs, ' ')
	mustPanic(t, "Fill on a dots layer", func() { c.Fill(dots, 0, 0, red) })
	mustPanic(t, "Dot on a field layer", func() { c.Dot(a, 0, 0, red) })
	mustPanic(t, "Glyph on a dots layer", func() { c.Glyph(dots, 0, 0, 'x', red) })
	mustPanic(t, "Fill on a glyph layer", func() { c.Fill(glyphs, 0, 0, red) })
}

func TestClear(t *testing.T) {
	c := grid.NewCanvas(2, 1)
	wall := c.Layer("wall", grid.Field, '▓')
	stars := c.Layer("stars", grid.Dots, ' ')
	windows := c.Layer("windows", grid.Glyphs, ' ')
	c.Fill(wall, 0, 0, red)
	c.Dot(stars, 2, 0, white)
	c.Glyph(windows, 0, 0, '▪', white)
	c.Clear()

	for _, m := range []grid.Mode{grid.Truecolor, grid.Mono} {
		f := c.Compose(m)
		for x := 0; x < 2; x++ {
			if got := cell(t, f, x, 0); got != (grid.Cell{Ch: ' '}) {
				t.Errorf("mode %d cell %d after Clear: %+v", m, x, got)
			}
		}
	}
	if c.Layer("wall", grid.Field, '▓') != wall {
		t.Error("Clear dropped the declared layers")
	}
}

func TestFieldHalves(t *testing.T) {
	c := grid.NewCanvas(3, 1)
	sky := c.Layer("sky", grid.Field, ' ')
	c.Fill(sky, 0, 0, red) // top half of cell 0
	c.Fill(sky, 0, 1, blue)
	c.Fill(sky, 1, 0, red) // both halves of cell 1
	c.Fill(sky, 1, 1, red)

	f := c.Compose(grid.Truecolor)
	if f.W != 3 || f.H != 1 {
		t.Fatalf("frame is %dx%d, want 3x1", f.W, f.H)
	}
	if got, want := cell(t, f, 0, 0), (grid.Cell{Ch: '▀', Fg: red, Bg: blue}); got != want {
		t.Errorf("two colours: %+v, want %+v", got, want)
	}
	if got, want := cell(t, f, 1, 0), (grid.Cell{Ch: ' ', Fg: red, Bg: red}); got != want {
		t.Errorf("one colour: %+v, want %+v", got, want)
	}
	if got, want := cell(t, f, 2, 0), (grid.Cell{Ch: ' ', Fg: black, Bg: black}); got != want {
		t.Errorf("unpainted: %+v, want %+v", got, want)
	}
}
