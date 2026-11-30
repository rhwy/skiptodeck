#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
model=${1:-base.en}
case "$model" in
  tiny.en) size='75 MiB' ;;
  base.en) size='142 MiB' ;;
  small.en) size='466 MiB' ;;
  *) printf 'Choose tiny.en, base.en or small.en\n' >&2; exit 2 ;;
esac
for tool in ffmpeg ffprobe git cmake curl; do
  command -v "$tool" >/dev/null 2>&1 || { printf 'Missing native development dependency: %s\n' "$tool" >&2; exit 3; }
done
mkdir -p "$root/.tools/bin" "$root/.tools/models"
if [ ! -x "$root/.tools/bin/whisper-cli" ]; then
  source_dir="$root/.tools/whisper.cpp"
  if [ ! -d "$source_dir/.git" ]; then
    git init "$source_dir"
    git -C "$source_dir" remote add origin https://github.com/ggml-org/whisper.cpp.git
    git -C "$source_dir" fetch --depth 1 origin b028db2ee0a4cba654c1699b0f5400d515227365
  fi
  git -C "$source_dir" checkout --detach b028db2ee0a4cba654c1699b0f5400d515227365
  cmake -S "$source_dir" -B "$root/.tools/whisper-build" -DCMAKE_BUILD_TYPE=Release \
    -DBUILD_SHARED_LIBS=OFF -DGGML_METAL=OFF -DGGML_BLAS=OFF -DWHISPER_BUILD_TESTS=OFF
  cmake --build "$root/.tools/whisper-build" --target whisper-cli -j 4
  cp "$root/.tools/whisper-build/bin/whisper-cli" "$root/.tools/bin/whisper-cli"
fi
model_path="$root/.tools/models/ggml-$model.bin"
printf 'Explicit ASR setup: model %s, approximately %s, destination %s\n' "$model" "$size" "$model_path" >&2
pointer=$(curl -fLsS --connect-timeout 15 --max-time 60 "https://huggingface.co/ggerganov/whisper.cpp/raw/main/ggml-$model.bin")
expected=$(printf '%s\n' "$pointer" | sed -n 's/^oid sha256://p')
[ "${#expected}" -eq 64 ] || { printf 'Could not obtain model SHA-256 manifest\n' >&2; exit 4; }
if [ ! -f "$model_path" ]; then
  curl -fL --connect-timeout 15 --max-time 600 --retry 2 -o "$model_path.part" \
    "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-$model.bin"
  printf '%s  %s\n' "$expected" "$model_path.part" | shasum -a 256 -c -
  mv "$model_path.part" "$model_path"
else
  printf '%s  %s\n' "$expected" "$model_path" | shasum -a 256 -c -
fi
printf '%s  %s\n' "$expected" "$model_path" | shasum -a 256 -c -
printf '%s\n' "$model_path" > "$root/.tools/model-path"
printf 'Native ASR ready. run-youtube.sh will discover this model automatically.\n' >&2
