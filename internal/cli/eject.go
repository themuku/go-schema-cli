package cli

import (
	"fmt"

	"github.com/mastaliyevmm/go-schema-cli/internal/templates"
	"github.com/spf13/cobra"
)

func newEjectCmd() *cobra.Command {
	var (
		dir    string
		filter string
		force  bool
	)

	cmd := &cobra.Command{
		Use:   "eject",
		Short: "Export built-in templates to .go-schema/templates/ for customization",
		Long: `Export embedded templates into .go-schema/templates/ inside your project so you can
customize any generated file to match your team's conventions.

Examples:
  go-schema eject                  # Export all templates
  go-schema eject --filter nestjs  # Export only NestJS templates`,
		RunE: func(cmd *cobra.Command, args []string) error {
			exported, err := templates.Eject(dir, filter, force)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(map[string]any{
					"ok":       true,
					"exported": exported,
				})
			}
			fmt.Printf("\n✅ Exported %d template(s) into .go-schema/templates/\n", len(exported))
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&dir, "dir", ".", "Target project directory")
	f.StringVar(&filter, "filter", "", "Filter templates by prefix (e.g. nestjs, express, go, spring-boot, common)")
	f.BoolVar(&force, "force", false, "Overwrite existing custom templates")

	return cmd
}
