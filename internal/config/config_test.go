package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()

	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}
}

func TestFindModuleRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")

	err := os.MkdirAll(nested, 0700)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	writeFile(t, root, "go.mod", "module example.com/mod\n")

	found, err := FindModuleRoot(nested)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if found != root {
		t.Fatalf("expected %s, got %s", root, found)
	}
}

func TestFindModuleRootNotFound(t *testing.T) {
	t.Parallel()

	// A temp directory has no go.mod above it.
	found, err := FindModuleRoot(t.TempDir())

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if found != "" {
		t.Fatalf("expected no module root, got %s", found)
	}
}

func TestLoadMissingFile(t *testing.T) {
	t.Parallel()

	cfg, err := Load(t.TempDir())

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if len(cfg.Paths.Exclude) != 0 {
		t.Fatalf("expected no excludes, got %v", cfg.Paths.Exclude)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, FileName, "")

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if len(cfg.Paths.Exclude) != 0 {
		t.Fatalf("expected no excludes, got %v", cfg.Paths.Exclude)
	}
}

func TestLoadExcludeList(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(
		t,
		root,
		FileName,
		"paths:\n  exclude:\n    - vendor/\n    - \"*.gen.go\"\n",
	)

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	expected := []string{"vendor/", "*.gen.go"}

	if !reflect.DeepEqual(cfg.Paths.Exclude, expected) {
		t.Fatalf("expected %v, got %v", expected, cfg.Paths.Exclude)
	}
}

func TestLoadUnknownKey(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, FileName, "paths:\n  excludes:\n    - vendor/\n")

	_, err := Load(root)

	if err == nil {
		t.Fatalf("expected an error for an unknown key, got none")
	}
}

func TestInit(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	target, err := Init(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if target != filepath.Join(root, FileName) {
		t.Fatalf("expected %s, got %s", filepath.Join(root, FileName), target)
	}

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected the template to load, got: %s", err.Error())
	}

	if len(cfg.Paths.Exclude) != 0 {
		t.Fatalf("expected an empty exclude list, got %v", cfg.Paths.Exclude)
	}

	_, err = Init(root)

	if err == nil {
		t.Fatalf("expected an error when the file already exists")
	}
}

func TestLoadCoverageSources(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(
		t,
		root,
		FileName,
		"coverage:\n  sources:\n    - format: lcov\n      env: JS_LCOV_OUT\n",
	)

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	expected := []Source{{Format: FormatLCOV, Env: "JS_LCOV_OUT"}}

	if !reflect.DeepEqual(cfg.Coverage.Sources, expected) {
		t.Fatalf("expected %v, got %v", expected, cfg.Coverage.Sources)
	}
}

func TestLoadInvalidCoverageSources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "missing format",
			content: "coverage:\n  sources:\n    - env: JS_LCOV_OUT\n",
		},
		{
			name:    "unsupported format",
			content: "coverage:\n  sources:\n    - format: cobertura\n      env: JS_LCOV_OUT\n",
		},
		{
			name:    "missing env",
			content: "coverage:\n  sources:\n    - format: lcov\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeFile(t, root, FileName, tt.content)

			_, err := Load(root)

			if err == nil {
				t.Fatalf("expected an error for a source with a %s, got none", tt.name)
			}
		})
	}
}

func TestLoadTestFlags(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, FileName, "test:\n  flags:\n    - -race\n    - -tags=integration\n")

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	expected := []string{"-race", "-tags=integration"}

	if !reflect.DeepEqual(cfg.Test.Flags, expected) {
		t.Fatalf("expected %v, got %v", expected, cfg.Test.Flags)
	}
}

func TestLoadInvalidTestFlags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "missing dash",
			content: "test:\n  flags:\n    - race\n",
		},
		{
			name:    "bare dashes",
			content: "test:\n  flags:\n    - \"--\"\n",
		},
		{
			name:    "reserved json",
			content: "test:\n  flags:\n    - -json\n",
		},
		{
			name:    "reserved coverprofile with value",
			content: "test:\n  flags:\n    - -coverprofile=x.out\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeFile(t, root, FileName, tt.content)

			_, err := Load(root)

			if err == nil {
				t.Fatalf("expected an error for a %s, got none", tt.name)
			}
		})
	}
}

func TestLoadCoverageThreshold(t *testing.T) { // nolint:paralleltest // uses shared helpers only
	root := t.TempDir()
	writeFile(t, root, FileName, "coverage:\n  threshold: 80\n")

	cfg, err := Load(root)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if cfg.Coverage.Threshold != 80 {
		t.Fatalf("expected a threshold of 80, got %v", cfg.Coverage.Threshold)
	}
}

func TestLoadInvalidCoverageThreshold(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"-1", "101"} {
		root := t.TempDir()
		writeFile(t, root, FileName, "coverage:\n  threshold: "+value+"\n")

		if _, err := Load(root); err == nil {
			t.Fatalf("expected an error for a threshold of %s", value)
		}
	}
}
