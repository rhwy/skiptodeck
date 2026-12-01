package docsite

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestGuideBuildAndLocalLinks(t *testing.T) {
	source := filepath.Join("..", "..", "docs", "guide")
	out := t.TempDir()
	if err := Build(source, out); err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`href="([^"]+)"`)
	ids := regexp.MustCompile(`id="([^"]+)"`)
	for _, p := range Pages {
		html := filepath.Join(out, strings.TrimSuffix(p.File, ".md")+".html")
		b, err := os.ReadFile(html)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `aria-current="page"`) || strings.Contains(string(b), `href="#"`) {
			t.Fatal("missing page state or heading anchor")
		}
		original, _ := os.ReadFile(filepath.Join(source, p.File))
		download, _ := os.ReadFile(filepath.Join(out, p.File))
		if string(original) != string(download) {
			t.Fatal("Markdown source changed")
		}
		for _, match := range links.FindAllStringSubmatch(string(b), -1) {
			u, err := url.Parse(match[1])
			if err != nil {
				t.Fatal(err)
			}
			if u.IsAbs() || u.Host != "" || strings.HasPrefix(u.Path, "../") {
				continue
			}
			target := html
			if u.Path != "" {
				target = filepath.Join(out, filepath.FromSlash(u.Path))
			}
			content, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("broken local link in %s: %s", p.File, match[1])
			}
			if u.Fragment != "" {
				found := false
				for _, id := range ids.FindAllStringSubmatch(string(content), -1) {
					if id[1] == u.Fragment {
						found = true
					}
				}
				if !found {
					t.Fatalf("broken fragment %s in %s", match[1], p.File)
				}
			}
		}
	}
}
func TestUnsafeMarkupAndMarkdownLinks(t *testing.T) {
	doc, err := render([]byte("# Guide\n\n## Native setup\n\n[Install](installation.md#native-prerequisites)\n\n<script>alert(1)</script>\n\n```sh\nskiptodeck --help\n```\n"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(doc.Content)
	if strings.Contains(s, "<script>") || !strings.Contains(s, `href="installation.html#native-prerequisites"`) || len(doc.TOC) != 1 || doc.TOC[0].ID != "native-setup" {
		t.Fatal(s)
	}
}
