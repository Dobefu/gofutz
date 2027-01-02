package testrunner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Dobefu/gofutz/internal/config"
)

// runAllAndWait runs all tests of the module in the working directory, and
// returns the output lines once the run has finished.
func runAllAndWait(t *testing.T, runner *TestRunner) []string {
	t.Helper()

	var mu sync.Mutex

	output := []string{}
	done := make(chan struct{})

	var once sync.Once

	runner.RunAllTests(
		func(_ File) error { return nil },
		func(line string) error {
			mu.Lock()
			output = append(output, line)
			mu.Unlock()

			return nil
		},
		func() { once.Do(func() { close(done) }) },
	)

	select {
	case <-done:
	case <-time.After(120 * time.Second):
		t.Fatal("the test run did not finish")
	}

	mu.Lock()
	defer mu.Unlock()

	return append([]string{}, output...)
}

// newTestRunnerForRun creates a runner without a file watcher, for running the
// tests of a module directly.
func newTestRunnerForRun() *TestRunner {
	return &TestRunner{ // nolint:exhaustruct_v5
		files:       map[string]File{},
		doneFiles:   map[string]bool{},
		coverage:    -1,
		sources:     []config.Source{},
		goTestFlags: []string{},
	}
}

func TestRunAllTestsPassingModule(t *testing.T) { // nolint:paralleltest // changes the working directory
	goPathForTest(t)
	t.Chdir(writeGoModule(t))

	runner := newTestRunnerForRun()
	output := runAllAndWait(t, runner)

	if !containsPrefix(output, "tests completed") {
		t.Fatalf("expected the run to complete, got output %v", output)
	}

	if runner.GetCoverage() <= 0 {
		t.Fatalf("expected some coverage, got %f", runner.GetCoverage())
	}
}

func TestRunAllTestsFailingModule(t *testing.T) { // nolint:paralleltest // changes the working directory
	goPathForTest(t)

	root := writeGoModule(t)
	failing := "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tt.Fatal(\"bad\")\n}\n"

	if err := os.WriteFile(filepath.Join(root, "pkg/a/a_test.go"), []byte(failing), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	t.Chdir(root)

	runner := newTestRunnerForRun()
	output := runAllAndWait(t, runner)

	if !containsPrefix(output, "tests failed") {
		t.Fatalf("expected the run to report a failure, got output %v", output)
	}

	if runner.GetCoverage() != -1 {
		t.Fatalf("expected no overall coverage after a failure, got %f", runner.GetCoverage())
	}
}

func TestRemovePackageRuns(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "profile.out")

	if err := os.WriteFile(path, []byte("mode: set\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	removePackageRuns([]packageRun{
		{target: "./a", profile: path},
		{target: "./b", profile: filepath.Join(dir, "missing.out")},
	})

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected the profile to be removed, got %v", err)
	}
}

func TestSkipUnreadableModulePath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	unreadable := errors.New("permission denied")

	if err := skipUnreadableModulePath(root, root, nil, unreadable); !errors.Is(err, unreadable) {
		t.Fatalf("expected the root error to be returned, got %v", err)
	}

	if err := skipUnreadableModulePath(root, filepath.Join(root, "x"), nil, unreadable); err != nil {
		t.Fatalf("expected an unreadable path to be skipped, got %v", err)
	}
}

func TestStartPendingFileChange(t *testing.T) {
	t.Parallel()

	called := make(chan struct{}, 2)

	runner := &TestRunner{ // nolint:exhaustruct_v5
		runID:             3,
		pendingFileChange: true,
		onFileChange:      func() { called <- struct{}{} },
	}

	// A run that is not the current one must not start the change.
	runner.startPendingFileChange(2)

	if !runner.pendingFileChange {
		t.Fatalf("expected the pending change to be kept for the current run")
	}

	runner.startPendingFileChange(3)

	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("expected the file change callback to run")
	}

	if runner.pendingFileChange {
		t.Fatalf("expected the pending change to be cleared")
	}
}

func TestHandleFileEventWhileRunning(t *testing.T) {
	t.Parallel()

	called := make(chan struct{}, 1)

	runner := &TestRunner{ // nolint:exhaustruct_v5
		debounceFiles:    make(map[string]*time.Timer),
		debounceDuration: time.Millisecond,
		isRunning:        true,
		onFileChange:     func() { called <- struct{}{} },
	}

	runner.handleFileEvent("missing.go", "WRITE")
	time.Sleep(50 * time.Millisecond)

	runner.mu.Lock()
	pending := runner.pendingFileChange
	runner.mu.Unlock()

	if !pending {
		t.Fatalf("expected the change to be recorded while a run is going")
	}

	select {
	case <-called:
		t.Fatalf("expected no callback while a run is going")
	default:
	}
}

func containsPrefix(lines []string, prefix string) bool {
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}

	return false
}
