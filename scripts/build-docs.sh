#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
CGO_ENABLED=0 go run ./cmd/docgen "$@"
