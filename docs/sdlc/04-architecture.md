# Local CLI architecture

## Metadata

artifact_id: ARCH-001; process_id: 4; owner: requester owns tradeoffs, agent implements local candidate; status: candidate within U05 scope; version: 0.1, 1 December 2026. Sources: REQ-001, SA-001; consumers: DESIGN-001, integration, System Analysis.

<!-- Record native dependencies and evidence limits when integrations change. -->

## Sense

Go coordinates kkdai/youtube v2.10.8, FFmpeg/ffprobe and optional whisper-cli. No Python or yt-dlp. The graph service is still unavailable, so source inspection falls back to local reads.

## Analyse

The CLI dispatches commands into a pipeline package. Acquisition writes raw captions and cached media; native decoding feeds Go image comparison; timed records feed alignment and bounded assistant units. A content digest binds slides/transcript/settings to derived artifacts. The renderer reads validated rewrites or explicitly labeled source text. An optional HTTP adapter rewrites units using a user-configured model endpoint, while a repository skill enables an assistant to write the same exchange file.

The bundle is the integration boundary. No database or service is required. Native subprocesses use argument arrays and cancellation. The downloader uses the discovery-tested player configuration, explicit language selection, complete-length verification, timeouts and retry limits. Source settings and artifact hashes govern reuse. User-requested local test execution is authorized by U05; release tradeoffs remain reviewable.

## Respond

Build the Go application with CGO disabled. Keep native ASR setup outside normal extraction. Preserve source/derived separation and partial manifests. Validate via RC01–RC07 and live sample execution before reporting the test build ready. Clean-target distribution remains outside the demonstrated architecture evidence.

## U07 architecture extension — 0.2.0

The public command is `skiptodeck`; source module/entry point names stay compatible. `internal/presentation` adds Goldmark v1.7.13 (pure Go) and three embedded `html/template` documents. It reads Markdown independently of the acquisition bundle, groups images/times/prose into ordered sections and emits offline HTML. `internal/install` copies the current executable or materializes embedded skill instructions/templates plus that executable. The installable skill is embedded via `skills/embed.go`; no external instruction files are needed beside the application to install it.

`cmd/dist` cross-compiles the six targets, packages CLI/skill archives and gathers exact compiled dependency notices. `cmd/site` assembles source static files, rendered examples, installers and all distributable assets into `dist/site`. This keeps first-push Pages downloads independent of a first tagged Release. `.github/workflows/build.yml` specifies native validation and Pages; `release.yml` specifies tagged release publication. The shell/PowerShell installers download or use local artifacts, verify checksums, invoke offline install commands and configure user PATH.

This supersedes the earlier repository-only skill/renderer boundary for distribution. FFmpeg/ffprobe and optional whisper.cpp/weights remain external. Graph indexing/search/snippets became available during this change and were used for discovery; the earlier graph-unavailable statement describes the original local candidate only. See [CHG-004](changes/CHG-004.md) and [distribution evidence](08-distribution.md).

## U08 refinement — 0.3.0

The CLI keeps a command-description/example catalog next to its actual flag definitions. The same help renderer supports terminal and Markdown output; `cmd/docgen` invokes the CLI with sanitized environment defaults, writes `docs/guide/reference.md` and checks drift. `internal/docsite` independently renders the complete ordinary Markdown guide with Goldmark, automatic heading anchors and Markdown-to-HTML link rewriting. It does not use the slide-row parser for user-guide prose.

The presentation package now composes one embedded HTML shell and shared CSS with eight small palette files/catalog entries. Existing `--template` names remain valid, with `--theme` as the clearer spelling. `Options.Layout` and document `.Layout` select physical partial order. Export resolves shared resources into one complete editable template per theme. The static site generates sixteen theme/layout examples and all guide pages from the same sources; no CDN/runtime service or new application dependency is introduced. Push/hosted results are recorded in [SPRINT-001](09-sprint-closeout.md).

## U09 delivery boundary — 0.4.0

`internal/delivery` owns temporary acquisition, atomic export and receipt-guarded cleanup. Exported Markdown/images are the reader boundary; the optional retained pipeline bundle is the agent/cache boundary. `internal/collection` uses the existing native YouTube client for public playlists and walks local folders; CLI batch orchestration isolates per-source failures and builds static indexes. No new service is required.

`internal/presentation` now uses pure-Go gopdf with embedded Go fonts for PDF pagination. It shares parsed Markdown sections with HTML and honors palette/column order, without invoking a browser. JPEGs embed directly; other supported raster formats normalize to 8-bit PNG. The font license is included in distribution notices. Native FFmpeg/ffprobe and optional whisper.cpp/weights remain external. The renamed embedded skill, installers and archive manifest all use `skiptodeck`.
