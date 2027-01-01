// Package config loads the gofutz configuration file.
package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FileName is the name of the configuration file, in the module root.
const FileName = ".gofutz.yaml"

// Config defines the gofutz configuration file.
type Config struct {
	Paths    Paths    `yaml:"paths"`
	Coverage Coverage `yaml:"coverage"`
}

// Paths defines the path-related settings.
type Paths struct {
	Exclude []string `yaml:"exclude"`
}

// Coverage defines the coverage settings.
type Coverage struct {
	Sources []Source `yaml:"sources"`
}

// Source defines a coverage source that the tests write to a file. On every
// test run, gofutz creates an empty file for it, and sets its path in the
// environment variable Env. Format is the format of the file. Only "lcov" is
// supported.
type Source struct {
	Format string `yaml:"format"`
	Env    string `yaml:"env"`
}

// FormatLCOV is the lcov format, which is the only coverage format that the
// sources can use.
const FormatLCOV = "lcov"

const template = `# gofutz configuration.
# Patterns are relative to the directory containing go.mod.
paths:
  # Directories (e.g. vendor/) and files (e.g. *.gen.go) to exclude.
  exclude: []

# Coverage that the tests write to a file, in addition to the Go coverage.
coverage:
  sources: []
`

// FindModuleRoot returns the nearest directory at or above dir that contains
// a go.mod file. It returns an empty string if there is none.
func FindModuleRoot(dir string) (string, error) {
	current, err := filepath.Abs(dir)

	if err != nil {
		return "", err
	}

	for {
		_, err := os.Stat(filepath.Join(current, "go.mod"))

		if err == nil {
			return current, nil
		}

		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}

		parent := filepath.Dir(current)

		if parent == current {
			return "", nil
		}

		current = parent
	}
}

// Load reads the configuration file in root. A missing file is not an error
// and yields an empty configuration.
func Load(root string) (*Config, error) {
	cfg := &Config{
		Paths:    Paths{Exclude: []string{}},
		Coverage: Coverage{Sources: []Source{}},
	}

	file, err := os.Open(filepath.Clean(filepath.Join(root, FileName)))

	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}

	if err != nil {
		return nil, err
	}

	defer func() { _ = file.Close() }()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	err = decoder.Decode(cfg)

	// An empty file returns io.EOF, which means there is nothing to configure.
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("could not parse %s: %s", FileName, err.Error())
	}

	for _, source := range cfg.Coverage.Sources {
		if source.Format != FormatLCOV {
			return nil, fmt.Errorf(
				"could not parse %s: coverage source format must be %q, got %q",
				FileName,
				FormatLCOV,
				source.Format,
			)
		}

		if source.Env == "" {
			return nil, fmt.Errorf(
				"could not parse %s: each coverage source needs an env",
				FileName,
			)
		}
	}

	return cfg, nil
}

// Init writes a template configuration file to root. It refuses to overwrite
// an existing file.
func Init(root string) (string, error) {
	target := filepath.Join(root, FileName)

	file, err := os.OpenFile(
		filepath.Clean(target),
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600,
	)

	if errors.Is(err, fs.ErrExist) {
		return target, fmt.Errorf("%s already exists", target)
	}

	if err != nil {
		return target, err
	}

	defer func() { _ = file.Close() }()

	_, err = file.WriteString(template)

	return target, err
}
