package config

import "testing"

func TestProjectConfigValidateAndDefaults(t *testing.T) {
	cfg := ProjectConfig{
		ProjectName: "my-api",
		Framework:   FrameworkGo,
	}
	cfg.ApplyDefaults()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.GoModule != "github.com/example/my-api" {
		t.Fatalf("unexpected GoModule: %s", cfg.GoModule)
	}
	if cfg.JavaPackage != "com.example.myapi" {
		t.Fatalf("unexpected JavaPackage: %s", cfg.JavaPackage)
	}
}

func TestProjectConfigInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		cfg  ProjectConfig
	}{
		{
			name: "invalid project name",
			cfg:  ProjectConfig{ProjectName: "123-bad", Framework: FrameworkNestJS},
		},
		{
			name: "unsupported framework",
			cfg:  ProjectConfig{ProjectName: "app", Framework: Framework("django")},
		},
		{
			name: "unsupported database",
			cfg:  ProjectConfig{ProjectName: "app", Framework: FrameworkExpress, Database: Database("oracle")},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.cfg.ApplyDefaults()
			if err := tc.cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}
