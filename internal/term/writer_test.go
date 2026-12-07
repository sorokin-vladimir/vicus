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
