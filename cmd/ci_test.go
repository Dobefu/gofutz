package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Dobefu/gofutz/internal/testrunner"
)

func TestEvaluateCI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		failed    bool
		coverage  float64
		threshold float64
		wantErr   string
	}{
		{name: "passing without threshold", failed: false, coverage: 10, threshold: 0, wantErr: ""},
		{name: "failed run", failed: true, coverage: 100, threshold: 0, wantErr: "tests failed"},
		{name: "above threshold", failed: false, coverage: 90, threshold: 80, wantErr: ""},
		{name: "below threshold", failed: false, coverage: 50, threshold: 80, wantErr: "below the threshold"},
		{name: "no coverage counts as zero", failed: false, coverage: -1, threshold: 80, wantErr: "0.0%"},
		{name: "no coverage without threshold", failed: false, coverage: -1, threshold: 0, wantErr: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := evaluateCI(tt.failed, tt.coverage, tt.threshold)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %s", err.Error())
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

// writeCIModule creates a module with a passing test, and a function that the
// test doesn't cover, so the coverage is below 100%. The module's test can be
// made to fail with failing.
func writeCIModule(t *testing.T, failing bool) string {
	t.Helper()

	root := t.TempDir()
	test := "package m\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F(1) != 1 {\n\t\tt.Fatal(\"bad\")\n\t}\n}\n"

	if failing {
		test = "package m\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tt.Fatal(\"bad\")\n}\n"
	}

	files := map[string]string{
		"go.mod":    "module example.com/m\n\ngo 1.24\n",
		"m.go":      "package m\n\nfunc F(x int) int {\n\tif x > 0 {\n\t\treturn x\n\t}\n\n\treturn -x\n}\n\nfunc Unused() int {\n\treturn 1\n}\n",
		"m_test.go": test,
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatalf("expected no error, got: %s", err.Error())
		}
	}

	return root
}

// TestRunCIPassingWithoutThreshold runs the CI check in a real module. It
// changes the working directory, so it isn't parallel.
func TestRunCIPassingWithoutThreshold(t *testing.T) {
	t.Chdir(writeCIModule(t, false))

	var out bytes.Buffer

	runner := testrunner.NewCIRunner(nil, nil, nil)

	if err := runCI(runner, 0, ciOutputs{junitPath: "", coverProfilePath: "", testReportPath: ""}, &out); err != nil {
		t.Fatalf("expected no error, got %s\n%s", err.Error(), out.String())
	}

	if !strings.Contains(out.String(), "Coverage:") {
		t.Fatalf("expected the coverage to be printed, got %s", out.String())
	}
}

func TestRunCIBelowThreshold(t *testing.T) { // nolint:paralleltest // changes the working directory
	t.Chdir(writeCIModule(t, false))

	var out bytes.Buffer

	runner := testrunner.NewCIRunner(nil, nil, nil)

	err := runCI(runner, 100, ciOutputs{junitPath: "", coverProfilePath: "", testReportPath: ""}, &out)

	if err == nil || !strings.Contains(err.Error(), "below the threshold") {
		t.Fatalf("expected the threshold to fail the run, got %v", err)
	}
}

func TestRunCIFailingTests(t *testing.T) { // nolint:paralleltest // changes the working directory
	t.Chdir(writeCIModule(t, true))

	var out bytes.Buffer

	runner := testrunner.NewCIRunner(nil, nil, nil)

	err := runCI(runner, 0, ciOutputs{junitPath: "", coverProfilePath: "", testReportPath: ""}, &out)

	if err == nil || !strings.Contains(err.Error(), "tests failed") {
		t.Fatalf("expected a failed run, got %v", err)
	}

	if !strings.Contains(out.String(), "--- FAIL: TestF") {
		t.Fatalf("expected the failure output to be printed, got %q", out.String())
	}
}

// TestRunCIWritesJUnitReport checks that the report is written for a failing
// run too. It changes the working directory, so it isn't parallel.
func TestRunCIWritesJUnitReport(t *testing.T) { // nolint:paralleltest // changes the working directory
	t.Chdir(writeCIModule(t, true))

	report := filepath.Join(t.TempDir(), "junit.xml")

	var out bytes.Buffer

	runner := testrunner.NewCIRunner(nil, nil, nil)

	err := runCI(runner, 0, ciOutputs{junitPath: report, coverProfilePath: "", testReportPath: ""}, &out)

	if err == nil {
		t.Fatalf("expected the failing run to return an error")
	}

	content, readErr := os.ReadFile(filepath.Clean(report))

	if readErr != nil {
		t.Fatalf("expected the report to be written, got: %s", readErr.Error())
	}

	if !strings.Contains(string(content), `<testcase name="TestF"`) || !strings.Contains(string(content), "<failure") {
		t.Fatalf("expected the failing test in the report, got %s", content)
	}
}
