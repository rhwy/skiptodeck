# Stakeholder needs for the local test build

## Metadata

artifact_id: NEED-001; process_id: 2; owner: requester accountable, agent drafter; status: implementation scope authorized; version: 0.1, 1 December 2026. Sources: DISC-001 U01–U04 and U05 below. Consumers: requirements, architecture, verification and user validation.

<!-- Preserve IDs and authorization scope. Do not equate permission to implement with release-quality acceptance. -->

## Sense

**U05:** “please continue, i want to test it with all features once done and please don't forget to add scripts so that i can run it with a youtube url”.

**NEED01:** accept a YouTube URL through a runnable script. **NEED02:** deliver the two-stage workflow, including actual caption output, slide timestamps, optional generated transcription, assistant rewrite exchange and Markdown. **NEED03:** keep the no-Python constraint and preserve original evidence. **NEED04:** let the user test a completed local candidate without repeated setup questions.

## Analyse

U05 explicitly authorizes implementation and reversible local integration work. Use native companion processes for this test build. Direct HTTP model rewriting is optional and user-configured; the assistant skill remains the default editorial integration. Model downloads belong to an explicit setup command. Architecture and KPI acceptance remain distinguishable from implementation authorization.

Impact: requirements, Processes 3–10, source and scripts; CHG-002 records propagation. Claims to verify include complete downloads, timestamp continuity, caption priority, repeatable bundles and rewrite coverage.

## Respond

Implement NEED01–NEED04 and document exact commands and limitations. Tests and live evidence determine build readiness; user evaluation determines fitness for purpose. No production deployment, external publication or acceptance of unmeasured quality targets is authorized or claimed.

## U07 — presentation and distribution, 1 December 2026

The user reports focused comparison reduced their test from 60+ selections to about 50 and calls that good enough. This is acceptance of the observed focused behavior for their test, not a measured general precision/recall result. They authorize the eight-part presentation/distribution implementation in [CHG-004](changes/CHG-004.md): readable timed source Markdown, three HTML layouts/custom conversion, native application distributions, user installation, bundled `video-to-slides` skill, static distribution site, Actions and the specified origin. Pushing and actual hosted publication were not requested. Source and AI summary Markdown must always remain available independently of HTML.

## U08 — sprint closeout refinement

The user requests complete colorful CLI help/display, full Markdown documentation with a nicely formatted site version, and reframing output as themable/extensible rather than presenting three layouts as an application feature. They request at least five familiar named palettes and swapped slide/text sides. They authorize finishing this scope and pushing the sprint to the configured remote. See [CHG-005](changes/CHG-005.md). This is sprint-scope acceptance conditional on the requested refinements, not an unmeasured recognition-quality claim or a blanket signature on prior formal gates.

## U09 — deliverables, identity and online transition

The requester authorizes push/setup/online verification after refreshing GitHub authentication. The skill and tool must share the SkipToDeck name and support natural requests for slides, PDFs and conference collections. Reading files belong in the current/selected directory; temporary acquisition is removed by default, while agent evidence remains through review and explicit cleanup. Intro skipping preserves source times. A precise icon, restrained site design, founder note, inspiration credit, honest platform detection and an agent theme prompt improve the public handoff. [CHG-006](changes/CHG-006.md) traces this scope to RC17–RC22; implementation and public distribution authorization do not imply recognition-quality acceptance.
