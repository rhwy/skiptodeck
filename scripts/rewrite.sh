#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
if [ "$#" -eq 0 ]; then
  printf 'Usage: %s BUNDLE --input ASSISTANT_JSON\n       %s BUNDLE --endpoint URL --model MODEL [--with-images=false]\n' "$0" "$0" >&2
  exit 2
fi
"$root/scripts/build.sh"
exec "$root/bin/sliders" rewrite "$@"
