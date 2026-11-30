# Sliders reference analysis

Research snapshot: 30 November 2026. Reference: [yt-slide-mark](https://github.com/exopoiesis/yt-slide-mark), commit `d9deb7421e556023ee99338540701d9c37cf0659`; its project metadata declares version 1.1.0. This source snapshot has not been verified as the exact installed version that produced the supplied sample.

This historical reference study is retained as context. The current Python-free investigation, native smoke results and implementation proposal are in [DISC-001](discovery.md) and [SA-001](sdlc/06-system-analysis.md). The earlier yt-dlp packaging option is excluded by the current discovery constraint.

## Supplied sample

The sample is [Build the Workshop Before the Software Factory](../samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/build-the-workshop-before-the-software-factory-armin-ronacher-earendil.md), with YouTube source ID `JNexz3Tbiu8`.

It contains 18 JPEG images, 18 Markdown slide sections, and a [slides.tsv](../samples/build-the-workshop-before-the-software-factory-armin-ronacher-earendil/slides/slides.tsv) containing 18 timestamp records. The table starts at 0.0 seconds and ends at 1182.7 seconds; that final value is a frame timestamp, not the video's known duration. TSV timestamps use one decimal place; Markdown links use whole seconds.

The user considers the slide images, timestamps, and final Markdown structure successful. Visual spot checks of frames 1, 6, and 18 show a blank opening frame, a legible presentation frame with a speaker inset, and an event outro. Treat the images as extracted frame occurrences, with optional later filtering for presentation content.

The Markdown transcript contains 293 case-insensitive `<unk>` markers, broken names, excessive fillers, and unnatural punctuation. Slides 4 and 5 split a sentence about the core harness across their boundary; slides 16 and 17 also divide a continuing thought. The final slide has an explicit no-transcript placeholder. The sample contains neither raw timed captions nor retained media, so it cannot establish whether an empty interval means silence or missing data.

## Reference implementation behavior

| Area | Verified behavior | Implication for Sliders |
| --- | --- | --- |
| CLI orchestration | `process_video` downloads media, fetches captions, extracts frames, maps text, optionally punctuates, and writes Markdown in one pipeline. | Keep stages separately reusable and independently report their status. |
| Media acquisition | `download_video` prefers a video-only format around 720p. | Add an explicit audio acquisition path for speech recognition. |
| Slide detection | `extract_unique_frames` compares grayscale frames with SSIM against the last accepted frame; exposes sampling, cooldown, and comparison regions; saves full frames and TSV diagnostics. | Preserve tunable detection and comparison regions. Benchmark the replacement rather than assuming SSIM scores are interchangeable. |
| Caption selection | `fetch_transcript` tries manual target-language captions, automatic target-language captions, translation from an available track, then an available original track. | Make language changes and translation explicit, and retain track provenance. |
| Segment mapping | `map_transcript_to_slides` assigns each complete segment to the last frame at or before the segment's start. | Record overlap and supply neighboring context; caption boundaries need not match slide transitions. |
| Punctuation | The ONNX/SentencePiece wrapper reconstructs text from token pieces. The CLI then replaces each slide's original segment list with a single derived segment. | Preserve raw text and timing independently from all transformations. |
| Output | Markdown links use integer-second YouTube timestamps; source segment timing and raw caption files are not separately exported by this pipeline. | Make a versioned evidence bundle the primary interface, with Markdown as derived output. |

The punctuation reconstruction path is a plausible contributor to the `<unk>` artifacts: `_Collector.produce` converts token IDs to pieces and appends their characters to the output. This is a hypothesis, not a reproduced diagnosis. Comparing the same raw captions with punctuation disabled and enabled would be needed to separate source-caption problems from tokenizer, model, and reconstruction problems. A punctuation-only model also cannot reliably recover missing words or use slide images to resolve terminology.

Source locations at the pinned snapshot:

- [README and documented pipeline](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/README.md)
- [CLI orchestration](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/yt_slide_mark/cli.py#L52-L140)
- [Video download and frame extraction](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/yt_slide_mark/video.py#L45-L197)
- [Caption fetching](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/yt_slide_mark/transcript.py#L10-L70)
- [Segment mapping](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/yt_slide_mark/mapper.py#L4-L27)
- [Punctuation reconstruction](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/yt_slide_mark/punctuation.py#L149-L254)
- [Package metadata](https://github.com/exopoiesis/yt-slide-mark/blob/d9deb7421e556023ee99338540701d9c37cf0659/pyproject.toml)

## Compiled CLI feasibility

Go is the initial application-language proposal because the main work is coordinating acquisition, media subprocesses, timed records, and files. Rust is a reasonable alternative if deeper native media integration becomes central. This is an engineering recommendation, not a measured language comparison or an established project decision.

FFmpeg can handle media decoding and offers an [SSIM filter](https://ffmpeg.org/ffmpeg-filters.html#ssim), but that filter alone is not a complete slide detector. Sliders must define which frames to compare, stability and cooldown behavior, and occurrence timing.

The [yt-dlp release documentation](https://github.com/yt-dlp/yt-dlp#release-files) distinguishes standalone builds from its generic Unix executable, which requires Python. A standalone downloader avoids requiring users to install Python, but still packages a Python application. Current [dependency documentation](https://github.com/yt-dlp/yt-dlp#dependencies) also identifies a JavaScript runtime and yt-dlp-ejs for full YouTube support; `doctor` and installation requirements must account for these. This is why a compiled Sliders binary does not imply a dependency-free acquisition stack.

[whisper.cpp](https://github.com/ggml-org/whisper.cpp) provides a C/C++ speech recognition engine and CLI with separate model files. It is a candidate for local transcription without a Python runtime in the user's workflow. Model selection, timing behavior, language coverage, and quality on technical talks still need evaluation. Optional model conversion or acceleration workflows are not required for the proposed initial runtime path.

No extraction, transcription benchmark, or replay of the upstream punctuation model was performed during this requirements study. The verified work was source inspection, sample text/table inspection, and visual spot checks. The acceptance criteria define the later implementation checks.
