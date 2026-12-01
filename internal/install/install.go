// Package install supports offline installation from the running executable.
package install

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"sliders.local/sliders/internal/presentation"
	"sliders.local/sliders/skills"
)

func DefaultBin() string {
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			return filepath.Join(dir, "SkipToDeck", "bin")
		}
	}
	return filepath.Join(home, ".local", "bin")
}
func DefaultSkill() string {
	home, _ := os.UserHomeDir()
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		root = filepath.Join(home, ".codex")
	}
	return filepath.Join(root, "skills", "skiptodeck")
}
func BinaryName() string {
	if runtime.GOOS == "windows" {
		return "skiptodeck.exe"
	}
	return "skiptodeck"
}

func CLI(dir string) (string, error) {
	if dir == "" {
		dir = DefaultBin()
	}
	target, err := filepath.Abs(filepath.Join(dir, BinaryName()))
	if err != nil {
		return "", err
	}
	source, err := os.Executable()
	if err != nil {
		return "", err
	}
	if a, e := os.Stat(source); e == nil {
		if b, e := os.Stat(target); e == nil && os.SameFile(a, b) {
			return target, nil
		}
	}
	if err = copyExecutable(source, target); err != nil {
		return "", err
	}
	return target, nil
}

// SkillFiles populates an empty directory for packaging or installation.
func SkillFiles(dir, executable string) error {
	err := fs.WalkDir(skills.Files, "skiptodeck", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("skiptodeck", path)
		target := filepath.Join(dir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		b, err := skills.Files.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0644)
	})
	if err != nil {
		return err
	}
	name := "skiptodeck"
	if strings.HasSuffix(executable, ".exe") {
		name += ".exe"
	}
	if err = copyExecutable(executable, filepath.Join(dir, "bin", name)); err != nil {
		return err
	}
	return presentation.Export(filepath.Join(dir, "assets", "templates"))
}
func Skill(dir, version string) (string, error) {
	if dir == "" {
		dir = DefaultSkill()
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if _, err = os.Stat(dir); err == nil {
		b, e := os.ReadFile(filepath.Join(dir, ".skiptodeck-install.json"))
		if e != nil {
			return "", fmt.Errorf("destination exists and is not a managed SkipToDeck skill: %s", dir)
		}
		var marker struct{ Tool string }
		if json.Unmarshal(b, &marker) != nil || marker.Tool != "skiptodeck" {
			return "", fmt.Errorf("invalid skill installation marker")
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".skiptodeck-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	source, err := os.Executable()
	if err != nil {
		return "", err
	}
	if err = SkillFiles(tmp, source); err != nil {
		return "", err
	}
	b, _ := json.Marshal(map[string]string{"tool": "skiptodeck", "version": version})
	if err = os.WriteFile(filepath.Join(tmp, ".skiptodeck-install.json"), b, 0644); err != nil {
		return "", err
	}
	backup := tmp + "-previous"
	if _, e := os.Stat(dir); e == nil {
		if err = os.Rename(dir, backup); err != nil {
			return "", err
		}
	}
	if err = os.Rename(tmp, dir); err != nil {
		_ = os.Rename(backup, dir)
		return "", err
	}
	_ = os.RemoveAll(backup)
	// Retire only a managed legacy default skill, never an unrelated user folder.
	if filepath.Base(dir) == "skiptodeck" {
		legacy := filepath.Join(filepath.Dir(dir), "video-to-slides")
		if b, e := os.ReadFile(filepath.Join(legacy, ".skiptodeck-install.json")); e == nil {
			var old struct{ Tool string }
			if json.Unmarshal(b, &old) == nil && old.Tool == "skiptodeck" {
				if e = os.RemoveAll(legacy); e != nil {
					fmt.Fprintln(os.Stderr, "Installed skiptodeck; could not remove the managed legacy skill:", e)
				}
			}
		}
	}

	return dir, nil
}
func copyExecutable(source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(target), ".skiptodeck-")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err = out.Chmod(0755); err != nil {
		out.Close()
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	// Windows cannot replace a running executable; the installer runs its downloaded temp copy.
	if runtime.GOOS == "windows" {
		_ = os.Remove(target)
	}
	return os.Rename(out.Name(), target)
}
