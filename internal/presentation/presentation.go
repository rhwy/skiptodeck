// Package presentation renders ordinary timestamped Markdown using offline HTML templates.
package presentation

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

//go:embed templates/*
var templates embed.FS

type Theme struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Mode        string `json:"mode"`
	Description string `json:"description"`
}

var Themes = loadThemes()
var Names = func() []string {
	var names []string
	for _, t := range Themes {
		names = append(names, t.Name)
	}
	return names
}()

func loadThemes() []Theme {
	b, err := templates.ReadFile("templates/themes.json")
	if err != nil {
		panic(err)
	}
	var themes []Theme
	if err = json.Unmarshal(b, &themes); err != nil {
		panic(err)
	}
	return themes
}
func ThemeList() []map[string]string {
	out := make([]map[string]string, 0, len(Themes))
	for _, t := range Themes {
		out = append(out, map[string]string{"name": t.Name, "label": t.Label, "mode": t.Mode, "description": t.Description})
	}
	return out
}

var clock = regexp.MustCompile(`\b(?:[0-9]{1,2}:)?[0-9]{1,2}:[0-9]{2}\b`)

type Image struct {
	URL template.URL
	Alt string
}
type Section struct {
	ID      string
	Title   string
	Time    string
	TimeURL string
	Images  []Image
	HTML    template.HTML
}
type Document struct {
	Layout   string
	Title    string
	Intro    template.HTML
	Sections []Section
}
type Options struct {
	Template    string // embedded name or trusted Go html/template file
	Layout      string // slides-left (default) or slides-right
	EmbedImages bool
}

// Template returns a copy of an embedded template, useful as a customization starter.
func Template(name string) ([]byte, error) {
	for _, theme := range Themes {
		if theme.Name != name {
			continue
		}
		base, err := templates.ReadFile("templates/base.html")
		if err != nil {
			return nil, err
		}
		common, err := templates.ReadFile("templates/common.css")
		if err != nil {
			return nil, err
		}
		css, err := templates.ReadFile("templates/" + name + ".css")
		if err != nil {
			return nil, err
		}
		return []byte(strings.NewReplacer("/* THEME */", string(css), "/* COMMON */", string(common), "THEME_ID", name, "THEME_LABEL", theme.Label).Replace(string(base))), nil
	}
	return nil, fmt.Errorf("unknown theme %q (use themes to list built-ins, or provide a template file)", name)
}

func Export(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, n := range Names {
		b, _ := Template(n)
		if err := os.WriteFile(filepath.Join(dir, n+".html"), b, 0644); err != nil {
			return err
		}
	}
	return nil
}

// Convert never modifies input. Local raster images are embedded by default by the CLI.
// Markdown raw HTML is disabled. User templates are trusted executable presentation logic.
func Convert(input, output string, opt Options) error {
	if opt.Layout == "" {
		opt.Layout = "slides-left"
	}
	if opt.Layout != "slides-left" && opt.Layout != "slides-right" {
		return fmt.Errorf("unknown layout %q; use slides-left or slides-right", opt.Layout)
	}

	in, err := filepath.Abs(input)
	if err != nil {
		return err
	}
	out, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	if in == out {
		return fmt.Errorf("HTML output must differ from the Markdown input")
	}
	if a, e := os.Stat(in); e == nil {
		if b, e := os.Stat(out); e == nil && os.SameFile(a, b) {
			return fmt.Errorf("output aliases the Markdown input")
		}
	}
	source, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	doc, err := parse(source, filepath.Dir(in), filepath.Dir(out), opt.EmbedImages)
	if err != nil {
		return err
	}
	doc.Layout = opt.Layout
	if doc.Title == "" {
		doc.Title = strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	}
	name := opt.Template
	if name == "" {
		name = "reader"
	}
	raw, err := Template(name)
	if err != nil {
		raw, err = os.ReadFile(name)
	}
	if err != nil {
		return err
	}
	t, err := template.New("document").Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return fmt.Errorf("template: %w", err)
	}
	var b bytes.Buffer
	if err = t.Execute(&b, doc); err != nil {
		return fmt.Errorf("template: %w", err)
	}
	if err = os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(out), ".skiptodeck-*.html")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b.Bytes()); err != nil {
		f.Close()
		return err
	}
	if err = f.Chmod(0644); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), out)
}

func parse(source []byte, base, out string, inline bool) (Document, error) {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	tree := md.Parser().Parse(text.NewReader(source))
	doc := Document{}
	var current *Section
	var intro, body bytes.Buffer
	flush := func() {
		if current == nil {
			return
		}
		current.HTML = template.HTML(body.String()) // Goldmark escapes/disables unsafe Markdown HTML.
		current.ID = fmt.Sprintf("section-%d", len(doc.Sections)+1)
		if current.Title == "" {
			current.Title = fmt.Sprintf("Slide %d", len(doc.Sections)+1)
		}
		doc.Sections = append(doc.Sections, *current)
		body.Reset()
		current = nil
	}
	for n := tree.FirstChild(); n != nil; n = n.NextSibling() {
		heading, isHeading := n.(*ast.Heading)
		if isHeading && heading.Level == 1 && doc.Title == "" && current == nil && len(doc.Sections) == 0 {
			doc.Title = string(n.Text(source))
			continue
		}
		// H2 is the document's section boundary; timestamped headings at any level work too.
		boundary := isHeading && (heading.Level == 2 || clock.Match(n.Text(source)))
		if boundary {
			flush()
			current = &Section{Title: string(n.Text(source))}
		}
		var imgs []*ast.Image
		var timeURL, stamp string
		ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
			if !entering {
				return ast.WalkContinue, nil
			}
			if im, ok := child.(*ast.Image); ok {
				imgs = append(imgs, im)
			}
			if link, ok := child.(*ast.Link); ok && clock.Match(link.Text(source)) {
				stamp = clock.FindString(string(link.Text(source)))
				timeURL = string(link.Destination)
			}
			return ast.WalkContinue, nil
		})
		if len(imgs) > 0 && !boundary {
			// Image-led documents need no headings: each next image begins another row.
			if current != nil && len(current.Images) > 0 {
				flush()
			}
			if current == nil {
				current = &Section{}
			}
		}
		for _, im := range imgs {
			value, e := imageURL(string(im.Destination), base, out, inline)
			if e != nil {
				return doc, e
			}
			current.Images = append(current.Images, Image{URL: template.URL(value), Alt: string(im.Text(source))})
		}
		if current != nil && (current.Time == "" || (current.TimeURL == "" && timeURL != "")) {
			if stamp == "" {
				stamp = clock.FindString(string(n.Text(source)))
			}
			current.Time, current.TimeURL = stamp, timeURL
		}
		if boundary {
			continue
		}
		// A standalone image belongs exclusively in the left column. Keep mixed prose intact.
		if len(imgs) > 0 && imageOnly(n) {
			continue
		}
		for _, im := range imgs {
			im.Parent().RemoveChild(im.Parent(), im)
		}
		// A standalone time is already shown as the row's linked timestamp.
		if current != nil && stamp != "" && n.Kind() == ast.KindParagraph {
			var visible strings.Builder
			ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
				if text, ok := child.(*ast.Text); ok && entering {
					visible.Write(text.Segment.Value(source))
				}
				return ast.WalkContinue, nil
			})
			plain := strings.TrimSpace(visible.String())
			plain = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(plain), "timestamp:"))
			if plain == stamp {
				continue
			}
		}
		target := &intro
		if current != nil {
			target = &body
		}
		if err := md.Renderer().Render(target, source, n); err != nil {
			return doc, err
		}
	}
	flush()
	doc.Intro = template.HTML(intro.String())
	return doc, nil
}
func imageOnly(n ast.Node) bool {
	only := true
	ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if _, ok := child.(*ast.Image); ok {
			return ast.WalkSkipChildren, nil
		}
		if _, ok := child.(*ast.Text); ok {
			only = false
		}
		if _, ok := child.(*ast.CodeSpan); ok {
			only = false
		}
		return ast.WalkContinue, nil
	})
	return only
}
func imageURL(raw, base, out string, inline bool) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme != "" || u.Host != "" {
		if u.Scheme != "http" && u.Scheme != "https" {
			return "", fmt.Errorf("unsupported image URL scheme: %s", u.Scheme)
		}
		return raw, nil // Never fetch remote images implicitly.
	}
	path := filepath.FromSlash(u.Path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	if !inline {
		rel, e := filepath.Rel(out, path)
		if e != nil {
			return "", e
		}
		return (&url.URL{Path: filepath.ToSlash(rel), Fragment: u.Fragment}).String(), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("image %s: %w", raw, err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() > 32<<20 {
		return "", fmt.Errorf("image %s exceeds 32 MiB", raw)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	mime := http.DetectContentType(b)
	if !strings.HasPrefix(mime, "image/") {
		return "", fmt.Errorf("%s is not a supported raster image", raw)
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}
