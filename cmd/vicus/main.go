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

	"github.com/sorokin-vladimir/vicus/internal/run"
	"github.com/sorokin-vladimir/vicus/internal/scene"
	"github.com/sorokin-vladimir/vicus/internal/term"
	"github.com/sorokin-vladimir/vicus/scenes/demo"
)

// version is set at release time with -ldflags.
var version = "dev"

// builtScenes makes a fresh scene by id; sceneIDs may list ids not built yet.
var builtScenes = map[string]func() scene.Scene{
	"demo": func() scene.Scene { return demo.New() },
}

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
	if o.Capture != "" {
		_, _ = fmt.Fprintln(stderr, "vicus: --capture is not wired yet")
		return 1
	}
	build, ok := builtScenes[o.Scene]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "vicus: scene %q is not built yet\n", o.Scene)
		return 1
	}
	if err := show(o, build(), stderr); err != nil {
		_, _ = fmt.Fprintln(stderr, "vicus:", err)
		return 1
	}
	return 0
}

// show runs the scene in the terminal and gives the terminal back on any
// exit, a panic included.
func show(o Options, s scene.Scene, stderr io.Writer) (err error) {
	cfg := run.Config{
		Scene: s,
		Seed:  seedOf(o.Seed),
		FPS:   o.FPS,
		Mono:  o.Mono,
		Dev:   o.Dev,
		Clock: sceneClock(o.Clock, o.DayMinutes, time.Now()),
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
