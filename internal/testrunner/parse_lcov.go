package testrunner

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ErrLCOVWithoutFile is returned when a DA record comes before its SF record.
var ErrLCOVWithoutFile = errors.New("lcov DA record before an SF record")

// ParseLCOV parses an lcov file into coverage lines. Each DA record becomes one
// line with one statement, because lcov has no statement counts or columns. The
// file names are the SF records, as the tool wrote them. Other records are
// skipped, and a file with no records gives no lines.
func ParseLCOV(path string) ([]CoverageLine, error) {
	file, err := os.Open(filepath.Clean(path))

	if err != nil {
		return nil, err
	}

	defer func() { _ = file.Close() }()

	lines := []CoverageLine{}
	current := ""
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		record := strings.TrimSpace(scanner.Text())

		switch {
		case strings.HasPrefix(record, "SF:"):
			current = strings.TrimPrefix(record, "SF:")

		case strings.HasPrefix(record, "DA:"):
			if current == "" {
				return nil, ErrLCOVWithoutFile
			}

			line, err := parseLCOVData(strings.TrimPrefix(record, "DA:"))

			if err != nil {
				return nil, fmt.Errorf("%s: %w", record, err)
			}

			line.File = current
			lines = append(lines, line)

		case record == "end_of_record":
			current = ""
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}

	return lines, nil
}

// parseLCOVData parses the "line,hits" part of a DA record. An optional
// checksum after the hits is ignored.
func parseLCOVData(data string) (CoverageLine, error) {
	fields := strings.Split(data, ",")

	if len(fields) < 2 {
		return CoverageLine{}, fmt.Errorf("expected a line and a hit count")
	}

	lineNumber, err := strconv.Atoi(fields[0])

	if err != nil {
		return CoverageLine{}, fmt.Errorf("invalid line number: %w", err)
	}

	hits, err := strconv.Atoi(fields[1])

	if err != nil {
		return CoverageLine{}, fmt.Errorf("invalid hit count: %w", err)
	}

	return CoverageLine{
		File:               "",
		StartLine:          lineNumber,
		StartColumn:        0,
		EndLine:            lineNumber,
		EndColumn:          0,
		NumberOfStatements: 1,
		ExecutionCount:     hits,
	}, nil
}
