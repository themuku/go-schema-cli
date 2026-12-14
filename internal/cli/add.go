package cli

import (
	"fmt"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/infra"
	"github.com/spf13/cobra"
)

func newAddCmd() *cobra.Command {
	var (
		dir       string
		framework string
	)

	cmd := &cobra.Command{
		Use:   "add <feature>",
		Short: "Add an infrastructure module to an existing project",
		Long: `Add a pre-configured infrastructure module into an existing backend project.

Supported features:
  s3, minio        Object storage service
  redis, memory    Caching module
  jwt, jwt-rbac    JWT authentication (+ RBAC)
  oauth2           OAuth2 authentication
  rate-limit       Request rate-limiter middleware
  logger           Structured JSON logger
  swagger          OpenAPI / Swagger docs setup
  ci               GitHub Actions CI workflow
  migrations       Database migration boilerplate
  docker           Dockerfile and docker-compose.yml
  graphql          GraphQL server & health resolver
  grpc             gRPC server & proto contract
  zod              Zod validation middleware/pipe
  rabbitmq         RabbitMQ publisher & consumer
  kafka            Kafka producer & consumer group`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := infra.AddFeature(dir, args[0], config.Framework(framework))
			if err != nil {
				return err
			}

			if jsonOutput {
				return printJSON(map[string]any{
					"ok":           true,
					"feature":      res.Feature,
					"framework":    res.Framework,
					"filesCreated": res.FilesCreated,
					"wired":        res.Wired,
					"installHint":  res.InstallHint,
				})
			}

			fmt.Printf("\n✅ Added %q (%s):\n", res.Feature, res.Framework)
			for _, f := range res.FilesCreated {
				fmt.Printf("  + %s\n", f)
			}
			if res.Wired {
				fmt.Println("  ⚡ Auto-wired into app.module.ts")
			}
			if res.InstallHint != "" {
				fmt.Printf("\nNext: %s\n", res.InstallHint)
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&dir, "dir", ".", "Target project directory")
	f.StringVarP(&framework, "framework", "f", "", "Override detected framework (nestjs, express, go, spring-boot)")

	return cmd
}
