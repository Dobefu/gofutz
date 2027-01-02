package testrunner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Dobefu/gofutz/internal/config"
)

func TestSetCoverageSources(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		sources: []config.Source{},
	}

	runner.SetCoverageSources([]config.Source{{Format: config.FormatLCOV, Env: "JS_LCOV_OUT"}})

	got := runner.getCoverageSources()

	if len(got) != 1 || got[0].Env != "JS_LCOV_OUT" {
		t.Fatalf("expected the coverage sources to be set, got %v", got)
	}

	// The returned slice is a copy, so changing it must not change the runner.
	got[0].Env = "CHANGED"

	if runner.sources[0].Env != "JS_LCOV_OUT" {
		t.Fatalf("expected the runner's sources to be unchanged, got %v", runner.sources)
	}
}

func TestProfilePaths(t *testing.T) {
	t.Parallel()

	paths := profilePaths([]moduleProfile{
		{dir: "/a", path: "/tmp/a.out", percentages: nil, analysisErr: nil},
		{dir: "/b", path: "/tmp/b.out", percentages: nil, analysisErr: nil},
	})

	if len(paths) != 2 || paths[0] != "/tmp/a.out" || paths[1] != "/tmp/b.out" {
		t.Fatalf("expected the profile paths in order, got %v", paths)
	}

	if empty := profilePaths(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("expected an empty, non-nil slice, got %v", empty)
	}
}

func TestHasCoverage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.out")
	filled := filepath.Join(dir, "filled.out")

	if err := os.WriteFile(empty, []byte{}, 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if err := os.WriteFile(filled, []byte("mode: set\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if hasCoverage(empty) {
		t.Errorf("expected an empty profile to have no coverage")
	}

	if !hasCoverage(filled) {
		t.Errorf("expected a profile with content to have coverage")
	}

	if hasCoverage(filepath.Join(dir, "missing.out")) {
		t.Errorf("expected a missing profile to have no coverage")
	}
}

func TestRemoveProfiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "profile.out")

	if err := os.WriteFile(path, []byte("mode: set\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	removeProfiles([]moduleProfile{
		{dir: dir, path: path, percentages: nil, analysisErr: nil},
		{dir: dir, path: filepath.Join(dir, "missing.out"), percentages: nil, analysisErr: nil},
	})

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected the profile to be removed, got: %v", err)
	}
}

func TestFuncCoverageOfModulesNoProfiles(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{} // nolint:exhaustruct_v5

	percentages, err := runner.funcCoverageOfModules(nil)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if percentages == nil || len(percentages) != 0 {
		t.Fatalf("expected an empty map, got %v", percentages)
	}
}
