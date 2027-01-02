package testrunner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// LastRunFailed reports whether the latest run failed or was stopped. A run with
// no packages to test has not failed.
func (t *TestRunner) LastRunFailed() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.lastRunFailed
}

// LastRunOutput returns the raw "go test -json" output of the latest run. It is
// empty before the first run, and for a run with no packages to test.
func (t *TestRunner) LastRunOutput() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.lastRunOutput
}

// LastRunCoverageProfile returns the coverage profile of the latest successful
// run, in the "go test -coverprofile" format, without the excluded files. It is
// empty when the latest run didn't produce coverage.
func (t *TestRunner) LastRunCoverageProfile() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.lastRunCoverageProfile
}

// keepCoverageProfile keeps the content of the filtered coverage profile of a
// successful run, so that it can be written out.
func (t *TestRunner) keepCoverageProfile(path string) {
	content, err := os.ReadFile(filepath.Clean(path))

	if err != nil {
		slog.Error(fmt.Sprintf("could not keep the coverage profile: %s", err.Error()))

		return
	}

	t.mu.Lock()
	t.lastRunCoverageProfile = string(content)
	t.mu.Unlock()
}
