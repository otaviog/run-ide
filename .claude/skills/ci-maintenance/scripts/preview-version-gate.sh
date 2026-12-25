#!/usr/bin/env bash
# Preview what the CI version gates would decide, without pushing.
#
#   scripts/preview-version-gate.sh [base-ref]
#
#   base-ref  the ref whose declared version is compared against the working
#             tree (the "base" side of the PR gate). Defaults to origin/main
#             when that ref exists, else main.
#
# Mirrors the two gates:
#   ci.yml      base-ref version  vs  working-tree version   (the PR bump gate)
#   release.yml latest v* tag     vs  working-tree version    (the release gate)
#
# Prints each side and a PASS/FAIL line per gate, exactly as the workflows
# would decide, so a workflow change can be tested before pushing.
set -euo pipefail

version_file="internal/version/version.go"

# Pull the Version constant out of a version.go blob on stdin, using the same
# pattern as scripts/version.sh so the two cannot drift.
parse_version() {
  sed -n 's/.*[^A-Za-z]Version[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' | head -1
}

# Version declared at a git ref, or in the working tree when ref is empty.
version_at() {
  local ref=${1:-}
  if [ -n "$ref" ]; then
    git show "$ref:$version_file" 2>/dev/null | parse_version
  else
    parse_version < "$version_file"
  fi
}

# Default base ref: prefer origin/main, fall back to main.
default_base="origin/main"
git rev-parse --verify --quiet "$default_base" >/dev/null 2>&1 || default_base="main"

base_ref=${1:-$default_base}

head_version=$(version_at "")
base_version=$(version_at "$base_ref")

# Latest published tag, without the leading "v" (release.yml's comparison).
latest_tag=$(git tag --list 'v*' --sort=-v:refname | head -1)
tag_version=${latest_tag#v}

echo "version file: $version_file"
echo "working tree (head): $head_version"
echo "base ($base_ref):        $base_version"
echo "latest tag:          ${tag_version:-<none>}"
echo ""

fail=0

if [ "$base_version" = "$head_version" ]; then
  echo "FAIL: version was not updated in this PR (base == head: $head_version)"
  fail=1
else
  echo "PASS: version changed relative to $base_ref ($base_version -> $head_version)"
fi

if [ -n "$tag_version" ] && [ "$head_version" = "$tag_version" ]; then
  echo "FAIL: version ($head_version) is already published as $latest_tag"
  fail=1
else
  echo "PASS: version ($head_version) is not yet published as a tag"
fi

exit "$fail"