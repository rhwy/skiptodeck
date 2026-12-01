# Native workflow and interchange format

The bundled Go binary contains the converter, eight built-in output themes and this skill. It does not contain FFmpeg, whisper.cpp, weights or a Go compiler. Install FFmpeg using the platform's native package mechanism. Native ASR is optional: configure `--whisper /path/to/whisper-cli --model /path/to/ggml-model.bin`; prefer downloaded captions when available. Run `run --help` for language and acquisition controls. No Python runtime is needed.

A successful `run --keep-output --json` exports `.transcript.md` (source speech in timed paragraphs), `.md`, `.html` and `.images/` into the destination/current directory. Optional `--pdf` adds native PDF. JSON returns those exact paths and the retained managed `bundle`; `derived/transcript.md`, `derived/notes.md`, raw cues and provenance remain inside that bundle through review. Without `--keep-output`, the bundle is temporary and removed automatically. The source remains original speech, including ASR mistakes. Paragraph times refer to the first included cue; alignment uses the cue's primary interval owner. A cue crossing a slide transition is not duplicated. Source JSON retains finer cue timing.

## Timestamped Markdown

Use one H1 title, optional introduction, and one H2 section per slide occurrence. The converter also supports image-led Markdown without headings and timestamped headings at other levels. Images and speech remain in document order; timestamps are read from headings or content, preferably linked to the video. Keep subheadings H3 or deeper for subsections of an occurrence. Preserve unassigned speech in its own H2 section. Example:

```markdown
# A presentation

> AI summary. Check the source transcript for exact wording.

## Slide 001 — Topic

![Slide 001](../slides/slide-001.jpg)

*[00:20](https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on)*

A concise, source-grounded explanation of this interval.
```

Remote HTTP(S) images remain remote and are never downloaded by the converter. Local raster images embed by default; `--embed-images=false` rebases their links to the HTML output directory. Share the exported Markdown and its sibling `.images/` directory; retained source media is unnecessary for reading it. Raw HTML in Markdown is disabled. User HTML templates are trusted Go `html/template` files: `.Title`, `.Intro`, `.Layout` (`slides-left` or `slides-right`), `.Sections`, and per section `.ID`, `.Title`, `.Time`, `.TimeURL`, `.Images` (`.URL`, `.Alt`), `.HTML`. No CDN or network is needed for embedded layouts. Avoid untrusted custom templates.

## Complete faithful rewriting

For a full edit rather than a summary, preserve the unit and coverage contract in `assistant/index.json`. Author `schema_version: 1`, the exact `revision`, `writer`, and a `units` array. Every unit must include its `id`, `paragraphs` (each with `text` and `source_ids`), `coverage` (each source cue exactly once as `rewritten`, `non-speech` or `unresolved`, with a reason for non-speech or unresolved cues), and `uncertainties`. Read the installed tool's validation errors and the bundle index instructions for the exact coverage semantics. Import with `rewrite BUNDLE --input rewrite.json`, which validates source references before rendering. Never claim summary coverage is a complete transcript edit.

Use `--theme NAME` (`--template` remains an alias) and `--layout slides-left|slides-right` independently. Exported starters handle both DOM/column orders; preserve that conditional when customizing. Full Markdown user documentation is in the source repository at `docs/guide/` and the distribution site's `/docs/`.
