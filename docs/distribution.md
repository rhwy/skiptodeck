# Build, install, render and distribute SkipToDeck

The product is SkipToDeck; `skiptodeck` is its installed command. The source entry point remains `cmd/sliders` and local builds also produce `bin/sliders` for existing scripts. No delivered command, installer, skill, build or site generator depends on Python. Building needs Go 1.26; users of binaries do not need Go.

## Try the complete local build

From the repository root:

```sh
./scripts/test.sh
./scripts/build.sh
./scripts/run-youtube.sh 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' --focus top-left --skip 20 --pdf
```

Open the reported final HTML or PDF in the current directory. Markdown, a source `.transcript.md` and the sibling `.images/` directory are always exported there. Acquisition runs in an owned system-temp workspace, removed by default even on failure. `--out DIR` changes the final destination; `--keep-output` retains the full managed bundle at `DIR/output/VIDEO_ID` for cache reuse/agent review. After review, `clean-output BUNDLE` removes those intermediates while preserving exported documents/images. A cross-boundary cue has one primary owner and is not duplicated. Source recognition mistakes remain visible until a separately labeled edit/summary is authored.

`run`, `render` and `rewrite` produce HTML by default; pass `--html=false` for Markdown only. `--theme NAME` (`--template` is an alias) selects a built-in palette or custom file. `--layout slides-left|slides-right` selects column/reading order independently. `extract` and partial `--only` modes require `--keep-output`. `--pdf` adds native paginated PDF without a browser. `batch FOLDER_OR_PLAYLIST --pdf` also creates a reading index.

## Markdown to HTML

```sh
skiptodeck html notes.md --template reader
skiptodeck html summary.md --template studio --output exports/summary.html
skiptodeck html summary.md --template paper --output exports/print.html
skiptodeck templates --export templates
skiptodeck html summary.md --template templates/reader.html
```

For the full illustrated documentation, start at [the user guide](guide/index.md), including [theme creation](guide/themes.md).

Use a title, optional introduction and H2 sections containing a slide image, timestamp and corresponding prose. The converter also supports image-led documents, and timestamped headings at other levels. H3 subsections stay in their parent row unless the heading contains a timestamp. Preserve images, timestamp links and chronological occurrence order when an assistant summarizes. See [the skill's format contract](../skills/skiptodeck/references/workflow.md).

Local raster images embed by default (up to 32 MiB each). Remote HTTP(S) images remain remote; the converter never downloads them. Use `--embed-images=false` to rebase local image links to the output directory. With that option, share the image files too. Raw Markdown HTML is disabled. Templates are trusted Go `html/template` files and receive `.Title`, `.Intro`, `.Layout`, `.Sections`, and section `.ID`, `.Title`, `.Time`, `.TimeURL`, `.Images` (`.URL`, `.Alt`), `.HTML`. Start with an exported template. CSS and images are offline in the embedded layouts; print and mobile layouts are included.

## Build the two distributions

```sh
./scripts/build-release.sh
# Quicker host-only example on Apple Silicon:
./scripts/build-release.sh --targets darwin/arm64 --out dist/host
# The skill build entry point uses the same binary/packaging pipeline:
./scripts/build-skill.sh --targets darwin/arm64 --out dist/host
```

Default targets: `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`. `CGO_ENABLED=0`, stripped symbols, trimmed source paths and deterministic archive metadata keep the application self-contained and packaging reproducible with the same Go compiler/source/target/version. Packages contain third-party dependency notices. Cross-compilation does not demonstrate execution on the other operating systems.

`dist/releases/` contains:

- `skiptodeck_OS_ARCH.tar.gz` (Windows uses `.zip`): one application binary plus installation information and dependency notices.
- `skiptodeck-skill_OS_ARCH.zip`: a `skiptodeck/` skill directory with the matching binary, workflow, references, agent metadata and editable templates.
- `SHA256SUMS` and `manifest.json`: checksums, platform, size and version metadata.

Do not ship FFmpeg, speech engines or model weights as if they were inside this binary. The converter and skill installation work without those programs. macOS binaries are currently unsigned/not notarized; use your platform's normal approval procedure for a locally built or downloaded executable.

## Install in the user's account

Use local artifacts immediately:

```sh
./scripts/install.sh --source dist/releases
./scripts/install-skill.sh --source dist/releases
# Explicit destinations, useful for trials:
./scripts/install.sh --source dist/releases --bin-dir "$HOME/.local/bin" --no-path
./scripts/install-skill.sh --source dist/releases --dest "$HOME/.codex/skills/skiptodeck"
./scripts/test-install.sh dist/releases
```

The POSIX installer verifies SHA-256, extracts the matching native archive and calls the binary's installer. Default CLI location is `~/.local/bin`; it adds an idempotent PATH line to `.zshrc`, `.bashrc` or `.profile` according to `$SHELL`. For fish, configure PATH using `fish_add_path ~/.local/bin`. Open a new terminal after installation. `--no-path` avoids startup-file edits. Basic installer tools are `curl` or `wget`, `tar`/`unzip` and `sha256sum` or `shasum`.

Windows (PowerShell):

```powershell
./scripts/install.ps1 -Source dist/releases
./scripts/install.ps1 -Skill -Source dist/releases
./scripts/install.ps1 -Source dist/releases -BinDir "$env:LOCALAPPDATA/SkipToDeck/bin" -NoPath
```

The Windows installer uses native PowerShell downloads/checksums/archive extraction, installs to `%LOCALAPPDATA%/SkipToDeck/bin`, and adds it to the user's PATH unless `-NoPath` is set. Skill installs do not need PATH changes. By default the skill goes to `${CODEX_HOME:-~/.codex}/skills/skiptodeck` on either platform; use `--dest`/`-Dest` for another assistant. Restart the assistant to discover it.

Alternatively unpack a CLI archive and run `skiptodeck install --bin-dir DIR`, or `skiptodeck install-skill --dest DIR`. These offline binary commands report destinations; only the shell/PowerShell installer configures PATH. Unpack a skill ZIP directly under your assistant's skills directory if preferred. Its binary lives inside `skiptodeck/bin/`. Upgrades replace only an installation bearing SkipToDeck's marker; unrecognized existing skill directories are left intact.

To uninstall, remove the installed executable or the skill directory. Remove the installer-added PATH line if no other tools use that directory. Media, generated notes and optional native ASR dependencies are managed separately.

## Static site and GitHub automation

```sh
./scripts/build-release.sh
./scripts/build-site.sh
./scripts/preview-site.sh
# Open http://127.0.0.1:8765/skiptodeck/; Ctrl+C stops the preview.
```

`dist/site/` contains only static files: the landing page, sixteen rendered theme/layout examples and the complete guide, the installers and all twelve downloadable archives. Relative URLs work under the `/skiptodeck/` GitHub Pages project path. Because downloads are included in Pages, it works before a tagged GitHub Release exists. Site installer commands point to that site's `downloads/` directory. The scripts' default remote source is the latest GitHub Release; override it with `--base-url URL` / `-BaseUrl URL` or `SKIPTODECK_DOWNLOAD_BASE`.

The origin is configured locally as `https://github.com/rhwy/skiptodeck.git`. Push and hosted setup are authorized by U09; observed results are recorded in [the delivery evidence](sdlc/10-deliverables.md). Before the first Pages deployment, choose **Settings → Pages → Build and deployment → Source: GitHub Actions**. The official [Pages publishing-source guide](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site) and [custom-workflow guide](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages) describe this repository setting and deployment permissions.

`.github/workflows/build.yml` verifies on macOS/Linux/Windows, checks native installers, cross-builds all six targets, assembles both distribution families and the static site, and uploads build artifacts. Pushes to `main` and manual runs on `main` deploy Pages after verification. Pull requests build without deploying. `.github/workflows/release.yml` builds and attaches archives/checksums/notices to a GitHub Release for pushed `v*` tags, or an explicitly selected existing tag. Set the version tag intentionally; for example `v0.4.0`. Native Linux/macOS/Windows verification, packaging and Pages deployment pass in [the recorded hosted run](https://github.com/rhwy/skiptodeck/actions/runs/46716732585). The [public site](https://rhwy.github.io/skiptodeck/) serves both distributions directly; no tagged Release has been created. Public download/installation checks are recorded in DELIVERY-001.
