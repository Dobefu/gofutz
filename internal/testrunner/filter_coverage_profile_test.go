package testrunner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Dobefu/gofutz/internal/exclude"
)

func TestFilterCoverageProfile(t *testing.T) {
	t.Parallel()

	profile := "mode: set\n" +
		"example.com/mod/internal/a/a.go:3.10,5.2 2 1\n" +
		"example.com/mod/internal/a/a.gen.go:3.10,5.2 4 0\n" +
		"example.com/mod/vendor/lib/lib.go:1.1,2.2 1 1\n"

	src := filepath.Join(t.TempDir(), "coverage.out")

	err := os.WriteFile(src, []byte(profile), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	excluder, err := exclude.New(
		t.TempDir(),
		"example.com/mod",
		[]string{"vendor/", "*.gen.go"},
		false,
	)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{excluder: excluder} //nolint:exhaustruct_v5

	filtered, err := runner.filterCoverageProfile(src)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer func() { _ = os.Remove(filtered) }()

	content, err := os.ReadFile(filepath.Clean(filtered))

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	expected := "mode: set\n" +
		"example.com/mod/internal/a/a.go:3.10,5.2 2 1\n"

	if string(content) != expected {
		t.Fatalf("expected %q, got %q", expected, string(content))
	}
}

func TestFilterCoverageProfileWithoutExcludes(t *testing.T) {
	t.Parallel()

	profile := "mode: set\nexample.com/mod/a.go:1.1,2.2 1 1\n"
	src := filepath.Join(t.TempDir(), "coverage.out")

	err := os.WriteFile(src, []byte(profile), 0600)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	runner := &TestRunner{excluder: nil} //nolint:exhaustruct_v5

	filtered, err := runner.filterCoverageProfile(src)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer func() { _ = os.Remove(filtered) }()

	content, err := os.ReadFile(filepath.Clean(filtered))

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if string(content) != profile {
		t.Fatalf("expected profile to be unchanged, got %q", string(content))
	}
}
