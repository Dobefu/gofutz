package testrunner

import (
	"errors"
	"testing"
)

func TestFinishRunSendsAllFilesBeforeCompletion(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"a.go": newStreamFile("a.go", TestStatusPending, -1),
			"b.go": newStreamFile("b.go", TestStatusPassed, 50),
		},
		runID: 1,
	}

	events := []string{}

	finish := runner.finishRun(1, func(file File) error {
		events = append(events, "file:"+file.Name)

		return nil
	}, func() {
		events = append(events, "completion")
	})

	finish()

	if len(events) != 3 || events[2] != "completion" {
		t.Fatalf("expected both files to be sent before completion, got %v", events)
	}
}

func TestFinishRunSendsAllFilesWhenCallbackErrors(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"a.go": newStreamFile("a.go", TestStatusPending, -1),
			"b.go": newStreamFile("b.go", TestStatusPending, -1),
		},
		runID: 1,
	}

	sent := 0
	completed := false

	runner.finishRun(1, func(_ File) error {
		sent++

		return errors.New("send failed")
	}, func() {
		completed = true
	})()

	if sent != 2 || !completed {
		t.Fatalf("expected every file to be attempted and completion to run, got %d and %t", sent, completed)
	}
}

func TestFinishRunStaleRunSendsNothing(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"a.go": newStreamFile("a.go", TestStatusPending, -1),
		},
		runID: 2,
	}

	sent := 0
	completed := false

	runner.finishRun(1, func(_ File) error {
		sent++

		return nil
	}, func() {
		completed = true
	})()

	if sent != 0 || completed {
		t.Fatalf("expected a stale run to send nothing, got %d files and completion %t", sent, completed)
	}
}
