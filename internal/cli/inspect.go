package cli

import (
	"path/filepath"

	"github.com/mastaliyevmm/go-schema-cli/internal/manifest"
	"github.com/spf13/cobra"
)

func newInspectCmd() *cobra.Command {
	var dir string

	cmd := &cobra.Command{
		Use:   "inspect",
		Short: "Inspect an existing project directory and report detected framework & config",
		RunE: func(cmd *cobra.Command, args []string) error {
			absDir, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			cfg, fromManifest, err := manifest.LoadOrDetect(absDir)
			if err != nil {
				return err
			}

			if jsonOutput {
				return printJSON(map[string]any{
					"ok":           true,
					"dir":          absDir,
					"fromManifest": fromManifest,
					"config":       cfg,
				})
			}

			cmd.Printf("Project:   %s\n", cfg.ProjectName)
			cmd.Printf("Framework: %s\n", cfg.Framework)
			cmd.Printf("Manifest:  %v\n", fromManifest)
			cmd.Printf("Database:  %s | Cache: %s | Auth: %s | Storage: %s | MQ: %s\n",
				cfg.Database, cfg.Cache, cfg.Auth, cfg.Storage, cfg.MessageQueue)
			return nil
		},
	}

	cmd.Flags().StringVar(&dir, "dir", ".", "Target project directory")
	return cmd
}
