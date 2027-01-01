package testrunner

import (
	"testing"
)

func TestGetDoneFiles(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		doneFiles: map[string]bool{"a.go": true},
	}

	done := runner.GetDoneFiles()

	if !done["a.go"] || len(done) != 1 {
		t.Fatalf("expected only a.go to be done, got %v", done)
	}

	// The returned map is a copy, so changing it must not change the runner.
	done["b.go"] = true

	if runner.doneFiles["b.go"] {
		t.Fatalf("expected the runner's done files to be unchanged, got %v", runner.doneFiles)
	}
}

func TestGetDoneFilesEmpty(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		doneFiles: nil,
	}

	done := runner.GetDoneFiles()

	if done == nil || len(done) != 0 {
		t.Fatalf("expected an empty, non-nil map, got %v", done)
	}
}
