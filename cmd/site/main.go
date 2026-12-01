// site assembles static GitHub Pages files and real, offline layout examples.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	documentation "sliders.local/sliders/internal/docsite"
	"sliders.local/sliders/internal/presentation"
)

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func build() error {
	out := flag.String("out", "dist/site", "static site directory")
	dist := flag.String("releases", "dist/releases", "distribution artifacts")
	serve := flag.String("serve", "", "serve built site at this address, e.g. 127.0.0.1:8765")
	flag.Parse()
	// Copy only source static files. Generated directories stay outside site/.
	if err := copyTree("site", *out); err != nil {
		return err
	}
	if err := copyTree(*dist, filepath.Join(*out, "downloads")); err != nil {
		return fmt.Errorf("build distributions first: %w", err)
	}
	b, err := os.ReadFile(filepath.Join(*out, "downloads", "manifest.json"))
	if err != nil {
		return err
	}
	var manifest struct {
		Assets []struct {
			Name, SHA256 string
			Bytes        int64
		}
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		return err
	}
	if len(manifest.Assets) == 0 {
		return fmt.Errorf("empty distribution manifest")
	}
	for _, a := range manifest.Assets {
		if _, err = os.Stat(filepath.Join(*out, "downloads", a.Name)); err != nil {
			return err
		}
	}
	for _, name := range []string{"install.sh", "install.ps1"} {
		if err = copyFile(filepath.Join("scripts", name), filepath.Join(*out, name)); err != nil {
			return err
		}
	}
	if err = os.WriteFile(filepath.Join(*out, ".nojekyll"), nil, 0644); err != nil {
		return err
	}
	examples := filepath.Join(*out, "examples")
	if err = os.MkdirAll(examples, 0755); err != nil {
		return err
	}
	var md strings.Builder
	md.WriteString("# From presentation to reading notes\n\n> Demonstration document. These are original example slides and explanatory notes, not an extracted talk.\n\n")
	titles := []string{"Capture the changing slides", "Keep speech beside its context", "Read it in your own format"}
	prose := []string{
		"A presentation often puts a speaker beside a deck. Comparing the slide corner helps the extractor concentrate on the material that changes. The saved images still contain the full frame.\n\nThe original transcript remains available with timestamps. Native caption acquisition is the first option; configured local speech recognition provides an alternative when captions are unavailable.",
		"Each transcript cue is assigned to its primary slide interval. This keeps speech in chronological order without duplicating a sentence that crosses a slide transition.\n\nThe basic Markdown needs no assistant. A separate AI summary can explain the same material more clearly while preserving the original images, timestamp links and source transcript for checking.",
		"Markdown is the editable source document. The HTML converter turns it into a two-column reading view with slides on the left and their corresponding notes on the right.\n\nChoose an included palette such as **Solarized**, **Monokai**, **Ubuntu** or **GitHub**. Place slides on either side independently of the theme. Export a starter to customize its colors, typography or layout. Local slide images are embedded, so the finished HTML can travel as one file.",
	}
	times := []string{"00:00", "00:25", "01:10"}
	for i := range titles {
		filename := fmt.Sprintf("slide-%d.png", i+1)
		if err = slide(filepath.Join(examples, filename), i); err != nil {
			return err
		}
		fmt.Fprintf(&md, "## %s\n\n![Example diagram %d](%s)\n\n*%s*\n\n%s\n\n", titles[i], i+1, filename, times[i], prose[i])
	}
	input := filepath.Join(examples, "example.md")
	if err = os.WriteFile(input, []byte(md.String()), 0644); err != nil {
		return err
	}
	for _, name := range presentation.Names {
		for _, layout := range []string{"slides-left", "slides-right"} {
			suffix := ""
			if layout == "slides-right" {
				suffix = "-slides-right"
			}
			if err = presentation.Convert(input, filepath.Join(examples, name+suffix+".html"), presentation.Options{Template: name, Layout: layout, EmbedImages: true}); err != nil {
				return err
			}
		}
	}
	if err = documentation.Build("docs/guide", filepath.Join(*out, "docs")); err != nil {
		return err
	}

	if *serve != "" {
		mux := http.NewServeMux()
		mux.Handle("/skiptodeck/", http.StripPrefix("/skiptodeck/", http.FileServer(http.Dir(*out))))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/skiptodeck/", http.StatusFound) })
		fmt.Printf("Preview: http://%s/skiptodeck/ (Ctrl+C to stop)\n", *serve)
		return http.ListenAndServe(*serve, mux)
	}
	return nil
}
func copyTree(src, dest string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(src, path)
		if e != nil {
			return e
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}
func copyFile(src, dest string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.Create(dest)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	return closeErr
}
func slide(path string, index int) error {
	im := image.NewRGBA(image.Rect(0, 0, 1200, 675))
	bg := color.RGBA{231, 235, 216, 255}
	ink := color.RGBA{74, 88, 58, 255}
	red := color.RGBA{189, 57, 38, 255}
	pale := color.RGBA{249, 250, 242, 255}
	box := func(x, y, w, h int, c color.RGBA) {
		draw.Draw(im, image.Rect(x, y, x+w, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	box(0, 0, 1200, 675, bg)
	box(65, 65, 210, 8, ink)
	box(65, 94, 320, 8, ink)
	box(65, 600, 1070, 2, ink)
	for i := 0; i < 3; i++ {
		x := 65 + i*365
		box(x, 245, 325, 225, ink)
		box(x+2, 247, 321, 221, pale)
		box(x+24, 270, 85, 65, red)
		for j := 0; j < 3; j++ {
			box(x+24, 365+j*23, 220-(j*30+index*15)%90, 5, ink)
		}
		if i < 2 {
			box(x+325, 352, 40, 3, ink)
		}
	}
	box(65+index*365, 190, 325, 12, red)
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return png.Encode(f, im)
}
