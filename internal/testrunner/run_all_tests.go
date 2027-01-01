package testrunner

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// RunAllTests runs all tests.
func (t *TestRunner) RunAllTests(
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	t.mu.Lock()

	if t.cancelFunc != nil {
		t.cancelFunc()
	}

	// The overall coverage and the finished files belong to this run only.
	t.coverage = -1
	t.doneFiles = make(map[string]bool)

	ctx, cancel := context.WithCancel(context.Background())
	t.cancelFunc = cancel
	t.runID++
	runID := t.runID
	t.mu.Unlock()

	go t.doRunAllTests(
		ctx,
		testCompleteCallback,
		outputCallback,
		t.finishRun(runID, testCompleteCallback, completionCallback),
	)
}

// finishRun wraps completionCallback for one run. When the run ends, every file
// is sent in its final state, so no file is left showing as running, whether
// the run passed, failed, was stopped or errored. If a newer run has started
// since, the old run sends nothing, so it can't overwrite the newer run.
func (t *TestRunner) finishRun(
	runID uint64,
	testCompleteCallback func(file File) error,
	completionCallback func(),
) func() {
	return func() {
		t.mu.Lock()
		isCurrent := t.runID == runID

		files := make([]File, 0, len(t.files))

		for _, file := range t.files {
			files = append(files, file)
		}

		t.mu.Unlock()

		if !isCurrent {
			return
		}

		for _, file := range files {
			err := testCompleteCallback(file)

			if err != nil {
				slog.Error(err.Error())
			}
		}

		completionCallback()
	}
}

func (t *TestRunner) doRunAllTests(
	ctx context.Context,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	coverageFile, err := os.CreateTemp("", "coverage.out")

	if err != nil {
		slog.Error(fmt.Sprintf("could not create coverage file: %s", err.Error()))
		completionCallback()

		return
	}

	defer func() { _ = coverageFile.Close() }()
	defer func() { _ = os.Remove(coverageFile.Name()) }()

	sourceFiles, sourceEnv, err := createSourceFiles(t.getCoverageSources())

	if err != nil {
		slog.Error(err.Error())
		completionCallback()

		return
	}

	defer removeSourceFiles(sourceFiles)

	root, err := os.Getwd()

	if err != nil {
		slog.Error(fmt.Sprintf("could not find the working directory: %s", err.Error()))
		completionCallback()

		return
	}

	startTime := time.Now()
	_ = outputCallback("Running all tests")

	goPath, err := exec.LookPath("go")

	if err != nil {
		slog.Error("go command not found")
		completionCallback()

		return
	}

	result, err := t.runAllModules(
		ctx,
		goPath,
		coverageFile.Name(),
		sourceEnv,
		func(pkg packageResult) {
			t.streamPackage(pkg, testCompleteCallback)
		},
	)
	defer removeProfiles(result.profiles)

	if ctx.Err() == context.Canceled {
		t.handleTestCancellation(outputCallback, completionCallback)

		return
	}

	if err != nil {
		_ = outputCallback(err.Error())
		completionCallback()

		return
	}

	if !result.tested {
		_ = outputCallback("no packages to test")
		completionCallback()

		return
	}

	if result.runErr != nil {
		t.handleTestFailure(
			result.output,
			result.runErr,
			testCompleteCallback,
			outputCallback,
			completionCallback,
		)

		return
	}

	t.handleTestSuccess(
		result.output,
		coverageFile.Name(),
		t.readSourceCoverage(root, sourceFiles),
		result.profiles,
		startTime,
		testCompleteCallback,
		outputCallback,
		completionCallback,
	)
}

// moduleTests is the result of running the tests of every Go module.
type moduleTests struct {
	// output is the output of every module's go test, in order.
	output []byte
	// runErr is the first failure of a module's go test, if any.
	runErr error
	// tested reports whether any module had packages to test.
	tested bool
	// profiles are the coverage profiles of the modules that were tested.
	profiles []moduleProfile
}

// moduleProfile is the coverage profile of the module in dir.
type moduleProfile struct {
	dir  string
	path string
}

// removeProfiles removes the coverage profiles of the modules.
func removeProfiles(profiles []moduleProfile) {
	for _, profile := range profiles {
		_ = os.Remove(profile.path)
	}
}

// profilePaths returns the paths of the coverage profiles.
func profilePaths(profiles []moduleProfile) []string {
	paths := make([]string, 0, len(profiles))

	for _, profile := range profiles {
		paths = append(paths, profile.path)
	}

	return paths
}

// runAllModules runs the tests of the module in the working directory, and of
// each nested module with its own go.mod. When every module passes, it merges
// their coverage into coverageFile. A nested module is run in its own directory,
// because go test doesn't reach into it from the root. Each go test gets env.
// onPackage is called with each package as soon as its tests finish.
func (t *TestRunner) runAllModules(
	ctx context.Context,
	goPath string,
	coverageFile string,
	env []string,
	onPackage func(pkg packageResult),
) (moduleTests, error) {
	root, err := os.Getwd()

	if err != nil {
		return moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}, err
	}

	nested, err := t.getNestedModules(root)

	if err != nil {
		return moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}, err
	}

	result := moduleTests{output: nil, runErr: nil, tested: false, profiles: nil}

	for _, dir := range append([]string{root}, nested...) {
		err := t.runModule(ctx, goPath, dir, env, &result, onPackage)

		if ctx.Err() != nil {
			return result, nil
		}

		if err != nil {
			return result, err
		}
	}

	if result.tested && result.runErr == nil {
		err = mergeCoverageProfiles(coverageFile, profilePaths(result.profiles))

		if err != nil {
			return result, err
		}
	}

	return result, nil
}

// runModule runs the tests of each package in dir, one package at a time, if
// the module has any. Each package gets its own coverage profile, so its
// results are known when it finishes, and onPackage is called with them. The
// output and the profiles of the packages go into result. A package without a
// profile, such as one with no tests, adds none. It returns an error only when
// it can't list the packages or create a coverage file.
func (t *TestRunner) runModule(
	ctx context.Context,
	goPath string,
	dir string,
	env []string,
	result *moduleTests,
	onPackage func(pkg packageResult),
) error {
	targets, err := t.getTestTargets(ctx, dir)

	if err != nil {
		return err
	}

	for _, target := range targets {
		if ctx.Err() != nil {
			return nil
		}

		profile, err := os.CreateTemp("", "coverage-module.out")

		if err != nil {
			return fmt.Errorf("could not create coverage file: %w", err)
		}

		_ = profile.Close()
		result.tested = true

		output, err := runGoTest(ctx, goPath, dir, []string{target}, profile.Name(), env)

		if ctx.Err() != nil {
			_ = os.Remove(profile.Name())

			return nil
		}

		result.output = append(result.output, output...)

		if err != nil && result.runErr == nil {
			result.runErr = err
		}

		onPackage(packageResult{
			dir:         dir,
			profilePath: profile.Name(),
			output:      output,
			runErr:      err,
		})

		if hasCoverage(profile.Name()) {
			result.profiles = append(result.profiles, moduleProfile{dir: dir, path: profile.Name()})

			continue
		}

		_ = os.Remove(profile.Name())
	}

	return nil
}

// hasCoverage reports whether the coverage profile at path has any content.
// A package that has no tests writes an empty profile.
func hasCoverage(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Size() > 0
}

// runGoTest runs go test on targets in the module in dir. It writes the coverage
// to profile, adds env to the environment, and returns the output.
func runGoTest(
	ctx context.Context,
	goPath string,
	dir string,
	targets []string,
	profile string,
	env []string,
) ([]byte, error) {
	args := []string{
		"test",
		"-json",
		"-count=1", // A cached run doesn't execute the tests, so they wouldn't write their coverage sources.
		"-buildvcs",
		"-timeout",
		"30s",
		"-coverprofile",
		filepath.Clean(profile),
	}
	args = append(args, targets...)

	cmd := exec.CommandContext(ctx, // #nosec G204 - The temp directory is safe.
		filepath.Clean(goPath),
		args...,
	)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)

	return cmd.CombinedOutput()
}

func (t *TestRunner) handleTestCancellation(
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback("Tests stopped by user")

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()

	completionCallback()
}

func (t *TestRunner) handleTestFailure(
	output []byte,
	err error,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback(
		fmt.Sprintf(
			"tests failed: %s\n%s",
			err.Error(),
			t.ParseErrorFromOutput(string(output)),
		),
	)

	coverageLines := []CoverageLine{}
	coveragePercentages := make(map[string]map[string]float64)

	failingTests := t.parseFailedTestFilesFromOutput(string(output))

	err = t.sendCallbacks(
		testCompleteCallback,
		completionCallback,
		coverageLines,
		coveragePercentages,
		failingTests,
	)

	if err != nil {
		slog.Error(
			fmt.Sprintf(
				"could not send callbacks after test failure: %s",
				err.Error(),
			),
		)
	}

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()
}

func (t *TestRunner) handleTestSuccess(
	output []byte,
	coverageFileName string,
	sourceLines []CoverageLine,
	profiles []moduleProfile,
	startTime time.Time,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback(string(output))
	_ = outputCallback(
		fmt.Sprintf("tests completed in %s", time.Since(startTime)),
	)

	filteredCoverageFile, err := t.filterCoverageProfile(coverageFileName)

	if err != nil {
		slog.Error(fmt.Sprintf("could not filter coverage: %s", err.Error()))
		completionCallback()

		return
	}

	defer func() { _ = os.Remove(filteredCoverageFile) }()

	coverageLines, err := t.ParseCoverage(filteredCoverageFile)

	if err != nil {
		slog.Error(fmt.Sprintf("could not parse coverage: %s", err.Error()))
		completionCallback()

		return
	}

	// The source lines count toward the overall total, weighted by statements
	// like the Go lines, and their files are shown with the Go files.
	root, err := os.Getwd()

	if err != nil {
		slog.Error(fmt.Sprintf("could not find the working directory: %s", err.Error()))
		completionCallback()

		return
	}

	t.registerSourceFiles(root, sourceLines)
	coverageLines = append(coverageLines, sourceLines...)

	coveragePercentages, err := t.funcCoverageOfModules(profiles)

	if err != nil {
		slog.Error(
			fmt.Sprintf("could not get coverage percentages: %s", err.Error()),
		)
		completionCallback()

		return
	}

	t.SetCoverage(GetOverallCoveragePercentage(coverageLines))

	err = t.sendCallbacks(
		testCompleteCallback,
		completionCallback,
		coverageLines,
		coveragePercentages,
		nil,
	)

	if err != nil {
		slog.Error(fmt.Sprintf("could not send callbacks: %s", err.Error()))
	}

	t.mu.Lock()
	t.cancelFunc = nil
	t.mu.Unlock()
}

func (t *TestRunner) sendCallbacks(
	testCompleteCallback func(file File) error,
	completionCallback func(),
	coverageLines []CoverageLine,
	coveragePercentages map[string]map[string]float64,
	failingTests map[string]bool,
) error {
	files := t.ParseCoverageLines(coverageLines, coveragePercentages)

	if len(failingTests) > 0 {
		t.coverage = -1
	}

	for i := range files {
		if failingTests != nil && failingTests[files[i].Name] {
			files[i].Status = TestStatusFailed
		}

		if len(failingTests) > 0 {
			files[i].Coverage = -1
			files[i].CoveredLines = []Line{}

			for j := range files[i].Functions {
				files[i].Functions[j].Result.Coverage = -1
			}
		}

		t.mu.Lock()
		t.files[files[i].Name] = files[i]
		t.mu.Unlock()
	}

	completionCallback()

	for _, file := range files {
		err := testCompleteCallback(file)

		if err != nil {
			slog.Error(err.Error())
		}
	}

	return nil
}

// funcCoverageOfModules gets the coverage of each function in the profiles of
// the modules. Each profile is analysed in its own module, because go tool
// cover only finds the packages of the module it runs in.
func (t *TestRunner) funcCoverageOfModules(
	profiles []moduleProfile,
) (map[string]map[string]float64, error) {
	percentages := make(map[string]map[string]float64)

	for _, profile := range profiles {
		filtered, err := t.filterCoverageProfile(profile.path)

		if err != nil {
			return nil, err
		}

		modulePercentages, err := t.GetFuncCoveragePercentages(filtered, profile.dir)

		_ = os.Remove(filtered)

		if err != nil {
			return nil, err
		}

		maps.Copy(percentages, modulePercentages)
	}

	return percentages, nil
}
