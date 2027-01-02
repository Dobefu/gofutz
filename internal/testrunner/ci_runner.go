package testrunner

import (
	"time"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
)

// NewCIRunner creates a runner for a single, non-interactive run. It doesn't
// collect or watch files, since only the run's results are needed. The excluder
// may be nil.
func NewCIRunner(
	excluder *exclude.Matcher,
	sources []config.Source,
	goTestFlags []string,
) *TestRunner {
	return &TestRunner{ // nolint:exhaustruct_v5
		files:                  map[string]File{},
		excluder:               excluder,
		hasRunTests:            false,
		coverage:               -1,
		sources:                sources,
		goTestFlags:            goTestFlags,
		sourceNames:            []string{},
		output:                 []string{},
		isRunning:              false,
		doneFiles:              map[string]bool{},
		debounceFiles:          map[string]*time.Timer{},
		debounceDuration:       100 * time.Millisecond,
		onFileChange:           nil,
		cancelFunc:             nil,
		runID:                  0,
		pendingFileChange:      false,
		lastRunFailed:          false,
		lastRunOutput:          "",
		lastRunCoverageProfile: "",
	}
}
