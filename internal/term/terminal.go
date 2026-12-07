package term

import (
	"errors"
	"os"

	xterm "golang.org/x/term"
)

// Terminal is the terminal vicus owns while it runs: raw input, the
// alternate screen, a hidden cursor.
type Terminal struct {
	in, out  *os.File
	state    *xterm.State
	keys     chan byte
	resized  chan struct{}
	stopWin  func()
	restored bool
}

// Open takes over the terminal on stdin and stdout.
func Open() (*Terminal, error) {
	in, out := os.Stdin, os.Stdout
	if !xterm.IsTerminal(int(in.Fd())) || !xterm.IsTerminal(int(out.Fd())) {
		return nil, errors.New("not a terminal: vicus needs an interactive terminal")
	}
	if err := enableVT(out); err != nil {
		return nil, err
	}
	state, err := xterm.MakeRaw(int(in.Fd()))
	if err != nil {
		return nil, err
	}
	t := &Terminal{in: in, out: out, state: state, keys: make(chan byte, 16), resized: make(chan struct{}, 1)}
	t.stopWin = watchResize(t.resized)
	if _, err := out.WriteString("\x1b[?1049h\x1b[?25l\x1b[0m\x1b[2J"); err != nil {
		t.Close()
		return nil, err
	}
	go t.readKeys()
	return t, nil
}

// Close gives the terminal back as it was. It is safe to call more than once.
func (t *Terminal) Close() {
	if t.restored {
		return
	}
	t.restored = true
	t.stopWin()
	_, _ = t.out.WriteString("\x1b[0m\x1b[?25h\x1b[?1049l")
	_ = xterm.Restore(int(t.in.Fd()), t.state)
}

// Out is where frames go.
func (t *Terminal) Out() *os.File { return t.out }

// Size is the window in cells.
func (t *Terminal) Size() (w, h int, err error) { return xterm.GetSize(int(t.out.Fd())) }

// Keys delivers input bytes. Escape sequences arrive byte by byte; vicus
// only uses single keys.
func (t *Terminal) Keys() <-chan byte { return t.keys }

// Resized fires when the window changes size, where the system says so;
// elsewhere the caller polls Size.
func (t *Terminal) Resized() <-chan struct{} { return t.resized }

func (t *Terminal) readKeys() {
	b := make([]byte, 64)
	for {
		n, err := t.in.Read(b)
		if err != nil {
			return
		}
		for _, c := range b[:n] {
			t.keys <- c
		}
	}
}
