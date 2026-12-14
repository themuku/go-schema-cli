package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/manifest"
	"github.com/mastaliyevmm/go-schema-cli/internal/templates"
)

// Result summarizes a completed project generation run.
type Result struct {
	OutputDir    string
	FilesCreated []string
}

type fileSpec struct {
	TemplatePath string
	OutputPath   string
	Condition    func(config.ProjectConfig) bool
}

var templateFuncs = template.FuncMap{
	"lower": strings.ToLower,
	"upper": strings.ToUpper,
}

// Generate scaffolds the project described by cfg into cfg.OutputDir.
func Generate(cfg config.ProjectConfig) (*Result, error) {
	cfg.ApplyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	absOut, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return nil, fmt.Errorf("resolve output directory: %w", err)
	}

	if err := ensureTargetDir(absOut); err != nil {
		return nil, err
	}

	specs := buildFileSpecs(cfg)
	created := make([]string, 0, len(specs))

	for _, spec := range specs {
		if spec.Condition != nil && !spec.Condition(cfg) {
			continue
		}

		renderedPath, err := renderString(spec.OutputPath, &cfg)
		if err != nil {
			return nil, fmt.Errorf("render output path %q: %w", spec.OutputPath, err)
		}

		raw, _, err := templates.ReadTemplate(absOut, spec.TemplatePath)
		if err != nil {
			return nil, fmt.Errorf("read template %q: %w", spec.TemplatePath, err)
		}

		content, err := renderString(string(raw), &cfg)
		if err != nil {
			return nil, fmt.Errorf("render template %q: %w", spec.TemplatePath, err)
		}

		dest := filepath.Join(absOut, filepath.FromSlash(renderedPath))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, fmt.Errorf("create parent dir for %q: %w", dest, err)
		}
		if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
			return nil, fmt.Errorf("write %q: %w", dest, err)
		}
		created = append(created, renderedPath)
	}

	if err := manifest.Save(absOut, cfg, "0.1.0"); err != nil {
		return nil, err
	}
	created = append(created, manifest.FileName)

	return &Result{
		OutputDir:    absOut,
		FilesCreated: created,
	}, nil
}

func ensureTargetDir(dir string) error {
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return fmt.Errorf("check output directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path %q exists and is not a directory", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read output directory: %w", err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("output directory %q is not empty", dir)
	}
	return nil
}

func renderString(tmplSrc string, cfg *config.ProjectConfig) (string, error) {
	tmpl, err := template.New("tmpl").Funcs(templateFuncs).Parse(tmplSrc)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func always(_ config.ProjectConfig) bool             { return true }
func hasDB(c config.ProjectConfig) bool             { return c.HasDatabase() }
func hasCache(c config.ProjectConfig) bool          { return c.HasCache() }
func hasAuth(c config.ProjectConfig) bool           { return c.HasAuth() }
func hasStorage(c config.ProjectConfig) bool        { return c.HasStorage() }
func hasRateLimiter(c config.ProjectConfig) bool    { return c.RateLimiter }
func hasLogger(c config.ProjectConfig) bool         { return c.Logger }
func hasDocker(c config.ProjectConfig) bool         { return c.Docker }
func hasSwagger(c config.ProjectConfig) bool        { return c.Swagger }
func hasCI(c config.ProjectConfig) bool             { return c.CI }
func hasMigrations(c config.ProjectConfig) bool     { return c.Migrations }
func hasGraphQL(c config.ProjectConfig) bool        { return c.GraphQL }
func hasGRPC(c config.ProjectConfig) bool           { return c.GRPC }
func hasZod(c config.ProjectConfig) bool            { return c.Zod }
func isRabbitMQ(c config.ProjectConfig) bool        { return c.MessageQueue == config.MQRabbitMQ }
func isKafka(c config.ProjectConfig) bool           { return c.MessageQueue == config.MQKafka }
func hasMQ(c config.ProjectConfig) bool             { return c.HasMQ() }
func isJWTRBAC(c config.ProjectConfig) bool         { return c.Auth == config.AuthJWTRBAC }
func isOAuth2(c config.ProjectConfig) bool          { return c.Auth == config.AuthOAuth2 }

func buildFileSpecs(cfg config.ProjectConfig) []fileSpec {
	specs := []fileSpec{
		{TemplatePath: "common/env.example.tmpl", OutputPath: ".env.example", Condition: always},
		{TemplatePath: "common/gitignore.tmpl", OutputPath: ".gitignore", Condition: always},
		{TemplatePath: "common/README.md.tmpl", OutputPath: "README.md", Condition: always},
		{TemplatePath: "common/docker-compose.yml.tmpl", OutputPath: "docker-compose.yml", Condition: hasDocker},
		{TemplatePath: "common/ci.yml.tmpl", OutputPath: ".github/workflows/ci.yml", Condition: hasCI},
		{TemplatePath: "common/health.proto.tmpl", OutputPath: "proto/health.proto", Condition: hasGRPC},
	}

	switch cfg.Framework {
	case config.FrameworkNestJS:
		specs = append(specs,
			fileSpec{TemplatePath: "nestjs/package.json.tmpl", OutputPath: "package.json", Condition: always},
			fileSpec{TemplatePath: "nestjs/tsconfig.json.tmpl", OutputPath: "tsconfig.json", Condition: always},
			fileSpec{TemplatePath: "nestjs/nest-cli.json.tmpl", OutputPath: "nest-cli.json", Condition: always},
			fileSpec{TemplatePath: "nestjs/Dockerfile.tmpl", OutputPath: "Dockerfile", Condition: hasDocker},
			fileSpec{TemplatePath: "nestjs/src/main.ts.tmpl", OutputPath: "src/main.ts", Condition: always},
			fileSpec{TemplatePath: "nestjs/src/app.module.ts.tmpl", OutputPath: "src/app.module.ts", Condition: always},
			fileSpec{TemplatePath: "nestjs/src/config/env.config.ts.tmpl", OutputPath: "src/config/env.config.ts", Condition: always},
			fileSpec{TemplatePath: "nestjs/src/health/health.controller.ts.tmpl", OutputPath: "src/health/health.controller.ts", Condition: always},
			fileSpec{TemplatePath: "nestjs/src/database/database.module.ts.tmpl", OutputPath: "src/database/database.module.ts", Condition: hasDB},
			fileSpec{TemplatePath: "nestjs/src/cache/cache.module.ts.tmpl", OutputPath: "src/cache/cache.module.ts", Condition: hasCache},
			fileSpec{TemplatePath: "nestjs/src/auth/auth.module.ts.tmpl", OutputPath: "src/auth/auth.module.ts", Condition: hasAuth},
			fileSpec{TemplatePath: "nestjs/src/auth/auth.guard.ts.tmpl", OutputPath: "src/auth/auth.guard.ts", Condition: hasAuth},
			fileSpec{TemplatePath: "nestjs/src/auth/roles.decorator.ts.tmpl", OutputPath: "src/auth/roles.decorator.ts", Condition: isJWTRBAC},
			fileSpec{TemplatePath: "nestjs/src/storage/storage.module.ts.tmpl", OutputPath: "src/storage/storage.module.ts", Condition: hasStorage},
			fileSpec{TemplatePath: "nestjs/src/storage/s3.service.ts.tmpl", OutputPath: "src/storage/s3.service.ts", Condition: hasStorage},
			fileSpec{TemplatePath: "nestjs/src/common/logger.config.ts.tmpl", OutputPath: "src/common/logger.config.ts", Condition: hasLogger},
			fileSpec{TemplatePath: "nestjs/src/graphql/graphql.module.ts.tmpl", OutputPath: "src/graphql/graphql.module.ts", Condition: hasGraphQL},
			fileSpec{TemplatePath: "nestjs/src/grpc/grpc.module.ts.tmpl", OutputPath: "src/grpc/grpc.module.ts", Condition: hasGRPC},
			fileSpec{TemplatePath: "nestjs/src/common/zod-validation.pipe.ts.tmpl", OutputPath: "src/common/zod-validation.pipe.ts", Condition: hasZod},
			fileSpec{TemplatePath: "nestjs/src/messaging/messaging.module.ts.tmpl", OutputPath: "src/messaging/messaging.module.ts", Condition: hasMQ},
			fileSpec{TemplatePath: "nestjs/src/messaging/rabbitmq.service.ts.tmpl", OutputPath: "src/messaging/rabbitmq.service.ts", Condition: isRabbitMQ},
			fileSpec{TemplatePath: "nestjs/src/messaging/kafka.service.ts.tmpl", OutputPath: "src/messaging/kafka.service.ts", Condition: isKafka},
			fileSpec{TemplatePath: "common/migration.sql.tmpl", OutputPath: "src/database/migrations/000001_init.sql", Condition: hasMigrations},
		)

	case config.FrameworkExpress:
		specs = append(specs,
			fileSpec{TemplatePath: "express/package.json.tmpl", OutputPath: "package.json", Condition: always},
			fileSpec{TemplatePath: "express/tsconfig.json.tmpl", OutputPath: "tsconfig.json", Condition: always},
			fileSpec{TemplatePath: "express/Dockerfile.tmpl", OutputPath: "Dockerfile", Condition: hasDocker},
			fileSpec{TemplatePath: "express/src/index.ts.tmpl", OutputPath: "src/index.ts", Condition: always},
			fileSpec{TemplatePath: "express/src/app.ts.tmpl", OutputPath: "src/app.ts", Condition: always},
			fileSpec{TemplatePath: "express/src/config/env.ts.tmpl", OutputPath: "src/config/env.ts", Condition: always},
			fileSpec{TemplatePath: "express/src/routes/health.routes.ts.tmpl", OutputPath: "src/routes/health.routes.ts", Condition: always},
			fileSpec{TemplatePath: "express/src/config/database.ts.tmpl", OutputPath: "src/config/database.ts", Condition: hasDB},
			fileSpec{TemplatePath: "express/src/services/cache.service.ts.tmpl", OutputPath: "src/services/cache.service.ts", Condition: hasCache},
			fileSpec{TemplatePath: "express/src/middleware/auth.middleware.ts.tmpl", OutputPath: "src/middleware/auth.middleware.ts", Condition: hasAuth},
			fileSpec{TemplatePath: "express/src/services/s3.service.ts.tmpl", OutputPath: "src/services/s3.service.ts", Condition: hasStorage},
			fileSpec{TemplatePath: "express/src/middleware/rateLimiter.ts.tmpl", OutputPath: "src/middleware/rateLimiter.ts", Condition: hasRateLimiter},
			fileSpec{TemplatePath: "express/src/utils/logger.ts.tmpl", OutputPath: "src/utils/logger.ts", Condition: hasLogger},
			fileSpec{TemplatePath: "express/src/config/swagger.ts.tmpl", OutputPath: "src/config/swagger.ts", Condition: hasSwagger},
			fileSpec{TemplatePath: "express/src/graphql/schema.ts.tmpl", OutputPath: "src/graphql/schema.ts", Condition: hasGraphQL},
			fileSpec{TemplatePath: "express/src/grpc/server.ts.tmpl", OutputPath: "src/grpc/server.ts", Condition: hasGRPC},
			fileSpec{TemplatePath: "express/src/middleware/zodValidate.ts.tmpl", OutputPath: "src/middleware/zodValidate.ts", Condition: hasZod},
			fileSpec{TemplatePath: "express/src/messaging/rabbitmq.ts.tmpl", OutputPath: "src/messaging/rabbitmq.ts", Condition: isRabbitMQ},
			fileSpec{TemplatePath: "express/src/messaging/kafka.ts.tmpl", OutputPath: "src/messaging/kafka.ts", Condition: isKafka},
			fileSpec{TemplatePath: "common/migration.sql.tmpl", OutputPath: "src/database/migrations/000001_init.sql", Condition: hasMigrations},
		)

	case config.FrameworkGo:
		specs = append(specs,
			fileSpec{TemplatePath: "go/go.mod.tmpl", OutputPath: "go.mod", Condition: always},
			fileSpec{TemplatePath: "go/Dockerfile.tmpl", OutputPath: "Dockerfile", Condition: hasDocker},
			fileSpec{TemplatePath: "go/cmd/api/main.go.tmpl", OutputPath: "cmd/api/main.go", Condition: always},
			fileSpec{TemplatePath: "go/internal/config/config.go.tmpl", OutputPath: "internal/config/config.go", Condition: always},
			fileSpec{TemplatePath: "go/internal/handler/health.go.tmpl", OutputPath: "internal/handler/health.go", Condition: always},
			fileSpec{TemplatePath: "go/internal/database/database.go.tmpl", OutputPath: "internal/database/database.go", Condition: hasDB},
			fileSpec{TemplatePath: "go/internal/cache/cache.go.tmpl", OutputPath: "internal/cache/cache.go", Condition: hasCache},
			fileSpec{TemplatePath: "go/internal/middleware/auth.go.tmpl", OutputPath: "internal/middleware/auth.go", Condition: hasAuth},
			fileSpec{TemplatePath: "go/internal/storage/s3.go.tmpl", OutputPath: "internal/storage/s3.go", Condition: hasStorage},
			fileSpec{TemplatePath: "go/internal/middleware/ratelimit.go.tmpl", OutputPath: "internal/middleware/ratelimit.go", Condition: hasRateLimiter},
			fileSpec{TemplatePath: "go/internal/logger/logger.go.tmpl", OutputPath: "internal/logger/logger.go", Condition: hasLogger},
			fileSpec{TemplatePath: "go/internal/handler/docs.go.tmpl", OutputPath: "internal/handler/docs.go", Condition: hasSwagger},
			fileSpec{TemplatePath: "go/internal/graphql/handler.go.tmpl", OutputPath: "internal/graphql/handler.go", Condition: hasGraphQL},
			fileSpec{TemplatePath: "go/internal/grpcserver/server.go.tmpl", OutputPath: "internal/grpcserver/server.go", Condition: hasGRPC},
			fileSpec{TemplatePath: "go/internal/messaging/rabbitmq.go.tmpl", OutputPath: "internal/messaging/rabbitmq.go", Condition: isRabbitMQ},
			fileSpec{TemplatePath: "go/internal/messaging/kafka.go.tmpl", OutputPath: "internal/messaging/kafka.go", Condition: isKafka},
			fileSpec{TemplatePath: "common/migration.sql.tmpl", OutputPath: "migrations/000001_init.up.sql", Condition: hasMigrations},
		)

	case config.FrameworkSpringBoot:
		pkgBase := "src/main/java/{{.JavaPackagePath}}"
		specs = append(specs,
			fileSpec{TemplatePath: "spring-boot/pom.xml.tmpl", OutputPath: "pom.xml", Condition: always},
			fileSpec{TemplatePath: "spring-boot/Dockerfile.tmpl", OutputPath: "Dockerfile", Condition: hasDocker},
			fileSpec{TemplatePath: "spring-boot/src/main/resources/application.yml.tmpl", OutputPath: "src/main/resources/application.yml", Condition: always},
			fileSpec{TemplatePath: "spring-boot/src/main/java/Application.java.tmpl", OutputPath: pkgBase + "/Application.java", Condition: always},
			fileSpec{TemplatePath: "spring-boot/src/main/java/controller/HealthController.java.tmpl", OutputPath: pkgBase + "/controller/HealthController.java", Condition: always},
			fileSpec{TemplatePath: "spring-boot/src/main/java/config/CacheConfig.java.tmpl", OutputPath: pkgBase + "/config/CacheConfig.java", Condition: hasCache},
			fileSpec{TemplatePath: "spring-boot/src/main/java/security/SecurityConfig.java.tmpl", OutputPath: pkgBase + "/security/SecurityConfig.java", Condition: hasAuth},
			fileSpec{TemplatePath: "spring-boot/src/main/java/service/StorageService.java.tmpl", OutputPath: pkgBase + "/service/StorageService.java", Condition: hasStorage},
			fileSpec{TemplatePath: "spring-boot/src/main/java/filter/RateLimitFilter.java.tmpl", OutputPath: pkgBase + "/filter/RateLimitFilter.java", Condition: hasRateLimiter},
			fileSpec{TemplatePath: "spring-boot/src/main/resources/logback-spring.xml.tmpl", OutputPath: "src/main/resources/logback-spring.xml", Condition: hasLogger},
			fileSpec{TemplatePath: "spring-boot/src/main/resources/graphql/schema.graphqls.tmpl", OutputPath: "src/main/resources/graphql/schema.graphqls", Condition: hasGraphQL},
			fileSpec{TemplatePath: "spring-boot/src/main/java/controller/GraphqlHealthController.java.tmpl", OutputPath: pkgBase + "/controller/GraphqlHealthController.java", Condition: hasGraphQL},
			fileSpec{TemplatePath: "spring-boot/src/main/java/messaging/RabbitMQService.java.tmpl", OutputPath: pkgBase + "/messaging/RabbitMQService.java", Condition: isRabbitMQ},
			fileSpec{TemplatePath: "spring-boot/src/main/java/messaging/KafkaService.java.tmpl", OutputPath: pkgBase + "/messaging/KafkaService.java", Condition: isKafka},
			fileSpec{TemplatePath: "common/migration.sql.tmpl", OutputPath: "src/main/resources/db/migration/V1__init.sql", Condition: hasMigrations},
		)
	}

	return specs
}
