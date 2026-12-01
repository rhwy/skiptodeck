// Package collection enumerates local folders and YouTube playlists without Python.
package collection

import (
	"context"
	"fmt"
	"github.com/kkdai/youtube/v2"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Source struct {
	Source string `json:"source"`
	Title  string `json:"title"`
}

func List(ctx context.Context, input string) ([]Source, error) {
	if stat, e := os.Stat(input); e == nil {
		if !stat.IsDir() {
			return []Source{{input, filepath.Base(input)}}, nil
		}
		var out []Source
		e = filepath.WalkDir(input, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if e = ctx.Err(); e != nil {
				return e
			}
			if d.IsDir() {
				if path != input && (strings.HasPrefix(d.Name(), ".") || d.Name() == "output") {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".mp4", ".mkv", ".webm", ".mov", ".m4v", ".avi", ".mpeg", ".mpg":
				abs, e := filepath.Abs(path)
				if e != nil {
					return e
				}
				out = append(out, Source{abs, strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))})
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
		if len(out) == 0 {
			return nil, fmt.Errorf("no supported videos in folder")
		}
		return out, nil
	}
	u, e := url.Parse(input)
	if e != nil || u.Query().Get("list") == "" {
		return nil, fmt.Errorf("expected an existing folder/video or a YouTube playlist URL with list=ID")
	}
	if u.Host != "www.youtube.com" && u.Host != "youtube.com" && u.Host != "youtu.be" {
		return nil, fmt.Errorf("expected a YouTube playlist URL")
	}
	playlist, e := fetchPlaylist(ctx, input)
	if e != nil {
		return nil, e
	}
	var out []Source
	seen := map[string]bool{}
	for _, v := range playlist.Videos {
		if v == nil || v.ID == "" || seen[v.ID] {
			continue
		}
		seen[v.ID] = true
		out = append(out, Source{"https://www.youtube.com/watch?v=" + v.ID, v.Title})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("playlist contains no accessible entries")
	}
	return out, nil
}

var fetchPlaylist = func(ctx context.Context, input string) (*youtube.Playlist, error) {
	client := youtube.Client{HTTPClient: &http.Client{Timeout: 2 * time.Minute}, PlayerParams: "2AMB"}
	return client.GetPlaylistContext(ctx, input)
}
