package wiring

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
)

// WireResource registers a newly generated resource into the project's entrypoint/module.
// Returns true if wiring was performed, false if the target file or markers were not found.
func WireResource(dir string, cfg *config.ProjectConfig, resourceName string) (bool, error) {
	kebab := config.ToKebabCase(resourceName)
	pascal := config.ToPascalCase(resourceName)
	camel := config.ToCamelCase(resourceName)

	switch cfg.Framework {
	case config.FrameworkNestJS:
		target := filepath.Join(dir, "src", "app.module.ts")
		importLine := fmt.Sprintf("import { %sModule } from './%s/%s.module';", pascal, kebab, kebab)
		moduleEntry := fmt.Sprintf("    %sModule,", pascal)
		return insertMarkers(target, []markerInsert{
			{marker: "// go-schema:imports", line: importLine, before: true},
			{marker: "// go-schema:modules", line: moduleEntry, before: true},
		})

	case config.FrameworkExpress:
		target := filepath.Join(dir, "src", "app.ts")
		importLine := fmt.Sprintf("import { %sRouter } from './routes/%s.routes';", camel, kebab)
		routeLine := fmt.Sprintf("app.use('/%s', %sRouter);", kebab, camel)
		return insertMarkers(target, []markerInsert{
			{marker: "// go-schema:imports", line: importLine, before: true},
			{marker: "// go-schema:routes", line: routeLine, before: true},
		})

	case config.FrameworkGo:
		target := filepath.Join(dir, "cmd", "api", "main.go")
		routeLine := fmt.Sprintf("\thandler.Register%sRoutes(r)", pascal)
		return insertMarkers(target, []markerInsert{
			{marker: "// go-schema:routes", line: routeLine, before: true},
		})

	case config.FrameworkSpringBoot:
		// Spring Boot auto-discovers @RestController and @Service via @SpringBootApplication component scan.
		return true, nil
	}
	return false, nil
}

// WireNestModule registers any NestJS module (e.g. StorageModule, CacheConfigModule) into src/app.module.ts.
func WireNestModule(dir, importLine, moduleName string) (bool, error) {
	target := filepath.Join(dir, "src", "app.module.ts")
	return insertMarkers(target, []markerInsert{
		{marker: "// go-schema:imports", line: importLine, before: true},
		{marker: "// go-schema:modules", line: "    " + moduleName + ",", before: true},
	})
}

// AppendEnvBlock appends env lines to .env.example if the header/first key is not already present.
func AppendEnvBlock(dir, checkKey, block string) error {
	envPath := filepath.Join(dir, ".env.example")
	existing, err := os.ReadFile(envPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if strings.Contains(string(existing), checkKey) {
		return nil
	}
	content := strings.TrimRight(string(existing), "\n")
	if content != "" {
		content += "\n\n"
	}
	content += strings.TrimSpace(block) + "\n"
	return os.WriteFile(envPath, []byte(content), 0o644)
}

type markerInsert struct {
	marker string
	line   string
	before bool
}

func insertMarkers(filePath string, ops []markerInsert) (bool, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	content := string(raw)
	changed := false

	for _, op := range ops {
		if strings.Contains(content, strings.TrimSpace(op.line)) {
			continue
		}
		idx := strings.Index(content, op.marker)
		if idx == -1 {
			continue
		}
		if op.before {
			lineStart := strings.LastIndex(content[:idx], "\n") + 1
			content = content[:lineStart] + op.line + "\n" + content[lineStart:]
		} else {
			lineEnd := strings.Index(content[idx:], "\n")
			if lineEnd == -1 {
				content += "\n" + op.line
			} else {
				pos := idx + lineEnd + 1
				content = content[:pos] + op.line + "\n" + content[pos:]
			}
		}
		changed = true
	}

	if !changed {
		return false, nil
	}
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return false, err
	}
	return true, nil
}
