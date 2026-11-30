package pipeline

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	youtube "github.com/kkdai/youtube/v2"
)

func TestCaptionSourcesAndTimings(t *testing.T) {
	xml := []byte(`<timedtext><body><p t="1000" d="2000"><s>Hello</s><s> world &amp; friends</s></p></body></timedtext>`)
	s, e := ParseXML(xml)
	if e != nil || len(s) != 1 || s[0].Text != "Hello world & friends" || s[0].EndMS != 3000 {
		t.Fatalf("%+v %v", s, e)
	}
	for _, input := range []string{"WEBVTT\n\n00:00:01.000 --> 00:00:02.500 align:start\n<b>Hello</b> <unk>\n", "1\n00:00:01,000 --> 00:00:02,500\nHello <unk>\n"} {
		s, e = ParseTimed([]byte(input), 12900)
		if e != nil || s[0].StartMS != 13900 || s[0].EndMS != 15400 || !strings.Contains(s[0].Text, "<unk>") {
			t.Fatalf("%+v %v", s, e)
		}
	}
	for _, bad := range []string{"NaN:01", "-1:00", "00:Inf"} {
		if _, e = timestamp(bad); e == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}
func TestSimilarityAndIgnoredSpeakerRegion(t *testing.T) {
	a := image.NewGray(image.Rect(0, 0, 480, 280))
	b := image.NewGray(a.Bounds())
	for y := 0; y < 280; y++ {
		for x := 0; x < 480; x++ {
			a.SetGray(x, y, color.Gray{Y: 200})
			b.SetGray(x, y, color.Gray{Y: 200})
			if x < 120 {
				b.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}
	plain := Config{}
	av, mask, e := comparison(a, plain)
	if e != nil {
		t.Fatal(e)
	}
	bv, _, _ := comparison(b, plain)
	if SSIM(av, bv, mask) > .9 {
		t.Fatal("full frame missed substantial change")
	}
	roi := Config{Exclude: []string{"0%,0%-25%,100%"}}
	av, mask, e = comparison(a, roi)
	if e != nil {
		t.Fatal(e)
	}
	bv, _, _ = comparison(b, roi)
	if v := SSIM(av, bv, mask); v < .99999 {
		t.Fatalf("ignored speaker motion changed similarity: %f", v)
	}
	if _, _, e = comparison(a, Config{Exclude: []string{"0%,0%-100%,100%"}}); e == nil {
		t.Fatal("empty comparison mask accepted")
	}
}
func TestOverlapOwnershipTieAndUnassigned(t *testing.T) {
	slides := []Slide{{ID: "a", StartMS: 1000, EndMS: 2000}, {ID: "b", StartMS: 2000, EndMS: 3000}}
	links := Align(slides, []Segment{{ID: "cross", StartMS: 1900, EndMS: 2600}, {ID: "tie", StartMS: 1500, EndMS: 2500}, {ID: "zero", StartMS: 2000, EndMS: 2000}, {ID: "intro", StartMS: 0, EndMS: 500}})
	if links[0].Owner != "b" || links[0].Overlaps["a"] != 100 || links[1].Owner != "a" || links[2].Owner != "b" || links[3].Owner != "" {
		t.Fatalf("%+v", links)
	}
}
func TestPreparedUnitTamperingIsRejected(t *testing.T) {
	root := fixture(t)
	_, idx, _, e := ReadUnits(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = writeBytes(filepath.Join(root, idx.Units[0]), []byte(`{}`)); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e = ReadUnits(root); e == nil {
		t.Fatal("changed prepared unit accepted")
	}
}
func TestRenderRelativeBundle(t *testing.T) {
	root := fixture(t)
	cwd, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	relative, e := filepath.Rel(cwd, root)
	if e != nil {
		t.Fatal(e)
	}
	if e = Render(relative, "", ""); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(root, "derived/notes.md")); e != nil {
		t.Fatal(e)
	}
}
func TestCaptionPriorityAndRawBytes(t *testing.T) {
	raw := `<transcript><text start="0" dur="1">manual text</text></transcript>`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/manual" {
			t.Error("automatic track selected before manual")
		}
		w.Write([]byte(raw))
	}))
	defer server.Close()
	v := &youtube.Video{CaptionTracks: []youtube.CaptionTrack{{LanguageCode: "en", Kind: "asr", BaseURL: server.URL + "/auto"}, {LanguageCode: "fr", BaseURL: server.URL + "/fr"}, {LanguageCode: "en", BaseURL: server.URL + "/manual"}}}
	b, _, kind, lang, e := fetchCaptions(context.Background(), server.Client(), v, "en")
	if e != nil || string(b) != raw || kind != "manual" || lang != "en" {
		t.Fatalf("%s %s %v", kind, lang, e)
	}
}
func TestAlignmentCrossingTieZeroAndUnassigned(t *testing.T) {
	slides := []Slide{{ID: "a", StartMS: 1000, EndMS: 2000}, {ID: "b", StartMS: 2000, EndMS: 3000}}
	segments := []Segment{{ID: "cross", StartMS: 1800, EndMS: 2500}, {ID: "tie", StartMS: 1500, EndMS: 2500}, {ID: "zero", StartMS: 2000, EndMS: 2000}, {ID: "intro", StartMS: 0, EndMS: 500}}
	l := Align(slides, segments)
	if l[0].Owner != "b" || l[0].Overlaps["a"] != 200 || l[1].Owner != "a" || l[2].Owner != "b" || l[3].Owner != "" {
		t.Fatalf("%+v", l)
	}
}
func TestROIIgnoresSpeakerMotion(t *testing.T) {
	a := image.NewGray(image.Rect(0, 0, 480, 280))
	b := image.NewGray(a.Bounds())
	for y := 0; y < 280; y++ {
		for x := 0; x < 480; x++ {
			a.SetGray(x, y, color.Gray{100})
			b.SetGray(x, y, color.Gray{100})
			if x < 120 {
				b.SetGray(x, y, color.Gray{240})
			}
		}
	}
	av, mask, e := comparison(a, Config{Exclude: []string{"0%,0%-25%,100%"}})
	if e != nil {
		t.Fatal(e)
	}
	bv, _, _ := comparison(b, Config{})
	if SSIM(av, bv, mask) < .999 {
		t.Fatal("ignored speaker changed score")
	}
	_, full, _ := comparison(a, Config{})
	if SSIM(av, bv, full) > .99 {
		t.Fatal("full comparison missed change")
	}
	if _, _, e = comparison(a, Config{Exclude: []string{"0%,0%-100%,100%"}}); e == nil {
		t.Fatal("empty ROI accepted")
	}
}
func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	m := &Manifest{SchemaVersion: Schema, SourceID: "test", Source: "local", Title: "Fixture", DurationMS: 3000, Stages: map[string]string{}, Artifacts: map[string]Artifact{}}
	if e := save(root, m); e != nil {
		t.Fatal(e)
	}
	writeJSON(filepath.Join(root, "transcript/segments.json"), Transcript{Language: "en", Segments: []Segment{{ID: "s1", StartMS: 0, EndMS: 1000, Text: "Hello world.", RawRef: "raw"}, {ID: "s2", StartMS: 1000, EndMS: 2000, Text: "A qualification.", RawRef: "raw"}}})
	if e := Prepare(root, PrepConfig{ContextMS: 1000, MaxWords: 20}); e != nil {
		t.Fatal(e)
	}
	return root
}
func goodRewrite(t *testing.T, root string) Rewrite {
	t.Helper()
	_, idx, units, e := ReadUnits(root)
	if e != nil {
		t.Fatal(e)
	}
	w := Rewrite{SchemaVersion: Schema, Revision: idx.Revision, Writer: "fixture"}
	for _, u := range units {
		v := WrittenUnit{ID: u.ID}
		for _, s := range u.Primary {
			v.Paragraphs = append(v.Paragraphs, Paragraph{Text: s.Text, SourceIDs: []string{s.ID}})
			v.Coverage = append(v.Coverage, Coverage{SegmentID: s.ID, Status: "rewritten"})
		}
		w.Units = append(w.Units, v)
	}
	return w
}
func TestRewriteRejectsMissingDuplicateContextAndStale(t *testing.T) {
	for _, kind := range []string{"missing", "duplicate", "unknown", "stale", "no-prose"} {
		t.Run(kind, func(t *testing.T) {
			root := fixture(t)
			w := goodRewrite(t, root)
			switch kind {
			case "missing":
				w.Units[0].Coverage = w.Units[0].Coverage[1:]
			case "duplicate":
				w.Units[0].Coverage = append(w.Units[0].Coverage, w.Units[0].Coverage[0])
			case "unknown":
				w.Units[0].Paragraphs[0].SourceIDs = []string{"context-only"}
			case "stale":
				w.Revision = "old"
			case "no-prose":
				w.Units[0].Paragraphs = nil
			}
			path := filepath.Join(root, "rewrite.json")
			writeJSON(path, w)
			if _, e := Validate(root, path); e == nil {
				t.Fatal("invalid rewrite accepted")
			}
		})
	}
}
func TestPreparationIntegrityAndUnassignedRendering(t *testing.T) {
	root := fixture(t)
	w := goodRewrite(t, root)
	path := filepath.Join(root, "rewrite.json")
	writeJSON(path, w)
	if e := Render(root, path, ""); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(filepath.Join(root, "derived/notes.md"))
	if !strings.Contains(string(b), "Speech at 0:00") || !strings.Contains(string(b), "qualification") {
		t.Fatal(string(b))
	}
	writeBytes(filepath.Join(root, "transcript/segments.json"), []byte(`{}`))
	if _, e := Validate(root, path); e == nil {
		t.Fatal("changed source accepted")
	}
}
func TestOptionalModelExchange(t *testing.T) {
	root := fixture(t)
	w := goodRewrite(t, root)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Error("expected POST")
		}
		text, _ := json.Marshal(w.Units[0])
		json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(text)}}}})
	}))
	defer server.Close()
	if e := RewriteModel(context.Background(), root, ModelConfig{Endpoint: server.URL, Model: "fixture", Timeout: time.Second}); e != nil {
		t.Fatal(e)
	}
	if _, e := Validate(root, filepath.Join(root, "derived/rewrite.json")); e != nil {
		t.Fatal(e)
	}
}
func TestLocalVideoWorkflowAndReuse(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip("FFmpeg unavailable")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "talk.mp4")
	c := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=c=white:s=480x280:d=2:r=5", "-f", "lavfi", "-i", "color=c=black:s=480x280:d=2:r=5", "-filter_complex", "[0:v][1:v]concat=n=2:v=1:a=0", "-c:v", "libx264", "-pix_fmt", "yuv420p", video)
	if b, e := c.CombinedOutput(); e != nil {
		t.Fatalf("%s %v", b, e)
	}
	captions := filepath.Join(dir, "captions.vtt")
	os.WriteFile(captions, []byte("WEBVTT\n\n00:00:00.000 --> 00:00:02.500\nFirst thought.\n\n00:00:02.500 --> 00:00:04.000\nSecond thought.\n"), 0600)
	cfg := Config{Out: filepath.Join(dir, "out"), Only: "all", Language: "en", TranscriptSource: "file", TranscriptFile: captions, PlayerParams: "2AMB", Sample: 1, Similarity: .85, FFmpeg: "ffmpeg", FFprobe: "ffprobe", Whisper: "whisper-cli", Timeout: time.Second}
	root, m, e := Extract(context.Background(), video, cfg)
	if e != nil {
		t.Fatal(e)
	}
	if m.DurationMS < 3900 {
		t.Fatal("local duration missing")
	}
	var slides []Slide
	readJSON(filepath.Join(root, "slides.json"), &slides)
	if len(slides) != 2 {
		t.Fatalf("slides: %+v", slides)
	}
	if e = Prepare(root, PrepConfig{ContextMS: 1000, MaxWords: 100}); e != nil {
		t.Fatal(e)
	}
	if e = Render(root, "", ""); e != nil {
		t.Fatal(e)
	}
	_, m, e = Extract(context.Background(), video, cfg)
	if e != nil || m.Stages["slides"] != "reused" || m.Stages["transcript"] != "reused" {
		t.Fatalf("reuse %+v %v", m.Stages, e)
	}
}
