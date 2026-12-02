# Deliverable-first workflows and public transition

artifact_id: DELIVERY-001; process_id: 7–10, feedback from 11/13; owner: agent implementation/evidence, requester fitness review; version: 0.4.0, 1 December 2026; status: locally/hosted verified and publicly distributed; user fitness review pending. Sources: U09, CHG-006, RC17–RC22. Consumers: delivery handoff, user guide, hosted readiness.

## Sense

U09 authorizes the named skill, precise icon/site redesign, absolute intro skip, temporary acquisition, retained agent review/cleanup, native PDF, collection workflows, example cleanup and GitHub push/setup after authentication refresh.

## Analyse

The implementation updates CLI/config/cache/preparation, delivery and PDF boundaries, collection enumeration/batching, embedded skill/installers/archive identity, public guide/static site and build checks. The application remains a CGO-disabled Go binary, with native FFmpeg/ffprobe and optional whisper.cpp/weights as explicit external dependencies. PDF needs neither Python nor browser. Missing glyphs are reported; custom HTML/CSS is not interpreted as PDF layout.

## Respond

Local evidence covers system-temp cleanup on normal runs; retained exact-time skip/reuse and receipt cleanup preserving final artifacts; unmanaged/missing-final cleanup refusal; recursive folder conversion/indexing; playlist order/deduplication with deterministic fixtures; native PDF Unicode/pagination and space-sensitive wrapping; identical geometric icons; existing help/theme/format/install contracts.

The approved live URL, with top-left focus and skip 20, produced 34 slide occurrences, first source time 20 seconds, 1,265 raw caption segments and a 2,673.280-second source duration. This is a smoke result, not annotated slide accuracy or transcript-quality acceptance. Markdown, source Markdown, HTML, images and native PDF were exported. PDF pages were rasterized and visually inspected; Poppler text bounds were checked. Older test video URLs are redacted from current tracked material; historical outcomes are not relabeled as this new sample.

Final build/install/browser and hosted results are appended after execution. See [machine-readable evidence](../evidence/delivery/verification.json). No formal recognition-quality or clean-machine gate is inferred from package builds.

### Local final checks

`./scripts/test.sh`, six-target release build, twelve-archive checksum/size audit, isolated native install/update/legacy-name migration and host CLI/skill reproducibility pass. The unified skill validates. Site generation produces sixteen examples and the complete guide. Browser checks at 1440px and 390px confirm the new layout, no page overflow, theme-authoring prompt and both archive links. Platform cases include client-hint macOS/Windows, Linux arm64, unknown Mac CPU, mobile and persisted manual choice. The final approved PDF has 32 A4 pages; all extracted words stay within the right margin (maximum xMax 558.691pt against 559.28pt). Source wording is deliberately unedited in the basic result.

### First hosted run and portability corrections

The first push (`db862b7`) succeeded and Pages was configured with `build_type=workflow`. Run [46716174662](https://github.com/rhwy/skiptodeck/actions/runs/46716174662) passed Linux/macOS native verification/installation. Windows ran the new extraction/delivery/PDF code but exposed two test assumptions: relative paths cannot cross checkout/temp drive letters, and the runner's PDF text extractor needs an explicit UTF-8 output encoding. The relative-path fixture now runs from its bundle parent and PDF verification requests UTF-8. These checks are retained rather than skipped. Deployment was correctly withheld after the failed job; rerun evidence follows.

### Successful hosted and public transition

Code commit `14302cc` passes [run 46716732585](https://github.com/rhwy/skiptodeck/actions/runs/46716732585): Linux, macOS and Windows native tests and installers, six-target packaging and Pages deployment all succeed (completed 1 December 2026, 18:44 UTC). The site is configured with workflow publishing and enforced HTTPS at [rhwy.github.io/skiptodeck](https://rhwy.github.io/skiptodeck/).

On 2 December 2026, public browser/HTTP checks returned 200 for all twelve archive URLs, sixteen theme/layout examples and eight guide pages. The public manifest reports 0.4.0. The theme-agent prompt anchor resolves. Both public CLI and skill packages were downloaded, checksum-verified, installed into owned temporary directories and executed successfully as 0.4.0; those test directories were then removed. The local preview process was stopped after online verification.

This closes the authorized functional/publication scope. No tagged GitHub Release was created; downloads are served directly by Pages. Broad recognition-quality benchmarks, clean-machine qualification, macOS signing and live-playlist reliability remain separate evidence limits. The approved example’s retained bundle remains available for user review alongside final files.
