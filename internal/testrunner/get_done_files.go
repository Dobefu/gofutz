package testrunner

import (
	"maps"
)

// GetDoneFiles returns the names of the files that the current run has
// finished, whose results are already in the files.
func (t *TestRunner) GetDoneFiles() map[string]bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	done := make(map[string]bool, len(t.doneFiles))
	maps.Copy(done, t.doneFiles)

	return done
}
