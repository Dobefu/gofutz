package testrunner

import (
	"fmt"
	"log/slog"
	"os"
)

// packageResult is the result of go test on one package.
type packageResult struct {
	// dir is the module that the package is in.
	dir string
	// profilePath is the coverage profile of the package.
	profilePath string
	// output is the output of its go test.
	output []byte
	// runErr is the error of its go test, if any.
	runErr error
	// percentages is the function coverage of the profile, from
	// profileFuncCoverage. It is nil when the profile has no content.
	percentages map[string]map[string]float64
	// analysisErr is the error of getting the function coverage, if any.
	analysisErr error
}

// streamPackage shows the results of one package as soon as its tests finish.
// The files that have coverage in the package get their coverage and status,
// and each one is sent to testCompleteCallback. The overall coverage and the
// merged profile come at the end of the run.
func (t *TestRunner) streamPackage(
	pkg packageResult,
	testCompleteCallback func(file File) error,
) {
	filtered, err := t.filterCoverageProfile(pkg.profilePath)

	if err != nil {
		slog.Error(fmt.Sprintf("could not filter the coverage of a package: %s", err.Error()))

		return
	}

	defer func() { _ = os.Remove(filtered) }()

	lines, err := t.ParseCoverage(filtered)

	if err != nil {
		slog.Error(fmt.Sprintf("could not parse the coverage of a package: %s", err.Error()))

		return
	}

	if len(lines) == 0 {
		return
	}

	if pkg.analysisErr != nil {
		slog.Error(fmt.Sprintf("could not get the function coverage of a package: %s", pkg.analysisErr.Error()))

		return
	}

	failing := t.parseFailedTestFilesFromOutput(string(pkg.output))

	for _, file := range t.applyPackageLines(lines, pkg.percentages, failing) {
		err := testCompleteCallback(file)

		if err != nil {
			slog.Error(err.Error())
		}
	}
}

// applyPackageLines sets the coverage and status of the files that have lines
// in a package, and stores them in the files. A file with a failing test shows
// as failed, as it does at the end of a run. It returns the files it changed.
func (t *TestRunner) applyPackageLines(
	lines []CoverageLine,
	percentages map[string]map[string]float64,
	failing map[string]bool,
) []File {
	byFile := make(map[string][]Line)

	for _, line := range lines {
		byFile[line.File] = append(byFile[line.File], Line{
			Number:             line.StartLine,
			StartLine:          line.StartLine,
			StartColumn:        line.StartColumn,
			EndLine:            line.EndLine,
			EndColumn:          line.EndColumn,
			ExecutionCount:     line.ExecutionCount,
			NumberOfStatements: line.NumberOfStatements,
		})
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.doneFiles == nil {
		t.doneFiles = make(map[string]bool)
	}

	updated := []File{}

	for name, fileLines := range byFile {
		file, ok := t.files[name]

		if !ok {
			continue
		}

		for i, function := range file.Functions {
			function.Result.Coverage = percentages[name][function.Name]
			file.Functions[i] = function
		}

		file.Coverage = getFileCoverage(fileLines)
		file.CoveredLines = fileLines

		if file.Status != TestStatusNoCodeToCover {
			file.Status = TestStatusPassed
		}

		if failing[name] {
			file.Status = TestStatusFailed
			file.Coverage = -1
			file.CoveredLines = []Line{}

			for i, function := range file.Functions {
				function.Result.Coverage = -1
				file.Functions[i] = function
			}
		}

		t.files[name] = file
		t.doneFiles[name] = true
		updated = append(updated, file)
	}

	return updated
}
