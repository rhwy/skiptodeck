package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sliders.local/sliders/internal/install"
	p "sliders.local/sliders/internal/pipeline"
	"sliders.local/sliders/internal/presentation"
)

func presentationCommand(cmd string, args []string) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	var pos, output, layout, binDir, dest string
	var embedImages, jsonMode bool
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		pos = args[0]
		args = args[1:]
	}
	fs.BoolVar(&jsonMode, "json", false, "machine-readable result")
	switch cmd {
	case "html":
		fs.StringVar(&output, "output", "", "HTML output (defaults beside input Markdown)")
		fs.StringVar(&layout, "template", "reader", "reader, studio, paper, or trusted Go HTML template file")
		fs.BoolVar(&embedImages, "embed-images", true, "embed local raster images in portable HTML")
	case "templates":
		fs.StringVar(&dest, "export", "", "export editable template starters to a directory")
	case "install":
		fs.StringVar(&binDir, "bin-dir", install.DefaultBin(), "user binary directory")
	case "install-skill":
		fs.StringVar(&dest, "dest", install.DefaultSkill(), "destination skill directory")
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if pos == "" && fs.NArg() > 0 {
		pos = fs.Arg(0)
	} else if fs.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional argument")
		return 2
	}
	if fs.NArg() > 1 || (cmd != "html" && pos != "") {
		fmt.Fprintln(os.Stderr, "unexpected positional argument")
		return 2
	}
	result := map[string]any{"command": cmd, "status": "complete"}
	var err error
	switch cmd {
	case "html":
		if pos == "" {
			fmt.Fprintln(os.Stderr, "Markdown file required")
			return 2
		}
		if output == "" {
			output = strings.TrimSuffix(pos, filepath.Ext(pos)) + ".html"
		}
		err = presentation.Convert(pos, output, presentation.Options{Template: layout, EmbedImages: embedImages})
		result["markdown"] = pos
		result["html"] = output
	case "templates":
		result["templates"] = presentation.Names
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
		fmt.Fprintln(os.Stderr, err)
	}
	enc := json.NewEncoder(os.Stdout)
	if !jsonMode {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(result)
	return code
}
