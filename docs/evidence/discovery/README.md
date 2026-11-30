# Native discovery evidence index

Evidence for DISC-001 and SA-001, observed 1 December 2026 Europe/Paris. Machine probe timestamps use UTC, so the first records show 30 November at 23:00–23:03 UTC. These are bounded research checks, not product verification or a release benchmark.

## Source snapshots

| Component | Pinned snapshot | Scope |
| --- | --- | --- |
| kkdai/youtube | [d3292dc](https://github.com/kkdai/youtube/tree/d3292dc6531049059bd0e907803654f105ae7227), Go module v2.10.8 | Source inspection, CGO-disabled build, live metadata/captions/media probe |
| Lux | [dd00f6d](https://github.com/iawia002/lux/tree/dd00f6d258d80b6684a0b9402d7124e5c18ef42f) | Source inspection only; YouTube extractor uses kkdai v2.10.5 |
| WaxTap | [ca2f94a](https://github.com/ColeSpringer/WaxTap/tree/ca2f94ada5fed56d6ba94d5eda6447daf5333a5b) | Source inspection, CGO-disabled build, live metadata and audio download |
| whisper.cpp | [b028db2](https://github.com/ggml-org/whisper.cpp/tree/b028db2ee0a4cba654c1699b0f5400d515227365) | Native CLI build, two inference smoke runs; bindings source inspection |
| FFmpeg/ffprobe | Installed 8.0.1 | Media probing, native frame extraction, tail decoding, SSIM, PCM conversion; release build not produced |
| Whisper model | tiny.en, SHA-256 `921e4cf8686fdd993dcd081a5da5b6c365bfde1162e72b08d75ac75289920b1f` | Preconverted model downloaded as data; no Python conversion used |

Current probe dependency versions are preserved in [go.mod](../../../spikes/native-discovery/go.mod), [go.sum](../../../spikes/native-discovery/go.sum), and [go-modules.txt](go-modules.txt). [environment.json](environment.json) records host/tools, native link inspection, model size/hash, and the extracted frame hash. Media, binaries, model weights and disposable source checkouts remain outside Git.

## Checks and results

| ID | Check | Observed result and record |
| --- | --- | --- |
| EV01 | Build the Go probe and inspect native dependencies | `CGO_ENABLED=0 go build` and `go vet` exited 0; no CGO packages listed; native links are OS libraries/frameworks. See environment.json and probe source. |
| EV02 | Restricted-PATH metadata, captions, and 1 MiB stream reads | Exit 0 for sample `JNexz3Tbiu8`, presentation `rFejpH_tAHM`, and short public control `jNQXAC9IVRw`. Twelve stages passed. [youtube-probe.jsonl](youtube-probe.jsonl). The control is not a third presentation quality fixture. |
| EV03 | Attempt complete sample reads under default player settings | Exit 1: video received 2,097,152 bytes then HTTP 403; audio received zero bytes and HTTP 403. [youtube-full-sample.jsonl](youtube-full-sample.jsonl). Stage labels retain the probe's `prefix` name on failure; the executed command below attempted full bounded copies. |
| EV04 | Repeat full sample reads with documented `PlayerParams="2AMB"` | Exit 0; video 33,667,910 bytes, original English AAC audio 19,352,040 bytes, both matched reported lengths. Captions: 603 segments, zero `<unk>` markers. [youtube-player-params.jsonl](youtube-player-params.jsonl). |
| EV05 | Probe complete configured media | Exit 0 for ffprobe. Video AV1 1280×720, 1195.627767 seconds; audio AAC 44.1 kHz stereo, 1195.711565 seconds. [Video](sample-video-probe.json), [audio](sample-audio-probe.json). Player metadata reports 1196 seconds. |
| EV06 | Build WaxTap and acquire sample audio without installed helpers on PATH | CGO-disabled build and metadata/download exited 0. VISIONOS client, original en-US Opus, no transcoding/cuts. Source 17,095,532 bytes, output 17,100,658 bytes; ffprobe passed. [Metadata summary](waxtap-summary.json), [download result](waxtap-download.json), [probe](waxtap-audio-probe.json). |
| EV07 | Frame extraction, tail decode, and SSIM primitives | Exit 0 extracting at requested 160.2 seconds with `yuvj420p`; visual check showed the same substantive slide as sample frame 6. Five seconds starting at 1180 seconds decoded with restricted PATH. FFmpeg SSIM on reference frames 6/7: Y 0.830255, All 0.880901. [environment.json](environment.json) and commands below. Detector accuracy not evaluated. |
| EV08 | Build whisper-cli and run timestamped inference | CMake configure/build exited 0. Restricted-PATH JFK smoke and 60-second sample excerpt exited 0 and wrote JSON/VTT. Sample excerpt yielded 5 segments, zero `<unk>` markers, engine-reported 4153.91 ms total. [asr-smoke.json](asr-smoke.json). No WER or fidelity verdict. |
| EV09 | Distinguish Python-free inference from dependency-free packaging | `file`, `otool -L`, source inspection, restricted-PATH runs; [environment.json](environment.json). Probe needs OS native facilities; whisper-cli links OS C++/Accelerate facilities. Homebrew FFmpeg still has native libraries. Clean installation and single-executable packaging untested. |
| EV10 | Repository/documentation checks | Go formatting/vet/build, JSON parsing, document links, whitespace check and staged-content review. Recorded in the repository bootstrap commit; these checks do not satisfy product verification. |

## Reproduction commands

Commands below use the original disposable directory for clarity. Set `research_dir` to a new empty directory and clone/check out the exact commits in the table before rebuilding; its original location was `/tmp/sliders-discovery.z2yJ94`. Run probe build commands from `spikes/native-discovery`, evidence-producing commands from the Sliders repository root. Machine outputs and hashes may change when YouTube changes its streams.

```sh
research_dir=/tmp/sliders-discovery.z2yJ94

# Native Go probe; the Go compiler is a development dependency, not a runtime one.
CGO_ENABLED=0 go build -o "$research_dir/native-discovery" .
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go list -deps -f '{{if .CgoFiles}}{{.ImportPath}}: {{.CgoFiles}}{{end}}' .

# EV02, from repository root; no credentials or external executable on PATH.
PATH=/nonexistent "$research_dir/native-discovery" --timeout 20s \
  JNexz3Tbiu8 rFejpH_tAHM jNQXAC9IVRw

# EV03: failed with HTTP 403. Use a fresh directory on each run.
PATH=/nonexistent "$research_dir/native-discovery" --timeout 45s \
  --stream-bytes 134217728 --save-streams "$research_dir/media" JNexz3Tbiu8

# EV04: passed with this documented upstream parameter.
PATH=/nonexistent "$research_dir/native-discovery" --timeout 45s \
  --player-params 2AMB --stream-bytes 134217728 \
  --save-streams "$research_dir/media-params" JNexz3Tbiu8

# EV05/EV07: retain actual offsets and durations in the product design.
ffprobe -v error -show_entries format=duration,size:stream=codec_name,codec_type,width,height,sample_rate,channels \
  -of json "$research_dir/media-params/JNexz3Tbiu8.video.media"
ffmpeg -v error -ss 160.2 -i "$research_dir/media-params/JNexz3Tbiu8.video.media" \
  -frames:v 1 -pix_fmt yuvj420p "$research_dir/extracted-slide-native.jpg"
PATH=/nonexistent /opt/homebrew/bin/ffmpeg -v error -ss 1180 \
  -i "$research_dir/media-params/JNexz3Tbiu8.video.media" -t 5 -f null -
ffmpeg -hide_banner -i samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/slides/slide_006.jpg \
  -i samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/slides/slide_007.jpg \
  -filter_complex ssim -f null -

# EV06: build from the pinned WaxTap checkout, then run from any directory.
CGO_ENABLED=0 go build -o "$research_dir/waxtap-cli" ./cmd/waxtap
PATH=/nonexistent "$research_dir/waxtap-cli" info JNexz3Tbiu8 --json --no-cache --qps 1
PATH=/nonexistent "$research_dir/waxtap-cli" download JNexz3Tbiu8 \
  --out "$research_dir/waxtap-audio.webm" --format copy --json --no-cache --qps 1

# EV08: build from the pinned whisper.cpp checkout. Model is separate data.
cmake -S . -B "$research_dir/whisper-build" -DCMAKE_BUILD_TYPE=Release \
  -DBUILD_SHARED_LIBS=OFF -DGGML_METAL=OFF -DGGML_BLAS=OFF -DWHISPER_BUILD_TESTS=OFF
cmake --build "$research_dir/whisper-build" --target whisper-cli -j 4
curl -fL --connect-timeout 15 --max-time 120 --retry 1 \
  -o "$research_dir/ggml-tiny.en.bin" \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-tiny.en.bin
shasum -a 256 "$research_dir/ggml-tiny.en.bin"
PATH=/nonexistent "$research_dir/whisper-build/bin/whisper-cli" \
  -m "$research_dir/ggml-tiny.en.bin" -f "$research_dir/whisper.cpp/samples/jfk.wav" \
  -oj -ovtt -of "$research_dir/jfk"
ffmpeg -v error -ss 12.9 -i "$research_dir/media-params/JNexz3Tbiu8.audio.media" \
  -t 60 -ar 16000 -ac 1 -c:a pcm_s16le "$research_dir/talk-60s.wav"
PATH=/nonexistent "$research_dir/whisper-build/bin/whisper-cli" \
  -m "$research_dir/ggml-tiny.en.bin" -f "$research_dir/talk-60s.wav" \
  -oj -ovtt -of "$research_dir/talk-60s"
```

The ASR clip starts at 12.9 seconds in the original audio. Its returned timestamps start at zero and need that offset reapplied before slide alignment. Native builds emitted non-fatal compiler/CMake warnings; no Python conversion, Core ML export, or optional Python toolchain was used for these paths.

## Inspection sources and limits

Caption priority and raw-source limitations follow from pinned [transcript.go](https://github.com/kkdai/youtube/blob/d3292dc6531049059bd0e907803654f105ae7227/transcript.go). The player parameter is documented in the pinned [README](https://github.com/kkdai/youtube/blob/d3292dc6531049059bd0e907803654f105ae7227/README.md). Lux's dependency relation is in its [YouTube extractor](https://github.com/iawia002/lux/blob/dd00f6d258d80b6684a0b9402d7124e5c18ef42f/extractors/youtube/youtube.go) and [go.mod](https://github.com/iawia002/lux/blob/dd00f6d258d80b6684a0b9402d7124e5c18ef42f/go.mod).

See [whisper Go bindings](https://github.com/ggml-org/whisper.cpp/blob/b028db2ee0a4cba654c1699b0f5400d515227365/bindings/go/README.md) for native linking, [GoCV](https://github.com/hybridgroup/gocv#requirements) for its OpenCV requirements, and [FFmpeg's configuration-dependent license notes](https://ffmpeg.org/legal.html) for the later packaging decision. These alternatives were source/docs-inspected, not built as Sliders integrations.

No controlled replay established why the old Markdown has unknown markers. No release-quality model evaluation, automatic slide accuracy measurement, clean-target installation, or production AI skill integration was performed. Evidence files intentionally exclude full transcript text and signed stream URLs.
