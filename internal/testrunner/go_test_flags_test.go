package testrunner

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestRunGoTestPassesFlags checks that the extra flags reach go test. A -run
// flag that matches no test stops the module's test from running.
func TestRunGoTestPassesFlags(t *testing.T) {
	t.Parallel()

	root := writeGoModule(t)
	goPath := goPathForTest(t)

	output, err := runGoTest(
		context.Background(),
		goPath,
		root,
		[]string{"./pkg/a"},
		filepath.Join(t.TempDir(), "coverage.out"),
		nil,
		[]string{"-run=^NoSuchTest$"},
	)

	if err != nil {
		t.Fatalf("expected no error, got: %s\n%s", err.Error(), output)
	}

	if strings.Contains(string(output), "TestA") {
		t.Fatalf("expected TestA not to run with the -run flag, got %s", output)
	}
}

func TestGetGoTestFlagsReturnsCopy(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		goTestFlags: []string{},
	}

	runner.SetGoTestFlags([]string{"-race"})

	got := runner.getGoTestFlags()
	got[0] = "-changed"

	if !slices.Equal(runner.getGoTestFlags(), []string{"-race"}) {
		t.Fatalf("expected the runner's flags to be unchanged, got %v", runner.goTestFlags)
	}
}
