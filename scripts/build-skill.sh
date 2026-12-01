#!/bin/sh
# Both distribution families share the same verified executable build.
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
exec "$root/scripts/build-release.sh" "$@"
