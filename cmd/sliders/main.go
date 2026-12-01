package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"sliders.local/sliders/internal/delivery"
	p "sliders.local/sliders/internal/pipeline"
	"sliders.local/sliders/internal/presentation"
)

type list []string

func (v *list) String() string     { return strings.Join(*v, ";") }
func (v *list) Set(s string) error { *v = append(*v, s); return nil }
func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	code := run(ctx, os.Args[1:])
	os.Exit(code)
}
func run(ctx context.Context, args []string) int {
	var errColor error
	var mode string
	args, mode, errColor = parseColor(args)
	if errColor != nil {
		fmt.Fprintln(os.Stderr, errColor)
		return 2
	}
	if colorMode(ctx) == "auto" || mode != "auto" {
		ctx = context.WithValue(ctx, colorKey{}, mode)
	}
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		rootHelp(ctx, os.Stdout, false)
		return 0
	}
	if args[0] == "help" {
		return helpCommand(ctx, args[1:])
	}

	if args[0] == "--version" {
		fmt.Println(p.Version)
		return 0
	}
	cmd := args[0]
	if cmd == "pdf" || cmd == "sources" || cmd == "clean-output" || cmd == "html" || cmd == "templates" || cmd == "themes" || cmd == "install" || cmd == "install-skill" {
		return presentationCommand(ctx, cmd, args[1:])
	}
	switch cmd {
	case "batch", "run", "extract", "prepare", "rewrite", "validate", "render", "doctor", "clean-cache":
	default:
		fmt.Fprintln(os.Stderr, "Unknown command:", cmd, "\nRun skiptodeck help to see available commands.")
		return 2
	}
	args = args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() { commandHelp(ctx, fs) }
	var cfg p.Config
	var inc, exc list
	var rewrite, input, output, endpoint, model, keyEnv string
	var images, jsonMode, makeHTML, makePDF, keepOutput bool
	var destination, pdfFont string
	var layout, sides string
	var contextSeconds float64
	var words int
	fs.BoolVar(&jsonMode, "json", false, "print one machine-readable result to stdout")
	if cmd == "batch" || cmd == "run" || cmd == "render" || cmd == "rewrite" {
		fs.BoolVar(&makeHTML, "html", true, "also produce HTML alongside the Markdown")
		htmlFlags(fs, &layout, &sides)
		fs.BoolVar(&makePDF, "pdf", false, "also create a native PDF reading document")
		fs.StringVar(&pdfFont, "pdf-font", "", "optional TrueType font path for additional Unicode scripts")
	}
	if cmd == "batch" || cmd == "run" || cmd == "extract" {

		fs.StringVar(&destination, "out", ".", "final document/image destination (default current directory)")
		fs.BoolVar(&keepOutput, "keep-output", false, "retain the managed source bundle/video for agent review; otherwise use and remove system-temp work")
		fs.Float64Var(&cfg.Skip, "skip", 0, "skip the first N seconds before frame detection and delivered speech; keep original source timestamps")
		fs.StringVar(&cfg.Only, "only", "all", "all, slides or transcript; run produces notes when all material is requested")
		fs.BoolVar(&cfg.Force, "refresh", false, "refresh slides/transcript while retaining verified cached media")
		fs.StringVar(&cfg.Language, "language", "en", "caption / ASR language")
		fs.StringVar(&cfg.CaptionKind, "caption-kind", "auto", "auto prefers manual tracks in the requested language; or require manual / automatic")
		fs.StringVar(&cfg.TranscriptSource, "transcript-source", "auto", "auto prefers captions then configured local ASR when absent; or require captions, asr or file")
		fs.StringVar(&cfg.TranscriptFile, "transcript-file", "", "SRT or VTT file (implies file mode)")
		fs.Int64Var(&cfg.OffsetMS, "offset-ms", 0, "offset for imported caption timestamps")
		fs.StringVar(&cfg.PlayerParams, "player-params", "2AMB", "YouTube player parameter (discovery-tested default)")
		fs.Float64Var(&cfg.Sample, "sample-interval", 1, "sample one frame every N seconds; smaller values catch faster transitions")
		fs.Float64Var(&cfg.Cooldown, "cooldown", 10, "minimum seconds between accepted frames; 0 allows rapid successive changes")
		fs.Float64Var(&cfg.Similarity, "similarity", 0.85, "accept below this SSIM similarity (0..1); lower requires a bigger change")
		fs.StringVar(&cfg.Focus, "focus", "", "compare one quarter: top-left, top-right, bottom-left, bottom-right; saves full frames; cannot combine with include/exclude")
		fs.Var(&inc, "include", "compare rectangle x1,y1-x2,y2 in pixels or percentages; repeat to include several regions")
		fs.Var(&exc, "exclude", "ignore rectangle x1,y1-x2,y2 in pixels or percentages; repeatable")
		fs.StringVar(&cfg.SlidesFrom, "slides-from", "", "legacy directory containing slides.tsv and numbered JPEGs")
		fs.StringVar(&cfg.Model, "model", os.Getenv("SLIDERS_MODEL"), "compatible local whisper.cpp GGML model file, required for ASR")
		fs.StringVar(&cfg.Whisper, "whisper", env("SLIDERS_WHISPER", "whisper-cli"), "native whisper.cpp executable name or full path")
		fs.StringVar(&cfg.FFmpeg, "ffmpeg", env("SLIDERS_FFMPEG", "ffmpeg"), "FFmpeg executable")
		fs.StringVar(&cfg.FFprobe, "ffprobe", env("SLIDERS_FFPROBE", "ffprobe"), "ffprobe executable")
		fs.BoolVar(&cfg.ASROnError, "asr-on-caption-error", false, "allow ASR after caption transport/access errors")
		fs.DurationVar(&cfg.Timeout, "timeout", 2*time.Minute, "timeout per network stage, e.g. 30s or 2m")
		if cmd == "run" || cmd == "batch" {
			fs.StringVar(&endpoint, "rewrite-endpoint", os.Getenv("SLIDERS_MODEL_ENDPOINT"), "optional exact model endpoint; sends prepared transcript and images when configured")
			fs.StringVar(&model, "rewrite-model", os.Getenv("SLIDERS_REWRITE_MODEL"), "model identifier for optional rewriting")
			fs.StringVar(&keyEnv, "rewrite-key-env", "SLIDERS_API_KEY", "environment variable holding optional model API key")
			fs.BoolVar(&images, "with-images", true, "send slide images to configured model")
		}
	}
	if cmd == "prepare" {
		fs.Float64Var(&contextSeconds, "context-seconds", 15, "neighbor context seconds for understanding only; never duplicated primary coverage")
		fs.IntVar(&words, "max-words", 700, "maximum primary words per assistant unit; complete long cues can exceed the limit")
	}
	if cmd == "rewrite" {
		fs.StringVar(&input, "input", "", "assistant-authored rewrite JSON to validate/import")
		fs.StringVar(&endpoint, "endpoint", os.Getenv("SLIDERS_MODEL_ENDPOINT"), "exact chat-completions HTTP endpoint; explicitly opt in")
		fs.StringVar(&model, "model", os.Getenv("SLIDERS_REWRITE_MODEL"), "model identifier at the configured endpoint")
		fs.StringVar(&keyEnv, "key-env", "SLIDERS_API_KEY", "environment variable containing optional model API key")
		fs.BoolVar(&images, "with-images", true, "send slide images to configured model; disable for text-only endpoints")
	}
	if cmd == "validate" || cmd == "render" {
		fs.StringVar(&rewrite, "rewrite", "", "rewrite JSON (render without it emits labeled source text)")
	}
	if cmd == "render" {
		fs.StringVar(&output, "output", "", "Markdown output path")
	}
	if cmd == "render" || cmd == "rewrite" {
		fs.StringVar(&destination, "out", ".", "final document/image destination (default current directory)")
	}
	pos, e := parseCommandArgs(fs, args)
	if e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		fmt.Fprintf(os.Stderr, "%v\nUse skiptodeck %s --help for options and examples.\n", e, cmd)
		return 2
	}
	if cmd == "batch" {
		return batchCommand(ctx, pos, fs, destination, jsonMode)
	}
	result := map[string]any{"command": cmd, "status": "complete"}
	var workspace delivery.Workspace
	var err error
	phase := ""
	if cmd == "doctor" {
		tools := map[string]string{}
		for _, name := range []string{"ffmpeg", "ffprobe", "whisper-cli"} {
			path, e := exec.LookPath(name)
			if e != nil {
				tools[name] = "missing"
			} else {
				tools[name] = path
			}
		}
		if w := os.Getenv("SLIDERS_WHISPER"); w != "" {
			tools["whisper-cli"] = w
		}
		result["tools"] = tools
		result["model"] = os.Getenv("SLIDERS_MODEL")
		result["version"] = p.Version
		result["note"] = "ASR is optional when captions are available; setup-native.sh explicitly installs its engine/model."
		if tools["ffmpeg"] == "missing" || tools["ffprobe"] == "missing" {
			err = fmt.Errorf("FFmpeg/ffprobe missing")
		}
	} else if pos == "" {
		fmt.Fprintln(os.Stderr, "source or bundle path required")
		return 2
	} else {
		switch cmd {
		case "run", "extract":
			if (cmd == "extract" || cfg.Only != "all") && !keepOutput {
				fmt.Fprintln(os.Stderr, "acquisition-only/partial modes require --keep-output; use run for clean final documents")
				return 2
			}
			workspace, err = delivery.New(destination, keepOutput)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 4
			}
			defer workspace.Close()
			cfg.Out = workspace.Base
			phase = "acquisition"
			cfg.Include = inc
			cfg.Exclude = exc
			if cfg.TranscriptFile != "" {
				cfg.TranscriptSource = "file"
			}
			var m *p.Manifest
			pos, m, err = p.Extract(ctx, pos, cfg)
			if keepOutput && m != nil && pos != "" {
				if e := delivery.Mark(pos, delivery.Files{}); e != nil && err == nil {
					err = e
				}
			}
			if m != nil {
				result["stages"] = m.Stages
				result["warnings"] = m.Warnings
			}
			if err == nil && cmd == "run" && cfg.Only == "all" {
				phase = "prepare"
				err = p.Prepare(pos, p.PrepConfig{ContextMS: 15000, MaxWords: 700})
				if err == nil {
					phase = "render"
					prior := filepath.Join(pos, "derived/rewrite.json")
					if _, e := p.Validate(pos, prior); e == nil {
						err = p.Render(pos, prior, "")
					} else {
						err = p.Render(pos, "", "")
					}
				}
				if err == nil && endpoint != "" {
					phase = "rewrite"
					err = p.RewriteModel(ctx, pos, p.ModelConfig{Endpoint: endpoint, Model: model, KeyEnv: keyEnv, WithImages: images, Timeout: 5 * time.Minute})
					if err == nil {
						err = p.Render(pos, filepath.Join(pos, "derived/rewrite.json"), "")
					}
				}
			}
			if current, loadErr := p.Load(pos); loadErr == nil {
				result["stages"] = current.Stages
				result["warnings"] = current.Warnings
			}
			result["bundle"] = pos
		case "prepare":
			err = p.Prepare(pos, p.PrepConfig{ContextMS: int64(contextSeconds * 1000), MaxWords: words})
		case "rewrite":
			if input != "" {
				err = p.ImportRewrite(pos, input)
			} else if endpoint != "" {
				err = p.RewriteModel(ctx, pos, p.ModelConfig{Endpoint: endpoint, Model: model, KeyEnv: keyEnv, WithImages: images, Timeout: 5 * time.Minute})
			} else {
				err = fmt.Errorf("provide --input from the assistant skill or explicitly configure --endpoint and --model")
			}
			if err == nil {
				err = p.Render(pos, filepath.Join(pos, "derived/rewrite.json"), "")
			}
		case "validate":
			if rewrite == "" {
				rewrite = filepath.Join(pos, "derived/rewrite.json")
			}
			_, err = p.Validate(pos, rewrite)
		case "render":
			err = p.Render(pos, rewrite, output)
		case "clean-cache":
			if _, err = p.Load(pos); err == nil {
				err = os.RemoveAll(filepath.Join(pos, "cache"))
			}
		default:
			err = fmt.Errorf("unknown command %q", cmd)
		}
		if cmd != "run" && cmd != "extract" {
			result["bundle"] = pos
		}
	}
	var final delivery.Files
	if err == nil && ((cmd == "run" && cfg.Only == "all") || ((cmd == "render" || cmd == "rewrite") && output == "")) {
		phase = "delivery"
		final, err = delivery.Export(pos, destination)
		if err == nil {
			result["markdown"] = final.Markdown
			result["transcript"] = final.Transcript
			result["images"] = final.Images
		}
	}
	if err == nil && (makeHTML || makePDF) && (cmd != "run" || cfg.Only == "all") {
		md := output
		if final.Markdown != "" {
			md = final.Markdown
		}
		if md == "" {
			md = filepath.Join(pos, "derived/notes.md")
		}
		phase = "render"
		opt := presentation.Options{Template: layout, Layout: sides, EmbedImages: true}
		if makeHTML {
			html := strings.TrimSuffix(md, filepath.Ext(md)) + ".html"
			err = presentation.Convert(md, html, opt)
			if err == nil {
				final.HTML = html
				result["html"] = html
			}
		}
		if err == nil && makePDF {
			pdf := strings.TrimSuffix(md, filepath.Ext(md)) + ".pdf"
			err = presentation.PDF(md, pdf, opt, pdfFont)
			if err == nil {
				final.PDF = pdf
				result["pdf"] = pdf
			}
		}
		result["markdown"] = md
		result["theme"] = layout
		result["layout"] = sides
	}
	if cmd == "run" && keepOutput && final.Markdown != "" && err == nil {
		err = delivery.Mark(pos, final)
		result["intermediates"] = "retained; clean-output BUNDLE after review"
	}
	if (cmd == "render" || cmd == "rewrite") && final.Markdown != "" && err == nil {
		if _, e := os.Stat(filepath.Join(pos, ".skiptodeck-work.json")); e == nil {
			err = delivery.Mark(pos, final)
		}
	}
	if workspace.Temporary {
		cleanupErr := workspace.Close()
		delete(result, "bundle")
		if cleanupErr != nil && err == nil {
			err = cleanupErr
		}
		if cleanupErr == nil {
			result["intermediates"] = "removed"
		}
	}

	code := 0

	if err != nil {
		if phase != "" {
			result["failed_stage"] = phase
		}
		result["status"] = "failed"
		result["error"] = p.SafeError(err)
		code = 4
		var configErr *p.ConfigError
		if errors.As(err, &configErr) {
			code = 2
		}
		if strings.Contains(err.Error(), "partial result") {
			result["status"] = "partial"
			code = 5
		}
		if cmd == "validate" || cmd == "rewrite" || cmd == "render" || cmd == "prepare" {
			code = 6
		}
		if phase == "prepare" || phase == "rewrite" || phase == "render" || phase == "delivery" {
			code = 6
		}
		if cmd == "doctor" {
			code = 3
		}
		if ctx.Err() != nil {
			code = 130
		}
		if jsonMode {
			fmt.Fprintln(os.Stderr, p.SafeError(err))
		}
	}
	printResult(ctx, result, jsonMode)
	return code
}
