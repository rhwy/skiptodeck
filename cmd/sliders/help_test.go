package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureRun(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	out, err := os.CreateTemp(t.TempDir(), "stdout-")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	diagnostic, err := os.CreateTemp(t.TempDir(), "stderr-")
	if err != nil {
		t.Fatal(err)
	}
	defer diagnostic.Close()
	previousOut, previousErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = out, diagnostic
	defer func() { os.Stdout, os.Stderr = previousOut, previousErr }()
	code := run(context.Background(), args)
	out.Seek(0, 0)
	diagnostic.Seek(0, 0)
	a, _ := io.ReadAll(out)
	b, _ := io.ReadAll(diagnostic)
	return code, string(a), string(b)
}
func TestHelpAndColorContract(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	code, out, err := captureRun(t, "--help")
	if code != 0 || err != "" || strings.Contains(out, "\x1b[") || strings.Count(out, "\n") < 25 {
		t.Fatalf("root help: %d %q %q", code, out, err)
	}
	for _, text := range []string{"GET THE MATERIAL", "WRITE AND PRESENT", "run", "html", "themes", "--color", "--json", "START HERE"} {
		if !strings.Contains(out, text) {
			t.Fatalf("missing %s", text)
		}
	}
	for _, cmd := range commands {
		t.Run(cmd.Name, func(t *testing.T) {
			code, out, err := captureRun(t, "help", cmd.Name)
			if code != 0 || err != "" {
				t.Fatalf("%d %s", code, err)
			}
			for _, text := range []string{cmd.Summary, "USAGE", "OPTIONS", "EXAMPLES", "--json"} {
				if !strings.Contains(out, text) {
					t.Fatalf("missing %s in %s", text, cmd.Name)
				}
			}
		})
	}
	code, out, _ = captureRun(t, "--color=always", "--help")
	if code != 0 || !strings.Contains(out, "\x1b[") {
		t.Fatal("explicit color not honored")
	}
	code, out, _ = captureRun(t, "themes", "--color=always", "--json")
	var data map[string]any
	if code != 0 || strings.Contains(out, "\x1b[") || json.Unmarshal([]byte(out), &data) != nil {
		t.Fatal("colored JSON", out)
	}
	if len(data["themes"].([]any)) != 8 {
		t.Fatal("missing theme metadata")
	}
	code, _, err = captureRun(t, "--color", "invalid", "--help")
	if code != 2 || !strings.Contains(err, "color mode") {
		t.Fatal("invalid color not explained")
	}
	code, out, _ = captureRun(t, "help", "--markdown")
	if code != 0 || !strings.Contains(out, "| `--focus VALUE`") || !strings.Contains(out, "## html") || strings.Contains(out, "\x1b[") {
		t.Fatal("incomplete Markdown reference")
	}
}
func TestInterleavedArgsAndLayoutConversion(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	os.WriteFile(input, []byte("# Talk\n\n## First 00:01\n\nSome speech."), 0644)
	output := filepath.Join(dir, "notes.html")
	code, out, err := captureRun(t, "html", "--theme", "monokai", input, "--layout", "slides-right", "--output", output, "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, err)
	}
	b, _ := os.ReadFile(output)
	if !strings.Contains(string(b), `data-layout="slides-right"`) || !strings.Contains(string(b), `data-theme="monokai"`) {
		t.Fatal("wrong presentation options")
	}
	code, _, _ = captureRun(t, "html", input, input)
	if code != 2 {
		t.Fatal("duplicate positional accepted")
	}
	code, _, _ = captureRun(t, "html", input, "--layout", "diagonal")
	if code != 6 {
		t.Fatal("invalid layout accepted")
	}
}
