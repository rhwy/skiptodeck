#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w' -o bin/skiptodeck ./cmd/sliders
cp bin/skiptodeck bin/sliders
printf 'Built %s/bin/skiptodeck (and compatibility copy bin/sliders)\n' "$root" >&2
