package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{ //nolint:exhaustruct_v5
	Use:          "init",
	Short:        "Create a .gofutz.yaml configuration file in the module root",
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE:         runInitCmd,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInitCmd(_ *cobra.Command, _ []string) error {
	cwd, err := os.Getwd()

	if err != nil {
		return err
	}

	root, err := config.FindModuleRoot(cwd)

	if err != nil {
		return err
	}

	if root == "" {
		return fmt.Errorf("no go.mod found in %s or any parent directory", cwd)
	}

	target, err := config.Init(root)

	if err != nil {
		return err
	}

	slog.Info(fmt.Sprintf("Created %s", target))

	return nil
}
