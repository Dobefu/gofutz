package websocket

import (
	"testing"

	"github.com/Dobefu/gofutz/internal/testrunner"
)

func TestRunningFiles(t *testing.T) {
	t.Parallel()

	files := map[string]testrunner.File{
		"a.go": {
			Name:            "a.go",
			Functions:       []testrunner.Function{{Name: "A", Result: testrunner.TestResult{Coverage: 50}}},
			Code:            "",
			HighlightedCode: "",
			Status:          testrunner.TestStatusPassed,
			Coverage:        50,
			CoveredLines:    []testrunner.Line{},
		},
		"b.go": {
			Name:            "b.go",
			Functions:       []testrunner.Function{},
			Code:            "",
			HighlightedCode: "",
			Status:          testrunner.TestStatusFailed,
			Coverage:        0,
			CoveredLines:    []testrunner.Line{},
		},
	}

	result := runningFiles(files, nil)

	a := result["a.go"]

	if a.Status != testrunner.TestStatusRunning || a.Coverage != -1 {
		t.Fatalf("expected a.go to be running with no coverage, got status %d and coverage %f", a.Status, a.Coverage)
	}

	if len(a.Functions) != 1 || a.Functions[0].Result.Coverage != -1 {
		t.Fatalf("expected the function of a.go to have no coverage, got %v", a.Functions)
	}

	if result["b.go"].Status != testrunner.TestStatusFailed {
		t.Fatalf("expected b.go without functions to keep its status, got %d", result["b.go"].Status)
	}

	if len(files["a.go"].Functions) != 1 || files["a.go"].Status != testrunner.TestStatusPassed {
		t.Fatalf("expected the input files to be unchanged")
	}

	done := runningFiles(files, map[string]bool{"a.go": true})

	if done["a.go"].Status != testrunner.TestStatusPassed || done["a.go"].Coverage != 50 {
		t.Fatalf("expected a done file to keep its results, got %v", done["a.go"])
	}

	if done["b.go"].Status != testrunner.TestStatusFailed {
		t.Fatalf("expected b.go without functions to keep its status, got %d", done["b.go"].Status)
	}
}
