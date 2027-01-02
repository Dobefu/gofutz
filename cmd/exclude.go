package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
	"github.com/Dobefu/gofutz/internal/testrunner"
)

// loadSettings builds the exclude matcher from the configuration file and the
// --exclude flags. It also returns the configured coverage sources and the
// extra go test flags, from the configuration file and the --test-flag flags.
// Patterns are relative to the module root.
func loadSettings() (*exclude.Matcher, []config.Source, []string, error) {
	cwd, err := os.Getwd()

	if err != nil {
		return nil, nil, nil, err
	}

	root, err := config.FindModuleRoot(cwd)

	if err != nil {
		return nil, nil, nil, fmt.Errorf("could not find go.mod: %s", err.Error())
	}

	moduleName := ""

	if root == "" {
		root = cwd
	} else {
		moduleName = testrunner.GetModuleName(filepath.Join(root, "go.mod"))
	}

	cfg, err := config.Load(root)

	if err != nil {
		return nil, nil, nil, err
	}

	patterns := append([]string{}, cfg.Paths.Exclude...)
	patterns = append(patterns, excludePatterns...)

	matcher, err := exclude.New(root, moduleName, patterns, verbose)

	if err != nil {
		return nil, nil, nil, err
	}

	err = config.ValidateTestFlags(cliTestFlags)

	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid --test-flag: %s", err.Error())
	}

	testFlags := append([]string{}, cfg.Test.Flags...)
	testFlags = append(testFlags, cliTestFlags...)

	return matcher, cfg.Coverage.Sources, testFlags, nil
}
