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
