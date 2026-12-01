package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	youtube "github.com/kkdai/youtube/v2"
)

var noCaptions = errors.New("no usable captions in requested language")

type ConfigError struct{ Err error }

func (e *ConfigError) Error() string { return e.Err.Error() }

func sameLanguage(a, b string) bool {
	return a == b || strings.Split(a, "-")[0] == strings.Split(b, "-")[0]
}
func rankedTracks(tracks []youtube.CaptionTrack, language string) []youtube.CaptionTrack {
	var out []youtube.CaptionTrack
	for _, t := range tracks {
		if sameLanguage(t.LanguageCode, language) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Kind != "asr" && out[j].Kind == "asr" })
	return out
}
func fetchCaptions(ctx context.Context, h *http.Client, video *youtube.Video, lang string, preserve ...func([]byte) error) ([]byte, []Segment, string, string, error) {
	tracks := rankedTracks(video.CaptionTracks, lang)
	if len(tracks) == 0 {
		return nil, nil, "", "", noCaptions
	}
	for _, t := range tracks {
		u, e := url.Parse(t.BaseURL)
		if e != nil {
			return nil, nil, "", "", e
		}
		q := u.Query()
		q.Set("fmt", "srv3")
		u.RawQuery = q.Encode()
		var body []byte
		for attempt := 0; attempt < 2; attempt++ {
			req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
			if e != nil {
				return nil, nil, "", "", e
			}
			res, e := h.Do(req)
			if e != nil {
				if attempt == 0 && ctx.Err() == nil {
					continue
				}
				return nil, nil, "", "", fmt.Errorf("caption transport: %s", SafeError(e))
			}
			body, e = io.ReadAll(io.LimitReader(res.Body, 32<<20))
			res.Body.Close()
			if e != nil {
				return nil, nil, "", "", e
			}
			if res.StatusCode >= 500 && attempt == 0 {
				continue
			}
			if res.StatusCode != 200 {
				return nil, nil, "", "", fmt.Errorf("caption HTTP %d", res.StatusCode)
			}
			break
		}
		for _, store := range preserve {
			if e := store(body); e != nil {
				return nil, nil, "", "", e
			}
		}
		segments, e := ParseXML(body)
		if e == nil {
			kind := "manual"
			if t.Kind == "asr" {
				kind = "automatic"
			}
			return body, segments, kind, t.LanguageCode, nil
		}
	}
	return nil, nil, "", "", noCaptions
}
func chooseFormat(video *youtube.Video, kind, language string) (youtube.Format, error) {
	formats := video.Formats.Select(func(f youtube.Format) bool {
		if !strings.HasPrefix(f.MimeType, kind+"/") {
			return false
		}
		if kind == "video" {
			return f.Height <= 720
		}
		return f.AudioTrack == nil || f.AudioTrack.AudioIsDefault
	})
	formats.Sort()
	if len(formats) == 0 {
		return youtube.Format{}, fmt.Errorf("no %s format with an unambiguous original audio identity", kind)
	}
	return formats[0], nil
}
func download(ctx context.Context, c *youtube.Client, v *youtube.Video, f *youtube.Format, path string) error {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	var last error
	for attempt := 0; attempt < 2; attempt++ {
		stream, size, e := c.GetStreamContext(ctx, v, f)
		if e != nil {
			last = e
			continue
		}
		tmp, e := os.CreateTemp(filepath.Dir(path), ".download-*")
		if e != nil {
			stream.Close()
			return e
		}
		n, e := io.Copy(tmp, stream)
		stream.Close()
		ce := tmp.Close()
		if e == nil {
			e = ce
		}
		if e == nil && size > 0 && n != size {
			e = fmt.Errorf("incomplete media: received %d of %d bytes", n, size)
		}
		if e == nil && n > 0 {
			e = os.Rename(tmp.Name(), path)
		}
		os.Remove(tmp.Name())
		if e == nil && n > 0 {
			return nil
		}
		last = e
		if last == nil {
			last = fmt.Errorf("empty media")
		}
		if ctx.Err() != nil {
			break
		}
	}
	return fmt.Errorf("download failed: %s", SafeError(last))
}
func Probe(ctx context.Context, tool, path string) (MediaInfo, error) {
	b, e := command(ctx, tool, "-v", "error", "-show_entries", "format=duration,start_time:stream=width,height", "-of", "json", path)
	if e != nil {
		return MediaInfo{}, e
	}
	var p struct {
		Format struct {
			Duration string `json:"duration"`
			Start    string `json:"start_time"`
		} `json:"format"`
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}
	if e = json.Unmarshal(b, &p); e != nil {
		return MediaInfo{}, e
	}
	d, e := strconv.ParseFloat(p.Format.Duration, 64)
	if e != nil || d <= 0 || math.IsNaN(d) || math.IsInf(d, 0) {
		return MediaInfo{}, fmt.Errorf("media duration unavailable")
	}
	s, _ := strconv.ParseFloat(p.Format.Start, 64)
	out := MediaInfo{DurationMS: int64(d * 1000), StartMS: int64(s * 1000)}
	for _, v := range p.Streams {
		if v.Width > 0 {
			out.Width = v.Width
			out.Height = v.Height
			break
		}
	}
	return out, nil
}
func Extract(ctx context.Context, source string, cfg Config) (string, *Manifest, error) {
	if e := validateConfig(cfg); e != nil {
		return "", nil, &ConfigError{e}
	}
	id, e := youtube.ExtractVideoID(source)
	local := false
	if _, stat := os.Stat(source); stat == nil {
		local = true
		source, _ = filepath.Abs(source)
		a, err := hashFile(source)
		if err != nil {
			return "", nil, err
		}
		id = "local-" + a.SHA256[:12]
	} else if e != nil {
		return "", nil, fmt.Errorf("expected a YouTube URL/ID or an existing video file")
	}
	root, _ := filepath.Abs(filepath.Join(cfg.Out, id))
	if e = os.MkdirAll(root, 0755); e != nil {
		return root, nil, e
	}
	if e = os.Mkdir(filepath.Join(root, ".lock"), 0700); e != nil {
		return root, nil, fmt.Errorf("bundle is locked; another run may be active: %w", e)
	}
	defer os.Remove(filepath.Join(root, ".lock"))
	m, loadErr := Load(root)
	if loadErr != nil {
		if !os.IsNotExist(loadErr) {
			return root, nil, loadErr
		}
		m = &Manifest{SchemaVersion: Schema, ToolVersion: Version, SourceID: id, Source: source, Title: filepath.Base(source), Stages: map[string]string{}, StageKeys: map[string]string{}, Artifacts: map[string]Artifact{}, Media: map[string]MediaInfo{}, Dependencies: map[string]string{}}
	}
	m.Settings = cfg
	m.ToolVersion = Version
	defer save(root, m)
	for label, tool := range map[string]string{"ffmpeg": cfg.FFmpeg, "ffprobe": cfg.FFprobe} {
		b, err := command(ctx, tool, "-version")
		if err == nil {
			m.Dependencies[label] = strings.SplitN(string(b), "\n", 2)[0]
		}
	}
	m.Dependencies["youtube"] = "github.com/kkdai/youtube/v2 v2.10.8"
	m.Dependencies["sliders"] = Version
	if local && m.MetadataDurationMS == 0 {
		info, err := Probe(ctx, cfg.FFprobe, source)
		if err != nil {
			return root, m, err
		}
		m.Media["source"] = info
		m.MetadataDurationMS = info.DurationMS
		m.DurationMS = info.DurationMS
	}
	h := &http.Client{Timeout: cfg.Timeout}
	client := &youtube.Client{HTTPClient: h, PlayerParams: cfg.PlayerParams, MaxRoutines: 2, ChunkSize: 2 << 20}
	var video *youtube.Video
	ensureVideo := func() error {
		if video != nil {
			return nil
		}
		c, cancel := context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
		v, err := client.GetVideoContext(c, id)
		if err != nil {
			return fmt.Errorf("YouTube metadata: %s", SafeError(err))
		}
		video = v
		m.Source = "https://www.youtube.com/watch?v=" + id
		m.Title = v.Title
		m.Author = v.Author
		m.MetadataDurationMS = v.Duration.Milliseconds()
		m.DurationMS = max(m.DurationMS, m.MetadataDurationMS)
		m.Tracks = nil
		for _, t := range v.CaptionTracks {
			m.Tracks = append(m.Tracks, Track{t.LanguageCode, t.Kind})
		}
		return nil
	}
	media := func(kind string) (string, error) {
		rel := "cache/" + kind + ".media"
		path := filepath.Join(root, rel)
		if valid(root, m, rel) {
			return path, nil
		}
		if local {
			if e := copyFile(source, path); e != nil {
				return "", e
			}
		} else {
			fmt.Fprintf(os.Stderr, "Downloading %s stream (verified cached files are reused)\n", kind)
			if e := ensureVideo(); e != nil {
				return "", e
			}
			f, e := chooseFormat(video, kind, cfg.Language)
			if e != nil {
				return "", e
			}
			if kind == "audio" {
				m.AudioTrack = f.LanguageDisplayName()
				if f.AudioTrack != nil {
					m.AudioTrack += " (" + f.AudioTrack.ID + ")"
				}
			}
			c, cancel := context.WithTimeout(ctx, cfg.Timeout)
			defer cancel()
			if e = download(c, client, video, &f, path); e != nil {
				return "", e
			}
		}
		info, e := Probe(ctx, cfg.FFprobe, path)
		if e != nil {
			return "", e
		}
		m.Media[kind] = info
		m.DurationMS = max(m.DurationMS, info.DurationMS)
		if e = register(root, m, rel); e != nil {
			return "", e
		}
		return path, nil
	}
	var problems []string
	if !local && m.MetadataDurationMS == 0 {
		if e := ensureVideo(); e != nil {
			m.Stages["metadata"] = "failed"
			problems = append(problems, e.Error())
		} else {
			m.Stages["metadata"] = "complete"
		}
	}
	if cfg.Only != "transcript" {
		importSignature := ""
		if cfg.SlidesFrom != "" {
			entries, _ := filepath.Glob(filepath.Join(cfg.SlidesFrom, "*"))
			var hashes []any
			for _, p := range entries {
				if strings.HasSuffix(p, ".jpg") || strings.HasSuffix(p, ".tsv") {
					a, err := hashFile(p)
					if err != nil {
						return root, m, err
					}
					hashes = append(hashes, filepath.Base(p), a)
				}
			}
			importSignature = key(hashes)
		}
		k := key(struct {
			S, C, T float64
			I, E    []string
			Import  string
		}{cfg.Sample, cfg.Cooldown, cfg.Similarity, cfg.Include, cfg.Exclude, cfg.SlidesFrom + importSignature})
		if cfg.Skip > 0 {
			k = key([]any{k, "skip-v1", cfg.Skip})
		}
		if cfg.Focus != "" {
			k = key([]string{k, "focus-v1", cfg.Focus})
		}
		if !cfg.Force && m.StageKeys["slides"] == k && slidesValid(root, m) {
			m.Stages["slides"] = "reused"
		} else {
			var slides []Slide
			var err error
			if cfg.SlidesFrom != "" {
				slides, err = ImportSlides(root, cfg.SlidesFrom, m.DurationMS)
			} else {
				path, e := media("video")
				if e != nil {
					err = e
				} else {
					fmt.Fprintln(os.Stderr, "Detecting slide occurrences…")
					slides, err = Detect(ctx, path, root, m.DurationMS, cfg)
				}
			}
			if err != nil {
				m.Stages["slides"] = "failed"
				problems = append(problems, "slides: "+err.Error())
			} else {
				if m.DurationMS == 0 && len(slides) > 0 {
					err = fmt.Errorf("duration required to close imported slide intervals")
				}
				if err == nil {
					err = writeJSON(filepath.Join(root, "slides.json"), slides)
				}
				if err == nil {
					err = register(root, m, "slides.json")
				}
				for _, s := range slides {
					if err == nil {
						err = register(root, m, s.Image)
					}
				}
				if err != nil {
					problems = append(problems, err.Error())
					m.Stages["slides"] = "failed"
				} else {
					m.StageKeys["slides"] = k
					m.Stages["slides"] = "complete"
				}
			}
		}
	}
	if cfg.Only != "slides" {
		fileHash := ""
		if cfg.TranscriptFile != "" {
			a, err := hashFile(cfg.TranscriptFile)
			if err != nil {
				return root, m, err
			}
			fileHash = a.SHA256
		}
		modelHash := ""
		if cfg.Model != "" {
			a, err := hashFile(cfg.Model)
			if err == nil {
				modelHash = a.SHA256
				m.Dependencies["whisper_model_sha256"] = modelHash
			}
		}
		k := key([]any{cfg.Language, cfg.CaptionKind, cfg.TranscriptSource, fileHash, modelHash, cfg.OffsetMS})
		if !cfg.Force && m.StageKeys["transcript"] == k && transcriptValid(root, m) {
			m.Stages["transcript"] = "reused"
		} else {
			var b []byte
			var segments []Segment
			var err error
			kind, lang, ext := "file", cfg.Language, "vtt"
			if cfg.TranscriptSource == "file" {
				b, err = os.ReadFile(cfg.TranscriptFile)
				if err == nil {
					segments, err = ParseTimed(b, cfg.OffsetMS)
				}
				ext = strings.TrimPrefix(filepath.Ext(cfg.TranscriptFile), ".")
			} else if cfg.TranscriptSource != "asr" && !local {
				fmt.Fprintln(os.Stderr, "Fetching requested-language captions (manual first)…")
				if err = ensureVideo(); err == nil {
					selected := *video
					if cfg.CaptionKind != "" && cfg.CaptionKind != "auto" {
						selected.CaptionTracks = nil
						for _, track := range video.CaptionTracks {
							if (cfg.CaptionKind == "manual" && track.Kind != "asr") || (cfg.CaptionKind == "automatic" && track.Kind == "asr") {
								selected.CaptionTracks = append(selected.CaptionTracks, track)
							}
						}
					}
					c, cancel := context.WithTimeout(ctx, cfg.Timeout)
					b, segments, kind, lang, err = fetchCaptions(c, h, &selected, cfg.Language, func(raw []byte) error {
						rel := "transcript/raw/" + digest(raw)[:16] + ".xml"
						if e := writeBytes(filepath.Join(root, rel), raw); e != nil {
							return e
						}
						return register(root, m, rel)
					})
					cancel()
				}
				ext = "xml"
			} else {
				err = noCaptions
			}
			if err != nil && cfg.TranscriptSource == "auto" {
				warn(m, "caption acquisition: "+SafeError(err))
			}
			if cfg.TranscriptSource == "asr" || (cfg.TranscriptSource == "auto" && err != nil && (errors.Is(err, noCaptions) || cfg.ASROnError)) {
				fmt.Fprintln(os.Stderr, "Generating timed transcript with local speech recognition…")
				path, e := media("audio")
				if e != nil {
					err = e
				} else {
					b, segments, err = Transcribe(ctx, path, root, cfg)
				}
				kind = "asr"
				lang = cfg.Language
				ext = "json"
			}
			if err == nil {
				raw := "transcript/raw/" + digest(b)[:16] + "." + ext
				err = writeBytes(filepath.Join(root, raw), b)
				if err == nil {
					err = register(root, m, raw)
				}
				if err == nil {
					segments, err = normalize(segments, raw)
				}
				if err == nil {
					tr := Transcript{ID: digest(b), Language: lang, Kind: kind, OffsetMS: cfg.OffsetMS, Segments: segments}
					if kind == "asr" {
						tr.Model = filepath.Base(cfg.Model)
					}
					for _, s := range segments {
						m.DurationMS = max(m.DurationMS, s.EndMS)
						if strings.Contains(strings.ToLower(s.Text), "<unk>") {
							warn(m, fmt.Sprintf("unknown marker %s at %dms", s.ID, s.StartMS))
						}
						words := strings.Fields(strings.ToLower(s.Text))
						run := 1
						for i := 1; i < len(words); i++ {
							if words[i] == words[i-1] {
								run++
							} else {
								run = 1
							}
							if run >= 6 {
								warn(m, fmt.Sprintf("repeated token in %s at %dms; inspect source", s.ID, s.StartMS))
								break
							}
						}
					}
					previous := int64(0)
					for _, s := range segments {
						if s.StartMS-previous >= 15000 {
							warn(m, fmt.Sprintf("transcript gap %d–%dms; absence of captions does not establish silence", previous, s.StartMS))
						}
						previous = max(previous, s.EndMS)
					}
					if m.DurationMS-previous >= 15000 {
						warn(m, fmt.Sprintf("trailing transcript gap %d–%dms; review source", previous, m.DurationMS))
					}
					err = writeJSON(filepath.Join(root, "transcript/segments.json"), tr)
				}
				if err == nil {
					err = register(root, m, "transcript/segments.json")
				}
			}
			if err != nil {
				m.Stages["transcript"] = "failed"
				problems = append(problems, "transcript: "+SafeError(err))
			} else {
				m.StageKeys["transcript"] = k
				m.Stages["transcript"] = "complete"
			}
		}
	}
	for kind, info := range m.Media {
		if m.MetadataDurationMS > 0 && abs(info.DurationMS-m.MetadataDurationMS) > 1000 {
			warn(m, kind+" duration differs from metadata by over one second")
		}
	}
	if e = save(root, m); e != nil {
		return root, m, e
	}
	if len(problems) > 0 {
		return root, m, fmt.Errorf("partial result: %s", strings.Join(problems, "; "))
	}
	return root, m, nil
}
func validateConfig(c Config) error {
	if _, err := comparisonIncludes(c); err != nil {
		return err
	}
	if c.CaptionKind != "" && c.CaptionKind != "auto" && c.CaptionKind != "manual" && c.CaptionKind != "automatic" {
		return fmt.Errorf("invalid caption kind")
	}
	if c.Only != "all" && c.Only != "slides" && c.Only != "transcript" {
		return fmt.Errorf("--only must be all, slides or transcript")
	}
	if c.TranscriptSource != "auto" && c.TranscriptSource != "captions" && c.TranscriptSource != "file" && c.TranscriptSource != "asr" {
		return fmt.Errorf("invalid transcript source")
	}
	if c.TranscriptSource == "file" && c.TranscriptFile == "" {
		return fmt.Errorf("file mode requires --transcript-file")
	}
	if c.Skip < 0 || math.IsNaN(c.Skip) || math.IsInf(c.Skip, 0) {
		return fmt.Errorf("--skip must be a finite nonnegative number of seconds")
	}
	if c.Skip > 0 && c.SlidesFrom != "" {
		return fmt.Errorf("--skip applies to video detection, not --slides-from imports")
	}
	if c.Sample <= 0 || c.Cooldown < 0 || c.Similarity <= 0 || c.Similarity >= 1 || c.Timeout <= 0 || math.IsNaN(c.Sample) || math.IsInf(c.Sample, 0) || math.IsNaN(c.Cooldown) || math.IsInf(c.Cooldown, 0) || math.IsNaN(c.Similarity) || math.IsInf(c.Similarity, 0) {
		return fmt.Errorf("invalid sampling, similarity, cooldown or timeout")
	}
	if len(c.Include) > 0 && len(c.Exclude) > 0 {
		return fmt.Errorf("include and exclude are mutually exclusive")
	}
	return nil
}
func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
func transcriptValid(root string, m *Manifest) bool {
	if !valid(root, m, "transcript/segments.json") {
		return false
	}
	var tr Transcript
	if readJSON(filepath.Join(root, "transcript/segments.json"), &tr) != nil || len(tr.Segments) == 0 {
		return false
	}
	for _, s := range tr.Segments {
		if !valid(root, m, s.RawRef) {
			return false
		}
	}
	return true
}
func Transcribe(ctx context.Context, path, root string, c Config) ([]byte, []Segment, error) {
	if c.Model == "" {
		return nil, nil, fmt.Errorf("ASR requires --model or SLIDERS_MODEL; run scripts/setup-native.sh explicitly")
	}
	if _, e := os.Stat(c.Model); e != nil {
		return nil, nil, e
	}
	tmp, e := os.MkdirTemp(filepath.Join(root), ".asr-*")
	if e != nil {
		return nil, nil, e
	}
	defer os.RemoveAll(tmp)
	wav := filepath.Join(tmp, "audio.wav")
	if _, e = command(ctx, c.FFmpeg, "-v", "error", "-i", path, "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", wav); e != nil {
		return nil, nil, e
	}
	prefix := filepath.Join(tmp, "asr")
	if _, e = command(ctx, c.Whisper, "-m", c.Model, "-f", wav, "-l", c.Language, "-oj", "-of", prefix); e != nil {
		return nil, nil, e
	}
	b, e := os.ReadFile(prefix + ".json")
	if e != nil {
		return nil, nil, e
	}
	var data struct {
		Transcription []struct {
			Offsets struct {
				From int64 `json:"from"`
				To   int64 `json:"to"`
			} `json:"offsets"`
			Text string `json:"text"`
		} `json:"transcription"`
	}
	if e = json.Unmarshal(b, &data); e != nil {
		return nil, nil, e
	}
	var segments []Segment
	for _, s := range data.Transcription {
		segments = append(segments, Segment{StartMS: s.Offsets.From, EndMS: s.Offsets.To, Text: s.Text})
	}
	return b, segments, nil
}

// Every network stage is bounded; ASR and decoding are bounded by caller cancellation.
