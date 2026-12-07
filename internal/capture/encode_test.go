package capture_test

import (
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/capture"
	"github.com/sorokin-vladimir/vicus/internal/grid"
)

var (
	red   = grid.RGB{R: 200, G: 40, B: 40}
	blue  = grid.RGB{R: 30, G: 60, B: 200}
	white = grid.RGB{R: 250, G: 250, B: 250}
)

func TestEncodeMono(t *testing.T) {
	f := grid.Frame{W: 2, H: 2, Mono: true, Cells: []grid.Cell{
		{Ch: '▓'}, {Ch: '▪'},
		{Ch: ' '}, {Ch: '⠁'},
	}}
	if got, want := string(capture.Encode(f)), "▓▪\n ⠁\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncodeTruecolor(t *testing.T) {
	cases := []struct {
		name  string
		frame grid.Frame
		want  string
	}{
		{
			name: "colours only when they change, spaces need no foreground",
			frame: grid.Frame{W: 4, H: 1, Cells: []grid.Cell{
				{Ch: '▀', Fg: red, Bg: blue},
				{Ch: '▀', Fg: red, Bg: blue},
				{Ch: ' ', Fg: white, Bg: blue},
				{Ch: 'x', Fg: red, Bg: red},
			}},
			want: "\x1b[38;2;200;40;40m\x1b[48;2;30;60;200m▀▀ \x1b[48;2;200;40;40mx\x1b[0m\n",
		},
		{
			name: "every line starts from scratch",
			frame: grid.Frame{W: 1, H: 2, Cells: []grid.Cell{
				{Ch: 'a', Fg: white, Bg: blue},
				{Ch: 'b', Fg: white, Bg: blue},
			}},
			want: "\x1b[38;2;250;250;250m\x1b[48;2;30;60;200ma\x1b[0m\n" +
				"\x1b[38;2;250;250;250m\x1b[48;2;30;60;200mb\x1b[0m\n",
		},
	}
	for _, c := range cases {
		if got := string(capture.Encode(c.frame)); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}
