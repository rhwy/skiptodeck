package pipeline

import (
	"context"
	"encoding/csv"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Region struct{ X1, Y1, X2, Y2 float64 }

func comparisonIncludes(c Config) ([]string, error) {
	if c.Focus == "" {
		return c.Include, nil
	}
	if len(c.Include) > 0 || len(c.Exclude) > 0 {
		return nil, fmt.Errorf("--focus cannot be combined with --include or --exclude; use one region selection method")
	}
	var region string
	switch c.Focus {
	case "top-left":
		region = "0%,0%-50%,50%"
	case "top-right":
		region = "50%,0%-100%,50%"
	case "bottom-left":
		region = "0%,50%-50%,100%"
	case "bottom-right":
		region = "50%,50%-100%,100%"
	default:
		return nil, fmt.Errorf("invalid --focus %q: choose top-left, top-right, bottom-left or bottom-right", c.Focus)
	}
	return []string{region}, nil
}

func ParseRegion(s string, w, h int) (Region, error) {
	p := strings.Split(s, "-")
	if len(p) != 2 {
		return Region{}, fmt.Errorf("invalid region %q", s)
	}
	parts := append(strings.Split(p[0], ","), strings.Split(p[1], ",")...)
	if len(parts) != 4 {
		return Region{}, fmt.Errorf("invalid region %q", s)
	}
	var v [4]float64
	for i, s := range parts {
		s = strings.TrimSpace(s)
		percent := strings.HasSuffix(s, "%")
		n, e := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		if e != nil {
			return Region{}, e
		}
		bound := float64(w)
		if i%2 == 1 {
			bound = float64(h)
		}
		if percent {
			n = n * bound / 100
		}
		if n < 0 || n > bound || math.IsNaN(n) || math.IsInf(n, 0) {
			return Region{}, fmt.Errorf("region outside image")
		}
		v[i] = n
	}
	if v[0] >= v[2] || v[1] >= v[3] {
		return Region{}, fmt.Errorf("empty or reversed region")
	}
	return Region{v[0], v[1], v[2], v[3]}, nil
}
func comparison(img image.Image, c Config) ([]float64, []bool, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	includes, err := comparisonIncludes(c)
	if err != nil {
		return nil, nil, err
	}
	var inc, exc []Region
	for _, s := range includes {
		r, e := ParseRegion(s, w, h)
		if e != nil {
			return nil, nil, e
		}
		inc = append(inc, r)
	}
	for _, s := range c.Exclude {
		r, e := ParseRegion(s, w, h)
		if e != nil {
			return nil, nil, e
		}
		exc = append(exc, r)
	}
	const width = 240
	height := max(8, int(float64(h)*width/float64(w)))
	values := make([]float64, width*height)
	mask := make([]bool, len(values))
	count := 0
	inside := func(x, y float64, regions []Region) bool {
		for _, r := range regions {
			if x >= r.X1 && x < r.X2 && y >= r.Y1 && y < r.Y2 {
				return true
			}
		}
		return false
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sx, sy := float64(x)*float64(w)/width, float64(y)*float64(h)/float64(height)
			i := y*width + x
			g := color.GrayModel.Convert(img.At(b.Min.X+int(sx), b.Min.Y+int(sy))).(color.Gray)
			values[i] = float64(g.Y)
			mask[i] = (len(inc) == 0 || inside(sx, sy, inc)) && !inside(sx, sy, exc)
			if mask[i] {
				count++
			}
		}
	}
	if count < 49 {
		return nil, nil, fmt.Errorf("comparison region too small")
	}
	return values, mask, nil
}
func SSIM(a, b []float64, mask []bool) float64 {
	if len(a) != len(b) || len(a) != len(mask) {
		return -1
	}
	const w = 240
	const c1 = 6.5025
	const c2 = 58.5225
	total, n := 0.0, 0
	for y := 0; y+7 <= len(a)/w; y += 7 {
		for x := 0; x+7 <= w; x += 7 {
			sa, sb, saa, sbb, sab, count := 0.0, 0.0, 0.0, 0.0, 0.0, 0.0
			for dy := 0; dy < 7; dy++ {
				for dx := 0; dx < 7; dx++ {
					i := (y+dy)*w + x + dx
					if !mask[i] {
						continue
					}
					av, bv := a[i], b[i]
					sa += av
					sb += bv
					saa += av * av
					sbb += bv * bv
					sab += av * bv
					count++
				}
			}
			if count < 10 {
				continue
			}
			ma, mb := sa/count, sb/count
			va, vb, cov := saa/count-ma*ma, sbb/count-mb*mb, sab/count-ma*mb
			total += ((2*ma*mb + c1) * (2*cov + c2)) / ((ma*ma + mb*mb + c1) * (va + vb + c2))
			n++
		}
	}
	if n == 0 {
		return -1
	}
	return total / float64(n)
}
func Detect(ctx context.Context, video, root string, duration int64, c Config) ([]Slide, error) {
	tmp, e := os.MkdirTemp(root, ".frames-*")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(tmp)
	pattern := filepath.Join(tmp, "frame_%07d.jpg")
	if c.Skip < 0 || math.IsNaN(c.Skip) || math.IsInf(c.Skip, 0) || int64(c.Skip*1000) >= duration {
		return nil, fmt.Errorf("--skip must be inside the video duration")
	}
	args := []string{"-v", "error"}
	if c.Skip > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.6f", c.Skip))
	}
	args = append(args, "-i", video, "-vf", fmt.Sprintf("fps=1/%.6f:round=down", c.Sample), "-pix_fmt", "yuvj420p", "-q:v", "2", pattern)
	cmd := exec.CommandContext(ctx, c.FFmpeg, args...)
	var errors strings.Builder
	cmd.Stderr = &errors
	if e = cmd.Run(); e != nil {
		return nil, fmt.Errorf("frame decoding: %s %s", e, errors.String())
	}
	files, e := filepath.Glob(filepath.Join(tmp, "frame_*.jpg"))
	if e != nil {
		return nil, e
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no video frames decoded")
	}
	if e = os.MkdirAll(filepath.Join(root, "slides"), 0755); e != nil {
		return nil, e
	}
	var slides []Slide
	var last []float64
	var accepted int64 = -1
	for i, path := range files {
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		ts := int64(c.Skip*1000) + int64(float64(i)*c.Sample*1000)
		if accepted >= 0 && float64(ts-accepted) < c.Cooldown*1000 {
			continue
		}
		f, e := os.Open(path)
		if e != nil {
			return nil, e
		}
		img, e := jpeg.Decode(f)
		f.Close()
		if e != nil {
			return nil, e
		}
		gray, mask, e := comparison(img, c)
		if e != nil {
			return nil, e
		}
		score := 1.0
		if last != nil {
			score = SSIM(last, gray, mask)
			if score >= c.Similarity {
				continue
			}
		}
		rel := fmt.Sprintf("slides/slide_%04d.jpg", len(slides)+1)
		if e = copyFile(path, filepath.Join(root, rel)); e != nil {
			return nil, e
		}
		a, e := hashFile(filepath.Join(root, rel))
		if e != nil {
			return nil, e
		}
		s := Slide{ID: fmt.Sprintf("slide-%04d", len(slides)+1), StartMS: ts, CaptureMS: ts, Image: rel, ImageSHA: a.SHA256, Score: score, PrecisionMS: int64(c.Sample * 1000)}
		var mean float64
		for _, v := range gray {
			mean += v
		}
		mean /= float64(len(gray))
		if mean < 5 || mean > 250 {
			s.Flags = []string{"likely_blank"}
		}
		slides = append(slides, s)
		last = gray
		accepted = ts
	}
	closeSlides(slides, duration)
	return slides, writeTSV(root, slides)
}
func closeSlides(slides []Slide, duration int64) {
	for i := range slides {
		slides[i].EndMS = duration
		if i+1 < len(slides) {
			slides[i].EndMS = slides[i+1].StartMS
		}
	}
}
func writeTSV(root string, slides []Slide) error {
	var b strings.Builder
	b.WriteString("slide\ttimestamp\ttime\tgap_sec\tssim\n")
	var previous int64
	for i, s := range slides {
		fmt.Fprintf(&b, "%d\t%.3f\t%s\t%.3f\t%.6f\n", i+1, float64(s.StartMS)/1000, FormatTime(s.StartMS), float64(s.StartMS-previous)/1000, s.Score)
		previous = s.StartMS
	}
	return writeBytes(filepath.Join(root, "slides.tsv"), []byte(b.String()))
}
func ImportSlides(root, dir string, duration int64) ([]Slide, error) {
	f, e := os.Open(filepath.Join(dir, "slides.tsv"))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	header, e := r.Read()
	if e != nil {
		return nil, e
	}
	idx, ts := -1, -1
	for i, s := range header {
		if s == "slide" {
			idx = i
		}
		if s == "timestamp" {
			ts = i
		}
	}
	if idx < 0 || ts < 0 {
		return nil, fmt.Errorf("legacy TSV needs slide and timestamp columns")
	}
	var slides []Slide
	for {
		row, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		n, e := strconv.Atoi(row[idx])
		if e != nil {
			return nil, e
		}
		seconds, e := strconv.ParseFloat(row[ts], 64)
		if e != nil || seconds < 0 {
			return nil, fmt.Errorf("invalid legacy time")
		}
		start := int64(math.Round(seconds * 1000))
		if len(slides) > 0 && start <= slides[len(slides)-1].StartMS {
			return nil, fmt.Errorf("legacy times must increase")
		}
		source := filepath.Join(dir, fmt.Sprintf("slide_%03d.jpg", n))
		if _, e = os.Stat(source); e != nil {
			source = filepath.Join(dir, fmt.Sprintf("slide_%04d.jpg", n))
		}
		rel := fmt.Sprintf("slides/slide_%04d.jpg", len(slides)+1)
		if e = copyFile(source, filepath.Join(root, rel)); e != nil {
			return nil, e
		}
		a, e := hashFile(filepath.Join(root, rel))
		if e != nil {
			return nil, e
		}
		slides = append(slides, Slide{ID: fmt.Sprintf("slide-%04d", len(slides)+1), StartMS: start, CaptureMS: start, Image: rel, ImageSHA: a.SHA256, PrecisionMS: 100, Flags: []string{"legacy_import"}})
	}
	if len(slides) == 0 {
		return nil, fmt.Errorf("empty legacy slides")
	}
	if duration <= slides[len(slides)-1].StartMS {
		return nil, fmt.Errorf("source duration must exceed last slide timestamp")
	}
	closeSlides(slides, duration)
	return slides, writeTSV(root, slides)
}
func slidesValid(root string, m *Manifest) bool {
	if !valid(root, m, "slides.json") {
		return false
	}
	var slides []Slide
	if readJSON(filepath.Join(root, "slides.json"), &slides) != nil || len(slides) == 0 {
		return false
	}
	for _, s := range slides {
		if !valid(root, m, s.Image) {
			return false
		}
	}
	return true
}
func FormatTime(ms int64) string {
	s := ms / 1000
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, (s/60)%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
