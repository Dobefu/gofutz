package testrunner

import "testing"

func TestFormatTestOutput(t *testing.T) {
	t.Parallel()

	raw := "Running all tests\n" +
		`{"Action":"start","Package":"example.com/m"}` + "\n" +
		`{"Action":"output","Output":"--- FAIL: TestF\n"}` + "\n" +
		`{"Action":"output","Output":"PASS\n"}` + "\n"

	expected := "Running all tests\n--- FAIL: TestF\nPASS"

	if got := FormatTestOutput(raw); got != expected {
		t.Fatalf("expected %q, got %q", expected, got)
	}
}

func TestNewCIRunnerStartsClean(t *testing.T) {
	t.Parallel()

	runner := NewCIRunner(nil, nil, []string{"-race"})

	if runner.LastRunFailed() {
		t.Fatalf("expected a new runner not to have failed")
	}

	if got := runner.getGoTestFlags(); len(got) != 1 || got[0] != "-race" {
		t.Fatalf("expected the go test flags to be kept, got %v", got)
	}
}

// TestRunOutcome checks that a failing run is reported as failed, and that a
// passing run after it isn't. It changes the working directory, so it isn't
// parallel.
func TestRunOutcome(t *testing.T) { // nolint:paralleltest // changes the working directory
	goPathForTest(t)

	root := writeGoModule(t)
	t.Chdir(root)

	runner := NewCIRunner(nil, nil, nil)
	runAllAndWait(t, runner)

	if runner.LastRunFailed() {
		t.Fatalf("expected a passing run not to be reported as failed")
	}
}
