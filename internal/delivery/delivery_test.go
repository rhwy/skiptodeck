package delivery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOwnedWorkspacesAndCleanupGuard(t *testing.T) {
	dir := t.TempDir()
	work, e := New(dir, false)
	if e != nil {
		t.Fatal(e)
	}
	if !work.Temporary {
		t.Fatal("not temporary")
	}
	if _, e = os.Stat(work.Base); e != nil {
		t.Fatal(e)
	}
	if e = work.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(work.Base); !os.IsNotExist(e) {
		t.Fatal("temp workspace remained")
	}
	root := filepath.Join(dir, "output", "source")
	os.MkdirAll(root, 0755)
	final := filepath.Join(dir, "final.md")
	images := filepath.Join(dir, "images")
	os.WriteFile(final, []byte("final"), 0644)
	os.Mkdir(images, 0755)
	if e = Mark(root, Files{Markdown: final, Transcript: final, Images: images}); e != nil {
		t.Fatal(e)
	}
	os.Remove(final)
	if e = Clean(root); e == nil {
		t.Fatal("cleaned without final deliverable")
	}
	if _, e = os.Stat(root); e != nil {
		t.Fatal("removed evidence")
	}
	os.WriteFile(final, []byte("final"), 0644)
	if e = Clean(root); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(final); e != nil {
		t.Fatal("removed final")
	}
}
