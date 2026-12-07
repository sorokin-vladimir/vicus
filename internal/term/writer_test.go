package term_test

import (
	"bytes"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/term"
)

var (
	red  = grid.RGB{R: 200, G: 40, B: 40}
	blue = grid.RGB{R: 30, G: 60, B: 200}
)

const (
	syncOn  = "\x1b[?2026h"
	syncOff = "\x1b[?2026l"
	fgRed   = "\x1b[38;2;200;40;40m"
	bgBlue  = "\x1b[48;2;30;60;200m"
)

func frame(w, h int, cells ...grid.Cell) grid.Frame {
	return grid.Frame{W: w, H: h, Cells: cells}
}

// write sends f and returns exactly what reached the terminal.
func write(t *testing.T, w *term.Writer, out *bytes.Buffer, f grid.Frame) string {
	t.Helper()
	out.Reset()
	if err := w.Write(f); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestOnlyChangedCells(t *testing.T) {
	var out bytes.Buffer
	w := term.NewWriter(&out)
	c := grid.Cell{Ch: '.', Fg: red, Bg: blue}
	write(t, w, &out, frame(3, 2, c, c, c, c, c, c))

	x := grid.Cell{Ch: 'x', Fg: red, Bg: blue}
	// Row 2: cells 1 and 2 changed, next to each other: one cursor move.
	// Row 1: cell 0 changed alone.
	got := write(t, w, &out, frame(3, 2, x, c, c, c, x, x))
	want := syncOn + "\x1b[1;1H" + fgRed + bgBlue + "x" + "\x1b[2;2H" + "xx" + syncOff
	if got != want {
		t.Errorf("changed cells:\n got %q\nwant %q", got, want)
	}
}

func TestFullRedraws(t *testing.T) {
	var out bytes.Buffer
	w := term.NewWriter(&out)
	c := grid.Cell{Ch: 'a', Fg: red, Bg: blue}
	write(t, w, &out, frame(1, 1, c))

	w.Invalidate()
	if got, want := write(t, w, &out, frame(1, 1, c)), syncOn+"\x1b[1;1H"+fgRed+bgBlue+"a"+syncOff; got != want {
		t.Errorf("after Invalidate:\n got %q\nwant %q", got, want)
	}
	if got, want := write(t, w, &out, frame(2, 1, c, c)), syncOn+"\x1b[1;1H"+fgRed+bgBlue+"aa"+syncOff; got != want {
		t.Errorf("after a resize:\n got %q\nwant %q", got, want)
	}

	// Mono uses the terminal's own colours: reset whatever colour is set,
	// then write characters only.
	mono := grid.Frame{W: 2, H: 1, Mono: true, Cells: []grid.Cell{{Ch: '▓'}, {Ch: ' '}}}
	if got, want := write(t, w, &out, mono), syncOn+"\x1b[0m"+"\x1b[1;1H"+"▓ "+syncOff; got != want {
		t.Errorf("switching to mono:\n got %q\nwant %q", got, want)
	}
}

// screen is a tiny terminal: it understands cursor moves, truecolor SGR and
// reset, and the synchronized-output brackets, enough to replay a writer.
type screen struct {
	w, h   int
	cells  []grid.Cell
	x, y   int
	fg, bg grid.RGB
}

func (s *screen) apply(t *testing.T, b []byte) {
	t.Helper()
	rs := []rune(string(b))
	for i := 0; i < len(rs); i++ {
		if rs[i] != 0x1b {
			if s.y < s.h && s.x < s.w {
				c := grid.Cell{Ch: rs[i], Fg: s.fg, Bg: s.bg}
				if c.Ch == ' ' {
					c.Fg = grid.RGB{} // a space shows no foreground
				}
				s.cells[s.y*s.w+s.x] = c
			}
			s.x++
			continue
		}
		j := i + 2                            // after ESC [
		for j < len(rs) && !isLetter(rs[j]) { // a CSI sequence ends with a letter
			j++
		}
		params, final := string(rs[i+2:j]), rs[j]
		var n []int
		for _, p := range bytes.Split([]byte(params), []byte(";")) {
			v := 0
			for _, d := range p {
				if d >= '0' && d <= '9' {
					v = v*10 + int(d-'0')
				}
			}
			n = append(n, v)
		}
		switch {
		case final == 'H':
			s.y, s.x = n[0]-1, n[1]-1
		case final == 'm' && n[0] == 0:
			s.fg, s.bg = grid.RGB{}, grid.RGB{}
		case final == 'm' && n[0] == 38:
			s.fg = grid.RGB{R: uint8(n[2]), G: uint8(n[3]), B: uint8(n[4])}
		case final == 'm' && n[0] == 48:
			s.bg = grid.RGB{R: uint8(n[2]), G: uint8(n[3]), B: uint8(n[4])}
		case final == 'h' || final == 'l': // synchronized output
		default:
			t.Fatalf("unexpected sequence %q", string(rs[i:j+1]))
		}
		i = j
	}
}

func isLetter(r rune) bool { return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') }

// shows reports whether the screen shows f, comparing foregrounds only where
// a character is drawn.
func (s *screen) shows(f grid.Frame) bool {
	for i, c := range f.Cells {
		want := c
		if f.Mono {
			want.Fg, want.Bg = s.cells[i].Fg, s.cells[i].Bg
		}
		if want.Ch == ' ' {
			want.Fg = grid.RGB{}
		}
		if s.cells[i] != want {
			return false
		}
	}
	return true
}

func TestModeSwitchesKeepTheScreenRight(t *testing.T) {
	var out bytes.Buffer
	w := term.NewWriter(&out)
	scr := &screen{w: 3, h: 2, cells: make([]grid.Cell, 6)}
	green := grid.RGB{G: 200}
	colour := frame(3, 2,
		grid.Cell{Ch: '▀', Fg: red, Bg: blue}, grid.Cell{Ch: ' ', Fg: blue, Bg: blue}, grid.Cell{Ch: '▀', Fg: green, Bg: red},
		grid.Cell{Ch: 'x', Fg: red, Bg: green}, grid.Cell{Ch: '▀', Fg: blue, Bg: red}, grid.Cell{Ch: ' ', Fg: red, Bg: red})
	mono := grid.Frame{W: 3, H: 2, Mono: true, Cells: []grid.Cell{{Ch: '▓'}, {Ch: ' '}, {Ch: '▀'}, {Ch: 'x'}, {Ch: '░'}, {Ch: ' '}}}

	for i, f := range []grid.Frame{colour, mono, colour, mono, colour} {
		scr.apply(t, []byte(write(t, w, &out, f)))
		if !scr.shows(f) {
			t.Fatalf("after frame %d (mono %v) the screen shows %+v, want %+v", i, f.Mono, scr.cells, f.Cells)
		}
	}
}

func TestFirstFrameThenNothing(t *testing.T) {
	var out bytes.Buffer
	w := term.NewWriter(&out)
	f := frame(2, 1, grid.Cell{Ch: 'a', Fg: red, Bg: blue}, grid.Cell{Ch: 'b', Fg: red, Bg: blue})

	want := syncOn + "\x1b[1;1H" + fgRed + bgBlue + "ab" + syncOff
	if got := write(t, w, &out, f); got != want {
		t.Errorf("first frame:\n got %q\nwant %q", got, want)
	}
	if got := write(t, w, &out, f); got != "" {
		t.Errorf("unchanged frame wrote %q; a redraw costs power, it must write nothing", got)
	}
}
