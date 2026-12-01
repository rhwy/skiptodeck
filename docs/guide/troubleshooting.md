# Troubleshooting

Start with `skiptodeck doctor` and the command's `--help`. Keep the bundle when reporting a problem; it records settings, stages and warnings. Share sanitized metadata rather than credentials, cookies or signed media URLs.

## Command not found

Open a new terminal after the installer changes PATH. Check the installed location: `~/.local/bin/skiptodeck` on Unix, or `%LOCALAPPDATA%/SkipToDeck/bin/skiptodeck.exe` on Windows. The direct binary `install` command copies files but does not edit shell profiles; the platform installer does. Use `--bin-dir` / `-BinDir` for your preferred path. For fish, use `fish_add_path`.

## Missing FFmpeg or speech engine

`ffmpeg` and `ffprobe` are required for video extraction, but not for HTML. Install native executables and put them in PATH, or supply explicit paths. A missing whisper.cpp/model is fine if usable captions exist. For ASR, provide both the engine and compatible model. Source-checkout users can run `./scripts/setup-native.sh base.en` explicitly.

## YouTube download or caption failure

Inspect the reported acquisition stage and preserved partial bundle. The native downloader uses a tested player configuration, but upstream access behavior can change. Try the URL in a browser to confirm availability. `--timeout` controls per-network-stage timeout. `--language` and `--caption-kind` control track selection.

Caption transport/access errors do not imply absence. Use `--asr-on-caption-error` only when you want configured local ASR after such a failure. You can also supply downloaded subtitles with `--transcript-file`. Python/yt-dlp is not an implicit fallback.

## Too many or too few slide images

Use a focus quarter or explicit include/exclude rectangles to avoid unrelated motion. A lower `--similarity` threshold requires more change; a higher value accepts smaller differences. Shorten `--cooldown` to allow fast changes, or lengthen it to suppress animations. Sampling limits temporal precision. The saved frame is still full-size; ROI controls comparison, not cropping.

## Missing or rough speech

Source Markdown preserves caption/ASR errors. Check the raw response and `transcript/segments.json` first. Timing warnings, gaps and unclear terms remain visible rather than being silently invented. A better native speech model can improve recognition, while an assistant summary can improve readability. These solve different problems. Verify a summary against source evidence.

## Stale rewrite or coverage errors

The edit must match the current `assistant/index.json` revision and every primary unit/cue. If source settings or preparation changed, reread the units and recreate the edit. Context-only speech must not be used as extra primary coverage. `rewritten` cues need paragraph references; `non-speech` and `unresolved` need reasons. A summarized Markdown document can go directly to `html` instead of claiming full edit coverage.

## Images missing in HTML

Local Markdown image paths are relative to the Markdown file. Keep filenames/case correct and use raster images. Embedding fails explicitly if a local image is absent, unsupported or larger than 32 MiB. Remote images require their network location to remain available. With `--embed-images=false`, move/copy referenced assets together with the HTML.

## Custom template failure

Start from `skiptodeck themes --export DIR`. Keep valid Go template expressions and the documented data fields. A malformed template or missing field fails conversion; the Markdown source is retained. `--layout` only changes templates that honor `.Layout`; the exported starters already do. See [the complete customization guide](themes.md#create-your-own-theme).

## Skill not discovered or upgrade refused

Restart the assistant. Check `CODEX_HOME` and the actual skills directory. The bundled skill must match the host OS/CPU. The installer refuses to overwrite an existing unrelated directory without a SkipToDeck marker; choose another destination or move the unrelated directory yourself.

## Exit codes and automation

| Code | Meaning |
| --- | --- |
| `0` | Success or requested help |
| `2` | Command/flag/acquisition configuration error |
| `3` | Required native dependencies missing in doctor |
| `4` | Acquisition/operation failure |
| `5` | Preserved partial acquisition result |
| `6` | Preparation, edit validation, rendering, HTML or installation failure |
| `130` | Interrupted/cancelled operation |

Use `--json` when integrating with an assistant or script. Machine stdout contains one JSON object with `command`, `status`, result paths and any error/stage information. Progress and diagnostics remain on stderr. Explicit `--color always` never adds ANSI escapes to JSON stdout. `NO_COLOR=1` or `--color never` makes human output plain too.

## Temporary output and review

Default `run` cleans system-temp intermediates while retaining final Markdown, HTML, images and requested PDF in the destination/current directory. Use `--keep-output` before acquisition if evidence or media must remain for review/reuse. Agent workflows always keep it through review, then use `clean-output` on the exact managed bundle once accepted/discarded. A failed managed acquisition can also be explicitly cleaned; an unmanaged path is refused. `extract` and partial `--only` modes require retention.

## PDF fonts and images

PDF rendering needs no browser, Python or external PDF tool. The embedded font covers common Latin, Greek and Cyrillic text; use `--pdf-font PATH.ttf` for other scripts. Unsupported glyphs are reported. PDF accepts local images and reports inaccessible remote images rather than downloading them implicitly. A very large section heading or a section with too many stacked images should be split into smaller Markdown sections.
