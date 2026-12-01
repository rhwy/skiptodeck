// Package delivery owns temporary acquisition work and publishes portable final files.
package delivery

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	p "sliders.local/sliders/internal/pipeline"
)

type Workspace struct {
	Base      string
	Temporary bool
}

func New(destination string, keep bool) (Workspace, error) {
	if e := os.MkdirAll(destination, 0755); e != nil {
		return Workspace{}, e
	}
	if keep {
		base, e := filepath.Abs(filepath.Join(destination, "output"))
		return Workspace{Base: base}, e
	}
	base, e := os.MkdirTemp("", "skiptodeck-work-")
	return Workspace{Base: base, Temporary: true}, e
}
func (w Workspace) Close() error {
	if w.Temporary {
		return os.RemoveAll(w.Base)
	}
	return nil
}

type Files struct {
	Markdown   string `json:"markdown"`
	Transcript string `json:"transcript"`
	HTML       string `json:"html,omitempty"`
	PDF        string `json:"pdf,omitempty"`
	Images     string `json:"images"`
}
type marker struct {
	Tool  string `json:"tool"`
	Root  string `json:"root"`
	Files Files  `json:"files"`
}

func Stem(title, id string) string {
	var b strings.Builder
	dash := false
	for _, r := range title {
		if b.Len() > 64 {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	name := strings.Trim(b.String(), "-")
	if name == "" {
		name = "presentation"
	}
	var safe strings.Builder
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			safe.WriteRune(r)
		}
	}
	return name + "--" + safe.String()
}
func Export(root, destination string) (Files, error) {
	m, e := p.Load(root)
	if e != nil {
		return Files{}, e
	}
	destination, e = filepath.Abs(destination)
	if e != nil {
		return Files{}, e
	}
	if e = os.MkdirAll(destination, 0755); e != nil {
		return Files{}, e
	}
	stem := Stem(m.Title, m.SourceID)
	files := Files{Markdown: filepath.Join(destination, stem+".md"), Transcript: filepath.Join(destination, stem+".transcript.md"), Images: filepath.Join(destination, stem+".images")}
	var slides []p.Slide
	b, e := os.ReadFile(filepath.Join(root, "slides.json"))
	if e != nil {
		return files, e
	}
	if e = json.Unmarshal(b, &slides); e != nil {
		return files, e
	}
	if e = os.MkdirAll(files.Images, 0755); e != nil {
		return files, e
	}
	replacements := []string{}
	for _, s := range slides {
		clean := filepath.Clean(filepath.FromSlash(s.Image))
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return files, fmt.Errorf("invalid bundle image path")
		}
		src := filepath.Join(root, clean)
		name := s.ID + filepath.Ext(src)
		dst := filepath.Join(files.Images, name)
		if e = copyFile(src, dst); e != nil {
			return files, e
		}
		old, _ := filepath.Rel(filepath.Join(root, "derived"), src)
		old = strings.ReplaceAll(filepath.ToSlash(old), " ", "%20")
		rel, _ := filepath.Rel(destination, dst)
		newURL := (&url.URL{Path: filepath.ToSlash(rel)}).String()
		replacements = append(replacements, "("+old+")", "("+newURL+")")
	}
	for _, doc := range []struct{ from, to string }{{"notes.md", files.Markdown}, {"transcript.md", files.Transcript}} {
		b, e = os.ReadFile(filepath.Join(root, "derived", doc.from))
		if e != nil {
			return files, e
		}
		if len(replacements) > 0 {
			b = []byte(strings.NewReplacer(replacements...).Replace(string(b)))
		}
		if !strings.HasPrefix(m.Source, "http://") && !strings.HasPrefix(m.Source, "https://") {
			b = []byte(strings.ReplaceAll(string(b), "**Source:** "+m.Source, "**Source:** "+filepath.Base(m.Source)))
		}
		if e = atomicWrite(doc.to, b); e != nil {
			return files, e
		}
	}
	return files, nil
}
func Mark(root string, files Files) error {
	root, e := filepath.Abs(root)
	if e != nil {
		return e
	}
	b, _ := json.MarshalIndent(marker{Tool: "skiptodeck", Root: root, Files: files}, "", "  ")
	return atomicWrite(filepath.Join(root, ".skiptodeck-work.json"), b)
}

// Clean removes only the exact managed bundle, after checking exported final documents still exist.
func Clean(root string) error {
	root, e := filepath.Abs(root)
	if e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(root, ".skiptodeck-work.json"))
	if e != nil {
		return fmt.Errorf("not a managed retained bundle: %w", e)
	}
	var m marker
	if e = json.Unmarshal(b, &m); e != nil {
		return e
	}
	if m.Tool != "skiptodeck" || m.Root != root {
		return fmt.Errorf("managed bundle identity does not match")
	}
	for _, path := range []string{m.Files.Markdown, m.Files.Transcript, m.Files.HTML, m.Files.PDF} {
		if path == "" {
			continue
		}
		rel, e := filepath.Rel(root, path)
		if e != nil || !(rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
			return fmt.Errorf("final documents must be outside the removable bundle")
		}
		if _, e = os.Stat(path); e != nil {
			return fmt.Errorf("final deliverable missing; keeping intermediates: %w", e)
		}
	}
	if m.Files.Images != "" {
		if _, e = os.Stat(m.Files.Images); e != nil {
			return e
		}
	}
	return os.RemoveAll(root)
}
func atomicWrite(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".skiptodeck-delivery-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func copyFile(source, target string) error {
	in, e := os.Open(source)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.CreateTemp(filepath.Dir(target), ".skiptodeck-image-")
	if e != nil {
		return e
	}
	defer os.Remove(out.Name())
	if _, e = io.Copy(out, in); e != nil {
		out.Close()
		return e
	}
	if e = out.Close(); e != nil {
		return e
	}
	return os.Rename(out.Name(), target)
}
