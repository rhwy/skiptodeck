// Native discovery probe, not the Sliders product CLI.
// It records metadata, captions, and bounded stream reads without credentials,
// signed media URLs, subprocesses, or a dependency on an installed script runtime.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	youtube "github.com/kkdai/youtube/v2"
)

type stage struct {
	Name   string `json:"stage"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Data   any    `json:"data,omitempty"`
}

var links = regexp.MustCompile(`https?://[^\s"<>]+`)

func clean(err error) string {
	if err == nil {
		return ""
	}
	return links.ReplaceAllString(err.Error(), "[URL omitted]")
}

func emit(id string, result stage) {
	_ = json.NewEncoder(os.Stdout).Encode(struct {
		VideoID string `json:"video_id"`
		At      string `json:"observed_at_utc"`
		stage
	}{id, time.Now().UTC().Format(time.RFC3339), result})
}

func main() {
	timeout := flag.Duration("timeout", 25*time.Second, "timeout per network stage")
	limit := flag.Int64("stream-bytes", 1<<20, "maximum bytes retained from each stream")
	params := flag.String("player-params", "", "optional upstream PlayerParams experiment")
	saveDir := flag.String("save-streams", "", "optional directory for bounded stream copies outside Git")
	flag.Parse()
	if flag.NArg() == 0 || *limit < 1 {
		fmt.Fprintln(os.Stderr, "provide video IDs and a positive stream byte limit")
		os.Exit(2)
	}
	if *saveDir != "" {
		if err := os.MkdirAll(*saveDir, 0700); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	failed := false
	for _, input := range flag.Args() {
		id, err := youtube.ExtractVideoID(input)
		if err != nil {
			emit(input, stage{Name: "input", Status: "failed", Error: clean(err)})
			failed = true
			continue
		}
		client := &youtube.Client{HTTPClient: &http.Client{Timeout: *timeout}, PlayerParams: *params, MaxRoutines: 1, ChunkSize: 2 << 20}
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		video, err := client.GetVideoContext(ctx, id)
		cancel()
		if err != nil {
			emit(id, stage{Name: "metadata", Status: "failed", Error: clean(err)})
			failed = true
			video = &youtube.Video{ID: id}
		} else {
			types := make([]map[string]any, 0, len(video.CaptionTracks))
			for _, track := range video.CaptionTracks {
				types = append(types, map[string]any{"language": track.LanguageCode, "kind": track.Kind})
			}
			emit(id, stage{Name: "metadata", Status: "passed", Data: map[string]any{"title": video.Title, "duration_ms": video.Duration.Milliseconds(), "formats": len(video.Formats), "caption_tracks": types}})
		}
		ctx, cancel = context.WithTimeout(context.Background(), *timeout)
		transcript, err := client.GetTranscriptCtx(ctx, video, "en")
		cancel()
		if err != nil {
			emit(id, stage{Name: "captions", Status: "failed", Error: clean(err)})
			failed = true
		} else {
			unknown := 0
			for _, segment := range transcript {
				unknown += strings.Count(strings.ToLower(segment.Text), "<unk>")
			}
			emit(id, stage{Name: "captions", Status: "passed", Data: map[string]any{"segments": len(transcript), "first_start_ms": transcript[0].StartMs, "last_start_ms": transcript[len(transcript)-1].StartMs, "unknown_markers": unknown, "selection": "upstream default prefers automatic captions"}})
		}
		for _, kind := range []string{"video/", "audio/"} {
			formats := video.Formats.Select(func(f youtube.Format) bool {
				return strings.HasPrefix(f.MimeType, kind) && (kind != "video/" || f.Height <= 720)
			})
			formats.Sort()
			if len(formats) == 0 {
				emit(id, stage{Name: kind + "prefix", Status: "not_exercised", Error: "no eligible format"})
				failed = true
				continue
			}
			ctx, cancel = context.WithTimeout(context.Background(), *timeout)
			stream, expected, openErr := client.GetStreamContext(ctx, video, &formats[0])
			if openErr != nil {
				emit(id, stage{Name: kind + "prefix", Status: "failed", Error: clean(openErr)})
				cancel()
				failed = true
				continue
			}
			hash := sha256.New()
			var sink io.Writer = hash
			var saved *os.File
			if *saveDir != "" {
				saved, err = os.OpenFile(filepath.Join(*saveDir, id+"."+strings.TrimSuffix(kind, "/")+".media"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				if err != nil {
					_ = stream.Close()
					cancel()
					emit(id, stage{Name: kind + "download", Status: "failed", Error: clean(err)})
					failed = true
					continue
				}
				sink = io.MultiWriter(hash, saved)
			}
			count, readErr := io.Copy(sink, io.LimitReader(stream, *limit))
			if saved != nil {
				if closeErr := saved.Close(); readErr == nil {
					readErr = closeErr
				}
			}
			_ = stream.Close()
			cancel()
			if readErr != nil || count == 0 {
				emit(id, stage{Name: kind + "prefix", Status: "failed", Error: fmt.Sprintf("bytes=%d error=%s", count, clean(readErr))})
				failed = true
				continue
			}
			name, scope := kind+"prefix", "bounded read; decode not checked"
			if *saveDir != "" {
				name = kind + "download"
				scope = "saved bounded stream; validate size and decode separately"
			}
			emit(id, stage{Name: name, Status: "passed", Data: map[string]any{"bytes": count, "expected_bytes": expected, "complete_by_reported_size": expected > 0 && count == expected, "sha256": hex.EncodeToString(hash.Sum(nil)), "itag": formats[0].ItagNo, "mime": formats[0].MimeType, "audio_language": formats[0].LanguageDisplayName(), "scope": scope}})
		}
	}
	if failed {
		os.Exit(1)
	}
}
