package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"sliders.local/sliders/internal/collection"
	p "sliders.local/sliders/internal/pipeline"
)

type commandSpec struct {
	Name, Summary, Usage, Detail string
	Examples                     []string
}

var commands = []commandSpec{{"batch", "Convert a folder/playlist and create a local reading site", "SOURCE [options]", "Recursively enumerate local videos or a public YouTube playlist, convert sequentially, and create index.md/index.html alongside each video's Markdown/HTML/images and optional PDF. Temporary work is cleaned per video unless --keep-output is set. Per-video failures remain visible in JSON; successful documents are preserved.", []string{"skiptodeck batch ./conference --pdf --skip 20 --focus top-left", "skiptodeck batch 'PLAYLIST_URL' --keep-output --json"}},
	{"sources", "List videos in a recursive folder or YouTube playlist", "SOURCE [options]", "Enumerate without downloading. Local extensions: mp4, mkv, webm, mov, m4v, avi, mpeg, mpg. Symlink directories/hidden folders are not followed. Public playlists require a URL with list=ID; inaccessible playlists fail explicitly.", []string{"skiptodeck sources ./conference --json", "skiptodeck sources 'PLAYLIST_URL' --json"}},
	{"pdf", "Create a native PDF reading document plus companion HTML", "FILE.md [options]", "Render local images and corresponding speech with embedded Unicode fonts, bounded pagination, the selected palette and column order. No browser, Python or external PDF program is needed. Custom HTML/CSS is not interpreted as PDF layout. Remote images must first be saved locally; use --pdf-font for a suitable additional TrueType font. The input Markdown remains available.", []string{"skiptodeck pdf notes.md --theme github --layout slides-right", "skiptodeck pdf summary.md --output reading.pdf --pdf-font /path/font.ttf"}},
	{"clean-output", "Remove an owned retained bundle, preserving final documents", "BUNDLE [options]", "Remove only a managed bundle returned by run --keep-output, after checking exported final documents still exist outside it. Use after agent review/adjustments are complete. Never target a source video or unrelated directory. Failed managed acquisitions can also be explicitly discarded.", []string{"skiptodeck clean-output output/VIDEO_ID --json"}},

	{"run", "Extract, align and produce Markdown + HTML", "SOURCE [options]", "Start here for a YouTube URL or local video. The default workflow acquires slides and speech, prepares timestamp alignment, and publishes named .transcript.md, .md, .html and .images in the current directory, using system-temp work by default. Native FFmpeg/ffprobe are required for video; ASR additionally needs whisper.cpp and a model.", []string{"skiptodeck run 'https://youtu.be/8heRXDyKc78?si=YW6ykGXXZE2cM8on' --focus top-left --skip 20", "skiptodeck run 'YOUTUBE_URL' --pdf --theme solarized-dark --layout slides-right", "skiptodeck run talk.mp4 --transcript-file captions.srt --offset-ms 1500", "skiptodeck run talk.mp4 --transcript-source asr --whisper /path/whisper-cli --model /path/ggml-base.en.bin"}},
	{"extract", "Acquire slides and/or speech as a reusable bundle", "SOURCE [options]", "Acquisition only (requires --keep-output): preserve slide occurrences, timestamps, raw captions and transcript JSON. Use run for a ready-to-read result, or prepare and render afterwards. --only slides/transcript limits acquisition; verified cached media is reused.", []string{"skiptodeck extract 'YOUTUBE_URL' --only slides --focus top-right --keep-output", "skiptodeck extract 'YOUTUBE_URL' --only transcript --caption-kind manual --keep-output", "skiptodeck extract 'YOUTUBE_URL' --include '35%,0%-100%,80%' --cooldown 5 --keep-output"}},
	{"prepare", "Align speech to slide intervals and create assistant units", "BUNDLE [options]", "Read an acquired bundle. Assign each cue once to its primary overlap interval and provide bounded units with neighboring context. Re-running preparation can invalidate older rewrites when the source revision changes.", []string{"skiptodeck prepare output/VIDEO_ID", "skiptodeck prepare output/VIDEO_ID --context-seconds 20 --max-words 500"}},
	{"rewrite", "Import a validated edit or call an explicitly configured model", "BUNDLE [options]", "Use --input for an assistant-authored coverage JSON edit. Alternatively configure --endpoint and --model to send prepared speech and optionally images to a chat-completions service. A summary.md is a separate artifact and can go straight to html; it does not need the complete-edit coverage contract.", []string{"skiptodeck rewrite output/VIDEO_ID --input edited.json", "skiptodeck rewrite output/VIDEO_ID --endpoint 'https://HOST/v1/chat/completions' --model MODEL --key-env MY_API_KEY --with-images=false --theme github"}},
	{"validate", "Check an edit against its original source revision", "BUNDLE [options]", "Validate unit IDs, revision, primary cue references and complete coverage. Non-speech and unresolved cues require a reason. This checks structural provenance, not semantic accuracy.", []string{"skiptodeck validate output/VIDEO_ID", "skiptodeck validate output/VIDEO_ID --rewrite edited.json --json"}},
	{"render", "Regenerate source/edited Markdown and themed HTML", "BUNDLE [options]", "Read a prepared bundle without downloading again. Without --rewrite, render labeled source speech. Always preserve derived/transcript.md, including when generating edited notes. HTML is on by default; --html=false produces Markdown only.", []string{"skiptodeck render output/VIDEO_ID --theme monokai --layout slides-right", "skiptodeck render output/VIDEO_ID --rewrite edited.json --output notes.md", "skiptodeck render output/VIDEO_ID --html=false"}},
	{"html", "Convert any slide/timestamp Markdown to portable HTML", "FILE.md [options]", "Works independently of extraction and needs no external programs. Use H2 sections containing an image, time and text, or image-led Markdown. Local raster images embed by default; remote HTTP(S) images remain remote. Raw Markdown HTML is disabled. User template files are trusted Go html/template documents.", []string{"skiptodeck html summary.md --theme github --layout slides-right", "skiptodeck html summary.md --theme ubuntu --output reading/summary.html", "skiptodeck html notes.md --template my-theme.html", "skiptodeck html notes.md --embed-images=false"}},
	{"themes", "List built-in themes or export editable template files", "[options]", "Theme and layout are independent. Every built-in supports slides-left and slides-right. Export a starter, edit its CSS/design, and pass the HTML file to --template. The templates command is a compatibility alias.", []string{"skiptodeck themes", "skiptodeck themes --export my-themes", "skiptodeck html summary.md --template my-themes/github.html --layout slides-right"}},
	{"templates", "List/export themes (compatibility alias)", "[options]", "Equivalent to themes. Existing reader, studio and paper template names remain supported.", []string{"skiptodeck templates --export my-templates"}},
	{"doctor", "Inspect native video and optional speech dependencies", "[options]", "Check FFmpeg and ffprobe in PATH, and report optional whisper.cpp/model configuration. A missing optional speech engine is fine when captions are available. HTML conversion and installation require none of these native programs.", []string{"skiptodeck doctor", "skiptodeck doctor --json"}},
	{"install", "Install this executable into a user bin directory", "[options]", "Copy the running binary into the chosen directory without administrator access. The binary command does not edit shell profiles; use install.sh or install.ps1 for automatic PATH configuration. Open a new terminal after the script installs it.", []string{"skiptodeck install", "skiptodeck install --bin-dir /path/to/bin"}},
	{"install-skill", "Install the bundled skiptodeck assistant skill", "[options]", "Install this platform's binary with assistant instructions, references and editable templates. Respect CODEX_HOME, or use --dest for another assistant. Only managed SkipToDeck skill installations are replaced. Restart the assistant after installation.", []string{"skiptodeck install-skill", "skiptodeck install-skill --dest /path/to/skills/skiptodeck"}},
	{"clean-cache", "Remove downloaded/decoded cache from an existing bundle", "BUNDLE [options]", "Remove BUNDLE/cache after checking its manifest. Keep slide images, transcripts, Markdown and HTML. Future acquisition may need another download.", []string{"skiptodeck clean-cache output/VIDEO_ID"}},
}

type markdownHelp struct{}
type colorKey struct{}

func specFor(name string) (commandSpec, bool) {
	for _, s := range commands {
		if s.Name == name {
			return s, true
		}
	}
	return commandSpec{}, false
}
func colorMode(ctx context.Context) string {
	if s, ok := ctx.Value(colorKey{}).(string); ok {
		return s
	}
	return "auto"
}
func useColor(mode string, f *os.File) bool {
	if mode == "always" {
		return true
	}
	if mode == "never" {
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	st, e := f.Stat()
	return e == nil && st.Mode()&os.ModeCharDevice != 0
}
func paint(enabled bool, code, s string) string {
	if enabled {
		return "\x1b[" + code + "m" + s + "\x1b[0m"
	}
	return s
}
func wrap(s string, width int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		if len(line)+len(word)+1 > width && line != "" {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
func paragraph(w io.Writer, s string) {
	for _, line := range wrap(s, 88) {
		fmt.Fprintln(w, "  "+line)
	}
	fmt.Fprintln(w)
}
func rootHelp(ctx context.Context, w io.Writer, markdown bool) {
	if markdown {
		fmt.Fprintf(w, "# Command reference\n\nGenerated from SkipToDeck %s. Run `skiptodeck COMMAND --help` for the same options inline.\n\n", p.Version)
		fmt.Fprint(w, "## Global controls\n\nUse `--color auto|always|never` anywhere before `--`. Automatic color is disabled for redirected output, `TERM=dumb`, or `NO_COLOR`. An explicit color flag takes priority. Operational commands accept `--json` for one ANSI-free JSON object on stdout; progress/errors go to stderr. `--help`/`-h` explains a command; `help COMMAND` is equivalent. `--version` prints the application version. Boolean flag values use `--flag=false`, not `--flag false`. Options may appear before or after a source/bundle.\n\n```sh\nskiptodeck run 'YOUTUBE_URL' --focus top-right\nskiptodeck html summary.md --theme github --layout slides-right\nskiptodeck themes --export my-themes\n```\n")
		return
	}
	c := useColor(colorMode(ctx), os.Stdout)
	fmt.Fprintf(w, "\n  %s  %s\n", paint(c, "1;36", "SkipToDeck"), p.Version)
	paragraph(w, "Turn a video presentation into slides, timed speech and illustrated reading notes.")
	fmt.Fprintln(w, paint(c, "1", "  USAGE"))
	fmt.Fprint(w, "    skiptodeck COMMAND [SOURCE | BUNDLE | FILE.md] [options]\n    skiptodeck help COMMAND\n")
	for _, group := range []struct {
		title string
		names []string
	}{{"GET THE MATERIAL", []string{"run", "batch", "sources", "extract", "doctor"}}, {"WRITE AND PRESENT", []string{"prepare", "rewrite", "validate", "render", "html", "pdf", "themes"}}, {"INSTALL AND MAINTAIN", []string{"install", "install-skill", "clean-output", "clean-cache"}}} {
		fmt.Fprintln(w, paint(c, "1", "  "+group.title))
		for _, name := range group.names {
			s, _ := specFor(name)
			fmt.Fprintf(w, "    %s %s\n", paint(c, "36", fmt.Sprintf("%-16s", s.Name)), s.Summary)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, paint(c, "1", "  START HERE"))
	fmt.Fprint(w, "    skiptodeck run 'YOUTUBE_URL' --focus top-right\n    skiptodeck html summary.md --theme github --layout slides-right\n    skiptodeck themes --export my-themes\n")
	fmt.Fprintln(w, paint(c, "1", "  GLOBAL OPTIONS"))
	fmt.Fprint(w, "    -h, --help                  Show help (also COMMAND --help)\n    --version                   Print the version\n    --color auto|always|never    Color mode; auto respects NO_COLOR / redirected output\n    --json                      Machine-readable result for operational commands\n")
	paragraph(w, "Source Markdown is always preserved. FFmpeg/ffprobe are needed for extraction; whisper.cpp and a model are optional for local ASR. The HTML converter needs only this executable.")
	paragraph(w, "Use --help on any command for every option, its default and runnable examples. Boolean values use --flag=false. Options may appear before or after the source. Templates is an alias for themes.")
	fmt.Fprint(w, "  Documentation: https://rhwy.github.io/skiptodeck/docs/\n")
}
func commandHelp(ctx context.Context, fs *flag.FlagSet) {
	s, _ := specFor(fs.Name())
	md, _ := ctx.Value(markdownHelp{}).(bool)
	c := useColor(colorMode(ctx), os.Stdout)
	w := io.Writer(os.Stdout)
	if md {
		fmt.Fprintf(w, "## %s\n\n%s\n\n%s\n\n```text\nskiptodeck %s %s\n```\n\n", s.Name, s.Summary, s.Detail, s.Name, s.Usage)
		fmt.Fprintln(w, "| Option | Default | Description |\n| --- | --- | --- |")
	} else {
		fmt.Fprintf(w, "\n  %s · %s\n\n", paint(c, "1;36", "skiptodeck "+s.Name), s.Summary)
		paragraph(w, s.Detail)
		fmt.Fprintln(w, paint(c, "1", "  USAGE"))
		fmt.Fprintf(w, "    skiptodeck %s %s\n\n", s.Name, s.Usage)
		fmt.Fprintln(w, paint(c, "1", "  OPTIONS"))
	}
	fs.VisitAll(func(f *flag.Flag) {
		kind := " VALUE"
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			kind = "[=BOOL]"
		}
		value := f.DefValue
		if md {
			switch f.Name {
			case "bin-dir":
				value = "platform user bin directory"
			case "dest":
				value = "CODEX_HOME/skills/skiptodeck"
			}
		}
		if f.Name == "endpoint" || f.Name == "rewrite-endpoint" {
			if value != "" {
				value = "from SLIDERS_MODEL_ENDPOINT"
			}
		}
		if value == "" {
			value = "—"
		}
		if md {
			esc := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
			fmt.Fprintf(w, "| `--%s%s` | %s | %s |\n", f.Name, kind, esc(value), esc(f.Usage))
			return
		}
		fmt.Fprintf(w, "    %s\n", paint(c, "36", "--"+f.Name+kind))
		for _, line := range wrap(f.Usage, 80) {
			fmt.Fprintln(w, "      "+line)
		}
		fmt.Fprintf(w, "      %s\n\n", paint(c, "2", "Default: "+value))
	})
	if md {
		fmt.Fprint(w, "\n### Examples\n")
		fmt.Fprintln(w, "```sh")
		for _, e := range s.Examples {
			fmt.Fprintln(w, e)
		}
		fmt.Fprint(w, "```\n")
		return
	}
	fmt.Fprint(w, "    -h, --help\n      Show this help.\n    --color auto|always|never\n      Terminal color (also respects NO_COLOR in auto mode).\n")
	fmt.Fprintln(w, paint(c, "1", "  EXAMPLES"))
	for _, e := range s.Examples {
		fmt.Fprintln(w, "    "+e)
	}
	fmt.Fprintln(w)
	if s.Name == "themes" || s.Name == "templates" {
		paragraph(w, "Built-ins: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github. Use --layout slides-left (default) or slides-right on HTML-producing commands.")
	}
}
func helpCommand(ctx context.Context, args []string) int {
	if len(args) == 1 && args[0] == "--markdown" {
		ctx = context.WithValue(ctx, markdownHelp{}, true)
		rootHelp(ctx, os.Stdout, true)
		for _, s := range commands {
			if code := run(ctx, []string{s.Name, "--help"}); code != 0 {
				return code
			}
		}
		return 0
	}
	if len(args) == 0 {
		rootHelp(ctx, os.Stdout, false)
		return 0
	}
	if len(args) == 1 {
		if _, ok := specFor(args[0]); ok {
			return run(ctx, []string{args[0], "--help"})
		}
	}
	fmt.Fprintln(os.Stderr, "Use skiptodeck help [COMMAND] or skiptodeck help --markdown.")
	return 2
}
func parseColor(args []string) ([]string, string, error) {
	mode := "auto"
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			out = append(out, args[i:]...)
			break
		}
		if a == "--color" {
			if i+1 == len(args) {
				return nil, "", fmt.Errorf("--color needs auto, always or never")
			}
			i++
			mode = args[i]
		} else if strings.HasPrefix(a, "--color=") {
			mode = strings.TrimPrefix(a, "--color=")
		} else {
			out = append(out, a)
		}
	}
	if mode != "auto" && mode != "always" && mode != "never" {
		return nil, "", fmt.Errorf("unknown color mode %q; use auto, always or never", mode)
	}
	return out, mode, nil
}
func parseCommandArgs(fs *flag.FlagSet, args []string) (string, error) {
	var flags, positions []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positions = append(positions, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.SplitN(strings.TrimLeft(a, "-"), "=", 2)
			if f := fs.Lookup(name[0]); f != nil && len(name) == 1 {
				b, ok := f.Value.(interface{ IsBoolFlag() bool })
				if !ok || !b.IsBoolFlag() {
					if i+1 < len(args) {
						i++
						flags = append(flags, args[i])
					}
				}
			}
		} else {
			positions = append(positions, a)
		}
	}
	if err := fs.Parse(flags); err != nil {
		return "", err
	}
	if len(positions) > 1 {
		return "", fmt.Errorf("one source/bundle/file is expected, got %d", len(positions))
	}
	if len(positions) == 1 {
		return positions[0], nil
	}
	return "", nil
}
func printResult(ctx context.Context, result map[string]any, jsonMode bool) {
	if observe, ok := ctx.Value(resultObserver{}).(func(map[string]any)); ok {
		observe(result)
		return
	}
	if jsonMode {
		_ = json.NewEncoder(os.Stdout).Encode(result)
		return
	}
	f := os.Stdout
	if result["status"] != "complete" {
		f = os.Stderr
	}
	c := useColor(colorMode(ctx), f)
	status := fmt.Sprint(result["status"])
	color := "32"
	if status != "complete" {
		color = "31"
	}
	fmt.Fprintf(f, "\n  %s  %s\n\n", paint(c, "1;"+color, strings.ToUpper(status)), paint(c, "1", "skiptodeck "+fmt.Sprint(result["command"])))
	for _, key := range []string{"version", "bundle", "markdown", "transcript", "html", "pdf", "images", "intermediates", "count", "failed", "theme", "layout", "binary", "skill", "directory", "error", "failed_stage", "model", "note", "path_note"} {
		v, ok := result[key]
		if !ok || v == "" || v == nil {
			continue
		}
		label := strings.ReplaceAll(key, "_", " ")
		fmt.Fprintf(f, "  %s %v\n", paint(c, "36", fmt.Sprintf("%-14s", label)), v)
	}
	if tools, ok := result["tools"].(map[string]string); ok {
		fmt.Fprintln(f, "  Dependencies")
		for _, name := range []string{"ffmpeg", "ffprobe", "whisper-cli"} {
			fmt.Fprintf(f, "    %-14s %s\n", name, tools[name])
		}
	}
	if stages, ok := result["stages"].(map[string]string); ok {
		keys := make([]string, 0, len(stages))
		for k := range stages {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintln(f, "  Stages")
		for _, k := range keys {
			fmt.Fprintf(f, "    %-14s %s\n", k, stages[k])
		}
	}
	if sources, ok := result["sources"].([]collection.Source); ok {
		for _, item := range sources {
			fmt.Fprintf(f, "  %s\n    %s\n", item.Title, item.Source)
		}
	}
	if ts, ok := result["themes"].([]map[string]string); ok {
		for _, t := range ts {
			fmt.Fprintf(f, "    %s %-8s %s\n", paint(c, "36", fmt.Sprintf("%-18s", t["name"])), t["mode"], t["description"])
		}
	}
	if warnings, ok := result["warnings"].([]string); ok {
		for _, v := range warnings {
			fmt.Fprintf(f, "  %s %s\n", paint(c, "33", "Warning:"), v)
		}
	}
	fmt.Fprintln(f)
}
