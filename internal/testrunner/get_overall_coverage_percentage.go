package testrunner

// GetOverallCoveragePercentage gets the overall coverage percentage of the
// coverage lines, weighted by their statements. It returns -1 when there are
// no statements.
func GetOverallCoveragePercentage(lines []CoverageLine) float64 {
	total := 0
	covered := 0

	for _, line := range lines {
		total += line.NumberOfStatements

		if line.ExecutionCount > 0 {
			covered += line.NumberOfStatements
		}
	}

	if total == 0 {
		return -1
	}

	return float64(covered) * 100 / float64(total)
}
