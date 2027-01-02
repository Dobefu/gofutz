package testrunner

import (
	"os"
	"strings"
	"testing"
)

func TestGetFuncCoveragePercentages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{
			name: "success",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			runner := &TestRunner{} // nolint:exhaustruct_v5

			percentages, err := runner.GetFuncCoveragePercentages(
				os.DevNull,
				"",
			)

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			if len(percentages) != 1 {
				t.Fatalf("expected 1 percentage, got: %d", len(percentages))
			}
		})
	}
}

func TestGetFuncCoveragePercentagesErr(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		file     string
		expected string
	}{
		{
			name:     "nonexistent file",
			file:     "/bogus",
			expected: "exit status",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
		})

		runner := &TestRunner{} // nolint:exhaustruct_v5

		_, err := runner.GetFuncCoveragePercentages(test.file, "")

		if err == nil {
			t.Fatalf("expected error, got nil")
		}

		if !strings.Contains(err.Error(), test.expected) {
			t.Fatalf(
				"expected error to contain \"%s\", got: \"%s\"",
				test.expected,
				err.Error(),
			)
		}
	}
}

// TestFuncCoverageOfModules checks that the function coverage of the modules
// is merged, and that no profiles give no coverage.
func TestFuncCoverageOfModules(t *testing.T) {
	t.Parallel()

	runner := &TestRunner{ // nolint:exhaustruct_v5
		excluder: nil,
	}

	got, err := runner.funcCoverageOfModules(nil)

	if err != nil || len(got) != 0 {
		t.Fatalf("funcCoverageOfModules(nil) = %v, %v", got, err)
	}

	failed := []moduleProfile{{
		dir:         "",
		path:        os.DevNull + "-missing",
		percentages: nil,
		analysisErr: os.ErrNotExist,
	}}

	if _, err := runner.funcCoverageOfModules(failed); err == nil {
		t.Fatal("funcCoverageOfModules of a profile with an analysis error did not fail")
	}
}
