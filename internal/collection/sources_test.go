package collection

import (
	"context"
	"github.com/kkdai/youtube/v2"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestRecursiveSources(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "nested"), 0755)
	os.Mkdir(filepath.Join(dir, "output"), 0755)
	for _, name := range []string{"b.MP4", "nested/a.webm", "output/cache.mp4", "notes.md"} {
		os.WriteFile(filepath.Join(dir, name), nil, 0644)
	}
	items, e := List(context.Background(), dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(items) != 2 || items[0].Title != "b" || items[1].Title != "a" {
		t.Fatalf("%+v", items)
	}
	if _, e = List(context.Background(), "https://example.test/playlist?list=PL123456789012345"); e == nil {
		t.Fatal("accepted foreign playlist host")
	}
}

func TestPlaylistOrderAndDeduplication(t *testing.T) {
	previous := fetchPlaylist
	defer func() { fetchPlaylist = previous }()
	fetchPlaylist = func(ctx context.Context, input string) (*youtube.Playlist, error) {
		return &youtube.Playlist{Videos: []*youtube.PlaylistEntry{{ID: "8heRXDyKc78", Title: "Approved example"}, nil, {ID: "8heRXDyKc78", Title: "Duplicate"}}}, nil
	}
	u := url.URL{Scheme: "https", Host: "www.youtube.com", Path: "/playlist", RawQuery: url.Values{"list": []string{"SYNTHETIC_PLAYLIST"}}.Encode()}
	items, e := List(context.Background(), u.String())
	if e != nil || len(items) != 1 || items[0].Title != "Approved example" {
		t.Fatalf("%+v %v", items, e)
	}
}
