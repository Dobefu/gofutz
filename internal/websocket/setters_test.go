package websocket

import (
	"testing"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
)

// These tests change package state, so they don't run in parallel.
func TestSetExcluder(t *testing.T) { // nolint:paralleltest // changes global state
	t.Cleanup(func() { SetExcluder(nil) })

	matcher, err := exclude.New(t.TempDir(), "example.com/m", []string{"skip/"}, false)

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	SetExcluder(matcher)

	if excluder != matcher {
		t.Fatalf("expected the excluder to be set")
	}
}

func TestSetCoverageSources(t *testing.T) { // nolint:paralleltest // changes global state
	t.Cleanup(func() { SetCoverageSources(nil) })

	sources := []config.Source{{Format: config.FormatLCOV, Env: "JS_LCOV_OUT"}}

	SetCoverageSources(sources)

	if len(coverageSources) != 1 || coverageSources[0].Env != "JS_LCOV_OUT" {
		t.Fatalf("expected the coverage sources to be set, got %v", coverageSources)
	}
}
