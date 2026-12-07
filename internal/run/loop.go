package run

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/scene"
	"github.com/sorokin-vladimir/vicus/internal/term"
)

// TickHz is the ambient tick: slow life changes this often (ADR 0003).
const TickHz = 2

// The smallest window a scene is drawn in.
const (
	MinW = 60
	MinH = 20
)

// Clock gives the scene clock's hour and daylight at a moment.
type Clock func(now time.Time) (hour, daylight float64)

// Config is what the loop runs.
type Config struct {
	Scene scene.Scene
	Seed  uint64
	FPS   int
	Mono  bool
	Dev   bool // status line and debug keys
	Clock Clock
	Log   *log.Logger
}

// Loop runs the scene in t until the user quits or a signal arrives.
func Loop(t *term.Terminal, c Config) error {
	if c.Log == nil {
		c.Log = log.New(io.Discard, "", 0)
	}
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)

	l := &loop{cfg: c, writer: term.NewWriter(t.Out()), sched: NewSchedule(TickHz, c.FPS), start: time.Now()}
	timer := time.NewTimer(0)
	defer timer.Stop()
	dirty := true
	for {
		select {
		case <-sigs:
			return nil
		case k := <-t.Keys():
			if l.key(k) {
				return nil
			}
			dirty = true
		case <-t.Resized():
			dirty = true
		case <-timer.C:
		}

		w, h, err := t.Size()
		if err != nil {
			return err
		}
		if l.resize(w, h) {
			dirty = true
		}
		wake, err := l.wake(time.Now(), dirty)
		if err != nil {
			return err
		}
		dirty = false
		timer.Reset(time.Until(wake))
	}
}

type loop struct {
	cfg    Config
	writer *term.Writer
	sched  *Schedule
	start  time.Time
	canvas *grid.Canvas
	w, h   int
	mono   bool
	stats  stats
}

// key handles one key and reports whether to quit.
func (l *loop) key(k byte) bool {
	switch k {
	case 'q', 3: // q, Ctrl+C in raw mode
		return true
	case 'm':
		if l.cfg.Dev {
			l.mono = !l.mono
		}
	}
	return false
}

// resize lays the scene out again when the window changed and reports it.
func (l *loop) resize(w, h int) bool {
	if l.canvas != nil && w == l.w && h == l.h {
		return false
	}
	l.w, l.h = w, h
	l.writer.Invalidate()
	rows := h
	if l.cfg.Dev {
		rows--
	}
	if w >= MinW && rows >= MinH {
		l.cfg.Scene.Layout(w, rows, l.cfg.Seed)
		l.canvas = grid.NewCanvas(w, rows)
	} else {
		l.canvas = grid.NewCanvas(0, 0)
	}
	l.cfg.Log.Printf("window %dx%d", w, h)
	return true
}

// wake does what one wake asks for and returns when to wake next.
func (l *loop) wake(now time.Time, dirty bool) (time.Time, error) {
	since := now.Sub(l.start).Seconds()
	mono := l.cfg.Mono != l.mono
	p := l.sched.Plan(since, l.cfg.Scene.Moving(), dirty, math.MaxFloat64)
	next := l.start.Add(time.Duration(p.Wake * float64(time.Second)))
	hour, day := l.cfg.Clock(now)
	t := scene.Time{Hour: hour, Daylight: day, Tick: p.Tick, Now: since}
	if l.canvas.Width() > 0 {
		l.cfg.Scene.Update(t)
	}
	if !p.Draw {
		return next, nil
	}

	var f grid.Frame
	if l.canvas.Width() == 0 {
		f = tooSmall(l.w, l.h, mono)
	} else {
		l.canvas.Clear()
		l.cfg.Scene.Draw(l.canvas, t)
		mode := grid.Truecolor
		if mono {
			mode = grid.Mono
		}
		f = l.canvas.Compose(mode)
		if l.cfg.Dev {
			f = l.withStatus(f, hour, since)
		}
	}
	if err := l.writer.Write(f); err != nil {
		return next, err
	}
	l.stats.add(since, l.writer)
	return next, nil
}

// withStatus adds the --dev status line under the scene.
func (l *loop) withStatus(f grid.Frame, hour, since float64) grid.Frame {
	hh := int(hour)
	mm := int((hour - float64(hh)) * 60)
	moving := "rest"
	if l.cfg.Scene.Moving() {
		moving = "moving"
	}
	text := fmt.Sprintf(" %02d:%02d | %s | %.1f redraws/s | %.0f cells | %.1f KB/s | m mono, q quit ",
		hh, mm, moving, l.stats.redraws, l.stats.cells, l.stats.kbps)
	cells := make([]grid.Cell, len(f.Cells)+f.W)
	copy(cells, f.Cells)
	putText(cells[len(f.Cells):], text, f.Mono)
	return grid.Frame{W: f.W, H: f.H + 1, Mono: f.Mono, Cells: cells}
}

// tooSmall is a frame with one centred line asking for a bigger window.
func tooSmall(w, h int, mono bool) grid.Frame {
	f := grid.Frame{W: w, H: h, Mono: mono, Cells: make([]grid.Cell, w*h)}
	for i := range f.Cells {
		f.Cells[i] = grid.Cell{Ch: ' '}
	}
	text := fmt.Sprintf("make the window at least %dx%d", MinW, MinH)
	if h > 0 {
		row := f.Cells[(h/2)*w : (h/2+1)*w]
		start := max(0, (w-len(text))/2)
		putText(row[start:], text, mono)
	}
	return f
}

var statusFg = grid.RGB{R: 170, G: 170, B: 180}

func putText(row []grid.Cell, text string, mono bool) {
	rs := []rune(text)
	for i := range row {
		ch := ' '
		if i < len(rs) {
			ch = rs[i]
		}
		if mono {
			row[i] = grid.Cell{Ch: ch}
		} else {
			row[i] = grid.Cell{Ch: ch, Fg: statusFg}
		}
	}
}

// stats keeps the status line's numbers, averaged over about a second.
type stats struct {
	from                 float64
	writes, cellN, byteN int
	redraws, cells, kbps float64
}

func (s *stats) add(now float64, w *term.Writer) {
	if c, b := w.LastWrite(); c > 0 {
		s.writes++
		s.cellN += c
		s.byteN += b
	}
	if span := now - s.from; span >= 1 {
		s.redraws = float64(s.writes) / span
		s.cells = float64(s.cellN) / float64(max(s.writes, 1))
		s.kbps = float64(s.byteN) / span / 1024
		s.from, s.writes, s.cellN, s.byteN = now, 0, 0, 0
	}
}
