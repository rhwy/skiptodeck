# Sliders lifecycle register

The project follows the 14-process SDLC from the `sdlc-ai-delivery` skill. Begin with [DISC-001](../discovery.md). U05 now authorizes the complete local test build, recorded in [NEED-001](02-stakeholder-needs.md) and [CHG-002](changes/CHG-002.md). Implementation authorization is distinct from accepting unmeasured quality or approving a production release.

| Process | Primary artifact | Current status |
| --- | --- | --- |
| 1 Business or Mission Analysis | [DISC-001](../discovery.md) | Discovery recorded; proposed mission measures await review |
| 2 Stakeholder Needs and Requirements Definition | [NEED-001](02-stakeholder-needs.md) | U05 local implementation scope recorded |
| 3 System Requirement Definition | [REQ-001](03-local-contract.md) and [initial requirements](../requirements.md) | Local assertions RC01–RC07 defined; release thresholds pending |
| 4 Architecture Definition | [ARCH-001](04-architecture.md) | Native local candidate implemented within U05 scope |
| 5 Design Definition | [DESIGN-001](05-design.md) | Components and behavioral checks defined |
| 6 System Analysis | [SA-001](06-system-analysis.md) | Discovery claims assessed with explicit limits; human verdict review pending |
| 7 Implementation | [Local build record](07-10-local-build.md) | Compiled CLI, scripts and skill implemented |
| 8 Integration | [Local build record](07-10-local-build.md) | Caption, ASR and imported-slide workflows exercised |
| 9 Verification | [Local build record](07-10-local-build.md) | Behavioral tests, native build and live evidence recorded; broad benchmarks open |
| 10 Transition | [Test guide](../testing.md) and [build record](07-10-local-build.md) | Local user-test handoff ready; redistribution not qualified |
| 11 Validation | [Local build record](07-10-local-build.md) | Awaiting the user's fitness-for-purpose evaluation |
| 12 Operation | Future KPI readings and incidents | Not started |
| 13 Maintenance | [CHG-001](changes/CHG-001.md), [CHG-002](changes/CHG-002.md), [CHG-003](changes/CHG-003.md) | Local changes traced; corner focus implemented after U06 user feedback |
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

U05 authorizes the local implementation/test handoff while formal release gates remain pending. The next evidence is the user's trial of the complete workflow, followed by any requirement/design changes and the outstanding accuracy and clean-install benchmarks. No production transition or unmeasured quality acceptance is claimed.
