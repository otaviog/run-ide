#!/usr/bin/env bash
# Prints the run-ide version declared in internal/version/version.go, without
# the leading "v". Used by the CI and release workflows so both read the
# version the same way.
set -euo pipefail

version_file="internal/version/version.go"

if [ ! -f "$version_file" ]; then
  echo "::error::missing version file: $version_file" >&2
  exit 1
fi

version=$(sed -n 's/.*[^A-Za-z]Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' "$version_file" | head -1)

if [ -z "$version" ]; then
  echo "::error::could not read the version from $version_file" >&2
  exit 1
fi

printf '%s' "$version"
