// docgen keeps the checked-in Markdown command reference and formatted guide in sync.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	documentation "sliders.local/sliders/internal/docsite"
	"strings"
)

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func build() error {
	check := flag.Bool("check", false, "verify generated reference without modifying files")
	out := flag.String("out", "dist/site/docs", "formatted guide output directory")
	flag.Parse()
	cmd := exec.Command("go", "run", "./cmd/sliders", "help", "--markdown")
	// Environment-configured endpoints, models and personal paths must never enter published docs.
	for _, v := range os.Environ() {
		key := strings.SplitN(v, "=", 2)[0]
		if !strings.HasPrefix(key, "SLIDERS_") && key != "NO_COLOR" {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "NO_COLOR=1", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		return err
	}
	path := filepath.Join("docs", "guide", "reference.md")
	if *check {
		old, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), b) {
			return fmt.Errorf("command reference is stale; run ./scripts/build-docs.sh")
		}
		return nil
	}
	if err = os.WriteFile(path, b, 0644); err != nil {
		return err
	}
	return documentation.Build("docs/guide", *out)
}
