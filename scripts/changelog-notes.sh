#!/usr/bin/env bash
# Hand the release's CHANGELOG.md section to GoReleaser as its name and notes.
# Appends RELEASE_NAME / RELEASE_HEADER to $GITHUB_ENV, which GoReleaser reads
# via .Env in .goreleaser.yaml. Usage: scripts/changelog-notes.sh <tag>
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
# shellcheck source=scripts/changelog-lib.sh
source scripts/changelog-lib.sh
# shellcheck source=scripts/release-lib.sh
source scripts/release-lib.sh

tag=${1:?usage: scripts/changelog-notes.sh <tag>}
version=${tag#v}

# The earliest guard in the Release workflow: only vX.Y.Z goes out.
is_release_tag "$tag" || { echo "error: unexpected release tag $tag (want vX.Y.Z)" >&2; exit 1; }

body=$(changelog_extract_body "CHANGELOG.md" "$version")
[ -n "$body" ] || { echo "error: CHANGELOG.md has no section for $version" >&2; exit 1; }
title=$(changelog_extract_title "CHANGELOG.md" "$version")

name="$tag"
[ -n "$title" ] && name="[$version] $title"

{
  echo "RELEASE_NAME=$name"
  echo "RELEASE_HEADER<<__CHANGELOG_EOF__"
  printf '%s\n' "$body"
  echo "__CHANGELOG_EOF__"
} >> "${GITHUB_ENV:?GITHUB_ENV is not set}"
