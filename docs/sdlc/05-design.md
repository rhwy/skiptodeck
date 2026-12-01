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

## U07 presentation and packaging design

Raw rendering groups whole primary cues at a 20-second span, 65-word boundary or 1.5-second gap, collapses whitespace, escapes Markdown controls and labels each paragraph with its first cue's time. This is formatting rather than speech correction. Source Markdown is written separately before edited notes. Existing overlap ownership and cue JSON retain their earlier semantics.

The converter uses Goldmark's AST and safe default HTML rendering. H2 or timestamped headings define rows; image-led paragraphs also begin rows. H3 subsections stay in a row unless timestamped. Images are moved to the visual column; source order is preserved and speech-only rows are explicit. Title/intro and timestamp links are retained. The HTML templates contain no external fonts, scripts or styles. Local raster images embed after MIME/size checks; linked-image mode rebases paths relative to the output location. Output is written via a temporary file, and input/output aliases are rejected. Arbitrary custom templates are trusted presentation code.

Packaging fixes archive timestamps/order/permissions, disables CGO and strips source/build paths. The two build families share the same target binary. Installation uses temporary files/directories and a managed-skill marker, refusing to replace an unrecognized skill directory. Skill instructions require a separate labeled `summary.md` and corresponding HTML, preserving original source Markdown. The static site uses original demonstration diagrams and the actual converter for all three previews. Its download manifest selects the platform and both package families.

Behavioral verification covers source retention/timing, Markdown association and safe markup, custom templates, image embedding/rebasing, deterministic archive metadata/permissions, and isolated installation/update/checksum refusal. Integration evidence and native/hosted limits are in [DIST-001](08-distribution.md).
