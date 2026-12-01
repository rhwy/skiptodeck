#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
if [ ! -f dist/releases/manifest.json ]; then ./scripts/build-release.sh; fi
exec go run ./cmd/site --serve 127.0.0.1:8765 "$@"
