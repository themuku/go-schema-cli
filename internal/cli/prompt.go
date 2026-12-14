package cli

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/mastaliyevmm/go-schema-cli/internal/config"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7C3AED")).
			MarginBottom(1)

	summaryBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7C3AED")).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#A78BFA")).
			Width(16)

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F9FAFB"))
)

// RunInteractivePrompts launches the interactive TUI wizard to populate ProjectConfig.
func RunInteractivePrompts(cfg *config.ProjectConfig) error {
	fmt.Println(titleStyle.Render("⚡ go-schema — Backend Architecture Scaffolder"))

	projectName := cfg.ProjectName
	if projectName == "" {
		projectName = "my-backend"
	}

	framework := string(cfg.Framework)
	if framework == "" {
		framework = string(config.FrameworkNestJS)
	}

	database := string(cfg.Database)
	if database == "" {
		database = string(config.DBPostgres)
	}

	cache := string(cfg.Cache)
	if cache == "" {
		cache = string(config.CacheRedis)
	}

	storage := string(cfg.Storage)
	if storage == "" {
		storage = string(config.StorageNone)
	}

	mq := string(cfg.MessageQueue)
	if mq == "" {
		mq = string(config.MQNone)
	}

	auth := string(cfg.Auth)
	if auth == "" {
		auth = string(config.AuthJWT)
	}

	selectedExtras := []string{"rate-limiter", "logger", "docker"}

	// Step 1: Core Project & Framework
	coreForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project name").
				Description("Directory and service name (letters, digits, '-' or '_')").
				Value(&projectName).
				Validate(func(s string) error {
					tmp := config.ProjectConfig{ProjectName: s, Framework: config.FrameworkNestJS}
					tmp.ApplyDefaults()
					if strings.TrimSpace(s) == "" {
						return fmt.Errorf("project name is required")
					}
					return tmp.Validate()
				}),

			huh.NewSelect[string]().
				Title("Backend framework").
				Options(
					huh.NewOption("NestJS (TypeScript, modular DI)", string(config.FrameworkNestJS)),
					huh.NewOption("Express (TypeScript, lightweight)", string(config.FrameworkExpress)),
					huh.NewOption("Go (Gin, idiomatic layout)", string(config.FrameworkGo)),
					huh.NewOption("Spring Boot (Java 21, Maven)", string(config.FrameworkSpringBoot)),
				).
				Value(&framework),
		),
	)
	if err := coreForm.Run(); err != nil {
		return err
	}

	// Step 2: Data & Infrastructure
	infraForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Database").
				Options(
					huh.NewOption("PostgreSQL", string(config.DBPostgres)),
					huh.NewOption("MySQL", string(config.DBMySQL)),
					huh.NewOption("MongoDB", string(config.DBMongoDB)),
					huh.NewOption("None", string(config.DBNone)),
				).
				Value(&database),

			huh.NewSelect[string]().
				Title("Caching").
				Options(
					huh.NewOption("Redis", string(config.CacheRedis)),
					huh.NewOption("In-memory", string(config.CacheMemory)),
					huh.NewOption("None", string(config.CacheNone)),
				).
				Value(&cache),

			huh.NewSelect[string]().
				Title("Object storage").
				Options(
					huh.NewOption("AWS S3", string(config.StorageS3)),
					huh.NewOption("MinIO (S3-compatible local)", string(config.StorageMinIO)),
					huh.NewOption("None", string(config.StorageNone)),
				).
				Value(&storage),

			huh.NewSelect[string]().
				Title("Message Queue / Event Streaming").
				Options(
					huh.NewOption("Kafka (KRaft + consumer/producer)", string(config.MQKafka)),
					huh.NewOption("RabbitMQ (AMQP + consumer/publisher)", string(config.MQRabbitMQ)),
					huh.NewOption("None", string(config.MQNone)),
				).
				Value(&mq),
		),
	)
	if err := infraForm.Run(); err != nil {
		return err
	}

	// Step 3: Security & Cross-cutting concerns
	securityForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Authentication").
				Options(
					huh.NewOption("JWT (stateless bearer tokens)", string(config.AuthJWT)),
					huh.NewOption("JWT + RBAC (role-based access control)", string(config.AuthJWTRBAC)),
					huh.NewOption("OAuth2 (provider flow + session/token)", string(config.AuthOAuth2)),
					huh.NewOption("None", string(config.AuthNone)),
				).
				Value(&auth),

			huh.NewMultiSelect[string]().
				Title("Cross-cutting & DevOps modules").
				Options(
					huh.NewOption("Rate Limiter (request throttling middleware)", "rate-limiter"),
					huh.NewOption("Structured Logger (JSON logging)", "logger"),
					huh.NewOption("Docker & docker-compose (ready local services)", "docker"),
					huh.NewOption("OpenAPI / Swagger docs (/docs)", "swagger"),
					huh.NewOption("GitHub Actions CI workflow", "ci"),
					huh.NewOption("Database migrations boilerplate", "migrations"),
					huh.NewOption("GraphQL API", "graphql"),
					huh.NewOption("gRPC server & .proto contracts", "grpc"),
					huh.NewOption("Zod schema validation", "zod"),
				).
				Value(&selectedExtras),
		),
	)
	if err := securityForm.Run(); err != nil {
		return err
	}

	cfg.ProjectName = strings.TrimSpace(projectName)
	cfg.Framework = config.Framework(framework)
	cfg.Database = config.Database(database)
	cfg.Cache = config.Cache(cache)
	cfg.Storage = config.Storage(storage)
	cfg.MessageQueue = config.MessageQueue(mq)
	cfg.Auth = config.Auth(auth)
	cfg.RateLimiter = contains(selectedExtras, "rate-limiter")
	cfg.Logger = contains(selectedExtras, "logger")
	cfg.Docker = contains(selectedExtras, "docker")
	cfg.Swagger = contains(selectedExtras, "swagger")
	cfg.CI = contains(selectedExtras, "ci")
	cfg.Migrations = contains(selectedExtras, "migrations")
	cfg.GraphQL = contains(selectedExtras, "graphql")
	cfg.GRPC = contains(selectedExtras, "grpc")
	cfg.Zod = contains(selectedExtras, "zod")
	cfg.ApplyDefaults()

	// Step 4: Language-specific options
	if cfg.Framework == config.FrameworkGo {
		goMod := cfg.GoModule
		err := huh.NewForm(huh.NewGroup(
			huh.NewInput().
				Title("Go module path").
				Value(&goMod),
		)).Run()
		if err != nil {
			return err
		}
		if strings.TrimSpace(goMod) != "" {
			cfg.GoModule = strings.TrimSpace(goMod)
		}
	} else if cfg.Framework == config.FrameworkSpringBoot {
		javaPkg := cfg.JavaPackage
		err := huh.NewForm(huh.NewGroup(
			huh.NewInput().
				Title("Java base package").
				Value(&javaPkg),
		)).Run()
		if err != nil {
			return err
		}
		if strings.TrimSpace(javaPkg) != "" {
			cfg.JavaPackage = strings.TrimSpace(javaPkg)
		}
	}

	PrintSummary(cfg)

	confirm := true
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title("Generate project with this configuration?").
			Value(&confirm),
	)).Run()
	if err != nil {
		return err
	}
	if !confirm {
		return fmt.Errorf("generation cancelled by user")
	}

	return nil
}

// PrintSummary renders a formatted configuration summary.
func PrintSummary(cfg *config.ProjectConfig) {
	rows := []string{
		row("Project", cfg.ProjectName),
		row("Output", cfg.OutputDir),
		row("Framework", string(cfg.Framework)),
		row("Database", string(cfg.Database)),
		row("Cache", string(cfg.Cache)),
		row("Auth", string(cfg.Auth)),
		row("Storage", string(cfg.Storage)),
		row("Message Queue", string(cfg.MessageQueue)),
		row("GraphQL", boolLabel(cfg.GraphQL)),
		row("gRPC", boolLabel(cfg.GRPC)),
		row("Zod", boolLabel(cfg.Zod)),
		row("Rate Limiter", boolLabel(cfg.RateLimiter)),
		row("Logger", boolLabel(cfg.Logger)),
		row("Docker", boolLabel(cfg.Docker)),
		row("Swagger", boolLabel(cfg.Swagger)),
		row("CI", boolLabel(cfg.CI)),
		row("Migrations", boolLabel(cfg.Migrations)),
	}
	fmt.Println(summaryBoxStyle.Render(strings.Join(rows, "\n")))
}

func row(label, val string) string {
	return labelStyle.Render(label+":") + valueStyle.Render(val)
}

func boolLabel(b bool) string {
	if b {
		return "enabled"
	}
	return "disabled"
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
