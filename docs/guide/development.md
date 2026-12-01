# Build & release

Building uses Go 1.26 and native shell/PowerShell tooling. Users of the compiled application do not need Go. No product, build script, installer, skill or site generator depends on Python. PDF rendering is native Go with embedded Go fonts, not a headless browser. Optional host-only development tools are separate from the delivered workflow.

## Build and verify locally

```sh
./scripts/test.sh
./scripts/build.sh
./bin/skiptodeck --help
./scripts/run-youtube.sh 'YOUTUBE_URL' --focus top-right
```

The main binary is `bin/skiptodeck`; `bin/sliders` is a compatibility copy for existing checkout scripts. Tests cover acquisition/alignment behavior, source preservation, Markdown rendering, themes/layouts, CLI display/JSON, packaging and documentation. `go vet` and shell syntax checks are included.

## Keep documentation in sync

```sh
./scripts/build-docs.sh
./scripts/build-docs.sh --check
```

The user guide's sources live in `docs/guide/`. The command-reference Markdown is generated from the actual CLI flag definitions and examples, with environment-specific values removed. The check mode refuses stale generated reference material. The site build renders these Markdown pages and copies their source alongside the HTML. To change prose, edit Markdown; do not edit generated `dist/site/docs` files.

## Build redistributable artifacts

```sh
./scripts/build-release.sh
./scripts/build-skill.sh --targets darwin/arm64 --out dist/host
# Direct Go equivalent, including from PowerShell:
go run ./cmd/dist --targets windows/amd64 --out dist/windows
```

The default build creates macOS/Linux/Windows amd64 and arm64 targets, with one application executable per target. CLI and `skiptodeck-skill_OS_ARCH.zip` archives share that executable. The skill folder is also named `skiptodeck`. The binaries embed the converter, themes and skill instructions. FFmpeg, whisper.cpp and models remain separate.

The build disables CGO, trims source paths, strips symbols, fixes archive metadata and includes exact dependency notices. `dist/releases` contains twelve archives, `manifest.json` and `SHA256SUMS`. Reproducibility requires the same compiler, sources, module contents, target and version; cross-compilation is distinct from native execution.

```sh
./scripts/test-install.sh dist/releases
```

The isolated installation check exercises CLI/skill upgrades, PATH with spaced/quoted directories, checksum refusal and protection of unrelated skill folders without changing your actual user installation.

## Build and preview the site

```sh
./scripts/build-release.sh
./scripts/build-site.sh
./scripts/preview-site.sh
```

Open `http://127.0.0.1:8765/skiptodeck/`; stop the preview with Ctrl+C. `dist/site` includes the landing page, complete documentation, rendered theme/layout examples, installers and all distributions. The site platform selector uses browser OS and available architecture hints; uncertain CPUs remain a user choice rather than treating MacIntel as proof of an Intel Mac. Relative URLs work under the GitHub Pages project path. Source sample media is never copied into the public site; examples use original demonstration diagrams.

## GitHub Actions and Pages

The configured origin is `https://github.com/rhwy/skiptodeck.git`. The build workflow verifies native macOS/Linux/Windows jobs, packages all targets and assembles the site. Main-branch pushes/manual runs deploy Pages after verification; pull requests do not deploy. Select GitHub Actions as the repository's Pages publishing source for its first deployment. See [GitHub's Pages configuration guide](https://docs.github.com/en/pages/getting-started-with-github-pages/configuring-a-publishing-source-for-your-github-pages-site).

The release workflow attaches versioned distributions/checksums to pushed `v*` tags or an explicitly selected existing tag. Set the intended version in source and tag deliberately. The sprint's SDLC records distinguish local tests, hosted CI execution, public publication, and unmeasured extraction/transcript quality.
