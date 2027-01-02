package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeModule creates a module root with go.mod, and the given configuration
// file content if it isn't empty.
func writeModule(t *testing.T, config string) string {
	t.Helper()

	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n\ngo 1.24\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if config != "" {
		if err := os.WriteFile(filepath.Join(root, ".gofutz.yaml"), []byte(config), 0600); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}

	return root
}

// resetCLIFlags restores the command-line flags after a test that sets them.
func resetCLIFlags(t *testing.T) {
	t.Helper()

	t.Cleanup(func() {
		cliTestFlags = []string{}
		excludePatterns = []string{}
	})
}

func TestLoadSettingsMergesTestFlags(t *testing.T) { // nolint:paralleltest // changes the working directory and the flags
	resetCLIFlags(t)
	t.Chdir(writeModule(t, "test:\n  flags:\n    - -race\n"))

	cliTestFlags = []string{"-count=1"}

	matcher, _, flags, err := loadSettings()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if matcher == nil {
		t.Fatalf("expected a matcher")
	}

	expected := []string{"-race", "-count=1"}

	if !slices.Equal(flags, expected) {
		t.Fatalf("expected %v, got %v", expected, flags)
	}
}

func TestLoadSettingsRejectsReservedCLIFlag(t *testing.T) { // nolint:paralleltest // changes the working directory and the flags
	resetCLIFlags(t)
	t.Chdir(writeModule(t, ""))

	cliTestFlags = []string{"-json"}

	_, _, _, err := loadSettings()

	if err == nil || !strings.Contains(err.Error(), "invalid --test-flag") {
		t.Fatalf("expected an invalid --test-flag error, got %v", err)
	}
}

func TestLoadSettingsExcludePatterns(t *testing.T) { // nolint:paralleltest // changes the working directory and the flags
	resetCLIFlags(t)
	t.Chdir(writeModule(t, "paths:\n  exclude:\n    - vendor/\n"))

	excludePatterns = []string{"*.gen.go"}

	matcher, sources, flags, err := loadSettings()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if matcher == nil || len(sources) != 0 || len(flags) != 0 {
		t.Fatalf("expected a matcher with no sources or flags, got %v %v %v", matcher, sources, flags)
	}
}

func TestRunInitCmd(t *testing.T) { // nolint:paralleltest // changes the working directory
	root := writeModule(t, "")
	t.Chdir(root)

	if err := runInitCmd(nil, nil); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if _, err := os.Stat(filepath.Join(root, ".gofutz.yaml")); err != nil {
		t.Fatalf("expected the configuration file to be created, got %s", err.Error())
	}

	if err := runInitCmd(nil, nil); err == nil {
		t.Fatalf("expected an error when the configuration file already exists")
	}
}
