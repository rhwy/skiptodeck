# Local feature build and verification record

## Metadata

artifact_id: BUILD-001; process_id: 7–10, with Process 11 handoff; owner: engineering draft, requester owns acceptance; status: local user-test candidate; version: 0.1.0, 1 December 2026. Sources: NEED-001 U05, REQ-001 RC01–RC07, ARCH-001, DESIGN-001. Consumers: user validation and maintenance.

<!-- Retain actual failing checks and subsequent fixes. Distinguish structural verification, live integration and human semantic acceptance. -->

## Sense

U05 requests completion of the feature workflow and scripts accepting a YouTube URL. Native acquisition remains pinned to kkdai v2.10.8 and discovery-tested player configuration. No Python or yt-dlp was introduced. The graph service remained unavailable during source discovery.

## Analyse

**B01, RC01:** the application preserves raw caption XML, normalizes timed cues, selects manual captions first, and supports explicit caption language/type. All selected media downloads check reported byte length, retain source identity and record original audio track. Native ASR and SRT/VTT import are independent alternatives.

**B02, RC02:** FFmpeg samples full-resolution JPEGs, Go compares 240-pixel grayscale representations using unweighted 7×7 SSIM windows against the last accepted image, and saves occurrence intervals plus diagnostics. This is not the reference's Gaussian-window SSIM. ROI/cooldown/sampling/threshold controls are exposed. Detection/capture timestamps remain estimates.

**B03, RC03–RC06:** prepared units have unique primary ownership, neighboring context and a revision digest. Rewrites require every primary segment to be classified and every rewritten segment referenced by prose. Changed images, transcripts, indexes or unit files invalidate old preparation. A standalone render test exposed a relative-path image-link failure; paths are now normalized and a regression test covers it. Repeated extraction reused verified stages.

**B04, RC07:** build/test/native-setup/run/rewrite shell scripts exercise the compiled Go binary. The setup script fetched pinned whisper.cpp source, built a CPU CLI, downloaded tiny.en explicitly, verified its published SHA-256, and wrote the model selection. No Python model conversion was used. The runtime binary does not require Go or a shell; launch scripts are convenience entry points.

### Evidence

| ID | Check | Outcome |
| --- | --- | --- |
| V01 | `./scripts/test.sh` | Go behavior and CLI tests, vet, shell syntax and CGO-disabled build pass. See `internal/pipeline/pipeline_test.go` and `cmd/sliders/main_test.go`. |
| V02 | URL script on `JNexz3Tbiu8` | Completed native acquisition, 21 frame occurrences, 603 caption segments, raw XML and source Markdown. Caption markers `<unk>` counted zero. No claim that 21 is the true slide count. |
| V03 | Repeat V02 | Slides and transcript reported reused; preparation/render reran without reacquisition. |
| V04 | Legacy slides mode | All 18 original JPEGs imported with timestamp precision retained; no slide media download required. |
| V05 | `./scripts/setup-native.sh tiny.en` then forced ASR with legacy slides | Native build and model verification passed. Full sample transcription produced 121 segments; original audio and raw engine JSON retained. |
| V06 | Isolated HTTP model fixture | Optional request/response exchange, coverage validation and final rewrite import pass without contacting a hosted provider or using credentials. Real model fidelity is not assessed by this fixture. |
| V07 | Synthetic local video and VTT | Complete offline acquisition/alignment/render/reuse works, including timed text crossing a visual boundary. |
| V08 | Behavioral edge cases | Caption priority/raw preservation, VTT/SRT offsets, unknown-marker preservation, ROI masking, overlap/tie/zero-duration ownership, unassigned speech, missing/duplicate/unknown coverage, stale sources, tampered units and relative bundle paths covered. |
| V09 | Compiled application with `PATH=/nonexistent` and explicit FFmpeg/ffprobe paths | Completed a sample run with cached slides, fresh caption acquisition, preparation and rendering. Go, Python and shell helpers were unavailable through PATH. This is runtime evidence on the existing host, not a clean-machine redistribution test. |

Live bundles are under ignored `output/`; no media, models, full captions or executable builds are committed. A small sanitized [test-build summary](../evidence/local-build.json) records counts/settings. Fresh YouTube outputs can change over time.

### Limits and pending quality evidence

Full-frame defaults produced 21 occurrences versus the supplied reference's 18; tune ROI/settings and review detections before claiming K01 precision/recall. The build flags blank frames but does not yet automatically distinguish every intro/outro or choose stable screenshots across fades. Rolling-caption normalization removes exact overlapping duplicates conservatively; ambiguous partial repeats remain for editorial review.

No clean-machine redistribution, three-talk labeled detector benchmark, agreed WER/term thresholds, real hosted-model integration, or human rewrite-fidelity acceptance is claimed. Native companion packaging, broader languages/platforms and authenticated sources remain scope decisions. Cookies integration, batch input, OCR, cropping, diarization and exports are not included. English models and local macOS arm64 were exercised.

## Respond

Patch 0.1.1 adds U06/S10 corner-focus comparison, with passing four-corner mask, native video, cache-invalidation/reuse and invalid-flag tests. The sample run used verified cached video and reused its transcript, produced 20 occurrences and retained full-frame images. See [CHG-003](changes/CHG-003.md). This extends the local test scope without closing the outstanding broader quality gates.

The local candidate is ready for user testing through [the test guide](../testing.md). The assistant skill and optional configured model adapter share the validated rewrite contract. Without either, the generated notes remain explicitly labeled as source text rather than an AI rewrite. Source evidence can be reused to improve editorial work without repeating acquisition.

Trace: U05 → NEED01–04 → RC01–RC07 → B01–B04 → V01–V09. CHG-002 enumerates affected upstream/downstream artifacts. The initial Define/Prove/Build/Deliver release gates are not falsely marked signed; user authorization covers this reversible local test implementation, and user validation remains pending.
