package testrunner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// filterCoverageProfile writes a copy of a coverage profile without the
// entries for excluded files. It returns the path of the copy, which the
// caller must remove.
func (t *TestRunner) filterCoverageProfile(coverageFile string) (string, error) {
	content, err := os.ReadFile(filepath.Clean(coverageFile))

	if err != nil {
		return "", err
	}

	kept := []string{}

	for line := range strings.SplitSeq(string(content), "\n") {
		if !strings.Contains(line, ":") || strings.HasPrefix(line, "mode:") {
			kept = append(kept, line)

			continue
		}

		if t.excluder.ExcludesImportPath(t.getCoverageFileName(line), false) {
			continue
		}

		kept = append(kept, line)
	}

	filtered, err := os.CreateTemp("", "coverage-filtered.out")

	if err != nil {
		return "", fmt.Errorf("could not create filtered coverage file: %s", err.Error())
	}

	defer func() { _ = filtered.Close() }()

	_, err = filtered.WriteString(strings.Join(kept, "\n"))

	if err != nil {
		_ = os.Remove(filtered.Name())

		return "", err
	}

	return filtered.Name(), nil
}
