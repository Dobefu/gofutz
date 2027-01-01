package testrunner

import (
	"testing"
)

func newStreamFile(name string, status TestStatus, coverage float64) File {
	return File{
		Name:            name,
		Functions:       []Function{{Name: "TestA", Result: TestResult{Coverage: -1}}},
		Code:            "",
		HighlightedCode: "",
		Status:          status,
		Coverage:        coverage,
		CoveredLines:    []Line{},
	}
}

func newStreamLine(name string, line int, statements int, count int) CoverageLine {
	return CoverageLine{
		File:               name,
		StartLine:          line,
		StartColumn:        0,
		EndLine:            line,
		EndColumn:          0,
		NumberOfStatements: statements,
		ExecutionCount:     count,
	}
}

func TestApplyPackageLines(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"pkg/a.go":   newStreamFile("pkg/a.go", TestStatusRunning, -1),
			"other/b.go": newStreamFile("other/b.go", TestStatusRunning, -1),
		},
	}

	lines := []CoverageLine{
		newStreamLine("pkg/a.go", 3, 2, 1),
		newStreamLine("pkg/a.go", 4, 2, 0),
	}
	percentages := map[string]map[string]float64{
		"pkg/a.go": {"TestA": 50},
	}

	updated := runner.applyPackageLines(lines, percentages, map[string]bool{})

	if len(updated) != 1 || updated[0].Name != "pkg/a.go" {
		t.Fatalf("expected only pkg/a.go to be updated, got %v", updated)
	}

	a := runner.files["pkg/a.go"]

	if a.Status != TestStatusPassed || a.Coverage != 50 || len(a.CoveredLines) != 2 {
		t.Fatalf("expected pkg/a.go to pass with 50%%, got status %d, coverage %f, lines %d", a.Status, a.Coverage, len(a.CoveredLines))
	}

	if a.Functions[0].Result.Coverage != 50 {
		t.Fatalf("expected the function to have 50%%, got %f", a.Functions[0].Result.Coverage)
	}

	if runner.files["other/b.go"].Status != TestStatusRunning {
		t.Fatalf("expected other/b.go to be left alone, got status %d", runner.files["other/b.go"].Status)
	}

	if !runner.doneFiles["pkg/a.go"] || runner.doneFiles["other/b.go"] {
		t.Fatalf("expected only pkg/a.go to be done, got %v", runner.doneFiles)
	}
}

func TestApplyPackageLinesFailing(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{
			"pkg/a.go": newStreamFile("pkg/a.go", TestStatusRunning, -1),
		},
	}

	lines := []CoverageLine{newStreamLine("pkg/a.go", 1, 1, 1)}

	runner.applyPackageLines(lines, nil, map[string]bool{"pkg/a.go": true})

	a := runner.files["pkg/a.go"]

	if a.Status != TestStatusFailed || a.Coverage != -1 || len(a.CoveredLines) != 0 {
		t.Fatalf("expected a failing file with no coverage, got status %d, coverage %f, lines %d", a.Status, a.Coverage, len(a.CoveredLines))
	}

	if a.Functions[0].Result.Coverage != -1 {
		t.Fatalf("expected the function of a failing file to have no coverage, got %f", a.Functions[0].Result.Coverage)
	}
}

func TestApplyPackageLinesUnknownFile(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		files: map[string]File{},
	}

	updated := runner.applyPackageLines(
		[]CoverageLine{newStreamLine("gone.go", 1, 1, 1)},
		nil,
		map[string]bool{},
	)

	if len(updated) != 0 {
		t.Fatalf("expected no files to be updated, got %v", updated)
	}
}
