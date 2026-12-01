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

## U08 terminal, guide and theme design

A shared argument parser separates flags/values from the one positional source, allowing flags around it and respecting `--`. Command help walks the real flag set for complete options/defaults and appends curated command examples. Human results use labeled paths/status/stages/dependencies/themes instead of JSON; `--json` retains a single machine-readable stdout object. ANSI style is auto-detected for terminals, disabled by `NO_COLOR`/dumb terminals/redirection, or explicitly selected. Help prints to stdout, errors/progress to stderr. Published command-reference defaults omit user paths and environment-configured endpoints/models.

Themes are data plus palette CSS around shared `base.html` and `common.css`. Visual/copy partials render in chosen order; no CSS-only reordering hides a different accessibility reading order. Both orders collapse to one column on mobile. User-exported templates receive `.Layout`; no compiled extension is required to customize a starter. Standalone timestamp labels move into row metadata without duplication in the prose.

The guide has eight Markdown source pages, including generated full flag reference, and a responsive HTML documentation shell with active navigation, heading TOC, source download and code/table styles. Internal relative `.md` links become `.html` links while preserving fragments. Raw Markdown HTML is disabled. Browser and behavioral checks verify help/color/JSON, sixteen theme/layout combinations, edited export reuse and complete documentation link/anchor integrity.

## U09 delivery, skip and collections

`delivery.Workspace` distinguishes temporary and retained roots; deferred close removes only owned temporary work. Export rewrites image links into a sibling final image directory, strips local private source directories and writes a managed receipt for retained runs. Explicit cleanup verifies final paths before removal. Acquisition-only commands require retention.

Detection seeks to skip before decoding and adds the skip offset back to sampled times; preparation excludes pre-skip primary cues while retaining raw source evidence. Cache/rewrite digests prevent stale reuse. Native PDF uses measured, space-sensitive line wrapping, two columns, repeated slide images on continuation pages, local image embedding, atomic output and configurable TrueType fonts. Collection enumeration is independent of conversion; batch runs each item sequentially, records failures and emits linked Markdown/HTML indexes. CLI stdout stays one JSON result in machine mode.

The site selector uses client hints when available, never infers Apple CPU from MacIntel, and preserves manual choice. Icon geometry is asserted from SVG coordinates. All user-facing workflows and the generated reference reflect these contracts.
