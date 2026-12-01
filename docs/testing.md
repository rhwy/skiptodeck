# Run the local Sliders test build

The compiled Go CLI implements acquisition, slide extraction, caption import/download or local ASR, alignment, assistant preparation, rewrite validation and illustrated Markdown. It uses no Python or yt-dlp. FFmpeg and ffprobe are native runtime dependencies. Go is needed to build; a built executable runs without Go.

From the repository directory:

```sh
./scripts/test.sh
./scripts/run-youtube.sh "https://www.youtube.com/watch?v=JNexz3Tbiu8"
```

The URL launcher builds the executable and runs the pipeline. It accepts a video ID or full URL and forwards additional CLI flags. Output defaults to `output/VIDEO_ID/` relative to the directory where you invoke it. Normal messages go to stderr; add `--json` for a single structured result on stdout.

Read `output/VIDEO_ID/derived/notes.md` for the illustrated source transcript, `slides/` for full-frame JPEGs, and `transcript/raw/` plus `transcript/segments.json` for original and normalized evidence. `slides.json` includes estimated interval/capture times and similarity diagnostics. Source text is explicitly labeled until an actual rewrite is supplied. Inspect `manifest.json` for selected caption language/type, native versions, source settings, hashes, stage status and warnings.

## Use local speech recognition

Caption download is attempted first by default, preferring manual tracks in the requested language. To explicitly install the native ASR engine and a model:

```sh
./scripts/setup-native.sh base.en
./scripts/run-youtube.sh "YOUTUBE_URL" --transcript-source asr
```

Setup builds a pinned whisper.cpp revision with native CMake/C++ tools and downloads a preconverted model, verifying its SHA-256 against its published LFS manifest. It also requires git, curl, FFmpeg and ffprobe. It does not install Python or convert models. `tiny.en` (about 75 MiB) is a quick smoke model; `base.en` (about 142 MiB) is the default setup choice, and `small.en` (about 466 MiB) is also supported. The model path is retained under `.tools/` and discovered by the URL script. Tiny was tested on the full sample; model fidelity still needs your review. Use `--model PATH --whisper PATH` for a separately installed engine/model.

Automatic mode falls back to configured ASR when target-language captions are missing/empty/unparseable. Access/transport errors require the explicit `--asr-on-caption-error` option before taking that fallback. Extraction never downloads a model implicitly.

## Rewrite with your AI assistant

Ask the assistant to use [the Sliders skill](../skills/sliders/SKILL.md) with the generated bundle. The skill is supplied in this repository; it is not automatically installed in your global skills directory. The assistant reads `assistant/index.json`, its listed unit JSONs, and the slide images, then writes `derived/rewrite.json` with source IDs and coverage classifications.

```sh
./scripts/rewrite.sh output/VIDEO_ID --input /path/to/assistant-rewrite.json
```

This validates the revision, IDs and coverage, imports the rewrite, and renders edited `derived/notes.md`. The raw evidence stays intact. A later source/preparation change makes an older rewrite stale and validation rejects it. A normal rerun preserves an existing valid rewrite rather than replacing it with source prose.

## Optional direct model rewriting

For a model server supporting chat-completions requests and JSON responses, provide the exact endpoint and model. This sends transcript units and, by default, slide images to that endpoint. No endpoint is selected implicitly. Remote endpoints require HTTPS; local HTTP is supported. Provider compatibility and prose quality require your own endpoint test.

```sh
# Add SLIDERS_API_KEY to your shell environment if the server needs authentication.
./scripts/run-youtube.sh "YOUTUBE_URL" \
  --rewrite-endpoint "http://127.0.0.1:8080/v1/chat/completions" \
  --rewrite-model "YOUR_MODEL"

# Or rewrite an existing bundle without acquiring media again:
./scripts/rewrite.sh output/VIDEO_ID \
  --endpoint "http://127.0.0.1:8080/v1/chat/completions" --model "YOUR_MODEL"
```

Use `--with-images=false` for a text-only server; the assistant skill remains the way to inspect slide images independently. `SLIDERS_MODEL_ENDPOINT` and `SLIDERS_REWRITE_MODEL` can supply defaults for these options. Extraction alone never contacts this endpoint. Completed model-unit responses are retained if a later request fails, but a new model rewrite currently starts its requests again.

## Useful variations

```sh
# Focus slide-change detection on the upper-right quarter of the frame.
./scripts/run-youtube.sh "YOUTUBE_URL" --focus top-right

# Only compare the part of the frame containing the slides.
./scripts/run-youtube.sh "YOUTUBE_URL" --include '25%,0%-100%,100%'

# Detect short slides; a long cooldown can miss them.
./scripts/run-youtube.sh "YOUTUBE_URL" --cooldown 0 --sample-interval 0.5

# Preserve the original sample images and rounded timestamps.
./scripts/run-youtube.sh "https://www.youtube.com/watch?v=JNexz3Tbiu8" \
  --slides-from samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/slides \
  --out output/imported

# Local media and timed captions; the caption offset is in milliseconds.
./scripts/run-youtube.sh /path/to/talk.mp4 --transcript-file /path/to/captions.vtt --offset-ms 0

# Individual stages.
./bin/sliders extract "YOUTUBE_URL" --only slides
./bin/sliders extract "YOUTUBE_URL" --only transcript --caption-kind manual
./bin/sliders prepare output/VIDEO_ID --context-seconds 15 --max-words 700
./bin/sliders validate output/VIDEO_ID --rewrite output/VIDEO_ID/derived/rewrite.json
./bin/sliders render output/VIDEO_ID --rewrite output/VIDEO_ID/derived/rewrite.json
./bin/sliders clean-cache output/VIDEO_ID
```

`--focus` accepts `top-left`, `top-right`, `bottom-left`, or `bottom-right`. Each preset compares exactly half the frame width and half its height: for example, `top-right` is equivalent to `--include '50%,0%-100%,50%'`. Only comparison pixels are restricted; saved images remain full frames. The setting is recorded in the manifest. Changing it recomputes slide selection from cached video while allowing unchanged transcript acquisition to be reused. It cannot be combined with `--include` or `--exclude`; use a custom rectangle instead when a quarter does not fit the layout. With no region options the default remains full-frame comparison. Focus applies to automatic detection; importing an existing slide directory retains its existing selection.

A quadrant can ignore speaker movement elsewhere, but it can also miss a genuine slide change if the selected quarter stays the same, or detect a changing animation inside that quarter. For the sample's larger slide panel, `--include '25%,0%-100%,80%'` covers more of the presentation when that is preferable.

`--refresh` regenerates slides/transcript while retaining verified cached media. Image and transcript artifacts are hashed before reuse; edits to imported slides/captions invalidate their stage keys. `clean-cache` only removes the bundle's cached media. A completed bundle can still be rewritten/rendered offline; new extraction or ASR may require reacquisition.

## Expected results and limits

The live sample test produced 21 frame occurrences with default full-frame comparison and 603 normalized caption segments without unknown-token markers. The legacy import preserved all 18 supplied images. These are different detection profiles, not an assertion that either count is ground truth. ROI, threshold, sampling and cooldown affect results. Blank frames are flagged; automatic intro/outro classification and stable-transition selection remain refinements.

The ASR path produced 121 segments using tiny.en on the full sample. These segment boundaries need not match YouTube captions. Structural rewrite exchange was tested with an isolated model server; no real hosted model, credentials or user semantic acceptance was assumed.

Failures return nonzero: invalid arguments/configuration 2, missing doctor dependencies 3, acquisition failure 4, partial acquisition 5, preparation/rewrite/render validation 6, cancellation 130. Completed evidence is retained. A `.lock` directory protects acquisition; after an uncatchable kill, confirm no process is active before removing the bundle's stale `.lock` directory. Only the local macOS arm64 environment has been exercised; clean-machine redistribution and release-quality benchmarks remain open.
