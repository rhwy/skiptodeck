# Command reference

Generated from SkipToDeck 0.4.0. Run `skiptodeck COMMAND --help` for the same options inline.

## Global controls

Use `--color auto|always|never` anywhere before `--`. Automatic color is disabled for redirected output, `TERM=dumb`, or `NO_COLOR`. An explicit color flag takes priority. Operational commands accept `--json` for one ANSI-free JSON object on stdout; progress/errors go to stderr. `--help`/`-h` explains a command; `help COMMAND` is equivalent. `--version` prints the application version. Boolean flag values use `--flag=false`, not `--flag false`. Options may appear before or after a source/bundle.

```sh
skiptodeck run 'YOUTUBE_URL' --focus top-right
skiptodeck html summary.md --theme github --layout slides-right
skiptodeck themes --export my-themes
```
## batch

Convert a folder/playlist and create a local reading site

Recursively enumerate local videos or a public YouTube playlist, convert sequentially, and create index.md/index.html alongside each video's Markdown/HTML/images and optional PDF. Temporary work is cleaned per video unless --keep-output is set. Per-video failures remain visible in JSON; successful documents are preserved.

```text
skiptodeck batch SOURCE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--asr-on-caption-error[=BOOL]` | false | allow ASR after caption transport/access errors |
| `--caption-kind VALUE` | auto | auto prefers manual tracks in the requested language; or require manual / automatic |
| `--cooldown VALUE` | 10 | minimum seconds between accepted frames; 0 allows rapid successive changes |
| `--exclude VALUE` | — | ignore rectangle x1,y1-x2,y2 in pixels or percentages; repeatable |
| `--ffmpeg VALUE` | ffmpeg | FFmpeg executable |
| `--ffprobe VALUE` | ffprobe | ffprobe executable |
| `--focus VALUE` | — | compare one quarter: top-left, top-right, bottom-left, bottom-right; saves full frames; cannot combine with include/exclude |
| `--html[=BOOL]` | true | also produce HTML alongside the Markdown |
| `--include VALUE` | — | compare rectangle x1,y1-x2,y2 in pixels or percentages; repeat to include several regions |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--keep-output[=BOOL]` | false | retain the managed source bundle/video for agent review; otherwise use and remove system-temp work |
| `--language VALUE` | en | caption / ASR language |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--model VALUE` | — | compatible local whisper.cpp GGML model file, required for ASR |
| `--offset-ms VALUE` | 0 | offset for imported caption timestamps |
| `--only VALUE` | all | all, slides or transcript; run produces notes when all material is requested |
| `--out VALUE` | . | final document/image destination (default current directory) |
| `--pdf[=BOOL]` | false | also create a native PDF reading document |
| `--pdf-font VALUE` | — | optional TrueType font path for additional Unicode scripts |
| `--player-params VALUE` | 2AMB | YouTube player parameter (discovery-tested default) |
| `--refresh[=BOOL]` | false | refresh slides/transcript while retaining verified cached media |
| `--rewrite-endpoint VALUE` | — | optional exact model endpoint; sends prepared transcript and images when configured |
| `--rewrite-key-env VALUE` | SLIDERS_API_KEY | environment variable holding optional model API key |
| `--rewrite-model VALUE` | — | model identifier for optional rewriting |
| `--sample-interval VALUE` | 1 | sample one frame every N seconds; smaller values catch faster transitions |
| `--similarity VALUE` | 0.85 | accept below this SSIM similarity (0..1); lower requires a bigger change |
| `--skip VALUE` | 0 | skip the first N seconds before frame detection and delivered speech; keep original source timestamps |
| `--slides-from VALUE` | — | legacy directory containing slides.tsv and numbered JPEGs |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |
| `--timeout VALUE` | 2m0s | timeout per network stage, e.g. 30s or 2m |
| `--transcript-file VALUE` | — | SRT or VTT file (implies file mode) |
| `--transcript-source VALUE` | auto | auto prefers captions then configured local ASR when absent; or require captions, asr or file |
| `--whisper VALUE` | whisper-cli | native whisper.cpp executable name or full path |
| `--with-images[=BOOL]` | true | send slide images to configured model |

### Examples
```sh
skiptodeck batch ./conference --pdf --skip 20 --focus top-left
skiptodeck batch 'PLAYLIST_URL' --keep-output --json
```
## sources

List videos in a recursive folder or YouTube playlist

Enumerate without downloading. Local extensions: mp4, mkv, webm, mov, m4v, avi, mpeg, mpg. Symlink directories/hidden folders are not followed. Public playlists require a URL with list=ID; inaccessible playlists fail explicitly.

```text
skiptodeck sources SOURCE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck sources ./conference --json
skiptodeck sources 'PLAYLIST_URL' --json
```
## pdf

Create a native PDF reading document plus companion HTML

Render local images and corresponding speech with embedded Unicode fonts, bounded pagination, the selected palette and column order. No browser, Python or external PDF program is needed. Custom HTML/CSS is not interpreted as PDF layout. Remote images must first be saved locally; use --pdf-font for a suitable additional TrueType font. The input Markdown remains available.

```text
skiptodeck pdf FILE.md [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--embed-images[=BOOL]` | true | embed local raster images in portable HTML |
| `--json[=BOOL]` | false | machine-readable result |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--output VALUE` | — | HTML output (defaults beside input Markdown) |
| `--pdf[=BOOL]` | false | also render native PDF |
| `--pdf-font VALUE` | — | TrueType font path for additional Unicode scripts |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |

### Examples
```sh
skiptodeck pdf notes.md --theme github --layout slides-right
skiptodeck pdf summary.md --output reading.pdf --pdf-font /path/font.ttf
```
## clean-output

Remove an owned retained bundle, preserving final documents

Remove only a managed bundle returned by run --keep-output, after checking exported final documents still exist outside it. Use after agent review/adjustments are complete. Never target a source video or unrelated directory. Failed managed acquisitions can also be explicitly discarded.

```text
skiptodeck clean-output BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck clean-output output/VIDEO_ID --json
```
## run

Extract, align and produce Markdown + HTML

Start here for a YouTube URL or local video. The default workflow acquires slides and speech, prepares timestamp alignment, and publishes named .transcript.md, .md, .html and .images in the current directory, using system-temp work by default. Native FFmpeg/ffprobe are required for video; ASR additionally needs whisper.cpp and a model.

```text
skiptodeck run SOURCE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--asr-on-caption-error[=BOOL]` | false | allow ASR after caption transport/access errors |
| `--caption-kind VALUE` | auto | auto prefers manual tracks in the requested language; or require manual / automatic |
| `--cooldown VALUE` | 10 | minimum seconds between accepted frames; 0 allows rapid successive changes |
| `--exclude VALUE` | — | ignore rectangle x1,y1-x2,y2 in pixels or percentages; repeatable |
| `--ffmpeg VALUE` | ffmpeg | FFmpeg executable |
| `--ffprobe VALUE` | ffprobe | ffprobe executable |
| `--focus VALUE` | — | compare one quarter: top-left, top-right, bottom-left, bottom-right; saves full frames; cannot combine with include/exclude |
| `--html[=BOOL]` | true | also produce HTML alongside the Markdown |
| `--include VALUE` | — | compare rectangle x1,y1-x2,y2 in pixels or percentages; repeat to include several regions |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--keep-output[=BOOL]` | false | retain the managed source bundle/video for agent review; otherwise use and remove system-temp work |
| `--language VALUE` | en | caption / ASR language |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--model VALUE` | — | compatible local whisper.cpp GGML model file, required for ASR |
| `--offset-ms VALUE` | 0 | offset for imported caption timestamps |
| `--only VALUE` | all | all, slides or transcript; run produces notes when all material is requested |
| `--out VALUE` | . | final document/image destination (default current directory) |
| `--pdf[=BOOL]` | false | also create a native PDF reading document |
| `--pdf-font VALUE` | — | optional TrueType font path for additional Unicode scripts |
| `--player-params VALUE` | 2AMB | YouTube player parameter (discovery-tested default) |
| `--refresh[=BOOL]` | false | refresh slides/transcript while retaining verified cached media |
| `--rewrite-endpoint VALUE` | — | optional exact model endpoint; sends prepared transcript and images when configured |
| `--rewrite-key-env VALUE` | SLIDERS_API_KEY | environment variable holding optional model API key |
| `--rewrite-model VALUE` | — | model identifier for optional rewriting |
| `--sample-interval VALUE` | 1 | sample one frame every N seconds; smaller values catch faster transitions |
| `--similarity VALUE` | 0.85 | accept below this SSIM similarity (0..1); lower requires a bigger change |
| `--skip VALUE` | 0 | skip the first N seconds before frame detection and delivered speech; keep original source timestamps |
| `--slides-from VALUE` | — | legacy directory containing slides.tsv and numbered JPEGs |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |
| `--timeout VALUE` | 2m0s | timeout per network stage, e.g. 30s or 2m |
| `--transcript-file VALUE` | — | SRT or VTT file (implies file mode) |
| `--transcript-source VALUE` | auto | auto prefers captions then configured local ASR when absent; or require captions, asr or file |
| `--whisper VALUE` | whisper-cli | native whisper.cpp executable name or full path |
| `--with-images[=BOOL]` | true | send slide images to configured model |

### Examples
```sh
skiptodeck run 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' --focus top-left --skip 20
skiptodeck run 'YOUTUBE_URL' --pdf --theme solarized-dark --layout slides-right
skiptodeck run talk.mp4 --transcript-file captions.srt --offset-ms 1500
skiptodeck run talk.mp4 --transcript-source asr --whisper /path/whisper-cli --model /path/ggml-base.en.bin
```
## extract

Acquire slides and/or speech as a reusable bundle

Acquisition only (requires --keep-output): preserve slide occurrences, timestamps, raw captions and transcript JSON. Use run for a ready-to-read result, or prepare and render afterwards. --only slides/transcript limits acquisition; verified cached media is reused.

```text
skiptodeck extract SOURCE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--asr-on-caption-error[=BOOL]` | false | allow ASR after caption transport/access errors |
| `--caption-kind VALUE` | auto | auto prefers manual tracks in the requested language; or require manual / automatic |
| `--cooldown VALUE` | 10 | minimum seconds between accepted frames; 0 allows rapid successive changes |
| `--exclude VALUE` | — | ignore rectangle x1,y1-x2,y2 in pixels or percentages; repeatable |
| `--ffmpeg VALUE` | ffmpeg | FFmpeg executable |
| `--ffprobe VALUE` | ffprobe | ffprobe executable |
| `--focus VALUE` | — | compare one quarter: top-left, top-right, bottom-left, bottom-right; saves full frames; cannot combine with include/exclude |
| `--include VALUE` | — | compare rectangle x1,y1-x2,y2 in pixels or percentages; repeat to include several regions |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--keep-output[=BOOL]` | false | retain the managed source bundle/video for agent review; otherwise use and remove system-temp work |
| `--language VALUE` | en | caption / ASR language |
| `--model VALUE` | — | compatible local whisper.cpp GGML model file, required for ASR |
| `--offset-ms VALUE` | 0 | offset for imported caption timestamps |
| `--only VALUE` | all | all, slides or transcript; run produces notes when all material is requested |
| `--out VALUE` | . | final document/image destination (default current directory) |
| `--player-params VALUE` | 2AMB | YouTube player parameter (discovery-tested default) |
| `--refresh[=BOOL]` | false | refresh slides/transcript while retaining verified cached media |
| `--sample-interval VALUE` | 1 | sample one frame every N seconds; smaller values catch faster transitions |
| `--similarity VALUE` | 0.85 | accept below this SSIM similarity (0..1); lower requires a bigger change |
| `--skip VALUE` | 0 | skip the first N seconds before frame detection and delivered speech; keep original source timestamps |
| `--slides-from VALUE` | — | legacy directory containing slides.tsv and numbered JPEGs |
| `--timeout VALUE` | 2m0s | timeout per network stage, e.g. 30s or 2m |
| `--transcript-file VALUE` | — | SRT or VTT file (implies file mode) |
| `--transcript-source VALUE` | auto | auto prefers captions then configured local ASR when absent; or require captions, asr or file |
| `--whisper VALUE` | whisper-cli | native whisper.cpp executable name or full path |

### Examples
```sh
skiptodeck extract 'YOUTUBE_URL' --only slides --focus top-right --keep-output
skiptodeck extract 'YOUTUBE_URL' --only transcript --caption-kind manual --keep-output
skiptodeck extract 'YOUTUBE_URL' --include '35%,0%-100%,80%' --cooldown 5 --keep-output
```
## prepare

Align speech to slide intervals and create assistant units

Read an acquired bundle. Assign each cue once to its primary overlap interval and provide bounded units with neighboring context. Re-running preparation can invalidate older rewrites when the source revision changes.

```text
skiptodeck prepare BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--context-seconds VALUE` | 15 | neighbor context seconds for understanding only; never duplicated primary coverage |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--max-words VALUE` | 700 | maximum primary words per assistant unit; complete long cues can exceed the limit |

### Examples
```sh
skiptodeck prepare output/VIDEO_ID
skiptodeck prepare output/VIDEO_ID --context-seconds 20 --max-words 500
```
## rewrite

Import a validated edit or call an explicitly configured model

Use --input for an assistant-authored coverage JSON edit. Alternatively configure --endpoint and --model to send prepared speech and optionally images to a chat-completions service. A summary.md is a separate artifact and can go straight to html; it does not need the complete-edit coverage contract.

```text
skiptodeck rewrite BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--endpoint VALUE` | — | exact chat-completions HTTP endpoint; explicitly opt in |
| `--html[=BOOL]` | true | also produce HTML alongside the Markdown |
| `--input VALUE` | — | assistant-authored rewrite JSON to validate/import |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--key-env VALUE` | SLIDERS_API_KEY | environment variable containing optional model API key |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--model VALUE` | — | model identifier at the configured endpoint |
| `--out VALUE` | . | final document/image destination (default current directory) |
| `--pdf[=BOOL]` | false | also create a native PDF reading document |
| `--pdf-font VALUE` | — | optional TrueType font path for additional Unicode scripts |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |
| `--with-images[=BOOL]` | true | send slide images to configured model; disable for text-only endpoints |

### Examples
```sh
skiptodeck rewrite output/VIDEO_ID --input edited.json
skiptodeck rewrite output/VIDEO_ID --endpoint 'https://HOST/v1/chat/completions' --model MODEL --key-env MY_API_KEY --with-images=false --theme github
```
## validate

Check an edit against its original source revision

Validate unit IDs, revision, primary cue references and complete coverage. Non-speech and unresolved cues require a reason. This checks structural provenance, not semantic accuracy.

```text
skiptodeck validate BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--rewrite VALUE` | — | rewrite JSON (render without it emits labeled source text) |

### Examples
```sh
skiptodeck validate output/VIDEO_ID
skiptodeck validate output/VIDEO_ID --rewrite edited.json --json
```
## render

Regenerate source/edited Markdown and themed HTML

Read a prepared bundle without downloading again. Without --rewrite, render labeled source speech. Always preserve derived/transcript.md, including when generating edited notes. HTML is on by default; --html=false produces Markdown only.

```text
skiptodeck render BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--html[=BOOL]` | true | also produce HTML alongside the Markdown |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--out VALUE` | . | final document/image destination (default current directory) |
| `--output VALUE` | — | Markdown output path |
| `--pdf[=BOOL]` | false | also create a native PDF reading document |
| `--pdf-font VALUE` | — | optional TrueType font path for additional Unicode scripts |
| `--rewrite VALUE` | — | rewrite JSON (render without it emits labeled source text) |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |

### Examples
```sh
skiptodeck render output/VIDEO_ID --theme monokai --layout slides-right
skiptodeck render output/VIDEO_ID --rewrite edited.json --output notes.md
skiptodeck render output/VIDEO_ID --html=false
```
## html

Convert any slide/timestamp Markdown to portable HTML

Works independently of extraction and needs no external programs. Use H2 sections containing an image, time and text, or image-led Markdown. Local raster images embed by default; remote HTTP(S) images remain remote. Raw Markdown HTML is disabled. User template files are trusted Go html/template documents.

```text
skiptodeck html FILE.md [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--embed-images[=BOOL]` | true | embed local raster images in portable HTML |
| `--json[=BOOL]` | false | machine-readable result |
| `--layout VALUE` | slides-left | column/reading order: slides-left or slides-right; independent of the theme |
| `--output VALUE` | — | HTML output (defaults beside input Markdown) |
| `--pdf[=BOOL]` | false | also render native PDF |
| `--pdf-font VALUE` | — | TrueType font path for additional Unicode scripts |
| `--template VALUE` | reader | alias for --theme; accepts an exported/custom Go HTML template path |
| `--theme VALUE` | reader | built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file) |

### Examples
```sh
skiptodeck html summary.md --theme github --layout slides-right
skiptodeck html summary.md --theme ubuntu --output reading/summary.html
skiptodeck html notes.md --template my-theme.html
skiptodeck html notes.md --embed-images=false
```
## themes

List built-in themes or export editable template files

Theme and layout are independent. Every built-in supports slides-left and slides-right. Export a starter, edit its CSS/design, and pass the HTML file to --template. The templates command is a compatibility alias.

```text
skiptodeck themes [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--export VALUE` | — | export editable template starters to a directory |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck themes
skiptodeck themes --export my-themes
skiptodeck html summary.md --template my-themes/github.html --layout slides-right
```
## templates

List/export themes (compatibility alias)

Equivalent to themes. Existing reader, studio and paper template names remain supported.

```text
skiptodeck templates [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--export VALUE` | — | export editable template starters to a directory |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck templates --export my-templates
```
## doctor

Inspect native video and optional speech dependencies

Check FFmpeg and ffprobe in PATH, and report optional whisper.cpp/model configuration. A missing optional speech engine is fine when captions are available. HTML conversion and installation require none of these native programs.

```text
skiptodeck doctor [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |

### Examples
```sh
skiptodeck doctor
skiptodeck doctor --json
```
## install

Install this executable into a user bin directory

Copy the running binary into the chosen directory without administrator access. The binary command does not edit shell profiles; use install.sh or install.ps1 for automatic PATH configuration. Open a new terminal after the script installs it.

```text
skiptodeck install [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--bin-dir VALUE` | platform user bin directory | user binary directory |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck install
skiptodeck install --bin-dir /path/to/bin
```
## install-skill

Install the bundled skiptodeck assistant skill

Install this platform's binary with assistant instructions, references and editable templates. Respect CODEX_HOME, or use --dest for another assistant. Only managed SkipToDeck skill installations are replaced. Restart the assistant after installation.

```text
skiptodeck install-skill [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--dest VALUE` | CODEX_HOME/skills/skiptodeck | destination skill directory |
| `--json[=BOOL]` | false | machine-readable result |

### Examples
```sh
skiptodeck install-skill
skiptodeck install-skill --dest /path/to/skills/skiptodeck
```
## clean-cache

Remove downloaded/decoded cache from an existing bundle

Remove BUNDLE/cache after checking its manifest. Keep slide images, transcripts, Markdown and HTML. Future acquisition may need another download.

```text
skiptodeck clean-cache BUNDLE [options]
```

| Option | Default | Description |
| --- | --- | --- |
| `--json[=BOOL]` | false | print one machine-readable result to stdout |

### Examples
```sh
skiptodeck clean-cache output/VIDEO_ID
```
