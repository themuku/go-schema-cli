package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEjectAndCustomOverride(t *testing.T) {
	dir := t.TempDir()

	exported, err := Eject(dir, "common/gitignore.tmpl", false)
	if err != nil {
		t.Fatalf("Eject failed: %v", err)
	}
	if len(exported) != 1 {
		t.Fatalf("expected 1 exported template, got %d", len(exported))
	}

	customPath := filepath.Join(dir, filepath.FromSlash(OverrideDir), "common", "gitignore.tmpl")
	if err := os.WriteFile(customPath, []byte("# custom gitignore\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	data, overridden, err := ReadTemplate(dir, "common/gitignore.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	if !overridden || string(data) != "# custom gitignore\n" {
		t.Fatalf("expected custom override to be loaded, overridden=%v data=%q", overridden, string(data))
	}
}
