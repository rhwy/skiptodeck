#!/bin/sh
# Install from published downloads or an existing local distribution directory.
set -eu
base=${SKIPTODECK_DOWNLOAD_BASE:-https://github.com/rhwy/skiptodeck/releases/latest/download}
source_dir= kind=cli bin_dir= dest= no_path=0
while [ "$#" -gt 0 ]; do
 case "$1" in
  --skill) kind=skill; shift ;;
  --source) source_dir=$2; shift 2 ;;
  --base-url) base=$2; shift 2 ;;
  --bin-dir) bin_dir=$2; shift 2 ;;
  --dest) dest=$2; shift 2 ;;
  --no-path) no_path=1; shift ;;
  --help) printf '%s\n' 'install.sh [--skill] [--source DIR | --base-url URL] [--bin-dir DIR] [--dest SKILL_DIR] [--no-path]'; exit 0 ;;
  *) printf 'Unknown option: %s\n' "$1" >&2; exit 2 ;;
 esac
done
case $(uname -s) in Darwin) target_os=darwin ;; Linux) target_os=linux ;; *) printf 'Use install.ps1 on Windows.\n' >&2; exit 1 ;; esac
case $(uname -m) in arm64|aarch64) target_arch=arm64 ;; x86_64|amd64) target_arch=amd64 ;; *) printf 'Unsupported CPU\n' >&2; exit 1 ;; esac
if [ "$kind" = skill ]; then archive="video-to-slides_${target_os}_${target_arch}.zip"; else archive="skiptodeck_${target_os}_${target_arch}.tar.gz"; fi
tmp=$(mktemp -d "${TMPDIR:-/tmp}/skiptodeck-install.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
fetch() {
 if [ -n "$source_dir" ]; then cp "$source_dir/$1" "$tmp/$1"
 elif command -v curl >/dev/null 2>&1; then curl -fLsS "$base/$1" -o "$tmp/$1"
 else wget -q "$base/$1" -O "$tmp/$1"; fi
}
fetch "$archive"
fetch SHA256SUMS
expected=$(awk -v name="$archive" '$2==name {print $1}' "$tmp/SHA256SUMS")
[ "${#expected}" -eq 64 ] || { printf 'Missing or invalid checksum\n' >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then actual=$(sha256sum "$tmp/$archive" | awk '{print $1}'); else actual=$(shasum -a 256 "$tmp/$archive" | awk '{print $1}'); fi
[ "$actual" = "$expected" ] || { printf 'Checksum mismatch\n' >&2; exit 1; }
if [ "$kind" = skill ]; then
 unzip -q "$tmp/$archive" -d "$tmp/package"
 tool="$tmp/package/video-to-slides/bin/skiptodeck"
 chmod +x "$tool"
 if [ -n "$dest" ]; then "$tool" install-skill --dest "$dest"; else "$tool" install-skill; fi
else
 mkdir "$tmp/package"
 tar -xzf "$tmp/$archive" -C "$tmp/package"
 tool="$tmp/package/skiptodeck"
 bin_dir=${bin_dir:-$HOME/.local/bin}
 # Canonicalize before putting it into a shell startup file.
 mkdir -p "$bin_dir"
 bin_dir=$(CDPATH= cd -- "$bin_dir" && pwd)
 "$tool" install --bin-dir "$bin_dir"
 if [ "$no_path" -eq 0 ]; then
  case ${SHELL:-} in */zsh) profile="$HOME/.zshrc" ;; */bash) profile="$HOME/.bashrc" ;; */fish) profile= ;; *) profile="$HOME/.profile" ;; esac
  if [ -n "$profile" ]; then
   # Quote literal paths, including spaces, quotes, dollar signs and backticks.
   quoted=$(printf '%s' "$bin_dir" | sed "s/'/'\\\\''/g")
   line="export PATH='$quoted':\$PATH"
   touch "$profile"
   if ! grep -Fqx "$line" "$profile"; then printf '\n# SkipToDeck user binary directory\n%s\n' "$line" >> "$profile"; fi
   printf 'PATH configured in %s. Open a new terminal to use skiptodeck.\n' "$profile"
  else printf 'Add %s to your shell PATH.\n' "$bin_dir"; fi
 fi
fi
