package testrunner

import "testing"

func TestClearOutput(t *testing.T) {
	t.Parallel()

	runner := NewCIRunner(nil, nil, nil)
	runner.AddOutput([]string{"first", "second"})

	runner.ClearOutput()

	if got := runner.GetOutput(); len(got) != 0 {
		t.Fatalf("expected an empty output after clearing, got %v", got)
	}

	runner.AddOutput([]string{"third"})

	if got := runner.GetOutput(); len(got) != 1 || got[0] != "third" {
		t.Fatalf("expected only the new output after clearing, got %v", got)
	}
}
