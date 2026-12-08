package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sorokin-vladimir/vicus/internal/clock"
)

// env builds a getenv over a map, with XDG_CONFIG_HOME and APPDATA pointing
// at dir so the default config path is <dir>/vicus/vicus.toml on every OS.
func env(dir string, vars ...string) func(string) string {
	m := map[string]string{"XDG_CONFIG_HOME": dir, "APPDATA": dir}
	for i := 0; i+1 < len(vars); i += 2 {
		m[vars[i]] = vars[i+1]
	}
	return func(k string) string { return m[k] }
}

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "vicus", "vicus.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, getenv func(string) string, args ...string) (Options, error) {
	t.Helper()
	return loadOptions(args, getenv, io.Discard)
}

func mustLoad(t *testing.T, getenv func(string) string, args ...string) Options {
	t.Helper()
	o, err := load(t, getenv, args...)
	if err != nil {
		t.Fatalf("loadOptions(%q): %v", args, err)
	}
	return o
}

func TestDefaultsWithoutConfigFile(t *testing.T) {
	o := mustLoad(t, env(t.TempDir()))
	if o.Scene != "city" || o.Time != "real" || o.DayMinutes != 24 || o.FPS != 15 || o.Seed != 0 || o.Mono {
		t.Errorf("defaults = %+v", o)
	}
	if o.Clock != (clock.Spec{Mode: clock.Real}) {
		t.Errorf("clock = %+v, want real", o.Clock)
	}
}

func TestConfigOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "fps = 10\nmono = true\nseed = 42\nday-minutes = 60\n")
	o := mustLoad(t, env(dir))
	if o.FPS != 10 || !o.Mono || o.Seed != 42 || o.DayMinutes != 60 {
		t.Errorf("got %+v", o)
	}
}

func TestFlagOverridesConfig(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "fps = 10\nmono = true\n")
	o := mustLoad(t, env(dir), "--fps", "20", "--mono=0")
	if o.FPS != 20 {
		t.Errorf("fps = %d, want 20", o.FPS)
	}
	if o.Mono {
		t.Error("--mono=0 should switch off mono from the config")
	}
}

func TestUnsetFlagKeepsConfigValue(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "time = \"fast\"\n")
	o := mustLoad(t, env(dir), "--fps", "20")
	if o.Time != "fast" {
		t.Errorf("time = %q, want the config's fast", o.Time)
	}
}

func TestNoColor(t *testing.T) {
	dir := t.TempDir()
	if o := mustLoad(t, env(dir, "NO_COLOR", "1")); !o.Mono {
		t.Error("NO_COLOR should turn mono on")
	}
	if o := mustLoad(t, env(dir, "NO_COLOR", "1"), "--mono=0"); o.Mono {
		t.Error("an explicit --mono=0 should beat NO_COLOR")
	}
}

func TestConfigErrors(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, dir, "fsp = 10\n")
	if _, err := load(t, env(dir)); err == nil || !strings.Contains(err.Error(), "unknown key") {
		t.Errorf("unknown key: err = %v", err)
	}

	writeConfig(t, dir, "capture = \"x\"\n")
	if _, err := load(t, env(dir)); err == nil {
		t.Error("a flag-only option in the config should be rejected")
	}

	writeConfig(t, dir, "fps = \"ten\"\n")
	if _, err := load(t, env(dir)); err == nil {
		t.Error("a value of the wrong type should be rejected")
	}

	missing := filepath.Join(t.TempDir(), "none.toml")
	if _, err := load(t, env(t.TempDir()), "--config", missing); err == nil {
		t.Error("a missing explicit config should be an error")
	}
}

func TestExplicitConfigPath(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "fps = 5\n")
	o := mustLoad(t, env(t.TempDir()), "--config", path)
	if o.FPS != 5 {
		t.Errorf("fps = %d, want 5 from --config", o.FPS)
	}
	if o.Config != path {
		t.Errorf("Config = %q, want %q", o.Config, path)
	}
}

func TestTimeSpec(t *testing.T) {
	good := map[string]clock.Spec{
		"real":  {Mode: clock.Real},
		"fast":  {Mode: clock.Fast},
		"18:30": {Mode: clock.Fixed, Hour: 18.5},
		"07:00": {Mode: clock.Fixed, Hour: 7},
		"7":     {Mode: clock.Fixed, Hour: 7},
		"0:15":  {Mode: clock.Fixed, Hour: 0.25},
	}
	for in, want := range good {
		o, err := load(t, env(t.TempDir()), "--time", in)
		if err != nil {
			t.Errorf("--time %s: %v", in, err)
			continue
		}
		if o.Clock != want {
			t.Errorf("--time %s = %+v, want %+v", in, o.Clock, want)
		}
	}
	for _, in := range []string{"", "noon", "24:00", "-1", "7:60", "7:", "7:5:0", "12.5"} {
		if _, err := load(t, env(t.TempDir()), "--time", in); err == nil {
			t.Errorf("--time %q should be rejected", in)
		}
	}
}

func TestWeatherOption(t *testing.T) {
	if o := mustLoad(t, env(t.TempDir())); o.Weather != "generated" {
		t.Errorf("default weather %q, want generated", o.Weather)
	}
	for _, name := range []string{"generated", "clear", "rain", "blizzard", "storm"} {
		if o := mustLoad(t, env(t.TempDir()), "--weather", name); o.Weather != name {
			t.Errorf("--weather %s gave %q", name, o.Weather)
		}
	}
	dir := t.TempDir()
	writeConfig(t, dir, "weather = \"fog\"\n")
	if o := mustLoad(t, env(dir)); o.Weather != "fog" {
		t.Errorf("weather from the config: %q, want fog", o.Weather)
	}
	if _, err := load(t, env(t.TempDir()), "--weather", "hail"); err == nil {
		t.Error("--weather hail should be rejected")
	}
}

func TestRangeChecks(t *testing.T) {
	bad := [][]string{
		{"--fps", "0"},
		{"--fps", "61"},
		{"--day-minutes", "0"},
		{"--day-minutes", "-3"},
		{"--scene", "aquarium"},
		{"stray"},
		{"--nope"},
	}
	for _, args := range bad {
		if _, err := load(t, env(t.TempDir()), args...); err == nil {
			t.Errorf("%q should be rejected", args)
		}
	}
}

func TestHelp(t *testing.T) {
	_, err := load(t, env(t.TempDir()), "-h")
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: err = %v, want flag.ErrHelp", err)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	cases := []struct {
		vars []string
		want string
	}{
		{[]string{"XDG_CONFIG_HOME", "/x", "HOME", "/h"}, filepath.Join("/x", "vicus", "vicus.toml")},
		{[]string{"HOME", "/h"}, filepath.Join("/h", ".config", "vicus", "vicus.toml")},
		{nil, ""},
	}
	for _, c := range cases {
		m := map[string]string{}
		for i := 0; i+1 < len(c.vars); i += 2 {
			m[c.vars[i]] = c.vars[i+1]
		}
		if got := defaultConfigPath("darwin", func(k string) string { return m[k] }); got != c.want {
			t.Errorf("unix %v: %q, want %q", c.vars, got, c.want)
		}
	}
	appdata := func(k string) string {
		if k == "APPDATA" {
			return `C:\Users\u\AppData\Roaming`
		}
		return ""
	}
	if got, want := defaultConfigPath("windows", appdata), filepath.Join(`C:\Users\u\AppData\Roaming`, "vicus", "vicus.toml"); got != want {
		t.Errorf("windows: %q, want %q", got, want)
	}
}

func TestCapture(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "captures")
	var out, errOut strings.Builder
	if code := realMain([]string{"--capture", dir, "--seed", "42"}, env(t.TempDir()), &out, &errOut); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
	for _, name := range []string{"city-noon.ans", "city-dusk.ans", "city-night.ans"} {
		path := filepath.Join(dir, name)
		b, err := os.ReadFile(path)
		if err != nil || len(b) == 0 {
			t.Errorf("%s: %v, %d bytes", name, err, len(b))
		}
		if !strings.Contains(out.String(), path) {
			t.Errorf("stdout does not name %s", path)
		}
	}
}

func TestRunExitCodes(t *testing.T) {
	getenv := env(t.TempDir())
	cases := map[string]struct {
		args []string
		code int
	}{
		"help":    {[]string{"-h"}, 0},
		"version": {[]string{"--version"}, 0},
		"bad":     {[]string{"--fps", "0"}, 2},
		"unknown": {[]string{"--nope"}, 2},
	}
	for name, c := range cases {
		var out, errOut strings.Builder
		if got := realMain(c.args, getenv, &out, &errOut); got != c.code {
			t.Errorf("%s: exit %d, want %d (stderr %q)", name, got, c.code, errOut.String())
		}
	}
	var out strings.Builder
	realMain([]string{"--version"}, getenv, &out, io.Discard)
	if !strings.HasPrefix(out.String(), "vicus ") {
		t.Errorf("--version printed %q", out.String())
	}
}
