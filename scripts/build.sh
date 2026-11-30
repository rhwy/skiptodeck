#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -o bin/sliders ./cmd/sliders
printf 'Built %s/bin/sliders\n' "$root" >&2
