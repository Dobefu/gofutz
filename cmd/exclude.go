package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
	"github.com/Dobefu/gofutz/internal/testrunner"
)

// settings are the settings from the configuration file and the command-line
// flags.
type settings struct {
	excluder  *exclude.Matcher
	sources   []config.Source
	testFlags []string
	threshold float64
}

// loadSettings builds the settings from the configuration file and the flags.
// Patterns are relative to the module root, and the --exclude patterns are added
// to the ones in the configuration file. The --test-flag flags are added after
// the ones in the configuration file.
func loadSettings() (settings, error) {
	cwd, err := os.Getwd()

	if err != nil {
		return settings{}, err
	}

	root, err := config.FindModuleRoot(cwd)

	if err != nil {
		return settings{}, fmt.Errorf("could not find go.mod: %s", err.Error())
	}

	moduleName := ""

	if root == "" {
		root = cwd
	} else {
		moduleName = testrunner.GetModuleName(filepath.Join(root, "go.mod"))
	}

	cfg, err := config.Load(root)

	if err != nil {
		return settings{}, err
	}

	patterns := append([]string{}, cfg.Paths.Exclude...)
	patterns = append(patterns, excludePatterns...)

	matcher, err := exclude.New(root, moduleName, patterns, verbose)

	if err != nil {
		return settings{}, err
	}

	err = config.ValidateTestFlags(cliTestFlags)

	if err != nil {
		return settings{}, fmt.Errorf("invalid --test-flag: %s", err.Error())
	}

	testFlags := append([]string{}, cfg.Test.Flags...)
	testFlags = append(testFlags, cliTestFlags...)

	return settings{
		excluder:  matcher,
		sources:   cfg.Coverage.Sources,
		testFlags: testFlags,
		threshold: cfg.Coverage.Threshold,
	}, nil
}
