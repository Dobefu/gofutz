package testrunner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// CoverageLine defines a coverage line.
type CoverageLine struct {
	File               string `json:"file"`
	StartLine          int    `json:"startLine"`
	StartColumn        int    `json:"startColumn"`
	EndLine            int    `json:"endLine"`
	EndColumn          int    `json:"endColumn"`
	NumberOfStatements int    `json:"numberOfStatements"`
	ExecutionCount     int    `json:"executionCount"`
}

// The patterns are compiled once, since they are used for every line of a
// coverage report.
var (
	// coverageRangePattern matches a "line.column" position.
	coverageRangePattern = regexp.MustCompile(`(\d+)\.(\d+)`)
	// coverageNumberPattern matches a number that follows whitespace.
	coverageNumberPattern = regexp.MustCompile(`\s(\d+)`)
)

// ParseCoverage parses the coverage report.
func (t *TestRunner) ParseCoverage(coverageFile string) ([]CoverageLine, error) {
	coverage, err := os.ReadFile(filepath.Clean(coverageFile))

	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(coverage), "\n")
	coverageLines := []CoverageLine{}

	for _, line := range lines {
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}

		// The positions and counts come after the file name, so they are read
		// from there. The file name can't be matched as a position, since an
		// import path can contain a number like "v2.1".
		_, details, found := strings.Cut(line, ":")

		if !found {
			return nil, fmt.Errorf("missing file name: %s", line)
		}

		startLine, startColumn, err := getCoverageStartLineAndColumn(details)

		if err != nil {
			return nil, err
		}

		endLine, endColumn, err := getCoverageEndLineAndColumn(details)

		if err != nil {
			return nil, err
		}

		numberOfStatements, err := getCoverageNumberOfStatements(details)

		if err != nil {
			return nil, err
		}

		executionCount, err := getCoverageExecutionCount(details)

		if err != nil {
			return nil, err
		}

		coverageLines = append(coverageLines, CoverageLine{
			File:               t.getCoverageFileName(line),
			StartLine:          startLine,
			EndLine:            endLine,
			EndColumn:          endColumn,
			StartColumn:        startColumn,
			NumberOfStatements: numberOfStatements,
			ExecutionCount:     executionCount,
		})
	}

	return coverageLines, nil
}

// getCoverageFileName returns the file name of a coverage line, which is the
// part before the first colon. A line without a colon gives the whole line.
func (t *TestRunner) getCoverageFileName(line string) string {
	name, _, _ := strings.Cut(line, ":")

	return name
}

// getCoverageStartLineAndColumn reads the start position from the details of a
// coverage line, which are the part after the file name.
func getCoverageStartLineAndColumn(details string) (int, int, error) {
	startLineAndColumnMatches := coverageRangePattern.FindAllString(details, -1)

	if len(startLineAndColumnMatches) < 1 {
		return 0, 0, fmt.Errorf("missing start line and column: %s", details)
	}

	startLineAndColumn := startLineAndColumnMatches[0]

	// This cannot fail, since we explicitly check for digits.
	startLine, _ := strconv.Atoi(
		startLineAndColumn[:strings.Index(startLineAndColumn, ".")],
	)

	// This cannot fail, since we explicitly check for digits.
	startColumn, _ := strconv.Atoi(
		startLineAndColumn[strings.Index(startLineAndColumn, ".")+1:],
	)

	return startLine, startColumn, nil
}

// getCoverageEndLineAndColumn reads the end position from the details of a
// coverage line.
func getCoverageEndLineAndColumn(details string) (int, int, error) {
	endLineAndColumnMatches := coverageRangePattern.FindAllString(details, -1)

	if len(endLineAndColumnMatches) < 2 {
		return 0, 0, fmt.Errorf("missing end line and column: %s", details)
	}

	endLineAndColumn := endLineAndColumnMatches[1]

	// This cannot fail, since we explicitly check for digits.
	endLine, _ := strconv.Atoi(
		endLineAndColumn[:strings.Index(endLineAndColumn, ".")],
	)

	// This cannot fail, since we explicitly check for digits.
	endColumn, _ := strconv.Atoi(
		endLineAndColumn[strings.Index(endLineAndColumn, ".")+1:],
	)

	return endLine, endColumn, nil
}

// getCoverageNumberOfStatements reads the number of statements from the details
// of a coverage line.
func getCoverageNumberOfStatements(details string) (int, error) {
	numberOfStatementsMatches := coverageNumberPattern.FindAllStringSubmatch(details, -1)

	if len(numberOfStatementsMatches) < 1 {
		return 0, fmt.Errorf("missing number of statements: %s", details)
	}

	return strconv.Atoi(numberOfStatementsMatches[0][1])
}

// getCoverageExecutionCount reads the execution count from the details of a
// coverage line.
func getCoverageExecutionCount(details string) (int, error) {
	executionCountMatches := coverageNumberPattern.FindAllStringSubmatch(details, -1)

	if len(executionCountMatches) < 2 {
		return 0, fmt.Errorf("missing execution count: %s", details)
	}

	return strconv.Atoi(executionCountMatches[1][1])
}
