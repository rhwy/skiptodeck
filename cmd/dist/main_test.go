package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveDeterminismAndExecutableMode(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "input")
	os.MkdirAll(filepath.Join(dir, "video-to-slides/bin"), 0755)
	name := "video-to-slides/bin/skiptodeck"
	os.WriteFile(filepath.Join(dir, name), []byte("example binary"), 0644)
	os.WriteFile(filepath.Join(dir, "video-to-slides/SKILL.md"), []byte("example instructions"), 0644)
	for _, zipMode := range []bool{false, true} {
		a, b := filepath.Join(root, "first"), filepath.Join(root, "second")
		if err := archive(dir, a, zipMode); err != nil {
			t.Fatal(err)
		}
		if err := archive(dir, b, zipMode); err != nil {
			t.Fatal(err)
		}
		aa, _ := os.ReadFile(a)
		bb, _ := os.ReadFile(b)
		if string(aa) != string(bb) {
			t.Fatal("archive metadata is not deterministic")
		}
		if zipMode {
			r, err := zip.OpenReader(a)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range r.File {
				if f.Name == name {
					found = true
					if f.Mode().Perm() != 0755 {
						t.Fatal("skill binary not executable")
					}
				}
			}
			r.Close()
			if !found {
				t.Fatal("missing binary")
			}
		} else {
			f, _ := os.Open(a)
			gz, err := gzip.NewReader(f)
			if err != nil {
				t.Fatal(err)
			}
			tr := tar.NewReader(gz)
			found := false
			for {
				h, e := tr.Next()
				if e != nil {
					break
				}
				if h.Name == name {
					found = true
					if h.Mode != 0755 {
						t.Fatal("skill binary not executable")
					}
				}
			}
			gz.Close()
			f.Close()
			if !found {
				t.Fatal("missing binary")
			}
		}
	}
}
