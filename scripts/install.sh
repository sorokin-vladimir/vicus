#!/bin/sh
#
# Install vicus on macOS or Linux: detect OS and architecture, download the
# matching binary from GitHub Releases, check it against the release's
# checksums.txt, and put it on the PATH. Adapted from tele. Usage:
#   curl -fsSL https://raw.githubusercontent.com/sorokin-vladimir/vicus/main/scripts/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --version v0.1.0
# Env:
#   VICUS_VERSION  tag to install (same as --version)
#   PREFIX         install dir (default: /usr/local/bin, else ~/.local/bin)
# POSIX sh: runs under dash, busybox ash and bash alike.
set -eu

REPO="sorokin-vladimir/vicus"
version="${VICUS_VERSION:-}"

while [ $# -gt 0 ]; do
  case "$1" in
    --version) shift; version="${1:-}" ;;
    --version=*) version="${1#*=}" ;;
    *) echo "unknown option: $1" >&2; exit 1 ;;
  esac
  shift
done

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) echo "unsupported OS: $(uname -s); on Windows download vicus.exe from the releases page" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

# Resolve "latest" to its tag first, so the binary and checksums.txt come from
# one release even if a new one is published in between.
if [ -n "$version" ]; then
  tag="$version"
else
  target="$(curl -fsSIL -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")" || {
    echo "cannot reach GitHub to find the latest release" >&2
    exit 1
  }
  case "$target" in
    */releases/tag/?*) tag="${target##*/releases/tag/}" ;;
    *) echo "no release found at github.com/${REPO}" >&2; exit 1 ;;
  esac
fi

asset="vicus-${os}-${arch}"
url="https://github.com/${REPO}/releases/download/${tag}"

dest="${PREFIX:-/usr/local/bin}"
if [ ! -d "$dest" ] || [ ! -w "$dest" ]; then
  dest="${HOME}/.local/bin"
  mkdir -p "$dest"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "Downloading vicus ($os/$arch, $tag)..." >&2
curl -fsSL "$url/$asset" -o "$tmp/$asset" || { echo "cannot download $asset of $tag" >&2; exit 1; }
curl -fsSL "$url/checksums.txt" -o "$tmp/checksums.txt" || {
  echo "the release has no checksums.txt; refusing to install" >&2
  exit 1
}

want="$(awk -v name="$asset" '$2 == name { print $1; exit }' "$tmp/checksums.txt")"
[ -n "$want" ] || { echo "checksums.txt does not list $asset" >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then
  got="$(sha256sum "$tmp/$asset" | awk '{ print $1 }')"
elif command -v shasum >/dev/null 2>&1; then
  got="$(shasum -a 256 "$tmp/$asset" | awk '{ print $1 }')"
else
  echo "no SHA-256 tool found (sha256sum or shasum)" >&2
  exit 1
fi
[ "$got" = "$want" ] || { echo "SHA-256 mismatch for $asset: expected $want, got $got; not installed" >&2; exit 1; }

chmod +x "$tmp/$asset"
mv "$tmp/$asset" "$dest/vicus"
echo "Installed vicus to $dest/vicus" >&2
case ":$PATH:" in
  *":$dest:"*) ;;
  *) echo "Note: $dest is not on your PATH; add it to run 'vicus' directly." >&2 ;;
esac
