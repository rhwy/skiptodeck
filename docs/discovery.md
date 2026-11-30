# Sliders mission and implementation discovery

## Metadata

| Field | Value |
| --- | --- |
| artifact_id | DISC-001 |
| process_id | 1 — Business or Mission Analysis |
| owner | Project requester accountable for mission and KPIs; AI agent drafted the discovery |
| status | Discovery recorded; proposed KPIs and architecture choices await their lifecycle reviews |
| version | 0.2, 1 December 2026 |
| source_inputs | U01–U04 below; [initial requirements](requirements.md); [reference analysis](reference-analysis.md) |
| downstream_consumers | Processes 2 and 3; [System Analysis](sdlc/06-system-analysis.md); future Architecture Definition |

<!-- Maintenance instruction: retain source IDs, separate proposed choices from accepted constraints, and update the change-impact record when this artifact changes. Material feasibility claims require Process 6 evidence. -->

## Sense

### Received inputs

| ID | Input |
| --- | --- |
| U01 | The user wants their own CLI, with at least two parts: slide/image extraction with timestamps, and transcript rewriting based on those timestamps. Extraction and transcript download or creation are its primary work; an AI assistant should consume the output through a skill. Prefer a compiled executable over Python scripts. |
| U02 | The user judges the supplied yt-slide-mark image extraction, timestamps, and Markdown successful, but its transcript poor. The sample contains 18 images and a timestamp table. |
| U03 | “analysis and requirements sound good but are you sure you can build it in go without any dependencies on python and so on ?” |
| U04 | “ok, please investigate the options of the suitable implementation proposal. Don't forget to record this discovery in docs (step 1 sdlc), init the git repo and follow the sdlc from now” |

### Constraints

- **N01**, from U01 and U03–U04: investigate a delivered workflow with no Python runtime, bundled Python, pip, or virtual environments. yt-dlp is excluded from that candidate workflow.
- **N02**, from U01 and U04: use a compiled CLI with reusable intermediate outputs. Native companion tools and model files are allowed as a discovery assumption; one executable containing every component has not been agreed.
- **N03**, from U01–U02: preserve successful image/timestamp behavior while separating source evidence from rewritten prose.
- **N04**, from U04: use Git and traceable SDLC artifacts for subsequent work. This authorizes research and bounded feasibility probes, not a production release.

### Unresolved questions

- **Q01**: Is a distribution directory containing Sliders, FFmpeg/ffprobe, whisper-cli, and model files the desired installation experience, or must native engines be linked into Sliders?
- **Q02**: Which transcript languages and operating systems are first-release commitments? English and macOS Apple Silicon remain proposals.
- **Q03**: Should an optional CLI command call an LLM directly, in addition to the proposed assistant/skill workflow?
- **Q04**: What measured transcript-quality and usability thresholds should become release requirements after evaluation?

These do not prevent completing the authorized discovery. They affect later requirements and architecture reviews.

## Analyse

### Mission and value

**G01**, from U01–U02: turn a presentation into useful illustrated notes with a faithful explanation of what was said at each slide.

**G02**, from U01 and N01–N03: let an AI assistant acquire and revisit the original evidence without repeating downloads, frame extraction, or transcription whenever the writing changes.

**G03**, from U03–U04: make installation and invocation predictable through a compiled application and explicitly managed native dependencies.

### Proposed success measures

| ID | Goal | Measure and evidence | Initial target and status |
| --- | --- | --- | --- |
| K01 | G01 | Manually annotated slide occurrences and transition times across three contrasting talks | Candidate target: at least 95% precision/recall and 95% of matched boundaries within 2 seconds under a 1-second sampling profile without cooldown. Proposed in requirements; requires review. |
| K02 | G01 | WER, names/technical-term accuracy, and reviewed rewrite fidelity against manually corrected speech | Establish thresholds after comparing source captions and candidate ASR models. No quality acceptance claimed from this discovery. |
| K03 | G02 | Trace every source segment through alignment and rewrite coverage; repeat writing with unchanged acquisition inputs | Target: every segment accounted for; no repeated acquisition solely because writing changed. Proposed. |
| K04 | G03 | Install and run on a clean target, inspect dependencies, and exercise acquisition and ASR | Target: no installed or bundled Python; no pip/venv setup. Local restricted-PATH probes passed, but clean-target installation remains untested. |
| K05 | G02–G03 | A skill reads a saved relocatable bundle and produces reviewable notes | Target: one complete workflow using documented commands and artifacts, without extractor internals. Not implemented. |

### Options and provisional recommendation

| Area | Options investigated | Discovery result |
| --- | --- | --- |
| YouTube video and captions | Direct kkdai/youtube Go library; Lux; custom acquisition; yt-dlp baseline | kkdai v2.10.8 is the leading candidate. Metadata/captions and prefixes worked for three videos; a complete sample download failed under defaults and passed with the documented `2AMB` player parameter. Lux uses an older version of the same library and is not an independent YouTube fallback. yt-dlp conflicts with N01. |
| Independent audio acquisition | WaxTap Go library/CLI | Native build and complete original-language sample audio download passed. Useful contingency for audio; not an established replacement for video and caption acquisition. |
| Media decoding and frames | FFmpeg subprocess; linked libav libraries; GoCV/OpenCV | Start with native FFmpeg/ffprobe processes. Frame extraction, native SSIM calculation, and end-of-video decoding passed. Linking can be evaluated if Q01 demands fewer files. GoCV adds an OpenCV installation without a demonstrated initial benefit. |
| Slide selection | Go detector using decoded frames; FFmpeg scene/SSIM filters | Keep occurrence selection, ROI rules, and stable-frame policy in Go. FFmpeg decoding is proven; the actual detector and accuracy remain unimplemented. Its scene metric and SSIM variants cannot inherit the reference's threshold without calibration. |
| Local transcription | whisper-cli subprocess; whisper.cpp Go bindings through CGO | Native whisper-cli with tiny.en built and emitted timed output, including from the sample. Prefer a process adapter initially. CGO bindings can reduce executable count but require per-platform native linking; no packaging proof was performed for them. |
| Final writing | Existing AI assistant/skill; optional hosted model calls | Retain assistant-led writing as the baseline proposal. Acquisition can work independently. Integrated model calls remain Q03. |

The recommended candidate is **Go + direct native acquisition + FFmpeg/ffprobe + whisper-cli**, with model files separate. This is a feasibility-backed direction, not an approved architecture. [SA-001](sdlc/06-system-analysis.md) records the exact claims, verdicts, source snapshots, and evidence limits.

### Assumptions and conflicts

**AS01**: the first acquisition scope is public, accessible, non-live YouTube videos and local files. Private, authenticated, age-restricted, regional, and changing platform behavior need separate requirements and evidence.

**AS02**: native executables and models may be delivered together without requiring users to compile them. Their build and update process still needs design.

**CF01**: the initial requirements proposed a bundled yt-dlp executable. N01 supersedes that proposal. Python-free feasibility is now supported for a tested path, while general YouTube reliability remains open.

**CF02**: the reference sample's “slides” include a blank introduction and event outro. Preserving source intervals and optionally filtering presentation frames are separate concerns.

**CF03**: kkdai's public transcript helper prefers automatic captions, which differs from requirement T03's manual-first policy. A production adapter must select tracks explicitly and preserve original caption bytes.

**CF04**: this sample exposes multiple dubbed audio tracks and repeated itags. Selecting an audio format by quality or itag alone can choose the wrong language. The original/requested audio identity must be explicit.

### Claims and change impact

Feasibility claims **C01–C07** are assessed in SA-001. [CHG-001](sdlc/changes/CHG-001.md) lists the effect of N01 and these discoveries on the requirements, planned architecture, validation, and distribution work. [Traceability](sdlc/traceability.md) connects goals to requirements and evidence.

### Proposed reconsideration and retirement criteria

- **RET01**, G01: reconsider the solution if evaluated transcripts and rewrites cannot meet agreed fidelity thresholds without excessive manual correction.
- **RET02**, G03/N01: reconsider native YouTube acquisition if recurring platform failures make it unmaintainable under the no-Python constraint; evaluate local-file intake or a separately approved acquisition service rather than silently adding yt-dlp.
- **RET03**, G02: retire redundant integrations or the tool if an accepted replacement supplies the required evidence bundle and editing workflow at lower maintenance effort.

These are proposed business criteria, not an authorization to retire anything.

## Respond

U05 later authorized continuing to a complete local feature build and URL scripts. See [NEED-001](sdlc/02-stakeholder-needs.md) and [CHG-002](sdlc/changes/CHG-002.md); this discovery record remains the source of the original feasibility findings rather than the current implementation status.

### Decisions and outputs

- **D01**, U04/N04: initialized a local Git repository on `main`; no remote or publication was requested.
- **D02**, N01/CF01: removed bundled yt-dlp from the active implementation proposal and updated the requirement impact record.
- **D03**, G01–G03/C01–C07: retain the candidate native stack for formal requirements and architecture work; do not claim a finished product or quality acceptance.
- **D04**, U04: established an SDLC register, reusable artifact template, trace links, change record, and repository agent instructions. Future work follows the lifecycle gates.

### Checks and evidence

The [evidence index](evidence/discovery/README.md) contains reproducible commands, source pins, observed exit codes, and links to sanitized machine records. The native downloader probe is preserved in [spikes/native-discovery](../spikes/native-discovery/README.md). Media, model weights, executable builds, cookies, and disposable upstream checkouts are outside Git.

### Human approval

U03 records a positive review of the initial requirements; U04 authorizes this investigation and SDLC adoption. Proposed KPIs, packaging choices, architecture tradeoffs, and release thresholds have not received formal gate approval. No additional approval was needed to complete this authorized discovery. Define and Prove gate reviews belong to later lifecycle work.
