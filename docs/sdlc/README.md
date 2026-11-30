# Sliders lifecycle register

The project follows the 14-process SDLC from the `sdlc-ai-delivery` skill. Begin with [DISC-001](../discovery.md). Source evidence and repository artifacts govern subsequent work. Research spikes support analysis and do not imply that production implementation has started.

| Process | Primary artifact | Current status |
| --- | --- | --- |
| 1 Business or Mission Analysis | [DISC-001](../discovery.md) | Discovery recorded; proposed mission measures await review |
| 2 Stakeholder Needs and Requirements Definition | Needs currently captured in DISC-001 U01–U04 and [requirements section 1](../requirements.md) | Formal needs artifact not yet established |
| 3 System Requirement Definition | [Initial requirements](../requirements.md), A01–A08, S01–S09, T01–T13, N01–N04 | Draft; interface and quality thresholds require refinement |
| 4 Architecture Definition | Future architecture artifact | Not started; native stack is a proposal |
| 5 Design Definition | Future component specifications | Not started |
| 6 System Analysis | [SA-001](06-system-analysis.md) | Discovery claims assessed with explicit limits; human verdict review pending |
| 7 Implementation | Future implementation evidence | Product not started; bounded probe source exists under spikes |
| 8 Integration | Future integrated build evidence | Not started; individual upstream smoke builds are not a Sliders integration |
| 9 Verification | Future verification evidence | Not started; discovery checks are not release verification |
| 10 Transition | Future readiness/deployment record | Not started |
| 11 Validation | Future fitness-for-purpose and KPI verdict | Not started |
| 12 Operation | Future KPI readings and incidents | Not started |
| 13 Maintenance | [CHG-001](changes/CHG-001.md) as an initial change-impact record | SDLC baseline established; no production maintenance claimed |
| 14 Disposal | Proposed RET01–RET03 in DISC-001 | Criteria drafted; no retirement decision |

## Working sequence

1. Read the upstream artifacts and [traceability matrix](traceability.md); identify the bounded process being executed.
2. Use [the artifact template](artifact-template.md) and Sense / Analyse / Respond. Preserve IDs and distinguish observed evidence from assumptions.
3. If an upstream requirement changes, enumerate downstream effects and update a change record. Do not silently change a consumer.
4. Run checks proportional to the claim. Record commands, versions, actual outcomes, and missing evidence. Follow the [evidence index](../evidence/discovery/README.md) format.
5. Prepare a concrete gate package when approval is needed. Record the human decision and its exact scope; never invent approval.

## Gate register

| Gate | Processes | Evidence still needed | Status |
| --- | --- | --- | --- |
| Define | 1–3 | Accepted mission KPIs, stakeholder needs, testable system requirements | Not ready; U03 is a positive review, not a signed gate record |
| Prove | 4–6 | Architecture, design, reviewed feasibility and quality verdicts | Not ready; native smoke evidence covers only bounded claims |
| Build | 7–9 | Product unit/integration/requirements verification evidence | Not ready |
| Deliver and run | 10–12 | Installation/readiness, fitness-for-purpose, operational KPI evidence | Not ready |
| Disposal | 14 | Retirement criteria met and human authorization | Not applicable |

Current authorized work was discovery and repository setup. The next lifecycle work is to formalize needs and requirements, settle packaging and evaluation scope, and prepare the Define package. No production architecture or implementation is being represented as approved.
