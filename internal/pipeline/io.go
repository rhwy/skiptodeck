package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func key(v any) string       { b, _ := json.Marshal(v); return digest(b) }
func hashFile(path string) (Artifact, error) {
	f, e := os.Open(path)
	if e != nil {
		return Artifact{}, e
	}
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, f)
	return Artifact{hex.EncodeToString(h.Sum(nil)), n}, e
}
func writeBytes(path string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".write-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, path)
}
func writeJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return writeBytes(path, append(b, '\n'))
}
func readJSON(path string, v any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if e = json.Unmarshal(b, v); e != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), e)
	}
	return nil
}
func save(root string, m *Manifest) error { return writeJSON(filepath.Join(root, "manifest.json"), m) }
func Load(root string) (*Manifest, error) {
	var m Manifest
	e := readJSON(filepath.Join(root, "manifest.json"), &m)
	if e != nil {
		return nil, e
	}
	if m.SchemaVersion != Schema {
		return nil, fmt.Errorf("unsupported bundle schema %d", m.SchemaVersion)
	}
	return &m, nil
}
func register(root string, m *Manifest, rel string) error {
	a, e := hashFile(filepath.Join(root, rel))
	if e == nil {
		m.Artifacts[rel] = a
	}
	return e
}
func valid(root string, m *Manifest, rel string) bool {
	expected, ok := m.Artifacts[rel]
	if !ok {
		return false
	}
	a, e := hashFile(filepath.Join(root, rel))
	return e == nil && a == expected
}
func copyFile(src, dst string) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
		return e
	}
	o, e := os.CreateTemp(filepath.Dir(dst), ".copy-*")
	if e != nil {
		return e
	}
	p := o.Name()
	defer os.Remove(p)
	_, e = io.Copy(o, f)
	ce := o.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(p, dst)
}

var urlPattern = regexp.MustCompile(`https?://[^\s"<>]+`)

func SafeError(e error) string {
	if e == nil {
		return ""
	}
	return urlPattern.ReplaceAllString(e.Error(), "[URL omitted]")
}
func command(ctx context.Context, tool string, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, tool, args...)
	var errbuf strings.Builder
	c.Stderr = &errbuf
	b, e := c.Output()
	if e != nil {
		s := errbuf.String()
		if len(s) > 1500 {
			s = s[len(s)-1500:]
		}
		return nil, fmt.Errorf("%s: %s: %s", filepath.Base(tool), SafeError(e), s)
	}
	return b, nil
}
func warn(m *Manifest, s string) {
	for _, old := range m.Warnings {
		if old == s {
			return
		}
	}
	m.Warnings = append(m.Warnings, s)
}
func bundlePath(root, rel string) (string, error) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("absolute artifact path")
	}
	clean := filepath.Clean(rel)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("artifact escapes bundle")
	}
	return filepath.Join(root, clean), nil
}
