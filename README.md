# vicus

Ambient miniature worlds in the terminal. A night city drawn with half-blocks, Braille dots and plain characters, in truecolor, that you can leave running in a terminal window for hours.

![The night city in Ghostty](docs/city-night.png)

Windows light up on their own evening schedules, a train crosses the viaduct, a plane blinks past, and on some nights there are fireworks. Day and night follow your clock. Small things happen often, large ones rarely, with quiet stretches in between.

It is built to stay cheap: slow changes share one 2 Hz tick, the full frame rate runs only while something moves, and a frame with no change writes nothing to the terminal. The target is at most 300 mW over an idle machine, terminal included.

## Install

Homebrew (macOS, Linux):

```sh
brew install sorokin-vladimir/tap/vicus
```

Script (macOS, Linux). It checks the download against the release's `checksums.txt`:

```sh
curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/vicus/main/scripts/install.sh | sh
```

Windows: download `vicus_windows_amd64.zip` (or `arm64`) from [Releases](https://github.com/sorokin-vladimir/vicus/releases) and run `vicus.exe` in Windows Terminal. The legacy console is not supported.

From source, with Go 1.27:

```sh
go install github.com/sorokin-vladimir/vicus/cmd/vicus@latest
```

vicus needs a terminal with truecolor and a font that has Braille patterns. Ghostty, kitty, WezTerm, iTerm2 and Windows Terminal work.

## Run

```sh
vicus                         # the city on your clock
vicus --time 23:00            # hold one hour
vicus --time fast             # a whole day in 24 minutes
vicus --time fast --day-minutes 3
vicus --weather snow          # hold one weather
vicus --mono                  # the terminal's own colours
```

| Key | |
|---|---|
| `q`, `Ctrl+C` | quit |
| `Space` | pause the clock |

| Flag | | Default |
|---|---|---|
| `--scene` | the scene to show; `city` for now | `city` |
| `--time` | `real`, `fast`, or an hour `HH[:MM]` | `real` |
| `--day-minutes` | length of a day with `--time fast` | `24` |
| `--weather` | `generated`, changing slowly with the seed and the date, or one fixed weather: `clear`, `cloudy`, `overcast`, `fog`, `drizzle`, `rain`, `wet-snow`, `snow`, `blizzard`, `storm` | `generated` |
| `--fps` | frame rate while something moves | `15` |
| `--seed` | the city's layout; `0` derives it from the host name, so your machine always shows the same city | `0` |
| `--mono` | shades instead of colours; also on with `NO_COLOR` | off |
| `--capture DIR` | write the scene at noon, dusk and night as `.ans` files, then quit | |
| `--dev` | a status line with redraws per second, `e` to start the next event, `m` to switch to mono, `W` to cycle the weathers, a log in the temp dir | off |
| `--config FILE` | config file | see below |

## Config

`~/.config/vicus/vicus.toml` (`$XDG_CONFIG_HOME` is honoured; `%APPDATA%\vicus\vicus.toml` on Windows). The keys are the flags' names; flags override the file, and an unknown key is an error.

```toml
time = "real"
weather = "generated"
fps = 15
seed = 42
mono = false
```

## Develop

The tools are pinned in `mise.toml`.

```sh
mise run dev        # the city with the --dev status line
mise run fast       # a day in 24 minutes
mise run check      # vet, lint on every OS, tests, vulnerabilities, spelling, secrets
mise run capture    # captures/ with noon, dusk and night
mise run power      # power over idle on macOS: mise run power -- --minutes 3 -- --weather rain
mise run snapshot   # every release target into dist/, nothing published
mise run release patch   # promote CHANGELOG.md, commit and tag; pushing the tag releases
```

Scenes live in `scenes/<id>/`. A scene lays itself out for any window size from a seed, draws back to front on typed layers (fields of half-blocks, Braille dots, single glyphs) and declares its ambient events; the core schedules the events, keeps the clock and decides when to draw. Golden captures in each scene's `testdata/` are refreshed with `go test ./... -update`.

## License

[MIT](LICENSE)
