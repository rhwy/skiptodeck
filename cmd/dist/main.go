// dist builds reproducible, Python-free CLI and skill distributions.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"sliders.local/sliders/internal/install"
	p "sliders.local/sliders/internal/pipeline"
)

type Asset struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}
type Manifest struct {
	Version    string  `json:"version"`
	Repository string  `json:"repository"`
	Assets     []Asset `json:"assets"`
}

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func build() error {
	targets := flag.String("targets", "darwin/amd64,darwin/arm64,linux/amd64,linux/arm64,windows/amd64,windows/arm64", "comma-separated GOOS/GOARCH targets")
	out := flag.String("out", "dist/releases", "distribution directory")
	version := flag.String("version", p.Version, "embedded version")
	flag.Parse()
	if strings.ContainsAny(*version, " \t\r\n'") {
		return fmt.Errorf("invalid version")
	}
	if err := os.MkdirAll(*out, 0755); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "skiptodeck-dist-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	licenses, err := notices()
	if err != nil {
		return err
	}
	manifest := Manifest{Version: *version, Repository: "https://github.com/rhwy/skiptodeck"}
	seen := map[string]bool{}
	for _, target := range strings.Split(*targets, ",") {
		if seen[target] {
			return fmt.Errorf("duplicate target %s", target)
		}
		seen[target] = true
		pair := strings.Split(target, "/")
		if len(pair) != 2 {
			return fmt.Errorf("invalid target %s", target)
		}
		goos, arch := pair[0], pair[1]
		if (goos != "darwin" && goos != "linux" && goos != "windows") || (arch != "amd64" && arch != "arm64") {
			return fmt.Errorf("unsupported target %s", target)
		}
		name := "skiptodeck"
		if goos == "windows" {
			name += ".exe"
		}
		cli := filepath.Join(work, goos+"_"+arch, "cli")
		skill := filepath.Join(work, goos+"_"+arch, "skill", "skiptodeck")
		if err = os.MkdirAll(cli, 0755); err != nil {
			return err
		}
		binary := filepath.Join(cli, name)
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -X sliders.local/sliders/internal/pipeline.Version="+*version, "-o", binary, "./cmd/sliders")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+arch)
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
		fmt.Fprintln(os.Stderr, "Building", target)
		if err = cmd.Run(); err != nil {
			return err
		}
		if err = install.SkillFiles(skill, binary); err != nil {
			return err
		}
		marker, _ := json.Marshal(map[string]string{"tool": "skiptodeck", "version": *version})
		if err = os.WriteFile(filepath.Join(skill, ".skiptodeck-install.json"), marker, 0644); err != nil {
			return err
		}
		for _, dir := range []string{cli, skill} {
			if err = os.WriteFile(filepath.Join(dir, "THIRD_PARTY_NOTICES.txt"), licenses, 0644); err != nil {
				return err
			}
			readme := fmt.Sprintf("SkipToDeck %s — %s\n\nCLI: run skiptodeck install --bin-dir DIR. Skill: run its bin/skiptodeck install-skill --dest DIR.\nUse the repository install.sh/install.ps1 for PATH setup. FFmpeg/ffprobe are required for video extraction; native whisper.cpp and model weights are optional for ASR. No Python or Go runtime required.\nDocs: https://github.com/rhwy/skiptodeck\n", *version, target)
			if err = os.WriteFile(filepath.Join(dir, "INSTALL.txt"), []byte(readme), 0644); err != nil {
				return err
			}
		}
		for _, kind := range []string{"cli", "skill"} {
			stem := "skiptodeck"
			dir := cli
			zipMode := goos == "windows"
			if kind == "skill" {
				stem = "skiptodeck-skill"
				dir = filepath.Dir(skill)
				zipMode = true
			}
			suffix := ".tar.gz"
			if zipMode {
				suffix = ".zip"
			}
			assetName := stem + "_" + goos + "_" + arch + suffix
			dest := filepath.Join(*out, assetName)
			if err = archive(dir, dest, zipMode); err != nil {
				return err
			}
			b, err := os.ReadFile(dest)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			manifest.Assets = append(manifest.Assets, Asset{assetName, kind, goos, arch, hex.EncodeToString(sum[:]), int64(len(b))})
		}
	}
	sort.Slice(manifest.Assets, func(i, j int) bool { return manifest.Assets[i].Name < manifest.Assets[j].Name })
	var sums strings.Builder
	for _, asset := range manifest.Assets {
		fmt.Fprintf(&sums, "%s  %s\n", asset.SHA256, asset.Name)
	}
	if err = os.WriteFile(filepath.Join(*out, "SHA256SUMS"), []byte(sums.String()), 0644); err != nil {
		return err
	}
	legacy, _ := filepath.Glob(filepath.Join(*out, "video-to-slides_*.zip"))
	for _, path := range legacy {
		if err = os.Remove(path); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(*out, "manifest.json"), append(b, '\n'), 0644)
}
func archive(dir, dest string, zipMode bool) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	var zw *zip.Writer
	var gz *gzip.Writer
	var tw *tar.Writer
	if zipMode {
		zw = zip.NewWriter(f)
	} else {
		gz = gzip.NewWriter(f)
		tw = tar.NewWriter(gz)
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		mode := int64(0644)
		if strings.Contains(rel, "bin/") || strings.HasPrefix(rel, "skiptodeck") {
			mode = 0755
		}
		var w io.Writer
		if zipMode {
			h := &zip.FileHeader{Name: rel, Method: zip.Deflate}
			h.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
			h.SetMode(os.FileMode(mode))
			w, e = zw.CreateHeader(h)
		} else {
			e = tw.WriteHeader(&tar.Header{Name: rel, Mode: mode, Size: info.Size(), ModTime: time.Unix(0, 0), Format: tar.FormatUSTAR})
			w = tw
		}
		if e != nil {
			return e
		}
		in, e := os.Open(path)
		if e != nil {
			return e
		}
		defer in.Close()
		_, e = io.Copy(w, in)
		return e
	})
	if err != nil {
		return err
	}
	if zipMode {
		return zw.Close()
	}
	if err = tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
func notices() ([]byte, error) {
	// Read licenses from the exact modules used, not from remote moving branches.
	cmd := exec.Command("go", "list", "-deps", "-json", "./cmd/sliders")
	b, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	var out strings.Builder
	out.WriteString("SkipToDeck third-party dependency notices\n\n")
	goLicense, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "LICENSE"))
	if os.IsNotExist(err) { // Homebrew keeps the distribution license beside libexec/.
		goLicense, err = os.ReadFile(filepath.Join(filepath.Dir(runtime.GOROOT()), "LICENSE"))
	}
	if err != nil {
		return nil, err
	}
	out.WriteString("=== Go standard library and runtime ===\n")
	out.Write(goLicense)
	seen := map[string]bool{}
	for {
		var pkg struct {
			Module *struct {
				Path, Version, Dir string
				Main               bool
			}
		}
		if err = dec.Decode(&pkg); err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if pkg.Module == nil || pkg.Module.Main || seen[pkg.Module.Path] {
			continue
		}
		m := pkg.Module
		seen[m.Path] = true
		fmt.Fprintf(&out, "\n=== %s %s ===\n", m.Path, m.Version)
		entries, err := os.ReadDir(m.Dir)
		if err != nil {
			return nil, err
		}
		found := false
		for _, entry := range entries {
			name := strings.ToUpper(entry.Name())
			if !entry.IsDir() && (strings.HasPrefix(name, "LICENSE") || strings.HasPrefix(name, "COPYING") || strings.HasPrefix(name, "NOTICE")) {
				b, e := os.ReadFile(filepath.Join(m.Dir, entry.Name()))
				if e != nil {
					return nil, e
				}
				out.Write(b)
				out.WriteString("\n")
				found = true
			}
		}
		if m.Path == "golang.org/x/image" {
			b, e := os.ReadFile(filepath.Join(m.Dir, "font/gofont/ttfs/README"))
			if e != nil {
				return nil, e
			}
			out.WriteString("\n=== Embedded Go fonts ===\n")
			out.Write(b)
		}
		if !found {
			return nil, fmt.Errorf("no license notice found for %s", m.Path)
		}
	}
	return []byte(out.String()), nil
}
