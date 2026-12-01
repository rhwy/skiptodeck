#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go run ./cmd/docgen --check
for script in scripts/*.sh; do sh -n "$script"; done
"$root/scripts/build.sh"
