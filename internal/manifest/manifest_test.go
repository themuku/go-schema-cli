package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
)

func TestSaveAndLoadManifest(t *testing.T) {
	dir := t.TempDir()
	cfg := config.ProjectConfig{
		ProjectName: "orders-api",
		Framework:   config.FrameworkNestJS,
		Database:    config.DBPostgres,
		Swagger:     true,
	}
	cfg.ApplyDefaults()

	if err := Save(dir, cfg, "0.1.0"); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, fromManifest, err := LoadOrDetect(dir)
	if err != nil {
		t.Fatalf("LoadOrDetect failed: %v", err)
	}
	if !fromManifest {
		t.Fatalf("expected fromManifest=true")
	}
	if loaded.Framework != config.FrameworkNestJS || !loaded.Swagger {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}
}

func TestAutoDetectWithoutManifest(t *testing.T) {
	t.Run("go.mod", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/acme/billing\n\ngo 1.23\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, fromManifest, err := LoadOrDetect(dir)
		if err != nil {
			t.Fatal(err)
		}
		if fromManifest {
			t.Fatalf("expected fromManifest=false")
		}
		if cfg.Framework != config.FrameworkGo || cfg.GoModule != "github.com/acme/billing" {
			t.Fatalf("unexpected Go detection: %+v", cfg)
		}
	})

	t.Run("express package.json", func(t *testing.T) {
		dir := t.TempDir()
		pkg := `{"name":"shop-api","dependencies":{"express":"^4.21.0"}}`
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(pkg), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, _, err := LoadOrDetect(dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Framework != config.FrameworkExpress || cfg.ProjectName != "shop-api" {
			t.Fatalf("unexpected Express detection: %+v", cfg)
		}
	})
}
