package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/generator"
)

func TestGenerateResourceAndAutoWireAcrossFrameworks(t *testing.T) {
	cases := []struct {
		fw          config.Framework
		wireFile    string
		wireSnippet string
		testFile    string
	}{
		{
			fw:          config.FrameworkNestJS,
			wireFile:    "src/app.module.ts",
			wireSnippet: "UsersModule",
			testFile:    "src/users/users.controller.spec.ts",
		},
		{
			fw:          config.FrameworkExpress,
			wireFile:    "src/app.ts",
			wireSnippet: "app.use('/users', usersRouter)",
			testFile:    "src/routes/users.routes.test.ts",
		},
		{
			fw:          config.FrameworkGo,
			wireFile:    "cmd/api/main.go",
			wireSnippet: "handler.RegisterUsersRoutes(r)",
			testFile:    "internal/handler/users_test.go",
		},
		{
			fw:          config.FrameworkSpringBoot,
			wireFile:    "",
			wireSnippet: "",
			testFile:    "src/test/java/com/example/myapi/controller/UsersControllerTest.java",
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.fw), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my-api")
			if _, err := generator.Generate(config.ProjectConfig{
				ProjectName: "my-api",
				OutputDir:   dir,
				Framework:   tc.fw,
			}); err != nil {
				t.Fatalf("scaffold failed: %v", err)
			}

			res, err := Generate(Options{
				Dir:       dir,
				Kind:      KindResource,
				Name:      "users",
				WithTests: true,
			})
			if err != nil {
				t.Fatalf("codegen failed: %v", err)
			}
			if !res.Wired {
				t.Fatalf("expected Wired=true for %s", tc.fw)
			}

			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(tc.testFile))); err != nil {
				t.Errorf("expected test file %s to exist: %v", tc.testFile, err)
			}

			if tc.wireFile != "" {
				raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(tc.wireFile)))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(raw), tc.wireSnippet) {
					t.Errorf("expected %s to contain %q", tc.wireFile, tc.wireSnippet)
				}
			}
		})
	}
}

func TestGenerateNoSpecSkipsTest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-api")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName: "go-api",
		OutputDir:   dir,
		Framework:   config.FrameworkGo,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := Generate(Options{
		Dir:       dir,
		Kind:      KindController,
		Name:      "invoices",
		WithTests: false,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, "internal/handler/invoices_test.go")); !os.IsNotExist(err) {
		t.Fatalf("expected test file to be skipped when WithTests=false")
	}
}

func TestFrameworkSpecificGeneratorsAndStyleConfig(t *testing.T) {
	// 1. NestJS: decorator, filter, interceptor, pagination, entity + snake naming
	nestDir := filepath.Join(t.TempDir(), "nest-style")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName: "nest-style",
		OutputDir:   nestDir,
		Framework:   config.FrameworkNestJS,
		Style:       config.StyleConfig{Naming: "snake"},
	}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		kind Kind
		name string
		file string
	}{
		{KindDecorator, "current-user", "src/common/decorators/current_user.decorator.ts"},
		{KindFilter, "http-exception", "src/common/filters/http_exception.filter.ts"},
		{KindInterceptor, "transform", "src/common/interceptors/transform.interceptor.ts"},
		{KindPagination, "pagination", "src/common/dto/pagination.dto.ts"},
		{KindEntity, "audit-log", "src/audit_log/entities/audit_log.entity.ts"},
	} {
		res, err := Generate(Options{Dir: nestDir, Kind: tc.kind, Name: tc.name})
		if err != nil {
			t.Fatalf("NestJS %s failed: %v", tc.kind, err)
		}
		if len(res.FilesCreated) == 0 || res.FilesCreated[0] != tc.file {
			t.Fatalf("expected %s, got %v", tc.file, res.FilesCreated)
		}
	}

	// 2. Spring Boot: MapStruct vs manual mapper + GlobalExceptionHandler
	sbDir := filepath.Join(t.TempDir(), "sb-app")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName: "sb-app",
		OutputDir:   sbDir,
		Framework:   config.FrameworkSpringBoot,
		Style:       config.StyleConfig{Mapper: "manual"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(Options{Dir: sbDir, Kind: KindMapper, Name: "order"}); err != nil {
		t.Fatal(err)
	}
	mapperBytes, err := os.ReadFile(filepath.Join(sbDir, "src/main/java/com/example/sbapp/mapper/OrderMapper.java"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mapperBytes), "@Component") {
		t.Fatalf("expected manual mapper to use @Component, got:\n%s", string(mapperBytes))
	}
	if _, err := Generate(Options{Dir: sbDir, Kind: KindFilter, Name: "global"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(sbDir, "src/main/java/com/example/sbapp/exception/GlobalExceptionHandler.java")); err != nil {
		t.Fatalf("expected GlobalExceptionHandler.java: %v", err)
	}
}

func TestGraphQLProtoConsumerAndZodGenerators(t *testing.T) {
	// Kafka consumer + GraphQL resolver + Proto + Zod schema in NestJS
	nestDir := filepath.Join(t.TempDir(), "super-nest")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName:  "super-nest",
		OutputDir:    nestDir,
		Framework:    config.FrameworkNestJS,
		MessageQueue: config.MQKafka,
		GraphQL:      true,
		GRPC:         true,
		Zod:          true,
	}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		kind Kind
		name string
		file string
	}{
		{KindResolver, "orders", "src/orders/orders.resolver.ts"},
		{KindProto, "orders", "proto/orders.proto"},
		{KindConsumer, "orders", "src/messaging/consumers/orders.consumer.ts"},
		{KindSchema, "orders", "src/orders/schemas/orders.schema.ts"},
	} {
		res, err := Generate(Options{Dir: nestDir, Kind: tc.kind, Name: tc.name})
		if err != nil {
			t.Fatalf("NestJS %s failed: %v", tc.kind, err)
		}
		if res.FilesCreated[0] != tc.file {
			t.Fatalf("expected %s, got %v", tc.file, res.FilesCreated)
		}
	}

	// RabbitMQ consumer in Go
	goDir := filepath.Join(t.TempDir(), "super-go")
	if _, err := generator.Generate(config.ProjectConfig{
		ProjectName:  "super-go",
		OutputDir:    goDir,
		Framework:    config.FrameworkGo,
		MessageQueue: config.MQRabbitMQ,
	}); err != nil {
		t.Fatal(err)
	}
	res, err := Generate(Options{Dir: goDir, Kind: KindConsumer, Name: "payments"})
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(goDir, res.FilesCreated[0]))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "RabbitMQ") {
		t.Fatalf("expected RabbitMQ consumer, got:\n%s", string(body))
	}
}
