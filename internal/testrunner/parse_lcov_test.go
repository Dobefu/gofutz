package testrunner

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeLCOV(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "coverage.info")

	err := os.WriteFile(path, []byte(content), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	return path
}

func TestParseLCOV(t *testing.T) {
	t.Parallel()

	path := writeLCOV(t, "TN:\n"+
		"SF:server/static/js/console.js\n"+
		"FN:1,log\n"+
		"FNDA:3,log\n"+
		"DA:1,3\n"+
		"DA:2,0,abc123\n"+
		"LF:2\n"+
		"LH:1\n"+
		"end_of_record\n"+
		"SF:server/static/js/tabs.js\n"+
		"DA:7,1\n"+
		"end_of_record\n")

	lines, err := ParseLCOV(path)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	expected := []CoverageLine{
		{
			File:               "server/static/js/console.js",
			StartLine:          1,
			StartColumn:        0,
			EndLine:            1,
			EndColumn:          0,
			NumberOfStatements: 1,
			ExecutionCount:     3,
		},
		{
			File:               "server/static/js/console.js",
			StartLine:          2,
			StartColumn:        0,
			EndLine:            2,
			EndColumn:          0,
			NumberOfStatements: 1,
			ExecutionCount:     0,
		},
		{
			File:               "server/static/js/tabs.js",
			StartLine:          7,
			StartColumn:        0,
			EndLine:            7,
			EndColumn:          0,
			NumberOfStatements: 1,
			ExecutionCount:     1,
		},
	}

	if !reflect.DeepEqual(lines, expected) {
		t.Fatalf("expected %v, got %v", expected, lines)
	}
}

func TestParseLCOVEmpty(t *testing.T) {
	t.Parallel()

	lines, err := ParseLCOV(writeLCOV(t, ""))

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if len(lines) != 0 {
		t.Fatalf("expected no lines, got %v", lines)
	}
}

func TestParseLCOVErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{name: "DA before SF", content: "DA:1,1\n"},
		{name: "missing hit count", content: "SF:a.js\nDA:1\n"},
		{name: "invalid line number", content: "SF:a.js\nDA:x,1\n"},
		{name: "invalid hit count", content: "SF:a.js\nDA:1,y\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseLCOV(writeLCOV(t, tt.content))

			if err == nil {
				t.Fatalf("expected an error for %s, got none", tt.name)
			}
		})
	}
}

func TestParseLCOVMissingFile(t *testing.T) {
	t.Parallel()

	_, err := ParseLCOV(filepath.Join(t.TempDir(), "missing.info"))

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a not-exist error, got %v", err)
	}
}
