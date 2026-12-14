package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List supported frameworks and infrastructure modules",
		RunE: func(cmd *cobra.Command, args []string) error {
			if jsonOutput {
				return printJSON(map[string]any{
					"ok":         true,
					"frameworks": []string{"nestjs", "express", "go", "spring-boot"},
					"databases":  []string{"postgres", "mysql", "mongodb", "none"},
					"caches":     []string{"redis", "memory", "none"},
					"auth":       []string{"jwt", "jwt-rbac", "oauth2", "none"},
					"storage":    []string{"s3", "minio", "none"},
					"mq":         []string{"rabbitmq", "kafka", "none"},
					"apis":       []string{"graphql", "grpc", "zod", "swagger"},
					"features":   []string{"rate-limit", "logger", "docker", "ci", "migrations"},
					"generators": []string{"resource", "controller", "service", "middleware", "decorator", "filter", "interceptor", "mapper", "pipe", "pagination", "entity", "resolver", "proto", "consumer", "schema"},
				})
			}
			fmt.Println("Supported Frameworks:")
			fmt.Println("  - nestjs       NestJS (TypeScript, modular DI)")
			fmt.Println("  - express      Express (TypeScript, lightweight)")
			fmt.Println("  - go           Go (Gin, idiomatic cmd/internal layout)")
			fmt.Println("  - spring-boot  Spring Boot (Java 21, Maven)")
			fmt.Println()
			fmt.Println("Infrastructure Modules:")
			fmt.Println("  Database:      postgres, mysql, mongodb, none")
			fmt.Println("  Cache:         redis, memory, none")
			fmt.Println("  Auth:          jwt, jwt-rbac, oauth2, none")
			fmt.Println("  Storage:       s3, minio, none")
			fmt.Println("  Message Queue: rabbitmq, kafka, none")
			fmt.Println("  APIs/Schemas:  --graphql, --grpc, --zod, --swagger")
			fmt.Println("  Cross-cutting: --rate-limit, --logger, --docker, --ci, --migrations")
			return nil
		},
	}
}
