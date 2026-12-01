package presentation

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/signintech/gopdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	_ "golang.org/x/image/webp"
)

var tags = regexp.MustCompile(`<[^>]+>`)

func pdfText(s string) string {
	s = strings.NewReplacer("</p>", "\n\n", "</h1>", "\n\n", "</h2>", "\n\n", "</h3>", "\n\n", "<br>", "\n", "<br />", "\n", "<li>", "• ", "</li>", "\n", "</tr>", "\n", "</td>", " | ", "</th>", " | ").Replace(s)
	return strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(s, "")))
}
func pdfColor(css, name string, fallback [3]uint8) [3]uint8 {
	re := regexp.MustCompile(`--` + name + `:\s*#([0-9a-fA-F]{6})`)
	m := re.FindStringSubmatch(css)
	if len(m) < 2 {
		return fallback
	}
	var out [3]uint8
	for i := range out {
		v, _ := strconv.ParseUint(m[1][i*2:i*2+2], 16, 8)
		out[i] = uint8(v)
	}
	return out
}

// PDF writes a native paginated reading document, without a browser or external renderer.
// HTML template CSS is not a PDF rendering engine: the native layout honors palette and side selection.
func PDF(input, output string, opt Options, fontPath string) error {
	if opt.Layout == "" {
		opt.Layout = "slides-left"
	}
	if opt.Layout != "slides-left" && opt.Layout != "slides-right" {
		return fmt.Errorf("invalid PDF layout")
	}
	in, e := filepath.Abs(input)
	if e != nil {
		return e
	}
	out, e := filepath.Abs(output)
	if e != nil {
		return e
	}
	if in == out {
		return fmt.Errorf("PDF cannot overwrite Markdown input")
	}
	if a, e := os.Stat(in); e == nil {
		if b, e := os.Stat(out); e == nil && os.SameFile(a, b) {
			return fmt.Errorf("PDF aliases Markdown input")
		}
	}
	source, e := os.ReadFile(in)
	if e != nil {
		return e
	}
	doc, e := parse(source, filepath.Dir(in), filepath.Dir(out), true)
	if e != nil {
		return e
	}
	if doc.Title == "" {
		doc.Title = strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	}
	name := opt.Template
	if name == "" {
		name = "reader"
	}
	css, e := Template(name)
	if e != nil {
		css, e = os.ReadFile(name)
		if e != nil {
			return e
		}
	}
	bg := pdfColor(string(css), "bg", [3]uint8{255, 255, 255})
	ink := pdfColor(string(css), "ink", [3]uint8{31, 35, 40})
	accent := pdfColor(string(css), "accent", [3]uint8{9, 105, 218})
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.SetInfo(gopdf.PdfInfo{Title: doc.Title, Creator: "SkipToDeck"})
	regular, bold := goregular.TTF, gobold.TTF
	if fontPath != "" {
		regular, e = os.ReadFile(fontPath)
		if e != nil {
			return e
		}
		bold = regular
	}
	missing := map[rune]bool{}
	ttf := gopdf.TtfOption{UseKerning: true, OnGlyphNotFound: func(r rune) { missing[r] = true }, OnGlyphNotFoundSubstitute: func(r rune) rune { return '?' }}
	if e = pdf.AddTTFFontDataWithOption("Reading", regular, ttf); e != nil {
		return e
	}
	if e = pdf.AddTTFFontDataWithOption("Heading", bold, ttf); e != nil {
		return e
	}
	// Prefer word boundaries; exceptionally long tokens still split to fit.
	wrap := func(text string, width float64) ([]string, error) {
		return pdf.SplitTextWithOption(text, width, &gopdf.BreakOption{Mode: gopdf.BreakModeIndicatorSensitive, BreakIndicator: ' '})
	}
	const margin = 36.0
	const gap = 24.0
	const pageW = 595.28
	const pageH = 841.89
	const lineH = 14.0
	colW := (pageW - margin*2 - gap) / 2
	visualX, textX := margin, margin+colW+gap
	if opt.Layout == "slides-right" {
		visualX, textX = textX, visualX
	}
	y := 70.0
	page := 0
	write := func(x, y float64, family string, size int, text string) error {
		if e := pdf.SetFont(family, "", size); e != nil {
			return e
		}
		pdf.SetXY(x, y)
		return pdf.Text(text)
	}
	newPage := func() error {
		pdf.AddPage()
		page++
		pdf.SetFillColor(bg[0], bg[1], bg[2])
		pdf.RectFromUpperLeftWithStyle(0, 0, pageW, pageH, "F")
		pdf.SetTextColor(ink[0], ink[1], ink[2])
		if e := pdf.SetFont("Reading", "", 9); e != nil {
			return e
		}
		header, e := wrap("SkipToDeck · "+doc.Title, pageW-margin*2)
		if e != nil {
			return e
		}
		if e := write(margin, 28, "Reading", 9, header[0]); e != nil {
			return e
		}
		if e := write(margin, pageH-22, "Reading", 9, fmt.Sprintf("%d", page)); e != nil {
			return e
		}
		y = 62
		return nil
	}
	if e = newPage(); e != nil {
		return e
	}
	if e = pdf.SetFont("Heading", "", 22); e != nil {
		return e
	}
	titleLines, e := wrap(doc.Title, pageW-margin*2)
	if e != nil {
		return e
	}
	for _, line := range titleLines {
		if y > pageH-60 {
			if e = newPage(); e != nil {
				return e
			}
		}
		if e = write(margin, y, "Heading", 22, line); e != nil {
			return e
		}
		y += 28
	}
	y += 14
	// The intro is a full-width preface, with pagination independent of slide sections.
	if intro := pdfText(string(doc.Intro)); intro != "" {
		pdf.SetFont("Reading", "", 11)
		var lines []string
		for _, paragraph := range strings.Split(intro, "\n") {
			if strings.TrimSpace(paragraph) == "" {
				lines = append(lines, "")
				continue
			}
			wrapped, err := wrap(strings.ReplaceAll(paragraph, "\t", "    "), pageW-margin*2)
			if err != nil {
				return err
			}
			lines = append(lines, wrapped...)
		}
		for _, line := range lines {
			if y > pageH-50 {
				if e = newPage(); e != nil {
					return e
				}
			}
			if e = write(margin, y, "Reading", 11, line); e != nil {
				return e
			}
			y += lineH
		}
		y += 22
	}
	for _, section := range doc.Sections {
		pdf.SetFont("Reading", "", 11)
		var lines []string
		for _, paragraph := range strings.Split(pdfText(string(section.HTML)), "\n") {
			if strings.TrimSpace(paragraph) == "" {
				lines = append(lines, "")
				continue
			}
			wrapped, e := wrap(paragraph, colW)
			if e != nil {
				return e
			}
			lines = append(lines, wrapped...)
		}
		type picture struct {
			holder gopdf.ImageHolder
			width  float64
			height float64
		}
		var pics []picture
		imageH := 0.0
		for _, im := range section.Images {
			value := string(im.URL)
			if !strings.HasPrefix(value, "data:image/") {
				return fmt.Errorf("native PDF requires local images; remote image is not fetched: %s", value)
			}
			parts := strings.SplitN(value, ",", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid embedded image")
			}
			b, e := base64.StdEncoding.DecodeString(parts[1])
			if e != nil {
				return e
			}
			img, imageKind, e := image.Decode(bytes.NewReader(b))
			if e != nil {
				return e
			}
			var encoded bytes.Buffer
			// Normalize to 8-bit channels; JPEG's YCbCr model otherwise becomes a
			// 16-bit PNG, which the PDF image reader does not support.
			if imageKind == "jpeg" {
				encoded.Write(b)
			} else {
				raster := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
				draw.Draw(raster, raster.Bounds(), img, img.Bounds().Min, draw.Src)
				if e = png.Encode(&encoded, raster); e != nil {
					return e
				}
			}
			holder, e := gopdf.ImageHolderByBytes(encoded.Bytes())
			if e != nil {
				return e
			}
			w := colW
			h := colW * float64(img.Bounds().Dy()) / float64(img.Bounds().Dx())
			if h > 230 {
				w *= 230 / h
				h = 230
			}
			pics = append(pics, picture{holder, w, h})
			imageH += h + 10
		}
		if imageH > pageH-160 {
			return fmt.Errorf("too many images in PDF section %q; split the Markdown into separate slide sections", section.Title)
		}
		if e = pdf.SetFont("Heading", "", 13); e != nil {
			return e
		}
		head, e := wrap(section.Title, pageW-margin*2)
		if e != nil {
			return e
		}
		headingH := float64(len(head))*17 + 22
		if headingH > pageH-145 {
			return fmt.Errorf("PDF heading too long; shorten section %q", section.Title)
		}
		continued := false
		for len(lines) > 0 || !continued {
			minBody := max(imageH, min(float64(len(lines))*lineH, 84.0))
			if y+headingH+minBody > pageH-45 {
				if e = newPage(); e != nil {
					return e
				}
			}
			pdf.SetTextColor(accent[0], accent[1], accent[2])
			label := section.Time
			if continued {
				label += " · continued"
			}
			if e = write(margin, y, "Reading", 9, label); e != nil {
				return e
			}
			if section.TimeURL != "" {
				pdf.AddExternalLink(section.TimeURL, margin, y-10, pageW-margin*2, 14)
			}
			y += 18
			pdf.SetTextColor(ink[0], ink[1], ink[2])
			for _, line := range head {
				if e = write(margin, y, "Heading", 13, line); e != nil {
					return e
				}
				y += 17
			}
			y += 5
			start := y
			iy := y
			for _, im := range pics {
				if e = pdf.ImageByHolder(im.holder, visualX+(colW-im.width)/2, iy, &gopdf.Rect{W: im.width, H: im.height}); e != nil {
					return e
				}
				iy += im.height + 10
			}
			count := min(len(lines), int((pageH-45-y)/lineH))
			if count == 0 && len(lines) > 0 {
				return fmt.Errorf("PDF section heading leaves no room for text")
			}
			for _, line := range lines[:count] {
				if line != "" {
					if e = write(textX, y+11, "Reading", 11, line); e != nil {
						return e
					}
				}
				y += lineH
			}
			lines = lines[count:]
			y = max(y, start+imageH) + 26
			continued = true
			if len(lines) > 0 {
				if e = newPage(); e != nil {
					return e
				}
			} else {
				break
			}
		}
	}
	if len(missing) > 0 {
		codes := []string{}
		for r := range missing {
			codes = append(codes, fmt.Sprintf("U+%04X", r))
		}
		sort.Strings(codes)
		fmt.Fprintf(os.Stderr, "PDF: unsupported glyphs %s were replaced with '?'; use --pdf-font with a suitable TrueType font.\n", strings.Join(codes, ", "))
	}
	if e = os.MkdirAll(filepath.Dir(out), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(out), ".skiptodeck-*.pdf")
	if e != nil {
		return e
	}
	name = f.Name()
	f.Close()
	defer os.Remove(name)
	if e = pdf.WritePdf(name); e != nil {
		return e
	}
	return os.Rename(name, out)
}
