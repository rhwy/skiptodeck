# Local test build contract

## Metadata

artifact_id: REQ-001; process_id: 3; owner: requester accountable, agent drafter; status: test-build scope; version: 0.1, 1 December 2026. Sources: NEED-001, initial requirements A/S/T/N IDs; consumers: ARCH-001, DESIGN-001, verification.

<!-- Keep assertions testable and record unmet release criteria explicitly. -->

## Sense

Implement the existing requirements for one presentation at a time, retaining independent acquisition and editorial stages. Native tools and models are explicit dependencies. User scripts accept a URL and forward CLI options.

## Analyse

**RC01:** acquire complete video and requested manual-first captions, preserving response bytes and provenance; use original audio for ASR. **RC02:** decode frames, compare against the last accepted frame, expose ROI/sampling/threshold/cooldown and save ordered occurrence intervals/images. **RC03:** import SRT/VTT and legacy slide TSV/images; preserve clip offsets. **RC04:** maximum-overlap ownership with earlier tie-breaking; every segment appears once as primary, with context in adjacent units. **RC05:** stale/missing/duplicate rewrite references fail validation; render reads validated source revisions. **RC06:** repeated writing does not repeat acquisition; partial results survive failures. **RC07:** scripts build, inspect dependencies, explicitly set up local ASR, and run a URL.

Use the larger of available source duration and transcript end for the evidence timeline, retain probed media durations/start offsets separately, and warn on differences over 1 second. Do not stretch text/audio. First-frame occurrence starts at zero; detection times are sampling estimates. For imported legacy slides use their rounded starts without inventing capture precision.

U06/S10 extends RC02 with four `--focus` quadrant presets. Each compares half the width by half the height, keeps full-frame images and is mutually exclusive with explicit include/exclude flags. Changing focus invalidates the slide-selection cache key; unchanged transcript acquisition remains reusable. See [CHG-003](changes/CHG-003.md).

## Respond

Unit/integration checks judge RC01–RC07. The three-talk slide precision/recall, agreed WER/term thresholds, clean-machine redistribution and human semantic fidelity remain release/user-validation criteria, not automatic claims of this local build. Direct model HTTP calls are opt-in and require a configured endpoint/model; extraction never calls a model endpoint.

## U07 presentation/distribution contract

[CHG-004](changes/CHG-004.md) defines R14–R19. **RC08 / R14:** successful source/edited rendering always writes `derived/transcript.md`, with complete source cues in chronological timed paragraphs, and retains basic `notes.md` without AI. **RC09 / R15:** `html FILE.md` accepts heading-led or image-led timestamped Markdown; Reader/Studio/Paper use desktop slide-left/text-right rows and mobile stacking. Local raster images embed by default; custom Go HTML template paths and exported starters are supported. Conversion never overwrites its Markdown input.

**RC10 / R16:** build six explicit macOS/Linux/Windows amd64/arm64 targets with CGO disabled. Keep native external dependencies explicit. **RC11 / R17:** produce CLI and platform-specific bundled skill archives with executable permissions, notices, deterministic metadata and verified SHA-256. Install into user-selected directories, default user bin/skills locations, configure PATH through platform installers, and support managed upgrades. **RC12 / R18:** static build includes real examples, both distribution families and relative URLs; CI defines native checks, build artifacts, Pages deployment and tagged releases. **RC13 / R19:** configure the specified remote without pushing.

Verification must distinguish cross-built executable formats from native OS execution, isolated installation from clean-machine testing, and configured workflows from successful hosted runs. User-authored custom templates are trusted inputs; remote images remain remote and are never fetched implicitly.

## U08 help, documentation and themes

**RC14 / R20:** root and per-command help are multiline, describe every actual flag/default and include practical examples; human command results are readable, with terminal colors controlled by `--color auto|always|never` and `NO_COLOR`. Redirected auto output and all JSON stdout remain ANSI-free. Commands accept source/options in either order; invalid argument counts are rejected.

**RC15 / R21:** publish a full Markdown guide and a static formatted version with navigation, heading anchors, code blocks, source downloads and valid internal links. Generate the committed command reference from the actual flag/help definitions with no personal environment defaults; a check detects stale reference content. The site links to documentation and explains custom theme creation end to end.

**RC16 / R22:** retain three existing theme names and add Solarized Light/Dark, Monokai, Ubuntu and GitHub inspired palettes. Each of eight built-ins supports `slides-left` and `slides-right` independently of color. Reversed layout changes both DOM and visual reading order, including mobile/print. Exported self-contained starters preserve layout support and can be edited without recompilation. Markdown, occurrence order, image/text association and source timestamps remain invariant. See [CHG-005](changes/CHG-005.md).

## U09 deliverable-first contract — 0.4.0

**RC17 / R23:** tool and installed skill share `skiptodeck`; descriptions and implicit-invocation metadata cover video-to-slides/PDF/folder/playlist requests. Package and installer paths agree, with managed legacy-name migration.

**RC18 / R24:** `--skip SECONDS` starts frame detection at that absolute source time and excludes earlier primary cues from final prose. Raw cues remain intact; cache/rewrite identities include skip, timestamps never restart at zero. Skip must be finite, nonnegative, within duration and incompatible with imported slides. This qualifies RC02's original first-frame-at-zero rule.

**RC19 / R25:** ordinary complete runs acquire in an owned system-temp workspace and remove it on every exit. Final Markdown, source Markdown, HTML and images go to the requested/current directory, with optional PDF. `--keep-output` retains the managed bundle under destination/output; partial acquisition requires retention. `clean-output` refuses unmanaged roots or missing exported documents and never removes exported finals/source media. Agents retain through review, offer adjustments and clean once accepted/discarded unless explicitly asked to retain. This supersedes RC06's implicit retention default, while retained runs preserve its resumable evidence behavior.

**RC20 / R26:** `pdf FILE.md` and `--pdf` produce native Go PDF, alongside Markdown/HTML, with local raster images, embedded font, source links, page bounds and pagination. Named palette/column order are honored; arbitrary browser CSS is not promised. Missing glyphs produce a diagnostic and an explicit font option.

**RC21 / R27:** native folder/public-playlist enumeration and batch conversion preserve order/per-video errors, produce a local Markdown/HTML reading index and do not imply public hosting. Agent instructions support source-grounded summaries of collections.

**RC22 / R28:** precise equal-square icon with 20% offset and centered solid play triangle; editable platform detection with explicit unknown-CPU fallback; corrected founder note, inspiration credit, agent theme prompt, minimalist site and a single approved real video example using top-left/skip 20. Push/Pages setup/online verification are authorized, superseding RC13's earlier no-push limit. See [CHG-006](changes/CHG-006.md).
