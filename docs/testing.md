# Test SkipToDeck

The Go application needs no Python runtime or browser renderer. FFmpeg and ffprobe handle media; optional local speech recognition uses whisper.cpp and model weights. See the [complete guide](guide/index.md), [workflow](guide/workflow.md), [assistant contract](guide/assistant.md) and [command reference](guide/reference.md).

```sh
./scripts/test.sh
./scripts/run-youtube.sh 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' \
  --focus top-left --skip 20 --pdf --json
```

Open the final Markdown, HTML and PDF paths reported in the JSON result. Slide images and a source `.transcript.md` are alongside them in the current directory. Acquisition works in an owned system-temp directory, which is removed on success or failure. Add `--out DIR` to choose another final destination. Progress goes to stderr; JSON stdout contains one result.

For cache reuse, source inspection or assistant editing, add `--keep-output`. The result then includes the managed bundle under `DESTINATION/output/VIDEO_ID`, containing manifest, slides, raw captions, normalized cue JSON and assistant units. The [skiptodeck skill](../skills/skiptodeck/SKILL.md) always retains that bundle through user review, offers theme/layout/skip/detail adjustments, then runs `clean-output BUNDLE` once accepted or discarded. This preserves exported documents and images. Acquisition-only `extract` and partial `--only` modes require `--keep-output`.

```sh
./scripts/setup-native.sh base.en
./scripts/run-youtube.sh 'YOUTUBE_URL' --transcript-source asr --keep-output
./scripts/rewrite.sh output/VIDEO_ID --input /path/to/assistant-rewrite.json
./bin/skiptodeck html summary.md --theme solarized-dark --layout slides-right --pdf
./bin/skiptodeck batch /path/to/conference --pdf --json
```

Native setup is explicit; extraction never downloads models. Caption access failures do not silently trigger ASR unless `--asr-on-caption-error` is chosen. A model rewrite endpoint is also opt-in; see the assistant guide before sending transcript/images to one.

The automated checks cover skip timing, source retention, managed cleanup, collection enumeration/batching, native PDF pagination/Unicode, Markdown association, all sixteen theme/layout combinations, custom templates, help/color/JSON, installers and documentation drift. The approved example is a live smoke check, not a manually annotated accuracy benchmark. Original sample measurements remain historical in the SDLC evidence; their old video links have been redacted. Quality acceptance still needs human review.

Build all distributions with `./scripts/build-release.sh`, test the host installer with `./scripts/test-install.sh dist/releases`, and generate the static site with `./scripts/build-site.sh`. Native OS execution and hosted publication are recorded in [the lifecycle register](sdlc/README.md).
