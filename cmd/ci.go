package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Dobefu/gofutz/internal/testrunner"
	"github.com/spf13/cobra"
)

var (
	ciMinCoverage    float64
	ciJUnitPath      string
	ciCoverProfile   string
	ciTestReportPath string
)

// ciOutputs are the files that a CI run writes. An empty path writes nothing.
type ciOutputs struct {
	junitPath        string
	coverProfilePath string
	testReportPath   string
}

var ciCmd = &cobra.Command{ //nolint:exhaustruct_v5
	Use:          "ci",
	Short:        "Run the tests once, and fail if they fail or the coverage is too low",
	Args:         cobra.NoArgs,
	SilenceUsage: true,
	RunE:         runCICmd,
}

func init() {
	rootCmd.AddCommand(ciCmd)

	ciCmd.Flags().StringVar(
		&ciJUnitPath,
		"junit",
		"",
		"Write a JUnit XML report of the tests to this file",
	)

	ciCmd.Flags().StringVar(
		&ciCoverProfile,
		"coverprofile",
		"",
		"Write the coverage profile to this file, in the go test -coverprofile format",
	)

	ciCmd.Flags().StringVar(
		&ciTestReportPath,
		"test-report",
		"",
		"Write the raw go test -json output of the run to this file",
	)

	ciCmd.Flags().Float64Var(
		&ciMinCoverage,
		"min-coverage",
		0,
		"The minimum overall coverage in percent. Overrides coverage.threshold in the configuration file",
	)
}

func runCICmd(cmd *cobra.Command, _ []string) error {
	s, err := loadSettings()

	if err != nil {
		return fmt.Errorf("could not load the configuration: %s", err.Error())
	}

	threshold := s.threshold

	if cmd.Flags().Changed("min-coverage") {
		if ciMinCoverage < 0 || ciMinCoverage > 100 {
			return errors.New("--min-coverage must be between 0 and 100")
		}

		threshold = ciMinCoverage
	}

	runner := testrunner.NewCIRunner(s.excluder, s.sources, s.testFlags)

	return runCI(runner, threshold, ciOutputs{
		junitPath:        ciJUnitPath,
		coverProfilePath: ciCoverProfile,
		testReportPath:   ciTestReportPath,
	}, os.Stdout)
}

// runCI runs all tests once with runner, and writes the output to out. Ctrl+C
// stops the run. The files in outputs are written whatever the result, except
// the coverage profile, which is only written for a run that produced coverage.
// It returns an error when the run failed or was stopped, or when the coverage
// is below threshold. A threshold of 0 turns the coverage check off.
func runCI(
	runner *testrunner.TestRunner,
	threshold float64,
	outputs ciOutputs,
	out io.Writer,
) error {
	done := make(chan struct{})
	stop := make(chan os.Signal, 1)

	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	go func() {
		select {
		case <-stop:
			runner.StopTests()
		case <-done:
		}
	}()

	var once sync.Once

	runner.RunAllTests(
		func(_ testrunner.File) error { return nil },
		func(output string) error {
			text := testrunner.FormatTestOutput(output)

			if text == "" {
				return nil
			}

			_, err := fmt.Fprintln(out, text)

			return err
		},
		func() { once.Do(func() { close(done) }) },
	)

	<-done

	if outputs.junitPath != "" {
		err := writeJUnitReport(outputs.junitPath, runner.LastRunOutput())

		if err != nil {
			return err
		}
	}

	if outputs.testReportPath != "" {
		err := writeOutputFile(outputs.testReportPath, []byte(runner.LastRunOutput()), "test report")

		if err != nil {
			return err
		}
	}

	if outputs.coverProfilePath != "" {
		err := writeOutputFile(outputs.coverProfilePath, []byte(runner.LastRunCoverageProfile()), "coverage profile")

		if err != nil {
			return err
		}
	}

	coverage := runner.GetCoverage()

	if coverage >= 0 {
		_, _ = fmt.Fprintf(out, "Coverage: %.1f%%\n", coverage)
	}

	return evaluateCI(runner.LastRunFailed(), coverage, threshold)
}

// evaluateCI returns the error for a CI run. A run that failed or was stopped
// fails. A coverage below threshold fails too, and no coverage counts as 0%.
func evaluateCI(failed bool, coverage float64, threshold float64) error {
	if failed {
		return errors.New("tests failed or were stopped")
	}

	if threshold <= 0 {
		return nil
	}

	current := max(coverage, 0)

	if current < threshold {
		return fmt.Errorf(
			"coverage %.1f%% is below the threshold of %.1f%%",
			current,
			threshold,
		)
	}

	return nil
}

// writeJUnitReport writes the JUnit XML report of a run to path.
func writeJUnitReport(path string, rawOutput string) error {
	report, err := testrunner.JUnitReport(rawOutput)

	if err != nil {
		return fmt.Errorf("could not build the JUnit report: %s", err.Error())
	}

	return writeOutputFile(path, report, "JUnit report")
}

// writeOutputFile writes content to path. name describes the file in errors.
func writeOutputFile(path string, content []byte, name string) error {
	err := os.WriteFile(path, content, 0600)

	if err != nil {
		return fmt.Errorf("could not write the %s: %s", name, err.Error())
	}

	return nil
}
