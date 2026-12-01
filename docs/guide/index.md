# A talk, at your own pace

SkipToDeck turns a video presentation into slide images, timestamped speech and illustrated reading notes. Run the native CLI for a usable result without AI. Add the bundled assistant skill when you want an edited summary. Keep the Markdown in either case.

## Start with one command

After [installation](installation.md), run:

```sh
skiptodeck run 'https://www.youtube.com/watch?v=JNexz3Tbiu8' --focus top-right
```

Open `output/VIDEO_ID/derived/notes.html`. The same folder contains `notes.md` and `transcript.md`; the source transcript is formatted into timed paragraphs and is retained after an edit or summary. If slides occupy a different corner, choose `top-left`, `bottom-left` or `bottom-right`. Omit focus for a full-frame comparison.

The executable needs no Python, pip, yt-dlp or Go runtime. Video extraction uses separate native FFmpeg/ffprobe. Optional local speech recognition uses whisper.cpp and model weights when captions are unavailable. [Prerequisites and setup](installation.md#native-prerequisites) explain both paths.

## A workflow you can rerun

| Step | Command | Result |
| --- | --- | --- |
| Get a readable result | `run SOURCE` | Slides, speech, Markdown and HTML |
| Acquire only | `extract SOURCE` | Reusable source bundle |
| Align speech | `prepare BUNDLE` | Timestamped assistant units |
| Make a complete edit | `rewrite BUNDLE --input edit.json` | Validated edited notes |
| Render again | `render BUNDLE` | Fresh Markdown/HTML without downloading |
| Present a summary | `html summary.md` | Portable themed HTML |

See [extraction and alignment](workflow.md), [transcripts and assistant summaries](assistant.md), and the [complete command reference](reference.md).

## Make the output yours

```sh
skiptodeck html summary.md --theme solarized-dark --layout slides-right
skiptodeck themes
skiptodeck themes --export my-themes
skiptodeck html summary.md --template my-themes/github.html
```

Eight built-in themes share the same content and timestamp contract. Choose the palette and column order independently. You can export a starter and change its colors, typography or structure. [The theme guide](themes.md) walks through creating and using a custom template.

## Get help in your terminal

```sh
skiptodeck --help
skiptodeck help run
skiptodeck html --help
skiptodeck doctor
```

Help includes every option, its default and examples. Human output uses color in a terminal; `--color never` or `NO_COLOR=1` disables automatic color. `--json` produces one clean machine-readable result on stdout, with progress and errors on stderr. Boolean flag values use `--flag=false`.
