package cli

import (
	"fmt"

	"github.com/mastaliyevmm/go-schema-cli/internal/codegen"
	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/spf13/cobra"
)

func newGenerateCmd() *cobra.Command {
	var (
		dir       string
		framework string
		noSpec    bool
		noWire    bool
	)

	cmd := &cobra.Command{
		Use:     "generate <type> <name>",
		Aliases: []string{"g", "gen"},
		Short:   "Generate a resource, controller, service, or middleware in an existing project",
		Long: `Generate boilerplate inside an existing backend project (auto-detected via .go-schema.json,
package.json, go.mod, or pom.xml).

Types:
  resource (res)      CRUD controller/handler, service, DTO/model, and test
  controller (ctrl)   Controller/handler and test
  service (svc)       Service class/struct
  middleware (mw)     Middleware/filter
  decorator (dec)     Custom decorator/annotation/context helper
  filter (exc)        Global exception handler / AppError
  interceptor (int)   Response envelope / interceptor
  mapper (map)        DTO/Entity mapper (MapStruct or manual)
  pipe (val)          Validation pipe / Zod schema middleware
  pagination (page)   Pagination DTO & query parser
  entity (ent)        Database entity/model with timestamps
  resolver (rsv)      GraphQL resolver & type/schema
  proto (grpc)        .proto contract & gRPC handler
  consumer (sub)      Kafka or RabbitMQ consumer handler
  schema (zod)        Zod validation schema (TS) or request schema`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			kind, err := codegen.NormalizeKind(args[0])
			if err != nil {
				return err
			}

			res, err := codegen.Generate(codegen.Options{
				Dir:               dir,
				Kind:              kind,
				Name:              args[1],
				FrameworkOverride: config.Framework(framework),
				WithTests:         !noSpec,
				NoWire:            noWire,
			})
			if err != nil {
				return err
			}

			if jsonOutput {
				return printJSON(map[string]any{
					"ok":           true,
					"kind":         kind,
					"name":         args[1],
					"framework":    res.Framework,
					"filesCreated": res.FilesCreated,
					"wired":        res.Wired,
				})
			}

			fmt.Printf("\n✅ Generated %s %q (%s):\n", kind, args[1], res.Framework)
			for _, f := range res.FilesCreated {
				fmt.Printf("  + %s\n", f)
			}
			if res.Wired {
				fmt.Println("  ⚡ Auto-wired into application module/routes")
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&dir, "dir", ".", "Target project directory")
	f.StringVarP(&framework, "framework", "f", "", "Override detected framework (nestjs, express, go, spring-boot)")
	f.BoolVar(&noSpec, "no-spec", false, "Skip generating test file")
	f.BoolVar(&noWire, "no-wire", false, "Skip auto-wiring into app module/routes")

	return cmd
}
