# SkipToDeck

Turn video presentations into illustrated reading notes. SkipToDeck is a native Go CLI that extracts slides and timed speech, writes readable Markdown, and renders portable HTML or PDF. The bundled `skiptodeck` skill helps an assistant produce a clearer summary from the same source material.

```sh
./scripts/run-youtube.sh 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' --focus top-left --skip 20 --pdf
```

Open the HTML path printed by the command. Final named Markdown, source transcript, HTML, images and optional PDF (`--pdf`) are written to the current directory. Temporary acquisition work is removed by default; `--keep-output` retains the source bundle for agent review. No AI account is needed. The source transcript retains caption/ASR errors; tidying whitespace and timing does not turn it into an editorial rewrite.

The application needs no Python, pip, yt-dlp, or Go runtime. Video extraction uses separate native **FFmpeg/ffprobe**. Local speech recognition additionally uses **whisper.cpp and a model** when captions are unavailable. For native ASR setup from this checkout, run `./scripts/setup-native.sh base.en`.

```sh
./scripts/build.sh                         # bin/skiptodeck; bin/sliders compatibility copy
./bin/skiptodeck html notes.md --theme github --layout slides-right
./bin/skiptodeck html summary.md --template studio --output summary.html
./bin/skiptodeck templates --export my-templates
./bin/skiptodeck html notes.md --template my-templates/reader.html
./scripts/build-release.sh                 # six OS/CPU targets; CLI + bundled skill
./scripts/install.sh --source dist/releases
./scripts/install-skill.sh --source dist/releases
./scripts/build-site.sh                    # dist/site, including downloads and examples
./scripts/preview-site.sh                  # local Pages-style preview; no Python/Node
```

Eight embedded output themes—Reader, Studio, Paper, Solarized Light/Dark, Monokai, Ubuntu and GitHub—support both slide-left and slide-right layouts independently. Local raster images embed by default for a single-file HTML result. Timestamped Markdown from an assistant or another editor works too. Custom Go HTML templates are supported.

The CLI and bundled skill distributions target macOS, Linux and Windows, each on amd64 and arm64. Build outputs, media and model weights stay out of Git. [Distribution and installation](docs/distribution.md) covers user-bin/PATH installation, Windows, checksums, skill packaging, custom templates and GitHub Pages setup.

- [Full user documentation](docs/guide/index.md) and [theme customization](docs/guide/themes.md)
- [Run and test the extraction CLI](docs/testing.md)
- [Bundled assistant skill](skills/skiptodeck/SKILL.md)
- [Initial requirements](docs/requirements.md) and [reference analysis](docs/reference-analysis.md)
- [SDLC register](docs/sdlc/README.md) and [presentation/distribution change](docs/sdlc/changes/CHG-004.md)
- [Native feasibility analysis](docs/sdlc/06-system-analysis.md)
- [Supplied reference sample](samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/build-the-workshop-before-the-software-factory-armin-ronacher-earendil.md)

Version 0.4.0. Local execution and cross-compilation evidence are recorded separately from hosted CI execution and public deployment. The repository origin is `https://github.com/rhwy/skiptodeck.git`.

The skill shares the tool's name, **skiptodeck**, and supports natural requests such as “convert this video to slides/PDF” or “create a reading site for these conference videos”. `batch FOLDER_OR_PLAYLIST --pdf` creates per-video documents and a local reading index. Agent runs retain evidence for review and use `clean-output BUNDLE` when finished.
