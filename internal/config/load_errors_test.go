package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadInvalidYAML(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, root, FileName, "paths: [unclosed\n")

	if _, err := Load(root); err == nil {
		t.Fatalf("expected an error for invalid YAML")
	}
}

// TestLoadUnreadableConfig checks that a configuration file that can be opened
// but not read is an error, not an empty configuration.
func TestLoadUnreadableConfig(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	if err := os.Mkdir(filepath.Join(root, FileName), 0750); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if _, err := Load(root); err == nil {
		t.Fatalf("expected an error when the configuration file can't be read")
	}
}
