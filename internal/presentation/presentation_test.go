package presentation

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a slide.png"), b.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(dir, "notes.md")
	source := "# The talk\n\n> AI summary.\n\n## First — 00:12\n\n![One](a%20slide.png)\n\n*[00:12](https://www.youtube.com/watch?v=test&t=12)*\n\nFirst **claim**.\n\n### Detail\n\n- Some evidence\n\n## Second\n\n![Two](a%20slide.png)\n\n[01:23](https://www.youtube.com/watch?v=test&t=83)\n\nSecond claim.\n\n## Speech at 02:00\n\nNo slide here.\n\n<script>alert(1)</script>\n\n[bad](javascript:alert(1))\n"
	if err := os.WriteFile(input, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	return dir, input
}
func TestAssociationAndOfflineTemplates(t *testing.T) {
	dir, input := fixture(t)
	source, _ := os.ReadFile(input)
	doc, err := parse(source, dir, dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Sections) != 3 {
		t.Fatalf("sections: %#v", doc.Sections)
	}
	a, b, c := doc.Sections[0], doc.Sections[1], doc.Sections[2]
	if a.Time != "00:12" || !strings.Contains(a.TimeURL, "t=12") || len(a.Images) != 1 || !strings.Contains(string(a.HTML), "First <strong>claim</strong>") || strings.Contains(string(a.HTML), "Second claim") {
		t.Fatalf("first association: %+v", a)
	}
	if b.Time != "01:23" || len(b.Images) != 1 || !strings.Contains(string(b.HTML), "Second claim") || len(c.Images) != 0 {
		t.Fatal("wrong image/text association")
	}
	for _, name := range Names {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name+".html")
			if err := Convert(input, path, Options{Template: name, EmbedImages: true}); err != nil {
				t.Fatal(err)
			}
			b, _ := os.ReadFile(path)
			html := string(b)
			for _, want := range []string{"data:image/png;base64,", "First <strong>claim</strong>", "Second claim", "<h3>Detail</h3>", "grid-template-columns"} {
				if !strings.Contains(html, want) {
					t.Fatalf("missing %s", want)
				}
			}
			for _, bad := range []string{"#ZgotmplZ", "<script>", "href=\"javascript:"} {
				if strings.Contains(html, bad) {
					t.Fatalf("unsafe or broken output %s", bad)
				}
			}
		})
	}
	after, _ := os.ReadFile(input)
	if !bytes.Equal(source, after) {
		t.Fatal("Markdown changed")
	}
}
func TestImageLedCustomAndRebased(t *testing.T) {
	dir, input := fixture(t)
	source := []byte("# Notes\n\n![One](a%20slide.png)\n\nTimestamp: 00:01\n\nFirst.\n\n![Two](a%20slide.png)\n\nTimestamp: 00:20\n\nSecond.")
	if err := os.WriteFile(input, source, 0644); err != nil {
		t.Fatal(err)
	}
	doc, err := parse(source, dir, filepath.Join(dir, "html"), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Sections) != 2 || string(doc.Sections[0].Images[0].URL) != "../a%20slide.png" || doc.Sections[1].Time != "00:20" {
		t.Fatalf("%+v", doc)
	}
	custom := filepath.Join(dir, "custom.html")
	os.WriteFile(custom, []byte(`<title>{{.Title}}</title>{{range .Sections}}<aside>{{.Time}}</aside>{{.HTML}}{{end}}`), 0644)
	out := filepath.Join(dir, "custom-output.html")
	if err := Convert(input, out, Options{Template: custom, EmbedImages: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if !strings.Contains(string(b), "<aside>00:20</aside>") {
		t.Fatal(string(b))
	}
	if err := Convert(input, input, Options{}); err == nil {
		t.Fatal("allowed source overwrite")
	}
	if err := Convert(input, out, Options{Template: "missing"}); err == nil {
		t.Fatal("unknown template accepted")
	}
}
func TestMissingAndUnsafeImages(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "notes.md")
	for _, image := range []string{"missing.png", "javascript:alert(1)", "file:///etc/passwd"} {
		os.WriteFile(input, []byte("## Test\n\n![x]("+image+")\n"), 0644)
		if err := Convert(input, filepath.Join(dir, "out.html"), Options{EmbedImages: true}); err == nil {
			t.Fatalf("accepted %s", image)
		}
	}
}
