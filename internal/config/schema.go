package config

import (
	"fmt"
	"regexp"
	"strings"
)

// Framework represents a supported backend framework.
type Framework string

const (
	FrameworkNestJS     Framework = "nestjs"
	FrameworkExpress    Framework = "express"
	FrameworkGo         Framework = "go"
	FrameworkSpringBoot Framework = "spring-boot"
)

// Database represents a supported database engine.
type Database string

const (
	DBNone     Database = "none"
	DBPostgres Database = "postgres"
	DBMySQL    Database = "mysql"
	DBMongoDB  Database = "mongodb"
)

// Cache represents a supported caching strategy.
type Cache string

const (
	CacheNone   Cache = "none"
	CacheRedis  Cache = "redis"
	CacheMemory Cache = "memory"
)

// Auth represents a supported authentication strategy.
type Auth string

const (
	AuthNone    Auth = "none"
	AuthJWT     Auth = "jwt"
	AuthJWTRBAC Auth = "jwt-rbac"
	AuthOAuth2  Auth = "oauth2"
)

// Storage represents a supported object storage backend.
type Storage string

const (
	StorageNone  Storage = "none"
	StorageS3    Storage = "s3"
	StorageMinIO Storage = "minio"
)

// MessageQueue represents a supported message broker.
type MessageQueue string

const (
	MQNone     MessageQueue = "none"
	MQRabbitMQ MessageQueue = "rabbitmq"
	MQKafka    MessageQueue = "kafka"
)

// StyleConfig controls customizable code-generation conventions per project.
type StyleConfig struct {
	Naming           string `json:"naming,omitempty"`           // kebab | camel | snake
	Validation       string `json:"validation,omitempty"`       // class-validator | zod
	Mapper           string `json:"mapper,omitempty"`           // mapstruct | manual
	TestFramework    string `json:"testFramework,omitempty"`    // jest | vitest | testing | testify | junit5
	ResponseEnvelope bool   `json:"responseEnvelope,omitempty"` // wrap responses in { data, timestamp }
}

// ProjectConfig holds all user selections for scaffolding a backend project.
type ProjectConfig struct {
	ProjectName string
	OutputDir   string
	Framework   Framework
	Database    Database
	Cache       Cache
	Auth         Auth
	Storage      Storage
	MessageQueue MessageQueue
	GraphQL      bool
	GRPC         bool
	Zod          bool
	WebSockets   bool
	Cron         bool
	Mailer       bool
	Metrics      bool
	RateLimiter  bool
	Logger      bool
	Docker      bool
	Swagger     bool
	CI          bool
	Migrations  bool
	Style       StyleConfig

	// Language-specific overrides (populated with sensible defaults if empty).
	GoModule    string
	JavaPackage string
}

var (
	validNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)
	nonAlphaNum = regexp.MustCompile(`[^a-zA-Z0-9]`)
)

// SupportedFrameworks returns all supported frameworks in display order.
func SupportedFrameworks() []Framework {
	return []Framework{
		FrameworkNestJS,
		FrameworkExpress,
		FrameworkGo,
		FrameworkSpringBoot,
	}
}

// SupportedDatabases returns all supported database options.
func SupportedDatabases() []Database {
	return []Database{DBPostgres, DBMySQL, DBMongoDB, DBNone}
}

// SupportedCaches returns all supported cache options.
func SupportedCaches() []Cache {
	return []Cache{CacheRedis, CacheMemory, CacheNone}
}

// SupportedAuths returns all supported auth options.
func SupportedAuths() []Auth {
	return []Auth{AuthJWT, AuthJWTRBAC, AuthOAuth2, AuthNone}
}

// SupportedStorages returns all supported object storage options.
func SupportedStorages() []Storage {
	return []Storage{StorageS3, StorageMinIO, StorageNone}
}

// SupportedMessageQueues returns all supported message broker options.
func SupportedMessageQueues() []MessageQueue {
	return []MessageQueue{MQRabbitMQ, MQKafka, MQNone}
}

// ApplyDefaults fills in derived defaults when optional fields are left blank.
func (c *ProjectConfig) ApplyDefaults() {
	if c.ProjectName == "" {
		c.ProjectName = "my-backend"
	}
	if c.OutputDir == "" {
		c.OutputDir = c.ProjectName
	}
	if c.Database == "" {
		c.Database = DBNone
	}
	if c.Cache == "" {
		c.Cache = CacheNone
	}
	if c.Auth == "" {
		c.Auth = AuthNone
	}
	if c.Storage == "" {
		c.Storage = StorageNone
	}
	if c.MessageQueue == "" {
		c.MessageQueue = MQNone
	}
	if c.GoModule == "" {
		c.GoModule = fmt.Sprintf("github.com/example/%s", strings.ToLower(c.ProjectName))
	}
	if c.JavaPackage == "" {
		sanitized := strings.ToLower(nonAlphaNum.ReplaceAllString(c.ProjectName, ""))
		if sanitized == "" {
			sanitized = "app"
		}
		c.JavaPackage = "com.example." + sanitized
	}
	if c.Style.Naming == "" {
		c.Style.Naming = "kebab"
	}
	if c.Style.Validation == "" {
		if c.Framework == FrameworkExpress {
			c.Style.Validation = "zod"
		} else {
			c.Style.Validation = "class-validator"
		}
	}
	if c.Style.Mapper == "" {
		c.Style.Mapper = "mapstruct"
	}
	if c.Style.TestFramework == "" {
		switch c.Framework {
		case FrameworkGo:
			c.Style.TestFramework = "testing"
		case FrameworkSpringBoot:
			c.Style.TestFramework = "junit5"
		default:
			c.Style.TestFramework = "jest"
		}
	}
}

// Validate checks that the ProjectConfig contains valid values.
func (c *ProjectConfig) Validate() error {
	if !validNameRe.MatchString(c.ProjectName) {
		return fmt.Errorf("invalid project name %q: must start with a letter and contain only letters, digits, '-' or '_'", c.ProjectName)
	}
	if !isOneOf(c.Framework, SupportedFrameworks()) {
		return fmt.Errorf("unsupported framework %q (supported: nestjs, express, go, spring-boot)", c.Framework)
	}
	if !isOneOf(c.Database, SupportedDatabases()) {
		return fmt.Errorf("unsupported database %q (supported: postgres, mysql, mongodb, none)", c.Database)
	}
	if !isOneOf(c.Cache, SupportedCaches()) {
		return fmt.Errorf("unsupported cache %q (supported: redis, memory, none)", c.Cache)
	}
	if !isOneOf(c.Auth, SupportedAuths()) {
		return fmt.Errorf("unsupported auth %q (supported: jwt, jwt-rbac, oauth2, none)", c.Auth)
	}
	if !isOneOf(c.Storage, SupportedStorages()) {
		return fmt.Errorf("unsupported storage %q (supported: s3, minio, none)", c.Storage)
	}
	if !isOneOf(c.MessageQueue, SupportedMessageQueues()) {
		return fmt.Errorf("unsupported message queue %q (supported: rabbitmq, kafka, none)", c.MessageQueue)
	}
	return nil
}

func isOneOf[T comparable](val T, allowed []T) bool {
	for _, item := range allowed {
		if val == item {
			return true
		}
	}
	return false
}

// HasDatabase reports whether a database was selected.
func (c *ProjectConfig) HasDatabase() bool {
	return c.Database != "" && c.Database != DBNone
}

// HasCache reports whether caching was selected.
func (c *ProjectConfig) HasCache() bool {
	return c.Cache != "" && c.Cache != CacheNone
}

// HasAuth reports whether authentication was selected.
func (c *ProjectConfig) HasAuth() bool {
	return c.Auth != "" && c.Auth != AuthNone
}

// HasStorage reports whether object storage (S3 or MinIO) was selected.
func (c *ProjectConfig) HasStorage() bool {
	return c.Storage == StorageS3 || c.Storage == StorageMinIO
}

// HasMQ reports whether a message broker (RabbitMQ or Kafka) was selected.
func (c *ProjectConfig) HasMQ() bool {
	return c.MessageQueue == MQRabbitMQ || c.MessageQueue == MQKafka
}

// JavaPackagePath returns the directory path corresponding to JavaPackage (e.g., com/example/myapp).
func (c *ProjectConfig) JavaPackagePath() string {
	return strings.ReplaceAll(c.JavaPackage, ".", "/")
}

// PascalName returns ProjectName converted to PascalCase for class names.
func (c *ProjectConfig) PascalName() string {
	return ToPascalCase(c.ProjectName)
}

// ToPascalCase converts a kebab/snake/mixed identifier to PascalCase.
func ToPascalCase(s string) string {
	parts := nonAlphaNum.Split(s, -1)
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	if b.Len() == 0 {
		return "App"
	}
	return b.String()
}

// ToCamelCase converts an identifier to camelCase.
func ToCamelCase(s string) string {
	p := ToPascalCase(s)
	if p == "" {
		return "app"
	}
	return strings.ToLower(p[:1]) + p[1:]
}

// ToSnakeCase converts an identifier to lowercase snake_case.
func ToSnakeCase(s string) string {
	return strings.ReplaceAll(ToKebabCase(s), "-", "_")
}

// FormatName formats an identifier according to StyleConfig.Naming (kebab, camel, or snake).
func FormatName(s, naming string) string {
	switch naming {
	case "camel":
		return ToCamelCase(s)
	case "snake":
		return ToSnakeCase(s)
	default:
		return ToKebabCase(s)
	}
}

// ToKebabCase converts an identifier to lowercase kebab-case.
func ToKebabCase(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	parts := nonAlphaNum.Split(s, -1)
	var filtered []string
	for _, p := range parts {
		if p != "" {
			filtered = append(filtered, p)
		}
	}
	if len(filtered) == 0 {
		return "resource"
	}
	return strings.Join(filtered, "-")
}
