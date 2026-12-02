# Sprint closeout: user experience, documentation and themes

## Metadata

artifact_id: SPRINT-001; process_id: 7–10, feedback from 11/13; owner: agent implementation/evidence, requester sprint acceptance; status: locally verified; push awaiting GitHub workflow authorization; version: 0.3.0, 1 December 2026. Sources: U08, [CHG-005](changes/CHG-005.md), RC14–RC16; consumers: sprint handoff, remote integration and operation.

<!-- Record execution evidence literally. U08 authorizes refinement and push, not a fictional hosted success or general recognition-quality acceptance. Preserve Markdown sources and the no-Python delivery constraint. -->

## Sense

Before closing the sprint, the user requests usable inline CLI help/display, a full Markdown-to-site guide, and extensible named themes with independently reversible slide/text sides. They authorize the completed result to be pushed to the configured fresh GitHub repository.

## Analyse

R20/RC14 is implemented through a shared command/help catalog and actual flag inspection, automatic/explicit terminal color and human result formatting. JSON remains separate. R21/RC15 uses eight Markdown pages, a generated/sanitized command reference with drift verification, and the native Go documentation renderer. R22/RC16 composes shared HTML/CSS with eight palettes and independent layout partial order, exporting self-contained editable starters.

Impacted sources: terminal CLI and argument parsing; presentation/catalog resources; new documentation generator/renderer and guide sources; landing-page theme preview/navigation; bundled skill instructions; version/build outputs and Pages actions. No acquisition/ASR algorithm or native runtime prerequisite changes. Source source/summary separation and image/timestamp correspondence remain in place.

## Respond

### Delivered scope

- Grouped root help, complete command options/defaults/examples and human command results, with `--color`, `NO_COLOR` and ANSI-free JSON.
- Full guide at `docs/guide/`, rendered into site `/docs/`; source downloads, active navigation, anchored TOC and complete command reference.
- Reader/Studio/Paper compatibility plus Solarized Light/Dark, Monokai, Ubuntu and GitHub; sixteen palette/layout combinations and editable export/custom-template workflow.
- Landing page describes themable/customizable output, includes both preview controls and links to theme-authoring documentation.
- Updated skill guidance, cross-platform package/site builds and current Pages actions.

### Verification and transition

Final local and hosted evidence is added below after execution. Native foreign-OS execution and public deployment are not inferred from cross-compilation or workflow files. Formal recognition-quality KPIs and pre-existing broad gates remain outside this UI/documentation sprint closeout.

### Local evidence — 1 December 2026

| Contract | Check | Observed outcome |
| --- | --- | --- |
| RC14 | CLI help/color/JSON/argument tests | Every operational command has explained options/defaults/examples. Explicit color emits ANSI; NO_COLOR/redirected auto output stays plain; JSON stays parseable even with color forced. Human results use labeled fields. Interleaved flag/source conversion succeeds; extra positionals are rejected. |
| RC15 | Generated-reference check and guide/link tests | Eight Markdown/HTML pairs, with unchanged downloadable source, working relative page/fragment links, code blocks, active navigation and automatic TOC. Command reference is generated with environment/personal defaults sanitized and CRLF-neutral checking. |
| RC16 | Palette/layout/export tests | All sixteen built-in combinations preserve occurrence/image/text/time association and Markdown; slide-right reverses actual DOM order. Exported GitHub starter edited/reused without recompilation. Standalone time metadata is not repeated as a separate prose line. |
| RC14–16 | `./scripts/test.sh` | Exit 0: behavioral tests, Go vet, generated-reference drift, shell syntax and native binary. |
| R21/R22 site | `./scripts/build-site.sh`; local HTTP/browser | Eight themes × two layouts generated; all sixteen example URLs return HTTP 200 under `/skiptodeck/`. Desktop 1440×1000/mobile 390×844 show no horizontal page overflow. Guide and gallery screenshots visually reviewed. Existing preview server was reused; a second bind attempt was refused and did not create an additional server. |
| R16/R17 regression | `./scripts/build-release.sh`; isolated install | All six targets build, twelve CLI/skill archives pass checksum/size verification. Isolated CLI/skill install/update/PATH and invalid checksum/unmanaged directory checks pass. No actual user installation was replaced. |
| Integration configuration | `actionlint`; live GitHub action-release metadata | Both workflows lint. Current Pages configure/deploy/artifact action majors checked via GitHub API and applied. Hosted execution remains separate evidence. |

See [machine-readable verification](../evidence/refinement/verification.json). Browser captures and native build outputs remain ignored local artifacts; the repository retains reproducible sources and sanitized evidence only. Public palette references are cited in the [theme-authoring guide](../guide/themes.md).

### Remote transition

The specified origin is reachable and the GitHub repository was observed public/empty. The environment-provided GitHub token is invalid; the authenticated local keyring account can access the repository over HTTPS when that environment override is removed. SSH authentication was unavailable. The final push result and any hosted run are recorded after the attempt; credentials are never written into source or remote URLs.

### Observed push outcome

Commit `77fb70d` contains the completed refinement. `git push -u origin main` reached GitHub but was rejected because the authenticated OAuth App lacks `workflow` scope for `.github/workflows/build.yml`. No remote branch or workflow run was created; the runs API returned an empty list. The user has been asked to refresh the GitHub CLI login with `workflow` scope, after which the already-authorized push can resume. Do not remove workflow files or describe this as a successful publication. Host CLI/skill reproducibility and isolated installation checks also passed for the final 0.3.0 build.

### U09 continuation supersedes the earlier authorization block

The requester refreshed GitHub authorization and explicitly authorized push/setup/online verification. U09 implementation and its test portability correction are pushed. [DELIVERY-001](10-deliverables.md) records successful native Linux/macOS/Windows CI, packaging, Pages deployment and actual public package installation. The workflow-scope rejection above remains the historical result of the earlier attempt.
