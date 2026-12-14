package infra

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/generator"
)

func TestAddInfraFeaturesToExistingNestProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nest-existing")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName: "nest-existing",
		OutputDir:   dir,
		Framework:   config.FrameworkNestJS,
	}); err != nil {
		t.Fatal(err)
	}

	res, err := AddFeature(dir, "minio", "")
	if err != nil {
		t.Fatalf("AddFeature minio failed: %v", err)
	}
	if !res.Wired {
		t.Fatalf("expected StorageModule to be auto-wired into app.module.ts")
	}

	envBytes, err := os.ReadFile(filepath.Join(dir, ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(envBytes), "S3_ENDPOINT=http://localhost:9000") {
		t.Fatalf("expected .env.example to contain MinIO config")
	}

	ciRes, err := AddFeature(dir, "ci", "")
	if err != nil {
		t.Fatalf("AddFeature ci failed: %v", err)
	}
	if len(ciRes.FilesCreated) != 1 || ciRes.FilesCreated[0] != ".github/workflows/ci.yml" {
		t.Fatalf("unexpected ci files: %v", ciRes.FilesCreated)
	}

	kafkaRes, err := AddFeature(dir, "kafka", "")
	if err != nil {
		t.Fatalf("AddFeature kafka failed: %v", err)
	}
	if !kafkaRes.Wired {
		t.Fatalf("expected MessagingModule to be auto-wired into app.module.ts")
	}

	gqlRes, err := AddFeature(dir, "graphql", "")
	if err != nil {
		t.Fatalf("AddFeature graphql failed: %v", err)
	}
	if !gqlRes.Wired {
		t.Fatalf("expected GraphqlConfigModule to be auto-wired into app.module.ts")
	}
}
