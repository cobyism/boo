#!/usr/bin/env bash
# Build and run boo, with a gum spinner while it compiles.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

bin="./boo"

if command -v gum >/dev/null 2>&1; then
	gum spin --spinner dot --title "Building boo…" --show-error -- go build -o "$bin" .
else
	echo "Building boo…"
	go build -o "$bin" .
fi

exec "$bin"
