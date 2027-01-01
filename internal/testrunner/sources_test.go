package testrunner

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
)

func TestCreateSourceFiles(t *testing.T) {
	t.Parallel()

	sources := []config.Source{
		{Format: config.FormatLCOV, Env: "JS_LCOV_OUT"},
		{Format: config.FormatLCOV, Env: "OTHER_LCOV_OUT"},
	}

	paths, env, err := createSourceFiles(sources)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer removeSourceFiles(paths)

	if len(paths) != len(sources) || len(env) != len(sources) {
		t.Fatalf("expected %d paths and variables, got %d and %d", len(sources), len(paths), len(env))
	}

	for i, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected the source file to exist, got: %s", err.Error())
		}

		expected := sources[i].Env + "=" + path

		if env[i] != expected {
			t.Fatalf("expected %s, got %s", expected, env[i])
		}
	}
}

func TestRemoveSourceFiles(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "source.info")

	err := os.WriteFile(path, []byte("SF:a.js\n"), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	removeSourceFiles([]string{path})

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected the source file to be removed, got: %v", err)
	}
}

func TestReadSourceCoverage(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	excluder, err := exclude.New(root, "", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	path := writeLCOV(t, strings.Join([]string{
		"SF:" + filepath.Join(root, "static", "a.js"),
		"DA:1,2",
		"end_of_record",
		"SF:skip/b.js",
		"DA:1,5",
		"end_of_record",
	}, "\n"))

	// A file that doesn't parse is logged and skipped, and the others still count.
	broken := writeLCOV(t, "DA:9,1\n")

	runner := &TestRunner{excluder: excluder} // nolint:exhaustruct_v5
	lines := runner.readSourceCoverage(root, []string{broken, path})

	expected := []CoverageLine{{
		File:               "static/a.js",
		StartLine:          1,
		StartColumn:        0,
		EndLine:            1,
		EndColumn:          0,
		NumberOfStatements: 1,
		ExecutionCount:     2,
	}}

	if !reflect.DeepEqual(lines, expected) {
		t.Fatalf("expected %v, got %v", expected, lines)
	}
}

func TestSourceFileName(t *testing.T) {
	t.Parallel()

	root := filepath.Join(string(filepath.Separator), "project")

	tests := []struct {
		name     string
		file     string
		expected string
	}{
		{name: "relative", file: "static/a.js", expected: "static/a.js"},
		{name: "dot prefix", file: "./a.js", expected: "a.js"},
		{name: "absolute inside root", file: filepath.Join(root, "a.js"), expected: "a.js"},
		{name: "absolute outside root", file: filepath.Join(string(filepath.Separator), "other", "a.js"), expected: "../other/a.js"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := sourceFileName(root, tt.file); got != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestRegisterSourceFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	err := os.MkdirAll(filepath.Join(root, "static"), 0700)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	err = os.WriteFile(filepath.Join(root, "static", "a.js"), []byte("const a = 1;\n"), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{files: map[string]File{}} // nolint:exhaustruct_v5
	runner.registerSourceFiles(root, []CoverageLine{{File: "static/a.js", StartLine: 1, EndLine: 1, NumberOfStatements: 1, ExecutionCount: 1}})

	file, ok := runner.files["static/a.js"]

	if !ok {
		t.Fatalf("expected the source file to be registered, got %v", runner.files)
	}

	if file.Code != "const a = 1;\n" || file.Status != TestStatusPending {
		t.Fatalf("expected the code of the source file, got %q with status %d", file.Code, file.Status)
	}

	runner.registerSourceFiles(root, nil)

	if _, ok := runner.files["static/a.js"]; ok {
		t.Fatalf("expected the source file to be removed once no lines have it")
	}
}
