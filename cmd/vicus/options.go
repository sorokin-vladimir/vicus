package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/sorokin-vladimir/vicus/internal/clock"
	"github.com/sorokin-vladimir/vicus/internal/weather"
)

// Options is what vicus runs with. Each source overrides the one before it:
// defaults, the config file, NO_COLOR, then the flags given on the command line.
type Options struct {
	Scene      string  `toml:"scene"`
	Time       string  `toml:"time"`
	DayMinutes float64 `toml:"day-minutes"`
	FPS        int     `toml:"fps"`
	Seed       uint64  `toml:"seed"` // 0 derives the seed from the host name
	Mono       bool    `toml:"mono"`
	Weather    string  `toml:"weather"` // "generated" or a preset name

	// Flag only: they make no sense as a lasting setting.
	Capture string `toml:"-"`
	Dev     bool   `toml:"-"`
	Version bool   `toml:"-"`
	Config  string `toml:"-"` // the config file that was looked for, read or not

	Clock clock.Spec `toml:"-"` // Time, parsed
}

// sceneIDs lists the scenes a user can ask for.
var sceneIDs = []string{"city"}

const maxFPS = 60

func defaults() Options {
	return Options{Scene: "city", Time: "real", DayMinutes: 24, FPS: 15, Weather: "generated"}
}

// usageError is a bad command line; the flag package has already printed it
// together with the usage.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func loadOptions(args []string, getenv func(string) string, stderr io.Writer) (Options, error) {
	d := defaults()
	var f Options
	flags := flag.NewFlagSet("vicus", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&f.Scene, "scene", d.Scene, "scene to show: "+strings.Join(sceneIDs, ", "))
	flags.StringVar(&f.Time, "time", d.Time, "scene clock: real, fast, or a fixed hour HH[:MM]")
	flags.Float64Var(&f.DayMinutes, "day-minutes", d.DayMinutes, "length of a day in minutes with --time fast")
	flags.IntVar(&f.FPS, "fps", d.FPS, "frames per second while something moves")
	flags.Uint64Var(&f.Seed, "seed", d.Seed, "seed of the scene's layout; 0 derives it from the host name")
	flags.BoolVar(&f.Mono, "mono", d.Mono, "terminal colours only; also on with NO_COLOR")
	flags.StringVar(&f.Weather, "weather", d.Weather, "generated, or a fixed weather: "+strings.Join(weather.PresetNames, ", "))
	flags.StringVar(&f.Capture, "capture", "", "write still frames at noon, dusk and night into `dir`, then quit")
	flags.BoolVar(&f.Dev, "dev", false, "status line, debug keys and a log file")
	flags.BoolVar(&f.Version, "version", false, "print the version and quit")
	flags.StringVar(&f.Config, "config", "", "config `file` (default ~/.config/vicus/vicus.toml)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Options{}, err
		}
		return Options{}, usageError{err}
	}
	if flags.NArg() > 0 {
		return Options{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	o := d
	o.Config = f.Config
	explicit := o.Config != ""
	if !explicit {
		o.Config = defaultConfigPath(runtime.GOOS, getenv)
	}
	if o.Config != "" {
		err := readConfig(o.Config, &o)
		if err != nil && (explicit || !errors.Is(err, fs.ErrNotExist)) {
			return Options{}, err
		}
	}
	if getenv("NO_COLOR") != "" {
		o.Mono = true
	}

	var err error
	flags.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "scene":
			o.Scene = f.Scene
		case "time":
			o.Time = f.Time
		case "day-minutes":
			o.DayMinutes = f.DayMinutes
		case "fps":
			o.FPS = f.FPS
		case "seed":
			o.Seed = f.Seed
		case "mono":
			o.Mono = f.Mono
		case "weather":
			o.Weather = f.Weather
		}
	})
	o.Capture, o.Dev, o.Version = f.Capture, f.Dev, f.Version

	if o.Clock, err = parseTime(o.Time); err != nil {
		return Options{}, err
	}
	return o, o.validate()
}

func (o Options) validate() error {
	switch {
	case !slices.Contains(sceneIDs, o.Scene):
		return fmt.Errorf("unknown scene %q; known: %s", o.Scene, strings.Join(sceneIDs, ", "))
	case o.Weather != "generated" && !slices.Contains(weather.PresetNames, o.Weather):
		return fmt.Errorf("unknown weather %q; use generated or one of: %s", o.Weather, strings.Join(weather.PresetNames, ", "))
	case o.DayMinutes <= 0:
		return fmt.Errorf("day-minutes must be above 0, got %g", o.DayMinutes)
	case o.FPS < 1 || o.FPS > maxFPS:
		return fmt.Errorf("fps must be 1 to %d, got %d", maxFPS, o.FPS)
	}
	return nil
}

// readConfig decodes a TOML file over o; a key that is not an option is an
// error, so a typo does not pass silently.
func readConfig(path string, o *Options) error {
	md, err := toml.DecodeFile(path, o)
	if err != nil {
		return fmt.Errorf("config %s: %w", path, err)
	}
	if keys := md.Undecoded(); len(keys) > 0 {
		return fmt.Errorf("config %s: unknown key %q", path, keys[0].String())
	}
	return nil
}

// defaultConfigPath is %APPDATA%\vicus\vicus.toml on Windows and the XDG
// location elsewhere, macOS included: a terminal app's config lives with the
// other dotfiles, not in Application Support.
func defaultConfigPath(goos string, getenv func(string) string) string {
	if goos == "windows" {
		if d := getenv("APPDATA"); d != "" {
			return filepath.Join(d, "vicus", "vicus.toml")
		}
		return ""
	}
	if d := getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "vicus", "vicus.toml")
	}
	if h := getenv("HOME"); h != "" {
		return filepath.Join(h, ".config", "vicus", "vicus.toml")
	}
	return ""
}

func parseTime(s string) (clock.Spec, error) {
	switch s {
	case "real":
		return clock.Spec{Mode: clock.Real}, nil
	case "fast":
		return clock.Spec{Mode: clock.Fast}, nil
	}
	bad := fmt.Errorf("time must be real, fast or an hour HH[:MM], got %q", s)
	hh, mm, hasMinutes := strings.Cut(s, ":")
	h, err := strconv.Atoi(hh)
	if err != nil || h < 0 || h > 23 {
		return clock.Spec{}, bad
	}
	m := 0
	if hasMinutes {
		if m, err = strconv.Atoi(mm); err != nil || m < 0 || m > 59 {
			return clock.Spec{}, bad
		}
	}
	return clock.Spec{Mode: clock.Fixed, Hour: float64(h) + float64(m)/60}, nil
}
