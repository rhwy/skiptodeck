# Presentation and distribution verification

## Metadata

artifact_id: DIST-001; process_id: 7–10, feedback into 11/13; owner: agent implementation/evidence, requester product acceptance; status: locally verified, hosted execution pending; version: 0.2.0, 1 December 2026. Sources: U07, [CHG-004](changes/CHG-004.md), REQ-001 RC08–RC13; consumers: installation handoff, CI, user validation.

<!-- Preserve evidence limits: building a target is not executing it; a workflow file is not a successful hosted deployment. Do not treat source transcript formatting as improved recognition accuracy. -->

## Sense

The user requests a clean runnable product and two installation families (CLI and bundled assistant skill), plus offline presentation output, scripts, GitHub Pages and Actions. They accept the observed focused slide result for their test. Existing samples must remain unchanged, media/binaries/models stay outside Git, and no Python runtime may enter the delivered workflow.

## Analyse

R14–R19 map to RC08–RC13. Goldmark v1.7.13 enables native Markdown parsing/rendering; embedded templates/instructions keep each target application to one executable. The CLI and skill share that executable; distribution archives additionally contain human-readable installation/license material. Go standard-library archive/image utilities build packages/examples without a Node or Python build dependency. Video engines/models remain explicit separate native dependencies.

The site includes actual archives, checksum/manifest files and installers so a Pages build can distribute both families without waiting for a tag. All URLs are relative to the project path. Source Markdown and AI summary output are intentionally separate, and local images embed in HTML by default.

## Respond

### Artifacts

- Source renderer, converter, three embedded HTML layouts, custom-template export and HTML command.
- Native CLI/skill install commands; POSIX/PowerShell installers; build/skill/site scripts.
- `skills/video-to-slides/`, with the packaged target binary added during builds, agent metadata and summary/HTML workflow.
- `site/` and `cmd/site`; generated outputs in ignored `dist/site` and `dist/releases`.
- Build/native-check/Pages workflow and tagged release workflow.
- [User build/install guide](../distribution.md), updated contracts/architecture/design/analysis and [machine-readable evidence](../evidence/distribution/verification.json).

### Verification observed on macOS arm64, Go 1.26.1

| Check | Command / method | Outcome |
| --- | --- | --- |
| RC08/09 | `./scripts/test.sh` | Exit 0: unit/integration tests, vet, shell syntax and native binary. Tests include timed source retention after edited rendering; section/image/time association; all layouts; raw HTML/unsafe image rejection; custom templates; embedding/rebasing; source-overwrite refusal. |
| RC10/11 | `./scripts/build-release.sh` | Exit 0: six targets, twelve archives, manifest/checksums. Parsed executable headers confirm expected CPUs/formats; Linux ELF has no dynamic interpreter. Foreign binaries were not executed locally. |
| Archive correctness | SHA-256/size recomputation for every manifest entry; archive unit test | 12/12 hashes/sizes match. Deterministic metadata and executable file modes pass. Exact Go/dependency notices are packaged. |
| Reproducibility | Repeat `--targets darwin/arm64 --out dist/repro`; compare with full-build assets | Both host CLI and skill archives byte-identical. This is a bounded compiler/source/target check, not a proof across arbitrary toolchains. |
| Installation | `./scripts/test-install.sh dist/releases` | Exit 0: CLI and skill execute from isolated destinations; managed upgrades and idempotent PATH profile; profile resolves installed command; path with spaces; unmanaged-directory refusal; corrupted-checksum rejection. Actual user PATH/skills were not changed. |
| Skill format | System skill `quick_validate.py skills/video-to-slides` | Valid. This optional development check used the host's Python; no Python is used by the product, its build scripts, installers, packaged skill or site generator. |
| Real sample | `./scripts/run-youtube.sh 'https://www.youtube.com/watch?v=JNexz3Tbiu8' --focus top-right --json` | Exit 0: 20 reused slide occurrences, 603 caption segments, fresh source Markdown/notes and Reader HTML. Studio/Paper conversion also exits 0. Existing trailing transcript-gap warning retained (1178703–1196000 ms). |
| RC12 static site | `./scripts/build-site.sh`, local HTTP server under `/skiptodeck/` | Exit 0. Manifest contains both families for six targets; all 12 downloads return HTTP 200. Actual converter-generated examples exist for each layout. |
| Browser | Playwright desktop 1440×1000/mobile 390×844 | No horizontal overflow; Reader/Studio/Paper switching and Windows ARM64 download/PowerShell-command mapping checked. Screenshots visually reviewed in ignored `output/playwright/`. |
| Workflows | `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.7 ...` | Exit 0 for both workflow files. Hosted runs remain pending. |
| RC13 | `git remote -v` | Origin matches the requested GitHub URL. No push performed. |

Early verification caught a test timestamp-format assumption (`0:00` is the established format) and a notice collector trying to open modules absent from the compiled dependency graph. These were corrected before successful checks. Homebrew's relocated Go license is handled as well. A browser file-URL restriction prevented direct file navigation; HTML/association tests and HTTP-served generated examples provided the browser checks. No failed check is treated as passed evidence.

### Transition and remaining validation

The local artifacts are ready to try using [the install guide](../distribution.md). Before a first Pages deployment, the repository owner selects GitHub Actions as the Pages publishing source; the workflow runs on a future push/manual run on `main`. Tagged releases are configured but have not been published. The three-platform native CI jobs, clean-machine checks, macOS signing/notarization and broader accuracy/semantic acceptance are pending. Existing formal SDLC gates remain unsigned; no new permission is needed for the completed local work and no public-release gate is inferred.
