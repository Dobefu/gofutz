package testrunner

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// getTestTargets returns the package arguments for go test in the module in
// dir. Without excluded paths this is ./..., otherwise it is every package that
// is not excluded.
func (t *TestRunner) getTestTargets(ctx context.Context, dir string) ([]string, error) {
	if !t.excluder.HasPatterns() {
		return []string{"./..."}, nil
	}

	goPath, err := exec.LookPath("go")

	if err != nil {
		return nil, fmt.Errorf("go command not found: %s", err.Error())
	}

	cmd := exec.CommandContext( // #nosec G204 - The go path is looked up from PATH.
		ctx,
		filepath.Clean(goPath),
		"list",
		"./...",
	)

	cmd.Dir = dir

	output, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("could not list packages: %s", err.Error())
	}

	targets := []string{}

	for _, pkg := range strings.Fields(string(output)) {
		if t.excluder.ExcludesImportPath(pkg, true) {
			continue
		}

		targets = append(targets, pkg)
	}

	return targets, nil
}
