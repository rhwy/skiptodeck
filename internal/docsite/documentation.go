// Package docsite builds the user guide directly from its Markdown sources.
package docsite

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

//go:embed assets/*
var assets embed.FS

type Page struct{ File, Label string }

var Pages = []Page{{"index.md", "Overview & quick start"}, {"installation.md", "Install & prerequisites"}, {"workflow.md", "Extract & align"}, {"assistant.md", "Transcripts & AI summaries"}, {"themes.md", "Themes & custom templates"}, {"reference.md", "Command reference"}, {"troubleshooting.md", "Troubleshooting"}, {"development.md", "Build & release"}}

type heading struct {
	ID, Title string
	Level     int
}
type view struct {
	Title, File string
	Content     template.HTML
	CSS         template.CSS
	Pages       []Page
	TOC         []heading
}

func Build(source, out string) error {
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	raw, err := assets.ReadFile("assets/page.html")
	if err != nil {
		return err
	}
	css, err := assets.ReadFile("assets/docs.css")
	if err != nil {
		return err
	}
	t, err := template.New("guide").Funcs(template.FuncMap{"htmlFile": func(s string) string { return strings.TrimSuffix(s, ".md") + ".html" }}).Parse(string(raw))
	if err != nil {
		return err
	}
	for _, page := range Pages {
		sourceBytes, err := os.ReadFile(filepath.Join(source, page.File))
		if err != nil {
			return err
		}
		doc, err := render(sourceBytes)
		if err != nil {
			return err
		}
		doc.File = page.File
		doc.Pages = Pages
		doc.CSS = template.CSS(css)
		var html bytes.Buffer
		if err = t.Execute(&html, doc); err != nil {
			return err
		}
		target := filepath.Join(out, strings.TrimSuffix(page.File, ".md")+".html")
		if err = os.WriteFile(target, html.Bytes(), 0644); err != nil {
			return err
		}
		// The actual Markdown is distributed alongside its formatted page.
		if err = os.WriteFile(filepath.Join(out, page.File), sourceBytes, 0644); err != nil {
			return err
		}
	}
	return nil
}
func render(source []byte) (view, error) {
	md := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	tree := md.Parser().Parse(text.NewReader(source))
	doc := view{}
	err := ast.Walk(tree, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if h, ok := n.(*ast.Heading); ok {
			title := string(h.Text(source))
			if h.Level == 1 && doc.Title == "" {
				doc.Title = title
			}
			if h.Level == 2 || h.Level == 3 {
				value, _ := h.AttributeString("id")
				id, _ := value.([]byte)
				doc.TOC = append(doc.TOC, heading{string(id), title, h.Level})
			}
		}
		if link, ok := n.(*ast.Link); ok {
			u, err := url.Parse(string(link.Destination))
			if err != nil {
				return ast.WalkStop, err
			}
			if u.Scheme == "" && u.Host == "" && strings.HasSuffix(u.Path, ".md") {
				u.Path = strings.TrimSuffix(u.Path, ".md") + ".html"
				link.Destination = []byte(u.String())
			}
		}
		return ast.WalkContinue, nil
	})
	if err != nil {
		return doc, err
	}
	if doc.Title == "" {
		return doc, fmt.Errorf("documentation page needs an H1 title")
	}
	var b bytes.Buffer
	if err = md.Renderer().Render(&b, source, tree); err != nil {
		return doc, err
	}
	doc.Content = template.HTML(b.String())
	return doc, nil
}
