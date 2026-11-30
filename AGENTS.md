# Sliders working instructions

## SDLC

Follow the `sdlc-ai-delivery` skill for future work. Start with [the lifecycle register](docs/sdlc/README.md), read the active process artifact, and preserve its stable identifiers and source links. Use the artifact template in `docs/sdlc/artifact-template.md` for new process artifacts.

Treat discovery spikes as evidence gathering, separate from production implementation. Record commands, pinned versions, observed results, limitations, and the claims they assess. Distinguish an executable building from a workflow working and from its quality meeting requirements.

When a requirement or upstream assumption changes, update the affected artifacts and traceability records. Human approval must be recorded explicitly; do not infer architecture, quality thresholds, or gate approval from encouragement. Prepare a concrete gate package before requesting a decision. Continue authorized research and reversible work without adding approval steps.

The implementation constraint is no Python runtime, bundled Python, pip, or virtual environments in the delivered workflow. U05 authorizes the local native Go test build with companion tools/model files and URL scripts; see NEED-001 and CHG-002. A single executable containing every native engine is not committed. Never reintroduce yt-dlp as a default without an explicit change to the constraint.

## Code discovery

This project uses codebase-memory-mcp. Prefer graph discovery over text search: `search_graph`, `trace_path`, `get_code_snippet`, `query_graph`, then `get_architecture`. Index an unindexed source checkout first. Fall back to `rg` and source reads for strings/configuration/non-code files, insufficient results, or a failed/unavailable graph service. Record service limitations when they affect evidence.

## Repository scope

Keep acquired media, binaries, model weights, credentials, cookies, and disposable upstream checkouts outside Git. Keep reproducible spike source, small sanitized evidence records, requirements, and SDLC artifacts in Git. Preserve the supplied samples.
