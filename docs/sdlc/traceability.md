# Sliders discovery traceability

This matrix links [DISC-001](../discovery.md) goals and constraints to existing draft requirements and [SA-001](06-system-analysis.md) evidence. It is an initial trace, not a completed verification matrix.

| Source | Derived contract | Analysis or evidence | Downstream work |
| --- | --- | --- | --- |
| U01/U02 → G01/N03 | S01–S09, T01–T13, alignment and rewrite quality | C04/C05/C07, EV07/EV08; reference sample | Annotated slide and speech fixtures; accepted K01/K02; product verification |
| U01 → G02 | A03/A04/A06, T01/T11, evidence bundle and revision contract | EV02/EV04 demonstrate acquisition only | Bundle schema, stage reuse design, AI skill integration; K03/K05 |
| U03/U04 → N01/G03 | No Python or bundled Python; native dependency inventory | C01/C05/C06, EV01/EV08/EV09 | Packaging decision Q01, clean-target installation, K04 |
| C02/RS01 | A01/A05/A07 | EV03 failed; EV04/EV05 passed | Acquisition profile, full-size verification, retries and failure fixtures |
| CF03 | T01/T03 | Pinned transcript.go source prefers automatic tracks | Explicit manual-first selector and raw-byte preservation |
| CF04/RS02 | T12 | Original English and dubbed formats observed in EV04/EV06 | Audio identity and duplicate-itag fixtures |
| RS03/RS06 | A02/S06/T13 and alignment contract | EV05/EV08 | Timeline origin, offsets, duration and tolerance policy |
| U04 → N04 | Lifecycle register, agent instructions, change propagation | Git initialization; [CHG-001](changes/CHG-001.md) | Define/Prove/Build/Deliver gate evidence as work advances |

U05 → NEED01–NEED04 → RC01–RC07 → ARCH-001/DESIGN-001 → BUILD-001 B01–B04 → V01–V08 now traces the local implementation and verification. See [the build record](07-10-local-build.md). Unsupported broad reliability, semantic quality, portability and single-executable claims remain explicitly open in SA-001; user acceptance is pending.

U06 → S10/RC02 → DESIGN-001 quadrant masks → CLI/config/comparison/cache changes → focus behavior and cache tests plus [sample evidence](../evidence/focus.json). See [CHG-003](changes/CHG-003.md) for impact and the remaining focused-detector accuracy limitation.

U07 → CHG-004 R14–R19 → REQ-001 RC08–RC13 → ARCH-001/DESIGN-001 presentation/installation/distribution extension → SA-001 C08–C10 → [DIST-001](08-distribution.md) verification and [installation guide](../distribution.md). User feedback accepts the focused result for their test; source formatting/HTML and isolated native installation are locally verified separately from six-target cross-compilation. Hosted CI, native Windows/Linux execution, first public deployment and broader extraction/transcript quality remain pending evidence.

U08 → [CHG-005](changes/CHG-005.md) R20–R22 → RC14–RC16 → ARCH-001/DESIGN-001 CLI/catalog/docsite/theme extension → SA-001 C11–C13 → [SPRINT-001](09-sprint-closeout.md). New user inputs authorize conditional sprint closeout and push; source Markdown and no-Python constraints persist. Verification distinguishes local builds/site/guide checks, cross-compilation, hosted execution and publication.

U09 → [CHG-006](changes/CHG-006.md) R23–R28 → RC17–RC22 → ARCH-001 delivery/collection/native-PDF boundary and DESIGN-001 output/skip/review contracts → C14–C16 → [DELIVERY-001](10-deliverables.md). This explicitly supersedes earlier default-retention, zero-start and no-push assumptions. Recognition-quality acceptance remains a separate human evaluation.
