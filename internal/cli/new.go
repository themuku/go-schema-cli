package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/generator"
	"github.com/spf13/cobra"
)

type createFlags struct {
	output      string
	framework   string
	database    string
	cache       string
	auth        string
	storage     string
	mq          string
	graphql     bool
	grpc        bool
	zod         bool
	websockets  bool
	cron        bool
	mailer      bool
	metrics     bool
	rateLimit   bool
	logger      bool
	docker      bool
	swagger     bool
	ci          bool
	migrations  bool
	goModule    string
	javaPackage string
	yes         bool
}

func newCreateCmd() *cobra.Command {
	flags := &createFlags{}

	cmd := &cobra.Command{
		Use:     "new [project-name]",
		Aliases: []string{"init", "create"},
		Short:   "Create a new backend project interactively or via flags",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.ProjectConfig{
				OutputDir:   flags.output,
				Framework:   config.Framework(flags.framework),
				Database:    config.Database(flags.database),
				Cache:       config.Cache(flags.cache),
				Auth:         config.Auth(flags.auth),
				Storage:      config.Storage(flags.storage),
				MessageQueue: config.MessageQueue(flags.mq),
				GraphQL:      flags.graphql,
				GRPC:         flags.grpc,
				Zod:          flags.zod,
				WebSockets:   flags.websockets,
				Cron:         flags.cron,
				Mailer:       flags.mailer,
				Metrics:      flags.metrics,
				RateLimiter:  flags.rateLimit,
				Logger:      flags.logger,
				Docker:      flags.docker,
				Swagger:     flags.swagger,
				CI:          flags.ci,
				Migrations:  flags.migrations,
				GoModule:    flags.goModule,
				JavaPackage: flags.javaPackage,
			}

			if len(args) == 1 {
				cfg.ProjectName = args[0]
			}

			if !flags.yes {
				if !isInteractiveTTY() {
					return fmt.Errorf("interactive mode requires a TTY; pass --yes with --framework (and --json for structured output)")
				}
				if err := RunInteractivePrompts(&cfg); err != nil {
					return err
				}
			} else {
				if cfg.Framework == "" {
					return fmt.Errorf("--framework is required when using --yes")
				}
				cfg.ApplyDefaults()
			}

			if flags.output != "" {
				cfg.OutputDir = flags.output
			}

			if err := cfg.Validate(); err != nil {
				return err
			}

			res, err := generator.Generate(cfg)
			if err != nil {
				return err
			}

			if jsonOutput {
				return printJSON(map[string]any{
					"ok":           true,
					"projectName":  cfg.ProjectName,
					"framework":    cfg.Framework,
					"outputDir":    res.OutputDir,
					"filesCreated": res.FilesCreated,
				})
			}

			fmt.Printf("\n✅ Project %q created at %s (%d files)\n", cfg.ProjectName, res.OutputDir, len(res.FilesCreated))
			printNextSteps(cfg, res.OutputDir)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&flags.output, "output", "o", "", "Output directory (defaults to ./<project-name>)")
	f.StringVarP(&flags.framework, "framework", "f", "", "Backend framework (nestjs, express, go, spring-boot)")
	f.StringVarP(&flags.database, "db", "d", "", "Database (postgres, mysql, mongodb, none)")
	f.StringVarP(&flags.cache, "cache", "c", "", "Cache (redis, memory, none)")
	f.StringVarP(&flags.auth, "auth", "a", "", "Auth (jwt, jwt-rbac, oauth2, none)")
	f.StringVarP(&flags.storage, "storage", "s", "", "Object storage (s3, minio, none)")
	f.StringVar(&flags.mq, "mq", "", "Message queue (rabbitmq, kafka, none)")
	f.BoolVar(&flags.graphql, "graphql", false, "Enable GraphQL server/schema")
	f.BoolVar(&flags.grpc, "grpc", false, "Enable gRPC server and proto contracts")
	f.BoolVar(&flags.zod, "zod", false, "Enable Zod schema validation")
	f.BoolVar(&flags.websockets, "websockets", false, "Enable WebSockets realtime gateway/hub")
	f.BoolVar(&flags.cron, "cron", false, "Enable scheduled cron jobs")
	f.BoolVar(&flags.mailer, "mailer", false, "Enable SMTP email service")
	f.BoolVar(&flags.metrics, "metrics", false, "Enable Prometheus /metrics observability")
	f.BoolVar(&flags.rateLimit, "rate-limit", false, "Enable rate limiter middleware")
	f.BoolVar(&flags.logger, "logger", false, "Enable structured JSON logger")
	f.BoolVar(&flags.docker, "docker", false, "Generate Dockerfile and docker-compose.yml")
	f.BoolVar(&flags.swagger, "swagger", false, "Enable OpenAPI / Swagger documentation (/docs)")
	f.BoolVar(&flags.ci, "ci", false, "Generate GitHub Actions CI workflow")
	f.BoolVar(&flags.migrations, "migrations", false, "Generate database migration boilerplate")
	f.StringVar(&flags.goModule, "go-module", "", "Go module path (for Go projects)")
	f.StringVar(&flags.javaPackage, "java-package", "", "Java base package (for Spring Boot projects)")
	f.BoolVarP(&flags.yes, "yes", "y", false, "Skip interactive prompts and use flags/defaults")

	return cmd
}

func printNextSteps(cfg config.ProjectConfig, outDir string) {
	rel := filepath.Base(outDir)
	fmt.Println("\nNext steps:")
	fmt.Printf("  cd %s\n", rel)
	fmt.Println("  cp .env.example .env")
	if cfg.Docker {
		fmt.Println("  docker compose up -d")
	}
	switch cfg.Framework {
	case config.FrameworkNestJS, config.FrameworkExpress:
		fmt.Println("  npm install")
		fmt.Println("  npm run start:dev")
	case config.FrameworkGo:
		fmt.Println("  go mod tidy")
		fmt.Println("  go run ./cmd/api")
	case config.FrameworkSpringBoot:
		fmt.Println("  mvn spring-boot:run")
	}
}

func isInteractiveTTY() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
