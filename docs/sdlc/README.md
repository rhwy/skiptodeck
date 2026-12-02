# Sliders lifecycle register

The project follows the 14-process SDLC from the `sdlc-ai-delivery` skill. Begin with [DISC-001](../discovery.md). U08 now refines the sprint with CLI help, full documentation, extensible themes and push authorization ([SPRINT-001](09-sprint-closeout.md)); U07 extended the local test build with presentation and distribution (see [CHG-004](changes/CHG-004.md) and [DIST-001](08-distribution.md)); U05 authorized the complete local test build, recorded in [NEED-001](02-stakeholder-needs.md) and [CHG-002](changes/CHG-002.md). Implementation authorization is distinct from accepting unmeasured quality or approving a production release.

| Process | Primary artifact | Current status |
| --- | --- | --- |
| 1 Business or Mission Analysis | [DISC-001](../discovery.md) | Discovery recorded; proposed mission measures await review |
| 2 Stakeholder Needs and Requirements Definition | [NEED-001](02-stakeholder-needs.md) | U05 implementation and U07 presentation/distribution scope recorded |
| 3 System Requirement Definition | [REQ-001](03-local-contract.md) and [initial requirements](../requirements.md) | RC01–RC22 defined; delivery/skip/PDF/collections and identity assertions traced |
| 4 Architecture Definition | [ARCH-001](04-architecture.md) | Native candidate and U07 presentation/distribution extension implemented |
| 5 Design Definition | [DESIGN-001](05-design.md) | Components and behavioral checks defined |
| 6 System Analysis | [SA-001](06-system-analysis.md) | Discovery claims assessed with explicit limits; human verdict review pending |
| 7 Implementation | [Local build record](07-10-local-build.md), [DIST-001](08-distribution.md) | CLI, converter, layouts, installers, bundled skill and static site implemented |
| 8 Integration | [Local build record](07-10-local-build.md), [DIST-001](08-distribution.md) | Native workflows, local installation and cross-platform packages exercised |
| 9 Verification | [Local build record](07-10-local-build.md), [DIST-001](08-distribution.md) | Local and native Linux/macOS/Windows checks pass; public package installation and browser evidence in DELIVERY-001 |
| 10 Transition | [Installation guide](../distribution.md) and [DIST-001](08-distribution.md) | CLI/skill downloads and documentation published through Pages; online installation verified |
| 11 Validation | [Local build record](07-10-local-build.md) | User accepts focused selection for their test; new presentation/distribution trial pending |
| 12 Operation | Future KPI readings and incidents | Not started |
| 13 Maintenance | [CHG-001](changes/CHG-001.md), [CHG-002](changes/CHG-002.md), [CHG-003](changes/CHG-003.md), [CHG-004](changes/CHG-004.md), [CHG-005](changes/CHG-005.md) | Focus and U07 presentation/distribution changes traced |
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

U07 presentation/distribution implementation and local verification are complete in [DIST-001](08-distribution.md). The next user trial covers the new layouts, installation and bundled summary skill. Cross-built targets and configured Actions do not replace native foreign-OS execution or a successful hosted deployment.

U08 conditional sprint closure/push authorization and R20–R22 implementation are tracked in [SPRINT-001](09-sprint-closeout.md). The full user guide is [Markdown-sourced](../guide/index.md) and rendered into the distribution site.

U09 extends processes 2–10 through R23–R28 / RC17–RC22: unified identity, absolute intro skip, temporary output by default, review/managed cleanup, native PDF, collections and the restrained site. [CHG-006](changes/CHG-006.md) records upstream scope/impact; [DELIVERY-001](10-deliverables.md) records verification and hosted transition. The requester authorizes push/setup/online checks after refreshing GitHub authentication. The earlier workflow-scope rejection remains historical evidence, superseded only by observed successful publication.

The current public handoff is 0.4.0: [site](https://rhwy.github.io/skiptodeck/), [guide](https://rhwy.github.io/skiptodeck/docs/), [hosted verification](https://github.com/rhwy/skiptodeck/actions/runs/46716732585). Processes 7–10 have bounded evidence in DELIVERY-001. Earlier gate/quality limitations remain explicit; U09 authorizes this functional distribution without inventing formal recognition-quality acceptance.
