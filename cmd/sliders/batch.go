package main

import (
	"context"
	"flag"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"sliders.local/sliders/internal/collection"
	p "sliders.local/sliders/internal/pipeline"
	"strings"
)

type resultObserver struct{}

func batchCommand(ctx context.Context, source string, fs *flag.FlagSet, destination string, jsonMode bool) int {
	result := map[string]any{"command": "batch", "status": "complete"}
	if source == "" {
		fmt.Fprintln(os.Stderr, "batch needs a folder or YouTube playlist URL")
		return 2
	}
	sources, e := collection.List(ctx, source)
	if e != nil {
		result["status"] = "failed"
		result["error"] = p.SafeError(e)
		printResult(ctx, result, jsonMode)
		return 4
	}
	if e = os.MkdirAll(destination, 0755); e != nil {
		result["status"] = "failed"
		result["error"] = e.Error()
		printResult(ctx, result, jsonMode)
		return 4
	}
	var options []string
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "json" {
			return
		}
		if values, ok := f.Value.(*list); ok {
			for _, v := range *values {
				options = append(options, "--"+f.Name+"="+v)
			}
		} else {
			options = append(options, "--"+f.Name+"="+f.Value.String())
		}
	})
	type entry struct{ Title, HTML, Markdown, PDF string }
	var entries []entry
	var results []map[string]any
	failed := 0
	for _, item := range sources {
		if ctx.Err() != nil {
			break
		}
		fmt.Fprintln(os.Stderr, "Converting:", item.Title)
		var current map[string]any
		child := context.WithValue(ctx, resultObserver{}, func(r map[string]any) { current = r })
		args := append([]string{"run", item.Source, "--json"}, options...)
		code := run(child, args)
		if current == nil {
			current = map[string]any{"status": "failed", "error": fmt.Sprintf("command exited %d", code)}
		}
		current["source"] = item.Source
		current["title"] = item.Title
		results = append(results, current)
		if code != 0 {
			failed++
			continue
		}
		rel := func(key string) string {
			path, _ := current[key].(string)
			if path == "" {
				return ""
			}
			path, _ = filepath.Abs(path)
			base, _ := filepath.Abs(destination)
			r, _ := filepath.Rel(base, path)
			return filepath.ToSlash(r)
		}
		entries = append(entries, entry{item.Title, rel("html"), rel("markdown"), rel("pdf")})
	}
	var md strings.Builder
	md.WriteString("# Presentation collection\n\n")
	for _, item := range entries {
		fmt.Fprintf(&md, "- [%s](%s) · [Markdown](%s)", strings.NewReplacer("[", "\\[", "]", "\\]").Replace(item.Title), (&urlPath{item.HTML}).escaped(), (&urlPath{item.Markdown}).escaped())
		if item.PDF != "" {
			fmt.Fprintf(&md, " · [PDF](%s)", (&urlPath{item.PDF}).escaped())
		}
		md.WriteString("\n")
	}
	indexMD := filepath.Join(destination, "index.md")
	indexHTML := filepath.Join(destination, "index.html")
	if e = os.WriteFile(indexMD, []byte(md.String()), 0644); e == nil {
		t, err := template.New("collection").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Presentation collection · SkipToDeck</title><style>body{max-width:950px;margin:70px auto;padding:0 6vw;background:#faf9f5;color:#252722;font:17px/1.8 Georgia,serif}h1{font-size:clamp(36px,6vw,64px);font-weight:normal;line-height:1.1}article{padding:25px 0;border-top:1px solid #daddd2}h2{font-size:25px;font-weight:normal;margin:0 0 12px}a{color:inherit;text-underline-offset:4px}nav{display:flex;gap:25px;font:14px/1.6 sans-serif}.brand{font:13px monospace}footer{margin-top:50px;border-top:1px solid #daddd2;padding-top:20px;font-size:14px}</style></head><body><p class="brand">SkipToDeck / Collection</p><h1>Presentations,<br>at your own pace.</h1>{{range .}}<article><h2>{{.Title}}</h2><nav>{{if .HTML}}<a href="{{.HTML}}">Read HTML</a>{{end}}<a href="{{.Markdown}}">Markdown</a>{{if .PDF}}<a href="{{.PDF}}">PDF</a>{{end}}</nav></article>{{end}}<footer>Source Markdown remains available for every presentation.</footer></body></html>`)
		if err != nil {
			e = err
		} else {
			var b strings.Builder
			if e = t.Execute(&b, entries); e == nil {
				e = os.WriteFile(indexHTML, []byte(b.String()), 0644)
			}
		}
	}
	result["items"] = results
	result["count"] = len(entries)
	result["failed"] = failed
	result["markdown"] = indexMD
	result["html"] = indexHTML
	code := 0
	if failed > 0 {
		result["status"] = "partial"
		code = 5
		if len(entries) == 0 {
			result["status"] = "failed"
			code = 4
		}
	}
	if e != nil {
		result["status"] = "failed"
		result["error"] = e.Error()
		code = 6
	}
	if ctx.Err() != nil {
		result["status"] = "partial"
		result["error"] = ctx.Err().Error()
		code = 130
	}
	printResult(ctx, result, jsonMode)
	return code
}

type urlPath struct{ value string }

func (p *urlPath) escaped() string { return (&url.URL{Path: p.value}).String() }
