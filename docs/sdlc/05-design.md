# Pipeline component design

## Metadata

artifact_id: DESIGN-001; process_id: 5; owner: engineering draft; status: local candidate; version: 0.1, 1 December 2026. Sources: ARCH-001/REQ-001; consumers: implementation and verification.

<!-- Update component assertions and verification evidence together when behavior changes. -->

## Sense

Stable millisecond timestamps, raw preservation, native dependencies and independent editorial reruns are required.

## Analyse

Components: typed bundle records and atomic JSON IO; YouTube/native file acquisition; caption parsing; FFmpeg/whisper adapters; grayscale local-window SSIM and ROI; maximum-overlap alignment and bounded units; rewrite validation/rendering; CLI and shell launchers. Tests focus on behavior: caption ordering/parsing, ROI isolation, repeated slides, overlap ties/unassigned speech, stale digests, missing/duplicate coverage, and isolated model HTTP exchange.

Compare small grayscale frames using 7×7 local SSIM windows; keep full-resolution JPEGs. Full frame image identity is hashed separately from occurrence identity. Sampling records requested media time without claiming frame-perfect transitions. Long slides split into bounded primary groups with neighboring context. Rewritten paragraphs reference only their unit's primary source IDs; context must never be copied as additional coverage.

For S10, translate a named focus quadrant into the existing percentage include rectangle before building the comparison mask. Persist the original preset as `settings.focus` and include it in the slide stage key. Leave the key unchanged when focus is omitted to preserve existing default cache reuse. Early validation rejects unknown corners and mixed region options. Image saving remains independent of the comparison mask.

## Respond

Implement a stage manifest with saved settings, artifacts and checksums; reuse only matching verified artifacts. Failed stages preserve earlier outputs and report partial results. CLI `run`, `extract`, `prepare`, `rewrite`, `validate`, `render`, `doctor`, `clean-cache` cover the local workflow. Credentials stay in environment variables; logs omit signed URLs. Direct rewriting validates every unit response before saving final output.
