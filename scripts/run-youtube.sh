#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
if [ "$#" -eq 0 ]; then
  printf 'Usage: %s YOUTUBE_URL [sliders options]\n' "$0" >&2
  exit 2
fi
"$root/scripts/build.sh"
if [ -x "$root/.tools/bin/whisper-cli" ]; then
  export SLIDERS_WHISPER="${SLIDERS_WHISPER:-$root/.tools/bin/whisper-cli}"
fi
if [ -f "$root/.tools/model-path" ] && [ -z "${SLIDERS_MODEL:-}" ]; then
  SLIDERS_MODEL=$(cat "$root/.tools/model-path")
  export SLIDERS_MODEL
fi
exec "$root/bin/sliders" run "$@"
