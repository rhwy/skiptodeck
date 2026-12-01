package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sliders.local/sliders/internal/presentation"
	"strings"
	"syscall"
	"time"

	p "sliders.local/sliders/internal/pipeline"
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
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		fmt.Println("SkipToDeck " + p.Version + "\nCommands: run/extract SOURCE [options], prepare BUNDLE, rewrite BUNDLE, validate BUNDLE, render BUNDLE, doctor, clean-cache BUNDLE, html FILE.md, templates, install, install-skill\nOptions may precede or follow SOURCE/BUNDLE. Use COMMAND --help for details.")
		return 0
	}
	if args[0] == "--version" {
		fmt.Println(p.Version)
		return 0
	}
	cmd := args[0]
	if cmd == "html" || cmd == "templates" || cmd == "install" || cmd == "install-skill" {
		return presentationCommand(cmd, args[1:])
	}
	switch cmd {
	case "run", "extract", "prepare", "rewrite", "validate", "render", "doctor", "clean-cache":
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		return 2
	}
	args = args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	// Go flags ordinarily stop at the first positional argument. Accept the documented SOURCE-first form.
	pos := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		pos = args[0]
		args = args[1:]
	}
	var cfg p.Config
	var inc, exc list
	var rewrite, input, output, endpoint, model, keyEnv string
	var images, jsonMode, makeHTML bool
	var layout string
	var contextSeconds float64
	var words int
	fs.BoolVar(&jsonMode, "json", false, "print one machine-readable result to stdout")
	if cmd == "run" || cmd == "render" || cmd == "rewrite" {
		fs.BoolVar(&makeHTML, "html", true, "also produce HTML alongside the Markdown")
		fs.StringVar(&layout, "template", "reader", "reader, studio, paper, or custom HTML template file")
	}
	if cmd == "run" || cmd == "extract" {

		fs.StringVar(&cfg.Out, "out", "output", "base output directory")
		fs.StringVar(&cfg.Only, "only", "all", "all, slides, transcript")
		fs.BoolVar(&cfg.Force, "refresh", false, "refresh slides/transcript while retaining verified cached media")
		fs.StringVar(&cfg.Language, "language", "en", "caption / ASR language")
		fs.StringVar(&cfg.CaptionKind, "caption-kind", "auto", "auto (manual first), manual or automatic")
		fs.StringVar(&cfg.TranscriptSource, "transcript-source", "auto", "auto, captions, asr, file")
		fs.StringVar(&cfg.TranscriptFile, "transcript-file", "", "SRT or VTT file (implies file mode)")
		fs.Int64Var(&cfg.OffsetMS, "offset-ms", 0, "offset for imported caption timestamps")
		fs.StringVar(&cfg.PlayerParams, "player-params", "2AMB", "YouTube player parameter (discovery-tested default)")
		fs.Float64Var(&cfg.Sample, "sample-interval", 1, "frame sample interval seconds")
		fs.Float64Var(&cfg.Cooldown, "cooldown", 10, "minimum seconds between accepted frames; 0 disables")
		fs.Float64Var(&cfg.Similarity, "similarity", 0.85, "local grayscale SSIM acceptance threshold")
		fs.StringVar(&cfg.Focus, "focus", "", "compare one quarter: top-left, top-right, bottom-left, bottom-right; saves full frames; cannot combine with include/exclude")
		fs.Var(&inc, "include", "comparison rectangle x1,y1-x2,y2, pixels or percentages; repeatable")
		fs.Var(&exc, "exclude", "ignore rectangle; repeatable")
		fs.StringVar(&cfg.SlidesFrom, "slides-from", "", "legacy directory containing slides.tsv and numbered JPEGs")
		fs.StringVar(&cfg.Model, "model", os.Getenv("SLIDERS_MODEL"), "local whisper model file")
		fs.StringVar(&cfg.Whisper, "whisper", env("SLIDERS_WHISPER", "whisper-cli"), "native whisper executable")
		fs.StringVar(&cfg.FFmpeg, "ffmpeg", env("SLIDERS_FFMPEG", "ffmpeg"), "FFmpeg executable")
		fs.StringVar(&cfg.FFprobe, "ffprobe", env("SLIDERS_FFPROBE", "ffprobe"), "ffprobe executable")
		fs.BoolVar(&cfg.ASROnError, "asr-on-caption-error", false, "allow ASR after caption transport/access errors")
		fs.DurationVar(&cfg.Timeout, "timeout", 2*time.Minute, "timeout per network stage")
		if cmd == "run" {
			fs.StringVar(&endpoint, "rewrite-endpoint", os.Getenv("SLIDERS_MODEL_ENDPOINT"), "optional exact model endpoint; sends prepared transcript and images when configured")
			fs.StringVar(&model, "rewrite-model", os.Getenv("SLIDERS_REWRITE_MODEL"), "model identifier for optional rewriting")
			fs.StringVar(&keyEnv, "rewrite-key-env", "SLIDERS_API_KEY", "environment variable holding optional model API key")
			fs.BoolVar(&images, "with-images", true, "send slide images to configured model")
		}
	}
	if cmd == "prepare" {
		fs.Float64Var(&contextSeconds, "context-seconds", 15, "neighbor context seconds")
		fs.IntVar(&words, "max-words", 700, "primary words per unit; long cues remain intact")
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
	if e := fs.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if pos == "" && fs.NArg() > 0 {
		pos = fs.Arg(0)
	}
	if fs.NArg() > 1 || (pos != "" && fs.NArg() > 0 && fs.Arg(0) != pos) {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		return 2
	}
	result := map[string]any{"command": cmd, "status": "complete"}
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
			phase = "acquisition"
			cfg.Include = inc
			cfg.Exclude = exc
			if cfg.TranscriptFile != "" {
				cfg.TranscriptSource = "file"
			}
			var m *p.Manifest
			pos, m, err = p.Extract(ctx, pos, cfg)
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
	if err == nil && makeHTML && (cmd != "run" || cfg.Only == "all") {
		md := output
		if md == "" {
			md = filepath.Join(pos, "derived/notes.md")
		}
		html := strings.TrimSuffix(md, filepath.Ext(md)) + ".html"
		phase = "render"
		err = presentation.Convert(md, html, presentation.Options{Template: layout, EmbedImages: true})
		result["markdown"] = md
		result["html"] = html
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
		if phase == "prepare" || phase == "rewrite" || phase == "render" {
			code = 6
		}
		if cmd == "doctor" {
			code = 3
		}
		if ctx.Err() != nil {
			code = 130
		}
		fmt.Fprintln(os.Stderr, p.SafeError(err))
	}
	if jsonMode {
		json.NewEncoder(os.Stdout).Encode(result)
	} else {
		b, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(b))
	}
	return code
}
