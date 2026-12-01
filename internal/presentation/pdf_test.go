package presentation

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativePDFUnicodePaginationAndSource(t *testing.T) {
	dir, input := fixture(t)
	b, _ := os.ReadFile(input)
	b = append(b, []byte("\n\n"+strings.Repeat("Café résumé and a substantive explanation of the presentation. ", 500))...)
	os.WriteFile(input, b, 0644)
	out := filepath.Join(dir, "notes.pdf")
	if e := PDF(input, out, Options{Template: "github", Layout: "slides-right"}, ""); e != nil {
		t.Fatal(e)
	}
	pdf, e := os.ReadFile(out)
	if e != nil || !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Fatal("bad PDF", e)
	}
	if _, e = exec.LookPath("pdftotext"); e == nil {
		cmd := exec.Command("pdftotext", "-enc", "UTF-8", out, "-")
		text, e := cmd.Output()
		if e != nil {
			t.Fatal(e)
		}
		for _, want := range []string{"First", "Second", "Café", "résumé", "substantive", "explanation"} {
			if !strings.Contains(string(text), want) {
				t.Fatalf("PDF lost %s; extracted prefix: %.160q", want, text)
			}
		}
	}
	after, _ := os.ReadFile(input)
	if string(after) != string(b) {
		t.Fatal("changed Markdown")
	}
	if e = PDF(input, input, Options{}, ""); e == nil {
		t.Fatal("overwrote source")
	}
}
