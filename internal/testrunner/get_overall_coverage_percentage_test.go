package testrunner

import (
	"testing"
)

// TestGetOverallCoveragePercentage checks that the overall coverage is the
// share of statements that ran, across all the coverage lines.
func TestGetOverallCoveragePercentage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		lines    []CoverageLine
		expected float64
	}{
		{
			name: "all statements ran",
			lines: []CoverageLine{
				{File: "", StartLine: 0, StartColumn: 0, EndLine: 0, EndColumn: 0, NumberOfStatements: 2, ExecutionCount: 1},
			},
			expected: 100.0,
		},
		{
			name: "weighted by statements",
			lines: []CoverageLine{
				{File: "", StartLine: 0, StartColumn: 0, EndLine: 0, EndColumn: 0, NumberOfStatements: 3, ExecutionCount: 1},
				{File: "", StartLine: 0, StartColumn: 0, EndLine: 0, EndColumn: 0, NumberOfStatements: 1, ExecutionCount: 0},
			},
			expected: 75.0,
		},
		{
			name:     "no lines",
			lines:    nil,
			expected: -1,
		},
		{
			name: "no statements",
			lines: []CoverageLine{
				{File: "", StartLine: 0, StartColumn: 0, EndLine: 0, EndColumn: 0, NumberOfStatements: 0, ExecutionCount: 1},
			},
			expected: -1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			coverage := GetOverallCoveragePercentage(test.lines)

			if coverage != test.expected {
				t.Fatalf("expected coverage to be %f, got: %f", test.expected, coverage)
			}
		})
	}
}
