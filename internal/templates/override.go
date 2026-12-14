package templates

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const OverrideDir = ".go-schema/templates"

// ReadTemplate loads a template from .go-schema/templates/ if present, otherwise from embedded FS.
func ReadTemplate(projectDir, templatePath string) ([]byte, bool, error) {
	if projectDir != "" {
		customPath := filepath.Join(projectDir, filepath.FromSlash(OverrideDir), filepath.FromSlash(templatePath))
		if data, err := os.ReadFile(customPath); err == nil {
			return data, true, nil
		}
	}
	data, err := FS.ReadFile(templatePath)
	return data, false, err
}

// Eject exports embedded templates into <projectDir>/.go-schema/templates/ for customization.
func Eject(projectDir, filterPrefix string, force bool) ([]string, error) {
	var exported []string
	prefix := strings.TrimPrefix(filepath.ToSlash(filterPrefix), "/")

	err := fs.WalkDir(FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if prefix != "" && !strings.HasPrefix(path, prefix) {
			return nil
		}
		raw, err := FS.ReadFile(path)
		if err != nil {
			return err
		}
		dest := filepath.Join(projectDir, filepath.FromSlash(OverrideDir), filepath.FromSlash(path))
		if !force {
			if _, err := os.Stat(dest); err == nil {
				return nil
			}
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, raw, 0o644); err != nil {
			return err
		}
		exported = append(exported, filepath.ToSlash(filepath.Join(OverrideDir, path)))
		return nil
	})
	return exported, err
}
