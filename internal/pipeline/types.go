package pipeline

import "time"

var Version = "0.4.0"

const Schema = 1

type Config struct {
	Out              string        `json:"-"`
	Only             string        `json:"-"`
	Force            bool          `json:"-"`
	Language         string        `json:"language"`
	CaptionKind      string        `json:"caption_kind"`
	TranscriptSource string        `json:"transcript_source"`
	TranscriptFile   string        `json:"transcript_file,omitempty"`
	OffsetMS         int64         `json:"offset_ms"`
	PlayerParams     string        `json:"player_params"`
	Skip             float64       `json:"skip_seconds,omitempty"`
	Sample           float64       `json:"sample_seconds"`
	Cooldown         float64       `json:"cooldown_seconds"`
	Similarity       float64       `json:"similarity"`
	Focus            string        `json:"focus,omitempty"`
	Include          []string      `json:"include,omitempty"`
	Exclude          []string      `json:"exclude,omitempty"`
	SlidesFrom       string        `json:"slides_from,omitempty"`
	Model            string        `json:"model,omitempty"`
	Whisper          string        `json:"whisper"`
	FFmpeg           string        `json:"ffmpeg"`
	FFprobe          string        `json:"ffprobe"`
	ASROnError       bool          `json:"asr_on_caption_error"`
	Timeout          time.Duration `json:"timeout_ns"`
}
type Artifact struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}
type Track struct {
	Language string `json:"language"`
	Kind     string `json:"kind"`
}
type MediaInfo struct {
	DurationMS int64 `json:"duration_ms"`
	StartMS    int64 `json:"start_ms"`
	Width      int   `json:"width"`
	Height     int   `json:"height"`
}
type Manifest struct {
	SchemaVersion      int                  `json:"schema_version"`
	ToolVersion        string               `json:"tool_version"`
	SourceID           string               `json:"source_id"`
	Source             string               `json:"source"`
	Title              string               `json:"title"`
	Author             string               `json:"author,omitempty"`
	DurationMS         int64                `json:"duration_ms"`
	MetadataDurationMS int64                `json:"metadata_duration_ms"`
	Tracks             []Track              `json:"caption_tracks,omitempty"`
	AudioTrack         string               `json:"audio_track,omitempty"`
	Settings           Config               `json:"settings"`
	Stages             map[string]string    `json:"stages"`
	StageKeys          map[string]string    `json:"stage_keys"`
	Artifacts          map[string]Artifact  `json:"artifacts"`
	Media              map[string]MediaInfo `json:"media,omitempty"`
	Dependencies       map[string]string    `json:"dependencies"`
	Warnings           []string             `json:"warnings,omitempty"`
	Revision           string               `json:"revision,omitempty"`
	Preparation        PrepConfig           `json:"preparation"`
}
type Slide struct {
	ID          string   `json:"id"`
	StartMS     int64    `json:"start_ms"`
	EndMS       int64    `json:"end_ms"`
	CaptureMS   int64    `json:"capture_ms"`
	Image       string   `json:"image"`
	ImageSHA    string   `json:"image_sha256"`
	Score       float64  `json:"ssim"`
	PrecisionMS int64    `json:"precision_ms"`
	Flags       []string `json:"flags,omitempty"`
}
type Segment struct {
	ID      string `json:"id"`
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	Text    string `json:"text"`
	RawRef  string `json:"raw_ref"`
}
type Transcript struct {
	ID       string    `json:"id"`
	Language string    `json:"language"`
	Kind     string    `json:"kind"`
	Model    string    `json:"model,omitempty"`
	OffsetMS int64     `json:"offset_ms"`
	Segments []Segment `json:"segments"`
}
type Link struct {
	SegmentID string           `json:"segment_id"`
	Owner     string           `json:"owner"`
	Overlaps  map[string]int64 `json:"overlaps_ms"`
}
type Alignment struct {
	Revision string `json:"revision"`
	Links    []Link `json:"links"`
}
type PrepConfig struct {
	ContextMS int64 `json:"context_ms"`
	MaxWords  int   `json:"max_words"`
}
type Unit struct {
	ID           string    `json:"id"`
	OccurrenceID *string   `json:"occurrence_id"`
	Image        *string   `json:"image"`
	StartMS      int64     `json:"start_ms"`
	EndMS        int64     `json:"end_ms"`
	Primary      []Segment `json:"primary"`
	Context      []Segment `json:"context_only"`
}
type Index struct {
	SchemaVersion int      `json:"schema_version"`
	Revision      string   `json:"revision"`
	Title         string   `json:"title"`
	Language      string   `json:"language"`
	Units         []string `json:"units"`
	Instructions  string   `json:"instructions"`
}
type Paragraph struct {
	Text      string   `json:"text"`
	SourceIDs []string `json:"source_ids"`
}
type Coverage struct {
	SegmentID string `json:"segment_id"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
}
type WrittenUnit struct {
	ID            string      `json:"id"`
	Paragraphs    []Paragraph `json:"paragraphs"`
	Coverage      []Coverage  `json:"coverage"`
	Uncertainties []string    `json:"uncertainties,omitempty"`
}
type Rewrite struct {
	SchemaVersion int           `json:"schema_version"`
	Revision      string        `json:"revision"`
	Writer        string        `json:"writer"`
	Units         []WrittenUnit `json:"units"`
}
