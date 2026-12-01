#!/bin/sh
# Uses only temporary destinations; never modifies the caller's actual PATH or skills.
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
source_dir=${1:-$root/dist/releases}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/skiptodeck-test.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
mkdir -p "$tmp/home"
HOME="$tmp/home" SHELL=/bin/zsh "$root/scripts/install.sh" --source "$source_dir" --bin-dir "$tmp/user's bin"
HOME="$tmp/home" SHELL=/bin/zsh "$root/scripts/install.sh" --source "$source_dir" --bin-dir "$tmp/user's bin"
[ "$(grep -c '^export PATH=' "$tmp/home/.zshrc")" -eq 1 ]
HOME="$tmp/home" sh -c '. "$HOME/.zshrc"; command -v skiptodeck; skiptodeck --version'
"$root/scripts/install-skill.sh" --source "$source_dir" --dest "$tmp/skills/skiptodeck"
"$tmp/skills/skiptodeck/bin/skiptodeck" --version
# A managed legacy name is retired during the next installation.
cp -R "$tmp/skills/skiptodeck" "$tmp/skills/video-to-slides"
"$root/scripts/install-skill.sh" --source "$source_dir" --dest "$tmp/skills/skiptodeck"
[ -f "$tmp/skills/skiptodeck/SKILL.md" ]
[ ! -d "$tmp/skills/video-to-slides" ]
[ -f "$tmp/skills/skiptodeck/assets/icon.svg" ]
[ -f "$tmp/skills/skiptodeck/assets/templates/reader.html" ]
mkdir "$tmp/unmanaged"
if "$tmp/user's bin/skiptodeck" install-skill --dest "$tmp/unmanaged"; then printf 'Overwrote an unmanaged directory\n' >&2; exit 1; fi
mkdir "$tmp/corrupt"
cp "$source_dir"/* "$tmp/corrupt/"
# Damage only the checksum list to exercise refusal before execution.
sed 's/^[0-9a-f]/z/' "$tmp/corrupt/SHA256SUMS" > "$tmp/corrupt/changed"
mv "$tmp/corrupt/changed" "$tmp/corrupt/SHA256SUMS"
if "$root/scripts/install.sh" --source "$tmp/corrupt" --bin-dir "$tmp/rejected" --no-path; then printf 'Accepted bad checksum\n' >&2; exit 1; fi
printf 'Isolated CLI/skill install, upgrade, PATH and checksum checks passed.\n'
