# Sliders

Sliders is a compiled Go CLI for extracting presentation slides and timed transcripts, with a separate workflow for an AI assistant or configured model endpoint to turn those materials into readable notes. The local test build uses native FFmpeg/ffprobe and optional whisper.cpp, without Python or yt-dlp.

```sh
./scripts/run-youtube.sh "https://www.youtube.com/watch?v=JNexz3Tbiu8"
```

Open `output/VIDEO_ID/derived/notes.md`. It is labeled source text until you supply a rewrite through the included skill or optional model endpoint. For local speech recognition, explicitly run `./scripts/setup-native.sh base.en`. See [the complete test guide](docs/testing.md) for all modes, setup requirements, model rewriting and expected outputs.

For slides in the upper-right area, add `--focus top-right`. Other corner presets are `top-left`, `bottom-left` and `bottom-right`; they restrict comparison to that quarter and keep the saved full-frame images. Custom `--include` rectangles remain available for other layouts.

The initial requirements preserve the successful image, timestamp, and Markdown workflow demonstrated by yt-slide-mark while making transcript quality, source preservation, and reuse by skills explicit.

- [Initial requirements](docs/requirements.md)
- [Run and test the CLI](docs/testing.md)
- [Assistant rewrite skill](skills/sliders/SKILL.md)
- [Mission and implementation discovery](docs/discovery.md)
- [Native feasibility analysis](docs/sdlc/06-system-analysis.md)
- [SDLC register and working sequence](docs/sdlc/README.md)
- [Reference analysis and sources](docs/reference-analysis.md)
- [Existing sample](samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/build-the-workshop-before-the-software-factory-armin-ronacher-earendil.md)

Status: local feature test build 0.1.1, 1 December 2026. [Implementation and verification evidence](docs/sdlc/07-10-local-build.md) records the tested scope. The [earlier probe](spikes/native-discovery/README.md) remains available as discovery history. Clean-machine redistribution, broader accuracy benchmarks and user validation remain pending.
