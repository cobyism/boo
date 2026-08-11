#!/usr/bin/env bash
# Captures a point-in-time snapshot of the installed ghostty binary's config
# reference and theme list under docs/upstream/<version>/, so upstream doc
# and default-value changes across ghostty releases can be diffed later.
#
# This is analysis tooling only — boo itself always reads live from the
# installed binary (see README) and never consumes these snapshots at
# runtime.
set -euo pipefail

if ! command -v ghostty >/dev/null 2>&1; then
  echo "error: ghostty binary not found on PATH" >&2
  exit 1
fi

version=$(ghostty --version | head -1 | awk '{print $2}')
if [ -z "$version" ]; then
  echo "error: could not determine ghostty version" >&2
  exit 1
fi

dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/docs/upstream/$version"
mkdir -p "$dir"

ghostty --version > "$dir/version.txt"
ghostty +show-config --default --docs > "$dir/show-config-docs.txt"
ghostty +list-themes > "$dir/list-themes.txt" 2>/dev/null || true

echo "snapshot written to docs/upstream/$version/"
