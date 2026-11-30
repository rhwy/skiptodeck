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
