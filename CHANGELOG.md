# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

A human title for a release is written as an em-dash suffix on its heading,
e.g. `## [0.2.0] - 2026-12-20 — The train window`.

## [Unreleased]

## [0.1.5] - 2026-12-09

### Changed

- `--time fast` no longer rushes the weather: it changes a few times a fast
  day instead of every minute, and evening events such as fireworks and a
  murmuration come about as often per evening as on the real clock.

## [0.1.4] - 2026-12-09

### Fixed

- In rain and snow, grey blocks no longer flicker on the roofline of the
  near buildings.

### Changed

- Rain and snow cost less power: a frame takes about a third of the time it
  did, and fewer bytes go to the terminal.

## [0.1.3] - 2026-12-08

### Fixed

- `brew install sorokin-vladimir/tap/vicus` works: the Homebrew formula was
  not published for the earlier releases.

## [0.1.2] - 2026-12-08

### Added

- Flocks of birds cross the day sky, flying in a V during the spring and
  autumn migrations; from October to February a murmuration may gather at
  dusk, a cloud of starlings that stretches, turns and ripples over the
  city.

## [0.1.1] - 2026-12-08

### Added

- By day the plane is a small silhouette instead of a dot, and in a clear
  or cloudy sky it leaves a contrail that stays after it and fades over a
  few minutes.

### Fixed

- `--dev`: `e` starts an event again outside a storm; it had kept picking
  lightning, which only plays in one.

## [0.1.0] - 2026-12-07 — The night city

### Added

- The night city: three rows of buildings grown from a seed, windows that
  light up on their own evening schedules, a viaduct with a lit rail and
  lamps, a train, a plane and, on some nights, fireworks.
- Day and night follow the real clock; `--time fast` runs a whole day in
  `--day-minutes`, `--time HH:MM` holds one hour, and `Space` pauses.
- The moon keeps the real sky: its phase comes from the date, it rises from
  behind the buildings on the left and sets on the right, up for twelve hours
  around its transit, so a full moon stays all night and a new moon not at
  all. With `--time fast` the phases go by with the days.
- Stars come out from the top of the sky down as it darkens and go out from
  the horizon up at dawn; none shine in the moon's glare.
- Weather that changes slowly with the seed and the date, in spells of an
  hour or so, with seasons and morning fog: clouds drifting with the wind,
  an overcast sky that greys the city and lights its windows early, fog that
  swallows the far buildings first, drizzle, rain and storms with lightning,
  wet snow, powdery snow and blizzards. At night clouds let the moon through
  their thin edges and glow with the city's light. `--weather` holds one
  weather instead.
- A monochrome mode, `--mono` or `NO_COLOR`, drawn in the terminal's own
  colours with shades instead of colour.
- `--capture DIR` writes the scene at noon, dusk and night as `.ans` files.
- `--dev`: a status line with redraws per second, and keys to trigger the
  next event (`e`), switch to mono (`m`) and cycle the weathers (`W`).
- A config file, `~/.config/vicus/vicus.toml` (`%APPDATA%\vicus\vicus.toml`
  on Windows), with the same keys as the flags.
- Low power by design: slow changes share a 2 Hz tick, the full frame rate
  runs only while something moves, and an unchanged frame writes nothing.
