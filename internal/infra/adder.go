package infra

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
	"github.com/mastaliyevmm/go-schema-cli/internal/wiring"
)

// AddResult reports the files created and any manual dependency install commands.
type AddResult struct {
	Feature      string
	Framework    config.Framework
	FilesCreated []string
	Wired        bool
	InstallHint  string
}

type infraFile struct {
	TemplatePath string
	OutputPath   string
}

// AddFeature installs an infrastructure module into an existing project.
func AddFeature(dir, feature string, frameworkOverride config.Framework) (*AddResult, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	cfg, _, err := manifest.LoadOrDetect(absDir)
	if err != nil {
		if frameworkOverride == "" {
			return nil, err
		}
		cfg = &config.ProjectConfig{
			ProjectName: filepath.Base(absDir),
			OutputDir:   absDir,
			Framework:   frameworkOverride,
		}
		cfg.ApplyDefaults()
	} else if frameworkOverride != "" {
		cfg.Framework = frameworkOverride
	}

	feat := strings.ToLower(strings.TrimSpace(feature))
	if err := applyFeatureToConfig(cfg, feat); err != nil {
		return nil, err
	}

	files, envKey, envBlock, installHint := planFeatureFiles(cfg, feat)
	created := make([]string, 0, len(files))

	for _, f := range files {
		raw, _, err := templates.ReadTemplate(absDir, f.TemplatePath)
		if err != nil {
			return nil, fmt.Errorf("read template %s: %w", f.TemplatePath, err)
		}
		rendered, err := render(string(raw), cfg)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", f.TemplatePath, err)
		}
		dest := filepath.Join(absDir, filepath.FromSlash(f.OutputPath))
		if _, err := os.Stat(dest); err == nil {
			return nil, fmt.Errorf("file already exists: %s", f.OutputPath)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, []byte(rendered), 0o644); err != nil {
			return nil, err
		}
		created = append(created, f.OutputPath)
	}

	if envKey != "" {
		if err := wiring.AppendEnvBlock(absDir, envKey, envBlock); err != nil {
			return nil, fmt.Errorf("update .env.example: %w", err)
		}
	}

	wired := false
	if cfg.Framework == config.FrameworkNestJS {
		switch feat {
		case "s3", "minio":
			wired, _ = wiring.WireNestModule(absDir, "import { StorageModule } from './storage/storage.module';", "StorageModule")
		case "redis", "memory":
			wired, _ = wiring.WireNestModule(absDir, "import { CacheConfigModule } from './cache/cache.module';", "CacheConfigModule")
		case "jwt", "jwt-rbac", "oauth2":
			wired, _ = wiring.WireNestModule(absDir, "import { AuthModule } from './auth/auth.module';", "AuthModule")
		case "graphql":
			wired, _ = wiring.WireNestModule(absDir, "import { GraphqlConfigModule } from './graphql/graphql.module';", "GraphqlConfigModule")
		case "grpc":
			wired, _ = wiring.WireNestModule(absDir, "import { GrpcModule } from './grpc/grpc.module';", "GrpcModule")
		case "rabbitmq", "kafka":
			wired, _ = wiring.WireNestModule(absDir, "import { MessagingModule } from './messaging/messaging.module';", "MessagingModule")
		}
	}

	_ = manifest.Save(absDir, *cfg, "0.1.0")

	return &AddResult{
		Feature:      feat,
		Framework:    cfg.Framework,
		FilesCreated: created,
		Wired:        wired,
		InstallHint:  installHint,
	}, nil
}

func applyFeatureToConfig(cfg *config.ProjectConfig, feat string) error {
	switch feat {
	case "s3":
		cfg.Storage = config.StorageS3
	case "minio":
		cfg.Storage = config.StorageMinIO
	case "redis":
		cfg.Cache = config.CacheRedis
	case "memory":
		cfg.Cache = config.CacheMemory
	case "jwt":
		cfg.Auth = config.AuthJWT
	case "jwt-rbac":
		cfg.Auth = config.AuthJWTRBAC
	case "oauth2":
		cfg.Auth = config.AuthOAuth2
	case "rate-limit":
		cfg.RateLimiter = true
	case "logger":
		cfg.Logger = true
	case "swagger":
		cfg.Swagger = true
	case "ci":
		cfg.CI = true
	case "migrations":
		cfg.Migrations = true
	case "docker":
		cfg.Docker = true
	case "graphql":
		cfg.GraphQL = true
	case "grpc":
		cfg.GRPC = true
	case "zod":
		cfg.Zod = true
	case "rabbitmq":
		cfg.MessageQueue = config.MQRabbitMQ
	case "kafka":
		cfg.MessageQueue = config.MQKafka
	default:
		return fmt.Errorf("unsupported feature %q (supported: s3, minio, redis, memory, jwt, jwt-rbac, oauth2, rate-limit, logger, swagger, ci, migrations, docker, graphql, grpc, zod, rabbitmq, kafka)", feat)
	}
	return nil
}

func planFeatureFiles(cfg *config.ProjectConfig, feat string) ([]infraFile, string, string, string) {
	switch feat {
	case "s3", "minio":
		envKey := "S3_BUCKET"
		envBlock := "# AWS S3\nAWS_REGION=us-east-1\nAWS_ACCESS_KEY_ID=your-access-key\nAWS_SECRET_ACCESS_KEY=your-secret-key\nS3_BUCKET=" + strings.ToLower(cfg.ProjectName) + "-uploads"
		if feat == "minio" {
			envBlock = "# MinIO (S3-compatible)\nS3_ENDPOINT=http://localhost:9000\nAWS_REGION=us-east-1\nAWS_ACCESS_KEY_ID=minioadmin\nAWS_SECRET_ACCESS_KEY=minioadmin\nS3_BUCKET=" + strings.ToLower(cfg.ProjectName) + "-uploads"
		}
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{
				{TemplatePath: "nestjs/src/storage/storage.module.ts.tmpl", OutputPath: "src/storage/storage.module.ts"},
				{TemplatePath: "nestjs/src/storage/s3.service.ts.tmpl", OutputPath: "src/storage/s3.service.ts"},
			}, envKey, envBlock, "npm install @aws-sdk/client-s3"
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "express/src/services/s3.service.ts.tmpl", OutputPath: "src/services/s3.service.ts"},
			}, envKey, envBlock, "npm install @aws-sdk/client-s3"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "go/internal/storage/s3.go.tmpl", OutputPath: "internal/storage/s3.go"},
			}, envKey, envBlock, "go get github.com/aws/aws-sdk-go-v2/aws github.com/aws/aws-sdk-go-v2/config github.com/aws/aws-sdk-go-v2/service/s3"
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/java/service/StorageService.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/service/StorageService.java"},
			}, envKey, envBlock, "Add software.amazon.awssdk:s3 to pom.xml"
		}

	case "redis", "memory":
		var envKey, envBlock string
		if feat == "redis" {
			envKey = "REDIS_URL"
			envBlock = "# Redis\nREDIS_HOST=localhost\nREDIS_PORT=6379\nREDIS_URL=redis://localhost:6379"
		}
		switch cfg.Framework {
		case config.FrameworkNestJS:
			hint := "npm install @nestjs/cache-manager cache-manager"
			if feat == "redis" {
				hint += " cache-manager-ioredis-yet ioredis"
			}
			return []infraFile{
				{TemplatePath: "nestjs/src/cache/cache.module.ts.tmpl", OutputPath: "src/cache/cache.module.ts"},
			}, envKey, envBlock, hint
		case config.FrameworkExpress:
			hint := ""
			if feat == "redis" {
				hint = "npm install ioredis"
			}
			return []infraFile{
				{TemplatePath: "express/src/services/cache.service.ts.tmpl", OutputPath: "src/services/cache.service.ts"},
			}, envKey, envBlock, hint
		case config.FrameworkGo:
			hint := ""
			if feat == "redis" {
				hint = "go get github.com/redis/go-redis/v9"
			}
			return []infraFile{
				{TemplatePath: "go/internal/cache/cache.go.tmpl", OutputPath: "internal/cache/cache.go"},
			}, envKey, envBlock, hint
		case config.FrameworkSpringBoot:
			hint := "Add spring-boot-starter-cache to pom.xml"
			if feat == "redis" {
				hint += " and spring-boot-starter-data-redis"
			}
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/java/config/CacheConfig.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/config/CacheConfig.java"},
			}, envKey, envBlock, hint
		}

	case "jwt", "jwt-rbac", "oauth2":
		envKey := "JWT_SECRET"
		envBlock := "# JWT Auth\nJWT_SECRET=change-me-in-production-super-secret-key\nJWT_EXPIRES_IN=1d"
		if feat == "oauth2" {
			envKey = "OAUTH2_CLIENT_ID"
			envBlock = "# OAuth2\nOAUTH2_CLIENT_ID=your-client-id\nOAUTH2_CLIENT_SECRET=your-client-secret\nOAUTH2_CALLBACK_URL=http://localhost:8080/auth/callback"
		}
		switch cfg.Framework {
		case config.FrameworkNestJS:
			files := []infraFile{
				{TemplatePath: "nestjs/src/auth/auth.module.ts.tmpl", OutputPath: "src/auth/auth.module.ts"},
				{TemplatePath: "nestjs/src/auth/auth.guard.ts.tmpl", OutputPath: "src/auth/auth.guard.ts"},
			}
			if feat == "jwt-rbac" {
				files = append(files, infraFile{TemplatePath: "nestjs/src/auth/roles.decorator.ts.tmpl", OutputPath: "src/auth/roles.decorator.ts"})
			}
			return files, envKey, envBlock, "npm install @nestjs/jwt @nestjs/passport passport passport-jwt"
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "express/src/middleware/auth.middleware.ts.tmpl", OutputPath: "src/middleware/auth.middleware.ts"},
			}, envKey, envBlock, "npm install jsonwebtoken && npm install -D @types/jsonwebtoken"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "go/internal/middleware/auth.go.tmpl", OutputPath: "internal/middleware/auth.go"},
			}, envKey, envBlock, "go get github.com/golang-jwt/jwt/v5"
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/java/security/SecurityConfig.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/security/SecurityConfig.java"},
			}, envKey, envBlock, "Add spring-boot-starter-security to pom.xml"
		}

	case "rate-limit":
		envKey := "RATE_LIMIT_MAX"
		envBlock := "# Rate Limiter\nRATE_LIMIT_TTL=60\nRATE_LIMIT_MAX=100"
		switch cfg.Framework {
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "express/src/middleware/rateLimiter.ts.tmpl", OutputPath: "src/middleware/rateLimiter.ts"},
			}, envKey, envBlock, "npm install express-rate-limit"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "go/internal/middleware/ratelimit.go.tmpl", OutputPath: "internal/middleware/ratelimit.go"},
			}, envKey, envBlock, "go get golang.org/x/time/rate"
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/java/filter/RateLimitFilter.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/filter/RateLimitFilter.java"},
			}, envKey, envBlock, "Add com.bucket4j:bucket4j-core to pom.xml"
		case config.FrameworkNestJS:
			return nil, envKey, envBlock, "npm install @nestjs/throttler (register ThrottlerModule in AppModule)"
		}

	case "logger":
		envKey := "LOG_LEVEL"
		envBlock := "# Logger\nLOG_LEVEL=info"
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{
				{TemplatePath: "nestjs/src/common/logger.config.ts.tmpl", OutputPath: "src/common/logger.config.ts"},
			}, envKey, envBlock, "npm install nestjs-pino pino-http"
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "express/src/utils/logger.ts.tmpl", OutputPath: "src/utils/logger.ts"},
			}, envKey, envBlock, "npm install pino pino-http"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "go/internal/logger/logger.go.tmpl", OutputPath: "internal/logger/logger.go"},
			}, envKey, envBlock, ""
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/resources/logback-spring.xml.tmpl", OutputPath: "src/main/resources/logback-spring.xml"},
			}, envKey, envBlock, ""
		}

	case "swagger":
		switch cfg.Framework {
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "express/src/config/swagger.ts.tmpl", OutputPath: "src/config/swagger.ts"},
			}, "", "", "npm install swagger-jsdoc swagger-ui-express && npm install -D @types/swagger-jsdoc @types/swagger-ui-express"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "go/internal/handler/docs.go.tmpl", OutputPath: "internal/handler/docs.go"},
			}, "", "", "Register r.GET(\"/docs/openapi.json\", handler.OpenAPISpec(...)) in cmd/api/main.go"
		case config.FrameworkNestJS:
			return nil, "", "", "npm install @nestjs/swagger (configure DocumentBuilder in src/main.ts)"
		case config.FrameworkSpringBoot:
			return nil, "", "", "Add org.springdoc:springdoc-openapi-starter-webmvc-ui to pom.xml"
		}

	case "ci":
		return []infraFile{
			{TemplatePath: "common/ci.yml.tmpl", OutputPath: ".github/workflows/ci.yml"},
		}, "", "", ""

	case "migrations":
		switch cfg.Framework {
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "common/migration.sql.tmpl", OutputPath: "migrations/000001_init.up.sql"},
			}, "", "", ""
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "common/migration.sql.tmpl", OutputPath: "src/main/resources/db/migration/V1__init.sql"},
			}, "", "", "Add org.flywaydb:flyway-core to pom.xml"
		default:
			return []infraFile{
				{TemplatePath: "common/migration.sql.tmpl", OutputPath: "src/database/migrations/000001_init.sql"},
			}, "", "", ""
		}

	case "docker":
		return []infraFile{
			{TemplatePath: string(cfg.Framework) + "/Dockerfile.tmpl", OutputPath: "Dockerfile"},
			{TemplatePath: "common/docker-compose.yml.tmpl", OutputPath: "docker-compose.yml"},
		}, "", "", ""

	case "graphql":
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{{TemplatePath: "nestjs/src/graphql/graphql.module.ts.tmpl", OutputPath: "src/graphql/graphql.module.ts"}}, "", "", "npm install @nestjs/graphql @nestjs/apollo @apollo/server graphql"
		case config.FrameworkExpress:
			return []infraFile{{TemplatePath: "express/src/graphql/schema.ts.tmpl", OutputPath: "src/graphql/schema.ts"}}, "", "", "npm install graphql graphql-http"
		case config.FrameworkGo:
			return []infraFile{{TemplatePath: "go/internal/graphql/handler.go.tmpl", OutputPath: "internal/graphql/handler.go"}}, "", "", "Register r.POST(\"/graphql\", graphql.Handler(...)) in cmd/api/main.go"
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "spring-boot/src/main/resources/graphql/schema.graphqls.tmpl", OutputPath: "src/main/resources/graphql/schema.graphqls"},
				{TemplatePath: "spring-boot/src/main/java/controller/GraphqlHealthController.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/controller/GraphqlHealthController.java"},
			}, "", "", "Add spring-boot-starter-graphql to pom.xml"
		}

	case "grpc":
		envKey := "GRPC_PORT"
		envBlock := "# gRPC\nGRPC_PORT=50051"
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{
				{TemplatePath: "common/health.proto.tmpl", OutputPath: "proto/health.proto"},
				{TemplatePath: "nestjs/src/grpc/grpc.module.ts.tmpl", OutputPath: "src/grpc/grpc.module.ts"},
			}, envKey, envBlock, "npm install @nestjs/microservices @grpc/grpc-js @grpc/proto-loader"
		case config.FrameworkExpress:
			return []infraFile{
				{TemplatePath: "common/health.proto.tmpl", OutputPath: "proto/health.proto"},
				{TemplatePath: "express/src/grpc/server.ts.tmpl", OutputPath: "src/grpc/server.ts"},
			}, envKey, envBlock, "npm install @grpc/grpc-js @grpc/proto-loader"
		case config.FrameworkGo:
			return []infraFile{
				{TemplatePath: "common/health.proto.tmpl", OutputPath: "proto/health.proto"},
				{TemplatePath: "go/internal/grpcserver/server.go.tmpl", OutputPath: "internal/grpcserver/server.go"},
			}, envKey, envBlock, "go get google.golang.org/grpc"
		case config.FrameworkSpringBoot:
			return []infraFile{
				{TemplatePath: "common/health.proto.tmpl", OutputPath: "proto/health.proto"},
			}, envKey, envBlock, "Add net.devh:grpc-spring-boot-starter to pom.xml"
		}

	case "zod":
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{{TemplatePath: "nestjs/src/common/zod-validation.pipe.ts.tmpl", OutputPath: "src/common/zod-validation.pipe.ts"}}, "", "", "npm install zod"
		case config.FrameworkExpress:
			return []infraFile{{TemplatePath: "express/src/middleware/zodValidate.ts.tmpl", OutputPath: "src/middleware/zodValidate.ts"}}, "", "", "npm install zod"
		default:
			return nil, "", "", "Zod is for TypeScript projects (NestJS / Express); use `go-schema g pipe <name>` for Go/Spring Boot"
		}

	case "rabbitmq":
		envKey := "RABBITMQ_URL"
		envBlock := "# RabbitMQ\nRABBITMQ_URL=amqp://guest:guest@localhost:5672\nRABBITMQ_QUEUE=" + strings.ToLower(cfg.ProjectName) + ".events"
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{
				{TemplatePath: "nestjs/src/messaging/messaging.module.ts.tmpl", OutputPath: "src/messaging/messaging.module.ts"},
				{TemplatePath: "nestjs/src/messaging/rabbitmq.service.ts.tmpl", OutputPath: "src/messaging/rabbitmq.service.ts"},
			}, envKey, envBlock, "npm install amqplib && npm install -D @types/amqplib"
		case config.FrameworkExpress:
			return []infraFile{{TemplatePath: "express/src/messaging/rabbitmq.ts.tmpl", OutputPath: "src/messaging/rabbitmq.ts"}}, envKey, envBlock, "npm install amqplib && npm install -D @types/amqplib"
		case config.FrameworkGo:
			return []infraFile{{TemplatePath: "go/internal/messaging/rabbitmq.go.tmpl", OutputPath: "internal/messaging/rabbitmq.go"}}, envKey, envBlock, "go get github.com/rabbitmq/amqp091-go"
		case config.FrameworkSpringBoot:
			return []infraFile{{TemplatePath: "spring-boot/src/main/java/messaging/RabbitMQService.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/messaging/RabbitMQService.java"}}, envKey, envBlock, "Add spring-boot-starter-amqp to pom.xml"
		}

	case "kafka":
		envKey := "KAFKA_BROKERS"
		envBlock := "# Kafka\nKAFKA_BROKERS=localhost:9092\nKAFKA_CLIENT_ID=" + strings.ToLower(cfg.ProjectName) + "\nKAFKA_GROUP_ID=" + strings.ToLower(cfg.ProjectName) + "-group\nKAFKA_TOPIC=" + strings.ToLower(cfg.ProjectName) + ".events"
		switch cfg.Framework {
		case config.FrameworkNestJS:
			return []infraFile{
				{TemplatePath: "nestjs/src/messaging/messaging.module.ts.tmpl", OutputPath: "src/messaging/messaging.module.ts"},
				{TemplatePath: "nestjs/src/messaging/kafka.service.ts.tmpl", OutputPath: "src/messaging/kafka.service.ts"},
			}, envKey, envBlock, "npm install kafkajs"
		case config.FrameworkExpress:
			return []infraFile{{TemplatePath: "express/src/messaging/kafka.ts.tmpl", OutputPath: "src/messaging/kafka.ts"}}, envKey, envBlock, "npm install kafkajs"
		case config.FrameworkGo:
			return []infraFile{{TemplatePath: "go/internal/messaging/kafka.go.tmpl", OutputPath: "internal/messaging/kafka.go"}}, envKey, envBlock, "go get github.com/segmentio/kafka-go"
		case config.FrameworkSpringBoot:
			return []infraFile{{TemplatePath: "spring-boot/src/main/java/messaging/KafkaService.java.tmpl", OutputPath: "src/main/java/" + cfg.JavaPackagePath() + "/messaging/KafkaService.java"}}, envKey, envBlock, "Add spring-kafka to pom.xml"
		}
	}
	return nil, "", "", ""
}

func render(src string, cfg *config.ProjectConfig) (string, error) {
	t, err := template.New("infra").Funcs(template.FuncMap{
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
	}).Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, cfg); err != nil {
		return "", err
	}
	return buf.String(), nil
}
