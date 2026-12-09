// Command vicus shows an ambient miniature world in the terminal.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/sorokin-vladimir/vicus/internal/capture"
	"github.com/sorokin-vladimir/vicus/internal/clock"
	"github.com/sorokin-vladimir/vicus/internal/grid"
	"github.com/sorokin-vladimir/vicus/internal/run"
	"github.com/sorokin-vladimir/vicus/internal/scene"
	"github.com/sorokin-vladimir/vicus/internal/term"
	"github.com/sorokin-vladimir/vicus/internal/weather"
	"github.com/sorokin-vladimir/vicus/scenes/city"
)

// version is set at release time with -ldflags.
var version = "dev"

// builtScenes makes a fresh scene by id; sceneIDs may list ids not built yet.
var builtScenes = map[string]func() scene.Scene{
	"city": func() scene.Scene { return city.New() },
}

// The window a capture is rendered in.
const captureW, captureH = 120, 36

func main() {
	os.Exit(realMain(os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func realMain(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	o, err := loadOptions(args, getenv, stderr)
	var usage usageError
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.As(err, &usage):
		return 2
	case err != nil:
		_, _ = fmt.Fprintln(stderr, "vicus:", err)
		return 2
	}
	if o.Version {
		_, _ = fmt.Fprintln(stdout, "vicus", version)
		return 0
	}
	build, ok := builtScenes[o.Scene]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "vicus: scene %q is not built yet\n", o.Scene)
		return 1
	}
	if o.Capture != "" {
		err = captureTo(o, build, stdout)
	} else {
		err = show(o, build(), stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "vicus:", err)
		return 1
	}
	return 0
}

// captureTo writes the scene at each capture moment into o.Capture and
// prints the paths.
func captureTo(o Options, build func() scene.Scene, stdout io.Writer) error {
	if err := os.MkdirAll(o.Capture, 0o755); err != nil {
		return err
	}
	mode := grid.Truecolor
	if o.Mono {
		mode = grid.Mono
	}
	for _, m := range capture.Moments {
		path := filepath.Join(o.Capture, o.Scene+"-"+m.Name+".ans")
		t := m.Time()
		t.Weather = weatherSource(o).At(t.Days, t.Days)
		if err := os.WriteFile(path, capture.Render(build(), captureW, captureH, seedOf(o.Seed), t, mode), 0o644); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, path)
	}
	return nil
}

// show runs the scene in the terminal and gives the terminal back on any
// exit, a panic included.
func show(o Options, s scene.Scene, stderr io.Writer) (err error) {
	cfg := run.Config{
		Scene:   s,
		Seed:    seedOf(o.Seed),
		FPS:     o.FPS,
		Mono:    o.Mono,
		Dev:     o.Dev,
		Clock:   clock.New(o.Clock, o.DayMinutes, time.Now()),
		Weather: weatherSource(o),
	}
	if o.Dev {
		path := filepath.Join(os.TempDir(), "vicus.log")
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer func() {
			_ = f.Close()
			_, _ = fmt.Fprintln(stderr, "vicus: log in", path)
		}()
		cfg.Log = log.New(f, "", log.Ltime|log.Lmicroseconds)
	}
	t, err := term.Open()
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			t.Close()
			panic(r)
		}
	}()
	defer t.Close()
	return run.Loop(t, cfg)
}

// weatherSource is the weather --weather asks for: generated from the seed,
// or a fixed preset.
func weatherSource(o Options) weather.Source {
	if w, ok := weather.Preset(o.Weather); ok {
		return weather.Fixed(w)
	}
	return weather.NewGenerated(seedOf(o.Seed))
}

// seedOf returns the seed, or one derived from the host name for 0, so the
// same machine shows the same place.
func seedOf(seed uint64) uint64 {
	if seed != 0 {
		return seed
	}
	host, _ := os.Hostname()
	h := uint64(14695981039346656037) // FNV-1a
	for _, b := range []byte(host) {
		h = (h ^ uint64(b)) * 1099511628211
	}
	return h
}
