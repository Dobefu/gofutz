// Package testrunner provides test runner functionality.
package testrunner

import (
	"context"
	"sync"
	"time"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
	"github.com/Dobefu/gofutz/internal/filewatcher"
)

// TestRunner defines a test runner.
type TestRunner struct {
	files            map[string]File
	excluder         *exclude.Matcher
	hasRunTests      bool
	coverage         float64
	sources          []config.Source
	goTestFlags      []string
	sourceNames      []string
	output           []string
	isRunning        bool
	doneFiles        map[string]bool
	debounceFiles    map[string]*time.Timer
	debounceDuration time.Duration
	mu               sync.Mutex
	onFileChange     func()
	cancelFunc       context.CancelFunc
	runID            uint64
	// pendingFileChange is set when a file changes while tests are running, so
	// the change is tested once the run finishes.
	pendingFileChange bool
	// lastRunFailed is set when the latest run failed, or was stopped.
	lastRunFailed bool
	// lastRunOutput is the raw "go test -json" output of the latest run.
	lastRunOutput string
	// lastRunCoverageProfile is the coverage profile of the latest successful run,
	// without the excluded files.
	lastRunCoverageProfile string
}

// NewTestRunner creates a new test runner. The excluder may be nil.
func NewTestRunner(
	files []string,
	fw *filewatcher.FileWatcher,
	excluder *exclude.Matcher,
	onFileChange func(),
) (*TestRunner, error) {
	tests, err := GetFunctionsFromFiles(files)

	if err != nil {
		return nil, err
	}

	runner := &TestRunner{
		files:                  tests,
		excluder:               excluder,
		hasRunTests:            false,
		coverage:               -1,
		sources:                []config.Source{},
		goTestFlags:            []string{},
		sourceNames:            []string{},
		output:                 []string{},
		isRunning:              false,
		doneFiles:              make(map[string]bool),
		debounceFiles:          make(map[string]*time.Timer),
		debounceDuration:       100 * time.Millisecond,
		mu:                     sync.Mutex{},
		onFileChange:           onFileChange,
		cancelFunc:             nil,
		runID:                  0,
		pendingFileChange:      false,
		lastRunFailed:          false,
		lastRunOutput:          "",
		lastRunCoverageProfile: "",
	}

	fw.AddListener(func(path, operation string) {
		go runner.handleFileEvent(path, operation)
	})

	return runner, nil
}
