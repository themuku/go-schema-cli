package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
)

const FileName = ".go-schema.json"

// Manifest persists the project's go-schema configuration in the project root.
type Manifest struct {
	Version string               `json:"version"`
	Config  config.ProjectConfig `json:"config"`
}

// Save writes .go-schema.json into projectDir.
func Save(projectDir string, cfg config.ProjectConfig, version string) error {
	m := Manifest{
		Version: version,
		Config:  cfg,
	}
	m.Config.OutputDir = "" // keep manifest portable
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	dest := filepath.Join(projectDir, FileName)
	if err := os.WriteFile(dest, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", FileName, err)
	}
	return nil
}

// LoadOrDetect reads .go-schema.json if present, or infers ProjectConfig from project files.
func LoadOrDetect(projectDir string) (*config.ProjectConfig, bool, error) {
	manifestPath := filepath.Join(projectDir, FileName)
	if data, err := os.ReadFile(manifestPath); err == nil {
		var m Manifest
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, false, fmt.Errorf("parse %s: %w", FileName, err)
		}
		m.Config.OutputDir = projectDir
		m.Config.ApplyDefaults()
		return &m.Config, true, nil
	}

	cfg, err := detectFromFiles(projectDir)
	if err != nil {
		return nil, false, err
	}
	return cfg, false, nil
}

func detectFromFiles(dir string) (*config.ProjectConfig, error) {
	cfg := &config.ProjectConfig{
		ProjectName: filepath.Base(dir),
		OutputDir:   dir,
	}

	if pkgBytes, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
		var pkg struct {
			Name         string            `json:"name"`
			Dependencies map[string]string `json:"dependencies"`
		}
		if json.Unmarshal(pkgBytes, &pkg) == nil {
			if pkg.Name != "" {
				cfg.ProjectName = pkg.Name
			}
			if _, ok := pkg.Dependencies["@nestjs/core"]; ok {
				cfg.Framework = config.FrameworkNestJS
			} else if _, ok := pkg.Dependencies["express"]; ok {
				cfg.Framework = config.FrameworkExpress
			}
		}
		if cfg.Framework != "" {
			cfg.ApplyDefaults()
			return cfg, nil
		}
	}

	if modBytes, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
		cfg.Framework = config.FrameworkGo
		for _, line := range strings.Split(string(modBytes), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				cfg.GoModule = strings.TrimSpace(strings.TrimPrefix(line, "module "))
				break
			}
		}
		cfg.ApplyDefaults()
		return cfg, nil
	}

	if pomBytes, err := os.ReadFile(filepath.Join(dir, "pom.xml")); err == nil {
		pom := string(pomBytes)
		if strings.Contains(pom, "spring-boot") {
			cfg.Framework = config.FrameworkSpringBoot
			re := regexp.MustCompile(`<groupId>([^<]+)</groupId>`)
			// Find the project groupId (skip spring-boot-starter-parent if it appears first).
			matches := re.FindAllStringSubmatch(pom, 3)
			for _, m := range matches {
				if len(m) > 1 && m[1] != "org.springframework.boot" {
					cfg.JavaPackage = strings.TrimSpace(m[1])
					break
				}
			}
			cfg.ApplyDefaults()
			return cfg, nil
		}
	}

	return nil, fmt.Errorf("could not detect project framework in %s (no %s, package.json, go.mod, or pom.xml found)", dir, FileName)
}
