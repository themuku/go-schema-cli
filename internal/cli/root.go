package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const Version = "0.1.0"

var jsonOutput bool

// NewRootCmd builds the root Cobra command for go-schema.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "go-schema",
		Short:         "Scaffold production-ready backend projects with modular infrastructure",
		SilenceErrors: true,
		SilenceUsage:  true,
		Long: `go-schema is an interactive and AI-agent-friendly CLI tool for generating backend project
templates with pre-wired database, caching, authentication, object storage (S3/MinIO),
GraphQL, gRPC, Zod, RabbitMQ, Kafka, rate limiting, structured logging, and Docker setup
across NestJS, Express, Go, and Spring Boot.`,
	}

	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output structured JSON (recommended for AI agents and scripts)")

	rootCmd.AddCommand(newCreateCmd())
	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newAddCmd())
	rootCmd.AddCommand(newInspectCmd())
	rootCmd.AddCommand(newEjectCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newVersionCmd())

	return rootCmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the go-schema version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if jsonOutput {
				return printJSON(map[string]any{"ok": true, "version": Version})
			}
			fmt.Printf("go-schema v%s\n", Version)
			return nil
		},
	}
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// PrintError formats CLI errors as JSON when --json is enabled.
func PrintError(err error) {
	if jsonOutput {
		_ = printJSON(map[string]any{"ok": false, "error": err.Error()})
		return
	}
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}
