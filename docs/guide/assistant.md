# Transcripts & AI summaries

There are three distinct outputs: source speech, a complete edited transcript, and a summary. Keep their labels and files separate so a reader can check what was actually said.

## Start without AI

`run` produces a usable illustrated transcript. The final `.transcript.md` preserves source speech, organized by slide timestamps and readable paragraph boundaries. The final `.md` and HTML initially present that source unless a valid complete edit exists or a model endpoint is explicitly configured.

The tool tidies whitespace and timing; it does not claim to repair recognition accuracy. Original captions/ASR cues and fine timing remain in the bundle.

## Use the bundled skill

Install `skiptodeck` as described in [installation](installation.md), restart the assistant, and ask it to use the skill:

> Use skiptodeck on this presentation. Preserve the source transcript, write a clear illustrated summary in Markdown, then render it with Solarized Dark and slides on the right.

The skill runs `run SOURCE --keep-output --json` with its bundled native tool, reads the retained source bundle and final slide images, and writes a separate `summary.md` in the final destination. It preserves occurrence order, image references and timestamp links. It then converts that Markdown to HTML. The assistant should mark the document as an AI summary, retain concrete source-grounded claims/examples, and flag ambiguity instead of inventing missing speech.

A summary does not need the complete-edit JSON contract:

```sh
skiptodeck html summary.md \
  --theme solarized-dark --layout slides-right
```

Markdown must always be delivered alongside HTML/PDF. The agent asks whether the output is satisfactory, offers another theme, column order, intro skip or summary detail, and keeps evidence during revisions. Once accepted/discarded and no further adjustment is wanted, it uses `clean-output` on the exact returned bundle; final documents/images remain. Explicit requests to retain evidence take priority. Keep the original transcript available for checking.

## Make a complete faithful edit

For a full edit, use `assistant/index.json` and every unit it lists. Preserve the exact source `revision`, unit IDs and primary cue references. The exchange JSON uses `schema_version`, `revision`, `writer`, and a `units` array. Each unit contains:

- `id`, matching the prepared unit.
- `paragraphs`, each with `text` and `source_ids` belonging to that unit's primary cues.
- `coverage`, with each primary `segment_id` exactly once as `rewritten`, `non-speech` or `unresolved`.
- A `reason` for non-speech/unresolved cues, and `uncertainties` where appropriate.

Do not duplicate `context_only` speech as coverage. Every rewritten cue must be referenced by a paragraph; non-speech cues must not appear in prose. Read the actual bundle's index instructions before authoring an edit.

```sh
skiptodeck validate output/VIDEO_ID --rewrite edit.json
skiptodeck rewrite output/VIDEO_ID --input edit.json --theme github
```

Validation rejects stale revisions, missing/duplicate coverage, and unknown/context-only references. It checks structure and provenance, not whether an edit is semantically faithful. Source Markdown remains preserved even when edited notes are rendered.

## Configure a model endpoint explicitly

The optional adapter uses an exact chat-completions HTTP endpoint and a model identifier:

```sh
skiptodeck rewrite output/VIDEO_ID \
  --endpoint 'https://HOST/v1/chat/completions' \
  --model MODEL --key-env MY_API_KEY --with-images=false
```

Set the key in the named environment variable; do not put it in Markdown or scripts. `--with-images=true` is the default when configured. This sends prepared speech and optionally images to that endpoint. Acquisition itself does not call a model. `run` supports the corresponding `--rewrite-endpoint`, `--rewrite-model` and `--rewrite-key-env` options.

## Environment settings

| Variable | Purpose |
| --- | --- |
| `SLIDERS_FFMPEG`, `SLIDERS_FFPROBE` | Native executable defaults |
| `SLIDERS_WHISPER`, `SLIDERS_MODEL` | Local speech engine/model defaults |
| `SLIDERS_MODEL_ENDPOINT`, `SLIDERS_REWRITE_MODEL` | Optional explicitly configured rewrite service |
| `SLIDERS_API_KEY` | Default named API-key variable |
| `CODEX_HOME` | Assistant skill installation root |
| `NO_COLOR` | Disable automatic terminal color |
| `SKIPTODECK_DOWNLOAD_BASE` | Installer download source |

The established `SLIDERS_*` names remain supported for compatibility. Avoid publishing credentials, raw media or personal environment settings with a generated guide or bundle.

## PDFs and collections

For “convert this video to PDF”, use `run SOURCE --keep-output --pdf --json`, then render the source-grounded summary with `pdf summary.md`. Native PDF supports the named palette, side selection, local images and Unicode fonts without a browser. Use `--pdf-font PATH.ttf` for scripts outside the embedded font's coverage; unsupported glyphs are reported. Custom HTML templates can supply palette colors, but arbitrary HTML/CSS is not interpreted as PDF layout.

For folders or conference playlists, the skill can enumerate with `sources`, convert via `batch`, summarize each successful presentation and improve the generated reading index. It must preserve per-video failures and Markdown sources. Local site creation does not authorize public hosting; publish only when the user requests publication. Review and clean owned intermediates per presentation rather than keeping many large video downloads indefinitely.
