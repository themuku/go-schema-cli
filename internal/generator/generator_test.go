package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
)

func TestGenerateAllFrameworksFullStack(t *testing.T) {
	frameworks := []struct {
		fw           config.Framework
		mustHaveFile string
	}{
		{config.FrameworkNestJS, "src/auth/roles.decorator.ts"},
		{config.FrameworkExpress, "src/middleware/rateLimiter.ts"},
		{config.FrameworkGo, "cmd/api/main.go"},
		{config.FrameworkSpringBoot, "src/main/java/com/example/sampleapp/Application.java"},
	}

	for _, tc := range frameworks {
		t.Run(string(tc.fw), func(t *testing.T) {
			outDir := filepath.Join(t.TempDir(), "sample-app")
			cfg := config.ProjectConfig{
				ProjectName: "sample-app",
				OutputDir:   outDir,
				Framework:   tc.fw,
				Database:    config.DBPostgres,
				Cache:       config.CacheRedis,
				Auth:        config.AuthJWTRBAC,
				Storage:     config.StorageMinIO,
				RateLimiter: true,
				Logger:      true,
				Docker:      true,
				Swagger:      true,
				CI:           true,
				Migrations:   true,
				GraphQL:      true,
				GRPC:         true,
				Zod:          true,
				MessageQueue: config.MQKafka,
			}

			res, err := Generate(cfg)
			if err != nil {
				t.Fatalf("Generate failed for %s: %v", tc.fw, err)
			}
			if len(res.FilesCreated) == 0 {
				t.Fatalf("expected files to be created for %s", tc.fw)
			}

			for _, rel := range []string{".env.example", ".go-schema.json", ".github/workflows/ci.yml", "proto/health.proto", "docker-compose.yml", "Dockerfile", tc.mustHaveFile} {
				if _, err := os.Stat(filepath.Join(outDir, filepath.FromSlash(rel))); err != nil {
					t.Errorf("expected file %s to exist: %v", rel, err)
				}
			}

			composeBytes, err := os.ReadFile(filepath.Join(outDir, "docker-compose.yml"))
			if err != nil {
				t.Fatalf("read docker-compose.yml: %v", err)
			}
			compose := string(composeBytes)
			for _, svc := range []string{"postgres:", "redis:", "minio:", "kafka:"} {
				if !strings.Contains(compose, svc) {
					t.Errorf("expected docker-compose.yml to contain %q", svc)
				}
			}
		})
	}
}

func TestGenerateMinimalSkipsOptionalFiles(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "minimal-go")
	cfg := config.ProjectConfig{
		ProjectName: "minimal-go",
		OutputDir:   outDir,
		Framework:   config.FrameworkGo,
		Database:    config.DBNone,
		Cache:       config.CacheNone,
		Auth:        config.AuthNone,
		Storage:     config.StorageNone,
		RateLimiter: false,
		Logger:      false,
		Docker:      false,
	}

	if _, err := Generate(cfg); err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	shouldNotExist := []string{
		"docker-compose.yml",
		"Dockerfile",
		"internal/database/database.go",
		"internal/cache/cache.go",
		"internal/storage/s3.go",
		"internal/middleware/auth.go",
		"internal/middleware/ratelimit.go",
		"internal/logger/logger.go",
	}
	for _, rel := range shouldNotExist {
		if _, err := os.Stat(filepath.Join(outDir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("expected optional file %s not to exist", rel)
		}
	}
}

func TestGenerateRejectsNonEmptyDir(t *testing.T) {
	outDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outDir, "existing.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := config.ProjectConfig{
		ProjectName: "conflict-app",
		OutputDir:   outDir,
		Framework:   config.FrameworkExpress,
	}
	if _, err := Generate(cfg); err == nil {
		t.Fatalf("expected error for non-empty output directory, got nil")
	}
}
