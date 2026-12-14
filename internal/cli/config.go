package cli

import (
	"fmt"
	"path/filepath"

	"github.com/mastaliyevmm/go-schema-cli/internal/manifest"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	var (
		dir           string
		naming        string
		mapper        string
		validation    string
		testFramework string
		envelope      bool
		setEnvelope   bool
	)

	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect or update project style conventions in .go-schema.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			absDir, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			cfg, _, err := manifest.LoadOrDetect(absDir)
			if err != nil {
				return err
			}

			updated := false
			if naming != "" {
				cfg.Style.Naming = naming
				updated = true
			}
			if mapper != "" {
				cfg.Style.Mapper = mapper
				updated = true
			}
			if validation != "" {
				cfg.Style.Validation = validation
				updated = true
			}
			if testFramework != "" {
				cfg.Style.TestFramework = testFramework
				updated = true
			}
			if cmd.Flags().Changed("envelope") {
				cfg.Style.ResponseEnvelope = setEnvelope
				updated = true
			}

			if updated {
				if err := manifest.Save(absDir, *cfg, Version); err != nil {
					return err
				}
			}

			if jsonOutput {
				return printJSON(map[string]any{
					"ok":        true,
					"updated":   updated,
					"framework": cfg.Framework,
					"style":     cfg.Style,
				})
			}

			if updated {
				fmt.Println("✅ Updated .go-schema.json style configuration:")
			} else {
				fmt.Println("Current .go-schema.json style configuration:")
			}

			fmt.Printf("  framework:         %s\n", cfg.Framework)
			fmt.Printf("  naming:            %s\n", cfg.Style.Naming)
			fmt.Printf("  mapper:            %s\n", cfg.Style.Mapper)
			fmt.Printf("  validation:        %s\n", cfg.Style.Validation)
			fmt.Printf("  testFramework:     %s\n", cfg.Style.TestFramework)
			fmt.Printf("  responseEnvelope:  %v\n", cfg.Style.ResponseEnvelope)
			_ = envelope
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&dir, "dir", ".", "Target project directory")
	f.StringVar(&naming, "naming", "", "File naming convention (kebab, camel, snake)")
	f.StringVar(&mapper, "mapper", "", "Mapper style for Spring Boot (mapstruct, manual)")
	f.StringVar(&validation, "validation", "", "Validation style (class-validator, zod)")
	f.StringVar(&testFramework, "test-framework", "", "Test framework (jest, vitest, testing, testify, junit5)")
	f.BoolVar(&setEnvelope, "envelope", false, "Wrap responses in { success, data, timestamp }")

	return cmd
}
