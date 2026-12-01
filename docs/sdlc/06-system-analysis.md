# Sliders native implementation feasibility

## Metadata

| Field | Value |
| --- | --- |
| artifact_id | SA-001 |
| process_id | 6 — System Analysis |
| owner | Architecture/engineering review responsibility pending assignment; AI agent performed discovery checks |
| status | Bounded discovery verdicts recorded; architecture and release approval pending |
| version | 0.1, 1 December 2026 |
| source_inputs | [DISC-001](../discovery.md), N01–N04, G01–G03; [requirements](../requirements.md) |
| downstream_consumers | Future architecture/design; verification planning; transition and packaging |

<!-- Maintenance instruction: retain failed evidence alongside successes. Never promote a build, prefix read, synthetic example, or transcript without ground truth into a general reliability or quality verdict. Reassess claims when dependency versions or source requirements change. -->

## Sense

### Received inputs and constraints

Investigate the no-Python compiled proposal authorized by DISC-001 U04. The sample video is `JNexz3Tbiu8`. Available host: Darwin arm64, Go 1.26.1, FFmpeg/ffprobe 8.0.1, CMake and Apple C/C++ toolchains. whisper-cli was not initially installed; it was built in a disposable directory.

Source snapshots and dependencies are pinned in the [evidence index](../evidence/discovery/README.md). The graph service returned `Transport closed` on indexing attempts, so source inspection used the pinned local checkouts. No user cookies, credentials, PO-token services, or authenticated browser session were used.

### Unresolved questions

DISC-001 Q01–Q04 remain open. No clean-machine packaging run, multi-platform distribution, complete slide detector, manually scored transcript benchmark, or final AI skill workflow exists yet.

## Analyse

### Claims and verdicts

| ID | Claim and source | Method and evidence | Verdict and boundary |
| --- | --- | --- | --- |
| C01 | Go can acquire metadata and timed captions without an installed Python/Node executable; N01/G03 | CGO-disabled probe, `PATH=/nonexistent`, three public video IDs; EV01–EV02 | Supported for the three observed requests. kkdai/youtube v2.10.8 supplies an embedded Go JS engine. This does not establish access to arbitrary videos or future platform stability. |
| C02 | Native Go acquisition can deliver complete usable sample media; A01/A05 | Default full read failed; `PlayerParams="2AMB"` full read passed with matching reported byte lengths; ffprobe, frame extraction and tail decode; EV03–EV05/EV07 | Supported with the tested parameter/profile for this sample. Default reliability is contradicted by HTTP 403 after a video prefix and a failed audio attempt. Pin and expose profile/configuration choices; never silently accept truncated files. |
| C03 | WaxTap offers an independent native audio path; A05 | CGO-disabled CLI, restricted PATH, metadata and complete original English audio download; EV06 | Supported for sample audio. Not an established video or caption fallback; full required workflow and transitive dependency/update review remain outstanding. |
| C04 | Decoding, frame extraction and similarity calculation can avoid Python; S01/S02 | FFmpeg extracted a 1280×720 JPEG at 160.2 seconds, decoded near the end, and calculated SSIM on reference frames 6 and 7; EV07 | Primitive operations supported. Automatic slide selection, ROI/stability rules, timestamp accuracy, precision/recall and long-video performance are unproved. |
| C05 | Local timestamped speech recognition can avoid Python; T07 | Built whisper-cli with native libraries; ran tiny.en on JFK fixture and a 60-second sample excerpt under restricted PATH; EV08 | Supported for native inference and timed output. Five sample segments and zero unknown markers are structural observations, not a fidelity verdict. Model/language selection remains open. |
| C06 | A Python-free distribution is deliverable; N01/N02/K04 | Native binary inspection and restricted-PATH runs; EV01/EV08/EV09 | Feasible candidate supported; release packaging unproved. The host already has OS frameworks and Homebrew FFmpeg dependencies. A single executable with every engine included has not been built. |
| C07 | The new workflow fixes the sample's transcript quality; G01/K02 | Current caption fetch returned 603 English segments with zero `<unk>` markers; existing sample Markdown contains 293; EV04 plus reference analysis | Quality improvement unproved. Acquisition and reconstruction differ across runs; no controlled replay or manually corrected reference was used. Do not claim the punctuation model as a confirmed root cause. |

### Acquisition option comparison

**OPT01 — direct kkdai/youtube v2.10.8.** Leading video/caption candidate. The probe builds with CGO disabled and requires no external JS runtime on the tested path. Its public caption helper prefers automatic tracks, so Sliders must implement manual-first track choice and preservation of the untouched HTTP response itself. Its default full sample read failed despite successful prefixes. The documented `2AMB` parameter succeeded without changing to Python. Profile changes must be recorded with the source version and compared in repeatable evaluation.

**OPT02 — Lux.** Its YouTube extractor imports kkdai/youtube, pinned to v2.10.5 in the inspected source. It adds a multi-site downloader abstraction and dependencies while retaining the same core YouTube dependency. Source-inspected only; not live-tested here because it would not independently establish a fallback. Not preferred for the initial YouTube-only scope.

**OPT03 — WaxTap.** A separate Go audio acquisition implementation, built here with CGO disabled. Sample metadata used its VISIONOS client and the original English audio downloaded successfully. The output was not byte-identical to the source stream: it reported 17,095,532 source bytes, 17,100,658 output bytes, and no transcoding/cutting. ffprobe reported 1195.669333 seconds. Any integration must preserve the original timeline and report container changes instead of treating output hash or duration as source identity. No external token/session sidecars were configured in this check.

**OPT04 — custom YouTube acquisition.** Possible in Go but adds player parsing, signature handling, captions, error classification, audio-language selection, and ongoing platform maintenance. No evidence that this is a better initial investment than adapting OPT01. Keep a narrow adapter boundary rather than a bespoke implementation by default.

**OPT05 — yt-dlp.** Excluded by N01, including standalone packaged builds. It remains a reference tool, not an implicit runtime fallback.

### Native media and ASR integration options

**OPT06 — native subprocess adapters.** Preferred initial direction: Go coordinates FFmpeg/ffprobe and whisper-cli using argument arrays. Native tools and models can be versioned separately, failures isolated by stage, and the Go core built without CGO. A release must package or document the exact native tools and their libraries; the current Homebrew installation does not demonstrate portability.

**OPT07 — native library linking.** libav libraries and whisper.cpp Go bindings can reduce companion executable count. The inspected whisper Go bindings use `import "C"` and platform-specific linker flags. This introduces CGO and platform build matrices, not Python, and needs a dedicated packaging spike if Q01 chooses this route. No such linking build was performed.

**OPT08 — GoCV/OpenCV.** A Python-free native computer-vision option, but it requires OpenCV and native build/link management. No initial function was identified that requires that additional stack beyond FFmpeg plus Go image comparison. Source/docs-inspected only.

**OPT09 — Go slide selection.** Implement the sampling/occurrence state machine, ROI, similarity and stability policy in Go, reading decoded frames from FFmpeg. This keeps detection decisions auditable and avoids requiring the Python OpenCV package. A scene-change filter is a useful baseline but does not directly implement comparison against the last accepted representative. FFmpeg's measured color SSIM `All=0.880901` and luma `Y=0.830255` on frames 6/7 illustrate why a single inherited 0.85 threshold is ambiguous.

### Risks and assumptions

| ID | Risk or assumption | Required follow-up |
| --- | --- | --- |
| RS01 | YouTube profile/player behavior changes; defaults already failed on complete reads | Repeat full-file checks across annotated presentations and document selected profile, retries, limits, and error categories. |
| RS02 | Dubbed tracks and duplicate itags can choose unintended audio | Select and record original/requested language and audio-track ID; test ambiguity explicitly. |
| RS03 | Media durations differ: metadata 1196s, video 1195.627767s, AAC audio 1195.711565s | Preserve original time origin, probe offsets and durations, define final timeline/tolerance policy in requirements/design. |
| RS04 | Clean deployment and native redistribution have not been established | Build a chosen FFmpeg configuration, inspect its libraries/notices, and test a release directory on a clean target. The installed FFmpeg build enables GPL components. |
| RS05 | Tiny English model smoke does not prove technical-talk fidelity or multilingual quality | Benchmark candidate models against manually corrected speech and agree K02 thresholds. Keep optional conversion tooling outside the user's runtime workflow. |
| RS06 | A chunked transcript or extracted audio clip can reset timestamps | Preserve and reapply the clip offset, such as 12,900 ms in EV08, before alignment. |
| RS07 | A restricted PATH is not a clean OS/process audit | Retain source/dependency review and native-link inspection; perform clean-target installation before K04 acceptance. |

### Impact assessment

N01 supersedes the bundled-downloader proposal. C02/RS01 affect A01/A07 and future acquisition design. CF03 affects T01/T03. RS02 and RS06 add T12/T13. RS03 affects A02, S06 and the alignment timeline contract. C06/RS04 affect distribution and K04. [CHG-001](changes/CHG-001.md) records the full affected set, including artifacts not yet created.

## Respond

**C08**, U06/S10: quadrant focus isolates comparison from outside motion on controlled fixtures for all four corners. A synthetic video detected 3 occurrences in full-frame mode and 2 in top-right mode, excluding the speaker-only change while preserving full-size JPEGs. The sample produced 20 occurrences with top-right focus versus 21 in the earlier full-frame run; there is no annotated accuracy verdict. [CHG-003](changes/CHG-003.md) records the analysis and [focus evidence](../evidence/focus.json) the observed integration result.

For U05's later implementation, [BUILD-001](07-10-local-build.md) now records integrated native caption/ASR acquisition, automatic frame extraction, legacy import, reuse, preparation and rendering, plus structural model-exchange tests. These support local functional integration beyond the earlier bounded probes. C07 transcript fidelity, broad downloader reliability, quantified detector accuracy and clean-target packaging remain unproved; the local build does not automatically close those quality claims.

### Decisions and outputs

**SA-D01**, C01–C06: recommend OPT01 + OPT06 + OPT09 as the candidate direction, with OPT03 as an audio contingency. This is a proposal for architecture review; there is no approved fallback chain yet.

**SA-D02**, C02: retain the failed default download record alongside the successful configured run. Do not use a prefix read as complete-download evidence.

**SA-D03**, C07/RS05: defer transcript-quality acceptance, ASR model choice, and detector-accuracy acceptance to measured evaluation. The original tool's exact failure cause remains unconfirmed.

### Checks and evidence

See EV01–EV10 in the [evidence index](../evidence/discovery/README.md). The probe passed `gofmt`, `go vet`, and a CGO-disabled build. These checks cover a research probe, not production Sliders requirements.

### Human approval

Discovery was authorized by U04. The analysis recommends a native path with explicit reliability and packaging limits. A Prove gate cannot yet be requested: architecture/design, broader reliability evidence, packaging proof and agreed quality results are missing. Further authorized discovery does not require an additional approval step; accepting the architecture and residual risks remains a human decision.

## U07 / SA presentation and distribution update

**C08 (R14/R15):** formatted source Markdown and embedded HTML generation are feasible inside the pure-Go application. Evidence: source-retention/timing and AST association tests, all three layouts, custom templates, raw-HTML suppression, portable local images and actual sample conversion. This does not claim improved transcript recognition accuracy; AI summaries remain a distinct authored artifact.

**C09 (R16/R17):** one application executable per target contains conversion/templates/skill installation without Python. Native engines and models are deliberately external. Six-target cross-compilation, archive metadata/checksums and macOS arm64 isolated installation are bounded evidence; native Linux/Windows and clean-machine execution remain pending hosted CI/user trials. Mac binaries are unsigned and not notarized. Reproducibility requires the same compiler, module contents, source, target and version.

**C10 (R18/R19):** static Pages-compatible distribution works locally with project-relative URLs and real downloadable artifacts; the specified origin is configured. Browser checks assess local responsiveness/download mapping, not availability of a public website. GitHub Actions files specify build/test/deploy/release behavior. A hosted run, repository Pages source setting and subsequent public deployment remain unobserved until a push. No automatic broad acquisition reliability, semantic quality or public release qualification is inferred.

See [DIST-001](08-distribution.md) for executable checks, observed outcomes and outstanding evidence. U07 propagates through REQ-001, ARCH-001, DESIGN-001, implementation, verification, transition docs, the bundled skill and distribution site.

## U08 analysis — help, documentation, theme extension and transition

**C11 / R20:** complete inline help can be generated from actual flags without a new CLI runtime dependency. Evidence requires every command help to include options/defaults/examples, explicit color/NO_COLOR/redirection checks and clean JSON stdout. Human display and argument parsing must retain automation compatibility.

**C12 / R21:** full documentation can be maintained as Markdown and compiled to static HTML using the existing native Go/Goldmark toolchain. Evidence includes a sanitized CLI-generated reference and drift check, guide page/source pairs, internal links/heading anchors, mobile layout and actual browser checks. A successful local site build is separate from public Pages availability.

**C13 / R22:** output theming and side selection can remain orthogonal while preserving content. Evidence covers all sixteen built-in combinations, exported/custom palette reuse, DOM/visual order, local-image embedding, source timestamps and Markdown immutability. Palette labels describe SkipToDeck adaptations rather than official endorsements. Familiar palette references are cited in the user guide. No claim is made that theming improves acquisition or transcript accuracy.

The user authorizes the sprint refinement and push. Hosted integration and authentication results must be recorded literally in [SPRINT-001](09-sprint-closeout.md); existing broad quality gates remain distinct from that authorization.

## U09 analysis

**C14 / R23–R25:** unified packaging, absolute skip timing and managed output lifecycle are feasible without Python. Verification must prove source preservation, final link portability, retention/reuse and cleanup refusal; checking only file existence is insufficient. Default temporary runs intentionally trade cache retention for disk cleanup.

**C15 / R26–R27:** native PDF and collection enumeration fit the compiled application. PDF is a dedicated layout, not a browser renderer; foreign-script coverage requires a suitable font. Public playlist access and YouTube acquisition remain network-dependent. Folder/batch failures must be explicit, not disguised as complete success.

**C16 / R28:** the restrained static design and honest platform selector need visual/mobile/browser checks in addition to builds. Only the approved video is used for current smoke evidence; earlier video URLs are redacted rather than attributing historical outcomes to the new sample. Hosted native verification and Pages remain claims requiring observed runs. See [DELIVERY-001](10-deliverables.md).
