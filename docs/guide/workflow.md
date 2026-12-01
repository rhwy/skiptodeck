# Extract & align

The acquisition and presentation stages are separate. A bundle preserves enough source data to rebuild notes or use another theme without another video download.

## Run a YouTube presentation

```sh
skiptodeck run 'YOUTUBE_URL' --out output --focus top-right
```

`run` acquires requested material in an owned system-temp workspace, prepares alignment, and writes final Markdown/HTML/images into the current directory. The source transcript is a separate `.transcript.md`; `--pdf` adds native PDF. `--out DIR` selects the final destination. Without `--keep-output`, temporary media and other intermediates are removed even after an error/cancellation. Without an existing validated edit or explicitly configured model endpoint, it uses labeled source speech. It never needs an AI account for this basic output.

Use `extract --keep-output` for acquisition alone. Partial `--only slides|transcript` modes also require explicit retention so useful raw output is not silently discarded:

```sh
skiptodeck extract 'YOUTUBE_URL' --only slides --keep-output
skiptodeck extract 'YOUTUBE_URL' --only transcript --language en --keep-output
skiptodeck prepare output/VIDEO_ID
skiptodeck render output/VIDEO_ID --theme github
```

## Focus slide comparison

If a speaker or audience moves outside the slide area, compare only the quarter containing the slides:

```sh
skiptodeck run 'YOUTUBE_URL' --focus top-right
```

Available quarters are `top-left`, `top-right`, `bottom-left` and `bottom-right`. Focus affects change detection only; saved images remain full frames. Do not combine `--focus` with `--include` / `--exclude`.

For another layout, use repeatable comparison rectangles. Coordinates can be pixels or percentages:

```sh
skiptodeck run 'YOUTUBE_URL' --include '35%,0%-100%,80%'
skiptodeck run 'YOUTUBE_URL' --exclude '0%,65%-30%,100%'
```

`--sample-interval` defaults to 1 second, `--cooldown` to 10 seconds, and `--similarity` to 0.85. A frame is compared with the last accepted frame; lower similarity thresholds require a larger change. A shorter cooldown can retain rapid changes but also keep more animations. These are selection controls, not slide-recognition guarantees.

## Choose the transcript source

```sh
skiptodeck run 'YOUTUBE_URL' --caption-kind manual --language en
skiptodeck run 'YOUTUBE_URL' --transcript-source captions
skiptodeck run 'YOUTUBE_URL' --transcript-source asr --model /path/model.bin
```

`--caption-kind auto` prefers manual captions in the requested language before automatic ones. `--transcript-source auto` can use configured native ASR when appropriate. Caption access/transport errors are distinct from absence; `--asr-on-caption-error` explicitly allows the fallback after such errors. Speech recognition needs a native engine and model as described in [installation](installation.md#native-prerequisites).

## Use local video or subtitles

```sh
skiptodeck run '/path/to/talk.mp4' --transcript-file '/path/to/captions.vtt'
skiptodeck run talk.mp4 --transcript-file captions.srt --offset-ms 1500
skiptodeck run talk.mp4 --transcript-source asr --whisper /path/whisper-cli --model /path/model.bin
```

Imported SRT/VTT timestamps can be shifted with `--offset-ms`; positive values move cues later. Keep the media's time origin in mind when importing captions for an edited clip. Legacy image/TSV output can be imported with `--slides-from DIR`.

## Skip a conference intro

```sh
skiptodeck run 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' --focus top-left --skip 20 --pdf
```

`--skip 20` starts frame detection at original time `00:20`. It also omits earlier cues from the delivered notes/assistant units. It never rebases later frames or speech to zero. A cue starting before the boundary is omitted as a whole; raw caption/segment evidence remains intact in a retained bundle. The skip must be nonnegative and inside the video; fractional seconds are accepted. It does not apply to pre-extracted `--slides-from` imports.

## How timing works


Slides are chronological occurrences, including returns to an earlier image. Detection times are sampled estimates. The first occurrence starts at zero, or at the selected skip time; a saved image's capture time can differ from its interval start. Full frame images and occurrence IDs are preserved separately.

Each transcript cue belongs once to the interval with the largest overlap, with earlier intervals winning ties. A cue crossing a slide transition is not duplicated. Neighbor context helps an assistant understand continuity but is not primary coverage. Speech outside slide intervals remains in explicit speech-only sections.

The basic transcript groups complete cues into readable paragraphs at a span/word/gap boundary. A paragraph's timestamp is its first cue's time; finer cue timing remains in JSON. Formatting does not correct ASR errors or invent missing speech.

## Final files and retained evidence

Default final filenames include a readable title and source ID: `.md`, `.transcript.md`, `.html`, an `.images/` folder, and optional `.pdf`. These remain after cleanup. For an agent or detailed inspection, pass `--keep-output`; the command then also returns a `bundle` under `DESTINATION/output/VIDEO_ID`. The following paths are inside that retained bundle.

### Bundle contents

| Path | Purpose |
| --- | --- |
| `manifest.json` | Settings, native dependencies, stages, source revision and artifact hashes |
| `slides.json`, `slides.tsv`, `slides/` | Ordered occurrences, timestamps and images |
| `transcript/raw/` | Original downloaded/imported response material |
| `transcript/segments.json` | Normalized timed cues and provenance |
| `alignment.json` | Cue-to-occurrence ownership |
| `assistant/index.json`, `assistant/units/` | Bounded primary speech and neighbor context |
| `derived/transcript.md` | Preserved basic source transcript with images/times |
| `derived/notes.md`, `derived/notes.html` | Current source or validated edited reading result |
| Final destination: `summary.md`, `summary.html` | Optional assistant-authored summary, separate from the bundle |
| `cache/` | Reusable media and decoded frames |

## Reuse, refresh and clean

Matching verified stage outputs are reused. Changing focus invalidates slide selection without requiring a new transcript acquisition. `--refresh` requests refreshed slides/transcript while retaining verified media where possible. New source/preparation revisions can make older edits stale.

```sh
skiptodeck render output/VIDEO_ID --theme ubuntu --layout slides-right
skiptodeck clean-cache output/VIDEO_ID
```

The old `clean-cache` command removes only cached media. After review is complete, `skiptodeck clean-output output/VIDEO_ID` removes the entire managed intermediate bundle after verifying exported final documents still exist outside it. Unknown directories are refused; source video files are never deleted. Share exported Markdown with its sibling `.images/` directory. Default HTML embeds local raster images, making that HTML portable as one file. See [troubleshooting](troubleshooting.md) for partial results and warnings.

## Convert folders and playlists

Use `skiptodeck sources SOURCE --json` to enumerate a recursive local folder or public playlist without downloading media. Use `skiptodeck batch SOURCE --pdf --focus top-left --skip 20` to convert sequentially and create `index.md`/`index.html` linking successful documents. Add `--keep-output` for agent review. JSON contains per-video successes/failures; successful final files survive failures in another video. Supported local extensions are mp4, mkv, webm, mov, m4v, avi, mpeg and mpg. Hidden and generated `output/` folders and symlink directories are skipped. Playlist access depends on upstream availability; private/deleted entries are not invented.
