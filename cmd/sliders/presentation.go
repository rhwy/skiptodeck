package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"sliders.local/sliders/internal/collection"
	"sliders.local/sliders/internal/delivery"
	"sliders.local/sliders/internal/install"
	p "sliders.local/sliders/internal/pipeline"
	"sliders.local/sliders/internal/presentation"
)

func presentationCommand(ctx context.Context, cmd string, args []string) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	var output, layout, sides, binDir, dest, pdfFont string
	var alsoPDF bool
	var embedImages, jsonMode bool
	fs.SetOutput(io.Discard)
	fs.Usage = func() { commandHelp(ctx, fs) }
	fs.BoolVar(&jsonMode, "json", false, "machine-readable result")
	switch cmd {
	case "html", "pdf":
		fs.StringVar(&output, "output", "", "HTML output (defaults beside input Markdown)")
		htmlFlags(fs, &layout, &sides)
		fs.BoolVar(&embedImages, "embed-images", true, "embed local raster images in portable HTML")
		fs.BoolVar(&alsoPDF, "pdf", false, "also render native PDF")
		fs.StringVar(&pdfFont, "pdf-font", "", "TrueType font path for additional Unicode scripts")
	case "themes", "templates":
		fs.StringVar(&dest, "export", "", "export editable template starters to a directory")
	case "install":
		fs.StringVar(&binDir, "bin-dir", install.DefaultBin(), "user binary directory")
	case "install-skill":
		fs.StringVar(&dest, "dest", install.DefaultSkill(), "destination skill directory")
	}
	pos, err := parseCommandArgs(fs, args)
	if err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintf(os.Stderr, "%v\nUse skiptodeck %s --help for options and examples.\n", err, cmd)
		return 2
	}
	if cmd != "html" && cmd != "pdf" && cmd != "sources" && cmd != "clean-output" && pos != "" {
		fmt.Fprintln(os.Stderr, "unexpected positional argument")
		return 2
	}
	result := map[string]any{"command": cmd, "status": "complete"}
	switch cmd {
	case "html", "pdf":
		if pos == "" {
			fmt.Fprintln(os.Stderr, "Markdown file required")
			return 2
		}
		opt := presentation.Options{Template: layout, Layout: sides, EmbedImages: embedImages}
		if cmd == "pdf" {
			if output == "" {
				output = strings.TrimSuffix(pos, filepath.Ext(pos)) + ".pdf"
			}
			err = presentation.PDF(pos, output, opt, pdfFont)
			result["pdf"] = output
			if err == nil {
				html := strings.TrimSuffix(output, filepath.Ext(output)) + ".html"
				err = presentation.Convert(pos, html, opt)
				result["html"] = html
			}
		} else {
			if output == "" {
				output = strings.TrimSuffix(pos, filepath.Ext(pos)) + ".html"
			}
			err = presentation.Convert(pos, output, opt)
			result["html"] = output
			if err == nil && alsoPDF {
				pdf := strings.TrimSuffix(output, filepath.Ext(output)) + ".pdf"
				err = presentation.PDF(pos, pdf, opt, pdfFont)
				result["pdf"] = pdf
			}
		}
		result["markdown"] = pos
		result["theme"] = layout
		result["layout"] = sides
	case "sources":
		if pos == "" {
			fmt.Fprintln(os.Stderr, "folder or playlist URL required")
			return 2
		}
		var sources []collection.Source
		sources, err = collection.List(ctx, pos)
		result["sources"] = sources
		result["count"] = len(sources)
	case "clean-output":
		if pos == "" {
			fmt.Fprintln(os.Stderr, "managed retained bundle path required")
			return 2
		}
		err = delivery.Clean(pos)
		result["intermediates"] = "removed"
		result["directory"] = pos

	case "themes", "templates":
		result["templates"] = presentation.Names
		result["themes"] = presentation.ThemeList()
		if dest != "" {
			err = presentation.Export(dest)
			result["directory"] = dest
		}
	case "install":
		var path string
		path, err = install.CLI(binDir)
		result["binary"] = path
		result["path_note"] = "Add the containing directory to PATH, or use scripts/install.sh / install.ps1 to configure it automatically."
	case "install-skill":
		var path string
		path, err = install.Skill(dest, p.Version)
		result["skill"] = path
	}
	code := 0
	if err != nil {
		code = 6
		result["status"] = "failed"
		result["error"] = err.Error()
		if jsonMode {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	printResult(ctx, result, jsonMode)
	return code
}

func htmlFlags(fs *flag.FlagSet, theme, layout *string) {
	fs.StringVar(theme, "theme", "reader", "built-in palette: reader, studio, paper, solarized-light, solarized-dark, monokai, ubuntu, github (or custom template file)")
	fs.StringVar(theme, "template", "reader", "alias for --theme; accepts an exported/custom Go HTML template path")
	fs.StringVar(layout, "layout", "slides-left", "column/reading order: slides-left or slides-right; independent of the theme")
}
