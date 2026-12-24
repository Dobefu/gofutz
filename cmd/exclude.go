package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
	"github.com/Dobefu/gofutz/internal/testrunner"
)

// newExcluder builds the exclude matcher from the configuration file and the
// --exclude flags. Patterns are relative to the module root.
func newExcluder() (*exclude.Matcher, error) {
	cwd, err := os.Getwd()

	if err != nil {
		return nil, err
	}

	root, err := config.FindModuleRoot(cwd)

	if err != nil {
		return nil, fmt.Errorf("could not find go.mod: %s", err.Error())
	}

	moduleName := ""

	if root == "" {
		root = cwd
	} else {
		moduleName = testrunner.GetModuleName(filepath.Join(root, "go.mod"))
	}

	cfg, err := config.Load(root)

	if err != nil {
		return nil, err
	}

	patterns := append([]string{}, cfg.Paths.Exclude...)
	patterns = append(patterns, excludePatterns...)

	return exclude.New(root, moduleName, patterns, verbose)
}
