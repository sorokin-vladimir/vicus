#!/usr/bin/env bash
# Render the city's night capture into docs/city-night.svg for the README.
#
# freeze's own PNG renderer has no Braille glyphs, so the picture is an SVG
# with DejaVu Sans Mono embedded (it covers Braille and block elements); a
# browser draws it with that font. The font is downloaded once into
# ~/.cache/vicus/fonts. A screenshot from a real terminal is still better:
# freeze lays text out in runs and the font's advance drifts slightly from
# the cell grid.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
fonts="${XDG_CACHE_HOME:-$HOME/.cache}/vicus/fonts"
font="$fonts/DejaVuSansMono.ttf"

if [ ! -f "$font" ]; then
  mkdir -p "$fonts"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL -o "$tmp/dejavu.tar.bz2" \
    https://github.com/dejavu-fonts/dejavu-fonts/releases/download/version_2_37/dejavu-fonts-ttf-2.37.tar.bz2
  tar -xjf "$tmp/dejavu.tar.bz2" -C "$tmp" dejavu-fonts-ttf-2.37/ttf/DejaVuSansMono.ttf
  mv "$tmp/dejavu-fonts-ttf-2.37/ttf/DejaVuSansMono.ttf" "$font"
fi

go run ./cmd/vicus --capture captures >/dev/null
freeze captures/city-night.ans --language ansi --window=false --padding 0 --margin 0 \
  --line-height 1 --font.family "DejaVu Sans Mono" --font.file "$font" \
  --output docs/city-night.svg
