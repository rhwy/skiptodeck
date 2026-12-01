package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func localPresentation(t *testing.T) (string, string, string) {
	t.Helper()
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("native FFmpeg not installed")
	}
	if _, e := exec.LookPath("ffprobe"); e != nil {
		t.Skip("native ffprobe not installed")
	}
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	os.Mkdir(input, 0755)
	video := filepath.Join(input, "talk.mkv")
	sub := filepath.Join(dir, "speech.srt")
	cmd := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=320x180:r=1:d=2", "-f", "lavfi", "-i", "color=c=blue:s=320x180:r=1:d=4", "-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0[v]", "-map", "[v]", "-c:v", "ffv1", "-threads", "1", video)
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("video fixture: %v %s", e, b)
	}
	os.WriteFile(sub, []byte("1\n00:00:00,000 --> 00:00:01,000\nINTRO_NOT_IN_FINAL\n\n2\n00:00:02,000 --> 00:00:03,000\nUseful content with café and résumé.\n\n3\n00:00:04,000 --> 00:00:05,000\nFinal explanation.\n"), 0644)
	return dir, video, sub
}
func TestDeliverablesSkipRetentionAndCleanup(t *testing.T) {
	dir, video, sub := localPresentation(t)
	dest := filepath.Join(dir, "final")
	args := []string{"run", video, "--transcript-file", sub, "--skip", "2", "--cooldown", "0", "--pdf", "--out", dest, "--json"}
	code, out, diagnostic := captureRun(t, args...)
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, diagnostic)
	}
	var result map[string]any
	if e := json.Unmarshal([]byte(out), &result); e != nil {
		t.Fatal(e)
	}
	if _, ok := result["bundle"]; ok {
		t.Fatal("default retained an intermediate bundle")
	}
	if result["intermediates"] != "removed" {
		t.Fatal(result)
	}
	md, _ := os.ReadFile(result["markdown"].(string))
	if strings.Contains(string(md), "INTRO_NOT_IN_FINAL") || !strings.Contains(string(md), "0:02") || !strings.Contains(string(md), "Useful content") {
		t.Fatal(string(md))
	}
	if _, e := os.Stat(filepath.Join(dest, "output")); !os.IsNotExist(e) {
		t.Fatal("default left a source folder")
	}
	pdf, _ := os.ReadFile(result["pdf"].(string))
	if !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Fatal("missing PDF")
	}
	code, out, diagnostic = captureRun(t, append(args, "--keep-output")...)
	if code != 0 {
		t.Fatalf("%s %s", out, diagnostic)
	}
	json.Unmarshal([]byte(out), &result)
	bundle := result["bundle"].(string)
	var slides []struct {
		StartMS   int64 `json:"start_ms"`
		CaptureMS int64 `json:"capture_ms"`
	}
	b, _ := os.ReadFile(filepath.Join(bundle, "slides.json"))
	json.Unmarshal(b, &slides)
	if len(slides) != 1 || slides[0].StartMS != 2000 || slides[0].CaptureMS != 2000 {
		t.Fatalf("wrong original times: %+v", slides)
	}
	raw, _ := os.ReadFile(filepath.Join(bundle, "transcript/segments.json"))
	if !strings.Contains(string(raw), "INTRO_NOT_IN_FINAL") {
		t.Fatal("raw evidence was lost")
	}
	code, out, _ = captureRun(t, "clean-output", bundle, "--json")
	if code != 0 {
		t.Fatal(out)
	}
	if _, e := os.Stat(bundle); !os.IsNotExist(e) {
		t.Fatal("bundle not cleaned")
	}
	for _, key := range []string{"markdown", "transcript", "html", "pdf", "images"} {
		if _, e := os.Stat(result[key].(string)); e != nil {
			t.Fatal("removed final", key)
		}
	}
	if _, e := os.Stat(video); e != nil {
		t.Fatal("removed source video")
	}
	code, _, _ = captureRun(t, "clean-output", filepath.Dir(video))
	if code == 0 {
		t.Fatal("removed unmanaged folder")
	}
}
func TestBatchFolderCreatesLinkedDocuments(t *testing.T) {
	dir, video, sub := localPresentation(t)
	b, _ := os.ReadFile(video)
	os.WriteFile(filepath.Join(filepath.Dir(video), "second.mkv"), b, 0644)
	dest := filepath.Join(dir, "site")
	code, out, diagnostic := captureRun(t, "batch", filepath.Dir(video), "--transcript-file", sub, "--skip", "2", "--out", dest, "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, diagnostic)
	}
	var result struct {
		Count int              `json:"count"`
		Items []map[string]any `json:"items"`
	}
	if e := json.Unmarshal([]byte(out), &result); e != nil {
		t.Fatal(e)
	}
	if result.Count != 2 || len(result.Items) != 2 {
		t.Fatal(out)
	}
	for _, item := range result.Items {
		if _, e := os.Stat(item["markdown"].(string)); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"index.md", "index.html"} {
		b, e := os.ReadFile(filepath.Join(dest, name))
		if e != nil || !strings.Contains(string(b), "second") {
			t.Fatal(name, e)
		}
	}
}
