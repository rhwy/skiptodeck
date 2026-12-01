# Sliders initial requirements

Draft for product and implementation discussion, 30 November 2026.

Updated 1 December 2026 following [DISC-001](discovery.md) and [CHG-001](sdlc/changes/CHG-001.md). This remains the combined initial needs/requirements draft; formal Process 2 and Process 3 acceptance is tracked in the [SDLC register](sdlc/README.md).

U05 subsequently authorized a complete local implementation and URL launch scripts. [NEED-001](sdlc/02-stakeholder-needs.md), [REQ-001](sdlc/03-local-contract.md) and [CHG-002](sdlc/changes/CHG-002.md) define this test-build scope. [Testing instructions](testing.md) describe the implemented commands; the initial proposed CLI examples below remain design history where names differ.

Build a simple compiled CLI that turns a YouTube presentation into reusable slide images, accurate timestamps, and a timed transcript. A separate stage uses those timestamps and images to produce a faithful, readable rewrite. An AI assistant must be able to consume the intermediate output through a skill and compile the final document without repeating the expensive extraction work.

## 1. User requirements and proposed choices

The user has established these requirements:

- Use yt-slide-mark's documentation, source, and the supplied sample as the starting reference.
- Preserve the quality of slide extraction, timestamp links, and Markdown presentation demonstrated by the sample.
- Improve transcript handling substantially.
- Separate extraction and transcript acquisition from transcript rewriting, with at least two independently usable parts.
- Make extraction and transcript download or creation the CLI's primary responsibility.
- Produce output an AI assistant can use through a skill to compile the final result.
- Deliver an executable binary, preferably built in a compiled language, without a collection of Python scripts.
- **N01:** the active discovery constraint excludes a Python runtime, bundled Python, pip, and virtual environments from the delivered workflow. Native dependencies are evaluated explicitly.
- **N02:** a compiled executable with native companion tools and model files is the working packaging proposal; a single executable containing every component remains an open choice.

The following are proposed choices, subject to revision:

| Choice | Initial proposal | Reason |
| --- | --- | --- |
| Application language | Go | Suitable for a small CLI that manages files, JSON, HTTP, and native subprocesses. Rust remains a viable alternative. |
| Packaging | One Sliders executable plus explicit external tools and optional model files | Keeps the application simple without promising that media tools and speech models fit inside one file. |
| Rewriting | The AI assistant performs the rewrite; the CLI prepares its inputs, validates the returned structure, and renders Markdown | Uses the assistant already running the skill and avoids making extraction depend on an LLM account. |
| YouTube acquisition | Direct native Go adapter, initially kkdai/youtube v2.10.8 | [SA-001](sdlc/06-system-analysis.md) records successful configured sample acquisition and failed default complete reads. No Python-based fallback is allowed under N01. |
| Media decoding | FFmpeg and ffprobe executables | Provides video timestamps, sampled frames, audio conversion, and media metadata. |
| Transcript creation | Local whisper.cpp adapter with a separately installed model | Provides a compiled speech recognition option; model quality and speed need evaluation. |
| Initial release | macOS Apple Silicon first | Matches the current working environment. Linux and Windows are follow-up release candidates. |
| Initial transcript language | English first, explicit language selection in the contract | Matches the supplied sample. French and Portuguese are evaluation candidates. |

Product decisions remain open on direct AI rewriting inside the CLI and companion-tool versus native-library packaging. The proposed MVP uses assistant-led rewriting and native media/speech tools. The earlier bundled yt-dlp proposal is superseded by N01; a working Python-free acquisition path has been demonstrated, but general reliability and clean-target distribution remain unproved.

## 2. Scope and responsibilities

### Part 1: Extract slides and acquire the transcript

Accept a YouTube URL or local video file. Obtain metadata, extract or reuse slide images, and acquire a transcript from captions, an imported timed transcript, or speech recognition. Save a complete evidence bundle before any editorial rewriting.

Slide extraction and transcript acquisition must also run independently. A transcript failure must preserve successful image extraction; missing slides must not erase a downloaded transcript.

### Part 2: Prepare and rewrite by slide interval

Read a saved bundle, align transcript segments to slide intervals, and prepare bounded inputs for the AI assistant. The assistant rewrites the spoken material using the images and neighboring transcript as context. The CLI accepts the structured rewrite, checks its references and coverage, and can render a final Markdown document.

In this proposed MVP, the writing operation runs in the assistant/skill. The CLI's second part handles alignment, exchange, validation, and rendering. If direct model calls are selected later, they must use the same exchange format and remain optional for extraction.

### Beyond the MVP

Batch URLs, playlist expansion, automatic slide cropping, OCR, speaker diarization, translation, and PDF or PowerPoint export can follow. A GUI, hosted service, and video editing are outside the initial scope. The U05 test build adds an opt-in generic chat-completions HTTP rewrite adapter; it requires a user-configured endpoint/model and shares the skill's validated exchange contract. Extraction does not call it.

## 3. Acquisition requirements

| ID | Priority | Requirement |
| --- | --- | --- |
| A01 | Must | Accept standard YouTube watch and short URLs, and local video paths. Resolve a stable video ID for YouTube sources. Process one video per invocation. |
| A02 | Must | Save title, source URL or local identity, channel/uploader when known, duration, available caption tracks, and acquisition settings. Keep speaker identity separate from uploader metadata. |
| A03 | Must | Support extraction of slides only, transcript only, or both. Default to both. |
| A04 | Must | Reuse completed media and output stages when their source identity, content hashes, and relevant settings match. Changing rewrite instructions must not redownload media. |
| A05 | Must | Acquire an audio stream when speech recognition is requested or needed. A video-only download is insufficient for this path. |
| A06 | Must | Support the supplied slide directory and slides.tsv as reusable inputs so transcript work can improve the existing result without extracting images again. Require a source URL or explicit duration when the imported files cannot establish the timeline. |
| A07 | Must | Report unavailable video, missing caption track, blocked or rate-limited request, missing dependency, and speech recognition failure as distinct errors. Preserve useful partial results. |
| A08 | Should | Offer an explicit cookies-file option for sources that need the user's authenticated access. Never copy credentials into output manifests or logs. |

No playlist or batch expansion is implicit. An extractor must not remove intros, silence, or other material in a way that changes the media timeline used by captions and slide timestamps.

## 4. Slide extraction requirements

| ID | Priority | Requirement |
| --- | --- | --- |
| S01 | Must | Save ordered JPEG images with stable occurrence IDs, relative paths, and timestamps on the original video timeline. Keep full frames by default. |
| S02 | Must | Compare sampled frames against the last accepted representative frame using a documented similarity method. Record its name, version, settings, and diagnostic score. |
| S03 | Must | Expose sampling interval, similarity threshold, and cooldown. Validate values and document that sampling and cooldown can miss brief slides. |
| S04 | Must | Support repeatable include or exclude rectangles in pixels or percentages for comparison. Validate bounds and reject an empty comparison region. Keep saved-image cropping separate from comparison regions. |
| S10 | Must | Provide `--focus top-left\|top-right\|bottom-left\|bottom-right` as a convenient quadrant comparison option. Preserve full-frame saved images, record the choice and invalidate cached selection when it changes. Reject combination with explicit include/exclude regions. |
| S05 | Must | Distinguish each occurrence of a slide from its image identity. Returning to an earlier slide creates a new occurrence and time interval, even if its image is reused. |
| S06 | Must | Store each occurrence's interval start, interval end, and screenshot capture time separately. A delayed stable screenshot must not silently shift the speech alignment interval. |
| S07 | Must | Export slides.json as the authoritative timeline and slides.tsv as a human-readable diagnostic view. Preserve millisecond values in JSON. |
| S08 | Should | Prefer stable frames over fades and animation transitions. Expose detection limitations rather than claiming exact transition times from sparse samples. |
| S09 | Should | Flag likely blank, intro, outro, or speaker-only frames for review; retain them and their time coverage unless explicitly excluded from the final document. |

Initial comparison settings to evaluate against the reference are a 1-second sampling interval, SSIM threshold 0.85, and 10-second cooldown. They are compatibility candidates, not proven optimal defaults. A 10-second cooldown must be disableable for fast presentations. SSIM implementations can produce different scores, so threshold equivalence must be measured.

For fresh extraction, label timestamps as detection estimates and record the sampling configuration. For legacy import, record that the reference TSV provides one decimal place and does not establish exact slide transitions or total video duration.

## 5. Transcript acquisition and preservation

| ID | Priority | Requirement |
| --- | --- | --- |
| T01 | Must | Preserve the acquired caption file or speech recognition response before normalization or rewriting. Save timed segments as a separate normalized representation. |
| T02 | Must | Give every normalized segment an ID, text, start and end in integer milliseconds, source artifact reference, language, and acquisition provenance. Do not invent word timings or confidence scores. |
| T03 | Must | In automatic mode, prefer manual captions in the requested language, then automatic captions in that language, then configured speech recognition. Permit explicit track selection and forced speech recognition even when captions exist. |
| T04 | Must | List available languages and track types. Any translation or switch to another language requires an explicit option and must be recorded. |
| T05 | Must | Distinguish unavailable captions from transport, authentication, rate-limit, and parsing errors. Use bounded retries and retain the original error when another configured path is attempted. |
| T06 | Must | Support importing WebVTT and SRT for local media and offline operation. Record any user-supplied timeline offset. |
| T07 | Must | Create a timed transcript from audio when the selected policy needs it. At least one speech recognition backend must be functional for the MVP; local whisper.cpp is the initial candidate. |
| T08 | Must | Keep normalization conservative and recorded: decode caption markup, normalize whitespace, and handle rolling-caption overlap with timing-aware rules. Retain the original text so repeated speech is not silently removed. |
| T09 | Must | Flag suspicious text such as unknown-token markers, extensive repetition, invalid timestamps, and missing transcript coverage. Warnings must include segment IDs and times. |
| T10 | Must | Keep music, silence, inaudible speech, missing captions, and a failed acquisition distinguishable. An empty slide interval alone does not establish silence. |
| T11 | Must | Treat all punctuation and editorial changes as derived output. Preserve raw and normalized transcripts when rewriting succeeds or fails. |
| T12 | Must | Select and record the original audio track, or an explicitly requested language/dub, with its audio-track identity. Do not select solely by itag or bitrate when multiple languages exist. Keep audio and caption language choices explicit. |
| T13 | Must | Preserve original time origin through audio extraction and ASR chunks. Record and reapply clip/chunk offsets before alignment; generated timestamps local to a clip must never be treated as full-video timestamps. |

Automatic mode must not pretend that existing captions are accurate. Users must be able to compare an acquired track with a separately generated transcript and choose which one is active. Switching the active transcript invalidates alignment and rewrite artifacts but preserves prior source artifacts.

Automatic fallback follows these rules:

- Missing target-language tracks, empty tracks, or tracks that cannot be parsed after the configured attempts allow the next eligible caption track and then configured ASR. Record each failed attempt and its reason.
- Authentication, access restrictions, and transport or rate-limit failures after bounded retries remain acquisition errors. They trigger ASR only with an explicit `--asr-on-caption-error` option and accessible audio; retain the caption error in the result.
- Suspicious but valid captions produce warnings and remain the active transcript. They do not trigger an unrequested transcription run; the user or assistant can explicitly select ASR.
- If a permitted fallback needs an unconfigured engine or model, report a partial result and retain successful slides and any acquired caption artifacts.

Local transcription must work with a preinstalled model without Python setup. Model downloads must expose their size, destination, and version; the core extraction command must not unexpectedly download a large model. Hosted speech recognition can be added later with an explicit provider selection and credential configuration.

## 6. Alignment and rewriting requirements

### Deterministic alignment

All timestamps use the original video's time origin. Each occurrence covers a half-open interval `[start_ms, end_ms)`; its end is the next occurrence's start, and the final end is the known video duration. Reject duplicate or decreasing starts. Preserve introductory or trailing speech even when a frame is excluded from presentation.

Retain source metadata duration, probed stream durations, and stream start offsets separately. The sample discovery found slightly different audio, video, and metadata durations. Process 3/design must define the canonical end-of-video policy and accepted tolerance before timeline verification; never silently stretch captions or audio to make durations equal.

For each normalized segment, record every slide interval it overlaps and the overlap duration. Give it exactly one primary owner: the interval with the largest overlap, breaking ties in favor of the earlier interval. A zero-duration cue belongs to the interval containing its start. Reject or explicitly flag out-of-range cues; never silently drop them.

A segment crossing a slide boundary remains intact unless genuine word timings permit a justified split. Include it as context for both intervals while identifying its primary owner, so the final prose does not repeat the same speech. If no slide covers a segment, retain it in an explicit unassigned section.

### Inputs for the AI assistant

Each prepared slide unit must contain the slide occurrence ID, interval, image path, primary segment IDs and text, overlapping context IDs, and a configurable neighboring transcript window. It must identify context that is supplied only for understanding. Include video title, language, relevant warnings, and any supplied terminology glossary.

Speech without a covering slide uses an `unassigned` unit with its own unit ID and interval; its occurrence ID and image path are null. It follows the same source-reference and coverage rules. Render its prose chronologically before, between, or after slide sections under a timestamped speech section without an image.

Prepare bounded units for long talks. A long slide can have multiple units, but each primary segment must occur in exactly one unit. Unit size and neighboring context must be configurable. Images remain separate local assets that the assistant can open; a text prompt alone does not give the assistant access to image contents.

### Rewrite quality

- Produce readable prose that retains the speaker's meaning, examples, important qualifications, names, technical terms, and numbers.
- Remove fillers, stutters, and accidental repeated caption text when justified. Preserve deliberate emphasis and repetition that carries meaning.
- Use images and neighboring transcript to resolve terminology when supported. A glossary may guide spelling but must not introduce new claims.
- Mark unresolved speech as uncertain with a time reference. Removing `<unk>` markers by guessing is not an acceptable correction.
- Keep editorial summaries, translations, or added explanations separately labeled and explicitly requested. Default to a faithful rewrite in the transcript's language.
- Preserve source references for every rewritten paragraph. These references provide traceability; structural validation cannot prove semantic fidelity.
- Keep all source intervals represented. Excluding a non-content frame from final notes must not delete its associated speech.

The assistant returns structured paragraphs keyed by unit IDs and nullable occurrence IDs, with source segment IDs and uncertainty notes. A coverage list classifies every primary segment, including unassigned speech, as rewritten, non-speech, or unresolved. Non-speech classification includes a reason. The CLI rejects unknown IDs, missing coverage, duplicate primary coverage, and a rewrite tied to a different input revision. It warns on substantial omissions or extreme compression; a human or AI review must still check meaning.

## 7. Evidence bundle contract

Proposed version 1 layout:

```text
<title-slug>--<source-id>/
  manifest.json
  slides.json
  slides.tsv
  slides/
    slide_0001.jpg
    slide_0002.jpg
  transcript/
    raw/<track-or-run-id>.<vtt|srt|json>
    segments.json
  alignment.json
  assistant/
    index.json
    units/<unit-id>.json
  derived/
    rewrite.json
    notes.md
```

The manifest lists actual artifacts; a partially completed bundle need not contain later-stage files. Cached media and optional retained audio/video are separately identified and governed by a retention setting. Intermediate evidence must be sufficient for rewriting and rendering offline after successful acquisition; forcing a new speech recognition pass may still require cached audio or reacquisition.

| Artifact | Required information |
| --- | --- |
| manifest.json | Schema version; stable source identity; original URL; metadata; known duration; application and dependency versions; stage status and errors; settings; artifact paths and hashes; active transcript ID; revision digest. |
| slides.json | Occurrence ID; optional shared image ID; interval start/end; capture time; relative image path; detector and score; timestamp precision; review flags. |
| segments.json | Active transcript ID; requested and actual language; track type or ASR backend/model; ordered segment IDs; start/end; normalized text; raw artifact/cue reference; genuine confidence or word timings only when available. |
| alignment.json | Input revision digest; primary ownership; all overlap links; overlap durations; unassigned segments; gaps and validation warnings. |
| assistant/index.json | Input revision digest; ordered units; referenced images; unit settings; exchange format version and instructions. |
| rewrite.json | Input revision digest; writer/model metadata when available; unit IDs and nullable occurrence IDs; paragraphs and source IDs; coverage classifications; uncertainties. |

All JSON uses UTF-8. Artifact paths are relative to the bundle root. Hashes identify actual saved bytes. Version and document incompatible schema changes. The revision digest must change when slides, the active transcript, alignment settings, or rewrite preparation settings change. Compatible readers may ignore additional fields but must reject unknown major versions.

Example alignment, using a synthetic caption and the sample's rounded slide times: a segment spanning 22,500–23,500 ms overlaps occurrence 2 `[12,900, 22,900)` for 400 ms and occurrence 3 for 600 ms. Occurrence 3 owns it; occurrence 2 receives context. Its words are not divided by estimating a character ratio.

Markdown must include title, uploader when known, source link, ordered images using relative links, clickable YouTube timestamps, and the corresponding rewritten prose. Local media uses readable timestamps without fabricated YouTube links. The assistant may compile Markdown itself; the renderer supplies a consistent fallback from validated rewrite data.

## 8. Proposed CLI interface

Names and flags below describe the intended user experience; they are not implemented commands.

```sh
# Part 1: acquire reusable evidence
sliders extract "ARCHIVED_VIDEO_URL" --out ./output
sliders extract ./talk.mp4 --transcript-source file --transcript-file ./captions.vtt --out ./output
sliders extract URL --only slides --include '25%,0%-100%,100%'
sliders extract URL --only transcript --transcript-source asr

# Reuse the supplied sample images and timestamp table
sliders extract URL --slides-from ./samples/TALK/slides --out ./output

# Part 2: prepare evidence, let the assistant write, then validate and render
sliders prepare ./output/TALK --context-seconds 15
# The AI skill reads assistant/index.json, unit files, and images,
# and writes derived/rewrite.json using the exchange contract.
sliders validate ./output/TALK --rewrite ./output/TALK/derived/rewrite.json
sliders render ./output/TALK --rewrite ./output/TALK/derived/rewrite.json

# Check executable dependencies, configuration, and available ASR models
sliders doctor --json
```

`--only` defaults to `all`; `--transcript-source` defaults to `auto` and accepts `captions`, `asr`, or `file`. A file source requires `--transcript-file`. Explicit modes must not silently switch sources. `--slides-from` requires `slides.tsv` and its referenced numbered images, validates their correspondence, and records the import's precision and provenance.

`render` must validate the supplied rewrite against the current bundle before producing output, even if a separate `validate` command previously succeeded.

All commands must provide `--help` and `--version` where applicable. Machine mode emits one JSON result to stdout; progress and diagnostics go to stderr. Commands run without interactive prompts, have bounded network timeouts, support cancellation, and identify partial results. Existing incompatible output must be rejected unless an explicit new revision or overwrite option is selected.

Proposed exit codes: `0` complete, `2` invalid arguments or schema, `3` dependency/configuration problem, `4` acquisition/transcription failure, `5` partial extraction, `6` rewrite/coverage validation failure, `130` cancellation. The JSON result must include stage status, error category, recovery guidance, and bundle path when one exists. Partial results must never appear as an unqualified success.

## 9. Reliability and distribution

- Publish a compiled Sliders executable with checksums and installation instructions. Users must not need a compiler, Python runtime, bundled Python, pip, a virtual environment, or project Python scripts.
- Report FFmpeg/ffprobe, downloader, JavaScript runtime where needed, speech engine, and model requirements in `doctor`. Optional stages should require only their own dependencies.
- Keep downloader and ASR integrations behind adapters so updates can be tested independently. Record actual versions on every run.
- Use native subprocess argument arrays and isolated working directories. Preserve useful outputs after failures and commit completed files atomically.
- Avoid holding the whole decoded video or all frames in memory. Allow inspection of stage timings, image counts, acquisition sources, and warnings.
- Resume a completed stage only after checking identity and settings; do not silently reuse stale alignment or rewrites.
- Offer explicit cache cleanup and media retention settings. Cleanup must not delete the source video supplied by the user or completed evidence artifacts.
- Allow slide extraction and transcript processing to finish independently when the other branch fails. Never let a model or rewrite failure erase acquired evidence.

The first technical spike must establish a performance baseline on named hardware and a representative talk, reporting download, decoding, detection, and transcription separately. Network speed and chosen ASR models make an unqualified end-to-end speed promise unsuitable at this stage.

## 10. Acceptance criteria

These are proposed MVP release gates, not results already demonstrated by Sliders.

| Scenario | Expected result |
| --- | --- |
| Import supplied sample slides | All 18 numbered images import without modification; TSV times retain their stated one-decimal precision; source metadata supplies or verifies total duration. No media download is needed solely for image extraction. |
| Inspect sample transcript | During fixture review, record unknown-token artifacts and empty slide sections at their displayed slide timestamps. This is manual analysis of the reference Markdown; a Markdown transcript importer is not required. Never treat it as an original timed caption file. |
| Extract a reference presentation | A manually reviewed set of substantive slide changes is detected with at least 95% recall and 95% precision, measured separately from flagged intro/outro frames. Start with the supplied talk and at least two contrasting presentations; freeze the annotations before scoring. |
| Evaluate slide timestamps | At least 95% of matched change estimates fall within 2 seconds of annotated boundaries under a 1-second sampling profile with cooldown disabled. Report the 10-second compatibility profile separately, including missed short slides. |
| Moving speaker and animated slides | ROI comparison suppresses speaker-driven false changes; results and missed animation states are reported against the annotated fixtures. |
| Select captions | Prefer the requested manual track when present; record automatic tracks explicitly; do not silently translate or select a different language. |
| Captions absent or unusable | With local ASR configured, produce a timed transcript from audio. Without the required backend/model, preserve slides and report a partial result with a useful next action. |
| Evaluate transcript quality | Compare captions and ASR on at least 3 minutes of manually corrected sample speech, including names, technical terms, numbers, and a slide boundary. Report word error rate and term accuracy separately. Before release, record model/language pass thresholds informed by the spike and verify them, with a reviewed comparison against the acquired-caption baseline. Reporting scores alone does not satisfy this gate. |
| Caption crosses a boundary | Record all overlaps, select exactly one owner using the defined rule, and expose adjacent context. Do not lose or duplicate primary segment coverage. |
| Intro, outro, empty interval | Distinguish no speech, missing captions, and an unavailable transcript; preserve speech when non-content frames are omitted from notes. |
| Rewrite the sample | Reviewed passages contain readable sentences without tool-introduced unknown tokens, preserve supported names and numbers, and mark unresolved speech rather than guessing. Every source segment has an explicit coverage classification. |
| Change active transcript or preparation settings | Reject the old rewrite as stale; recompute alignment/preparation without extracting images again. |
| Interrupt or fail a stage | Keep completed evidence, report the failed stage, and resume reusable stages without redownloading or repeating successful extraction. |
| Run through an AI skill | One extraction produces a relocatable bundle. The assistant opens images and prepared transcript units, returns a valid rewrite, and compiles or renders Markdown without accessing extractor internals. |
| Install on the first target | Run the compiled executable and documented native dependencies on a clean macOS Apple Silicon environment without Python, including bundled Python, pip or virtual environments. Inventory actual native libraries and models. Restricted-PATH discovery probes alone do not satisfy this release gate. |

The 18 sample frames are a compatibility fixture, not a universal definition of a perfect slide deck: frame 1 is blank and frame 18 is an event outro. Original video media, raw captions, and exact run settings are not included in the sample, so fresh extraction and transcript quality gates require separately acquired evaluation inputs.

The evaluation set must include original media/audio and duration, untouched timed captions with track metadata, manually corrected speech, frozen slide-boundary annotations for three contrasting talks, caption-selection and acquisition-failure fixtures, and a clean target installation environment. Include moving-speaker, animation, rapid-slide, repeated-slide, and boundary-crossing examples.

## 11. Delivery sequence and remaining decisions

1. Establish the bundle and rewrite exchange contracts, then import the existing images and obtain an untouched timed transcript for the sample.
2. Spike Go, FFmpeg sampling, the downloader, and local ASR. Compare extraction accuracy and transcript quality before fixing detector defaults and the ASR model.
3. Implement independent acquisition stages, partial results, caching, and machine-readable command output.
4. Implement deterministic alignment, assistant preparation, rewrite validation, Markdown rendering, and the consuming skill.
5. Evaluate the acceptance fixtures and publish the first compiled release.

Resolve the packaging and direct-LLM choices from section 1 before committing to those designs. Confirm additional languages and operating systems before treating them as release commitments. Follow the [SDLC register](sdlc/README.md) for needs, requirements, architecture and evidence reviews; the bundle contract and evidence-preservation requirements apply across these choices.

## 12. Evidence and references

[Reference analysis](reference-analysis.md) records the source snapshot, sample observations, known limitations, and the implementation details that motivated these requirements. The proposed product behavior above belongs to Sliders; matching every upstream default is not a requirement.

## U09 accepted implementation extension

The current executable contract is [RC17–RC22](sdlc/03-local-contract.md): `skiptodeck` skill/tool identity; absolute `--skip`; final artifacts in the current/selected directory with temporary acquisition by default and explicit retained agent review; native PDF; folder/public-playlist batch reading indexes; precise icon, honest platform detection and revised site/docs. Default temporary cleanup supersedes the earlier implicit retention requirement; `--keep-output` restores resumable evidence retention. The user authorizes push/Pages setup/online verification. These functional changes do not assert the proposed recognition-quality benchmarks above have been met.
