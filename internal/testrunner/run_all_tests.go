package testrunner

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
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
	t.lastRunFailed = false
	t.lastRunOutput = ""
	t.lastRunCoverageProfile = ""
	t.coverage = -1
	t.doneFiles = make(map[string]bool)

	ctx, cancel := context.WithCancel(context.Background())
	t.cancelFunc = cancel
	t.runID++
	runID := t.runID
	t.mu.Unlock()

	go t.doRunAllTests(
		ctx,
		runID,
		testCompleteCallback,
		outputCallback,
		t.finishRun(runID, testCompleteCallback, completionCallback),
	)
}

// releaseCancel forgets the cancel function of run runID once that run has
// finished. If a newer run has started, its cancel function is left alone, so
// Stop still stops the newer run.
func (t *TestRunner) releaseCancel(runID uint64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.runID == runID {
		t.cancelFunc = nil
	}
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

		t.startPendingFileChange(runID)
	}
}

// startPendingFileChange runs the file change callback if a file changed while
// run runID was running. Such a change was not tested by the run, so the
// callback starts a new run that tests it. Only the current run does this.
func (t *TestRunner) startPendingFileChange(runID uint64) {
	t.mu.Lock()
	pending := t.pendingFileChange && t.runID == runID

	if !pending {
		t.mu.Unlock()

		return
	}

	t.pendingFileChange = false
	callback := t.onFileChange
	t.mu.Unlock()

	if callback != nil {
		go callback()
	}
}

func (t *TestRunner) doRunAllTests(
	ctx context.Context,
	runID uint64,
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

	t.mu.Lock()
	t.lastRunOutput = string(result.output)
	t.mu.Unlock()

	if ctx.Err() == context.Canceled {
		t.handleTestCancellation(runID, outputCallback, completionCallback)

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
			runID,
			result.output,
			result.runErr,
			testCompleteCallback,
			outputCallback,
			completionCallback,
		)

		return
	}

	t.handleTestSuccess(
		runID,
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

// moduleProfile is the coverage profile of the module in dir, with the function
// coverage that was worked out from it, or the error that happened doing so.
type moduleProfile struct {
	dir         string
	path        string
	percentages map[string]map[string]float64
	analysisErr error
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

// packageRun is one package's go test run in a module. Its coverage profile
// is created before the run starts.
type packageRun struct {
	// target is the package argument for go test.
	target string
	// profile is the path of the package's coverage profile.
	profile string
}

// indexedPackage is the result of one package's go test, with the index of
// its packageRun, so the results can be put back in target order.
type indexedPackage struct {
	index int
	pkg   packageResult
}

// runModule runs the tests of each package in dir, if the module has any. The
// packages run in parallel, one go test each, on a pool of workers. Each
// package gets its own coverage profile, and onPackage is called with each
// package as its tests finish. It is always called from the same goroutine,
// so it doesn't need to be safe for concurrent use. Once all the packages have
// finished, their output and profiles go into result in target order. A package
// without a profile, such as one with no tests, adds none. It returns an error
// only when it can't list the packages or create a coverage file.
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

	if len(targets) == 0 || ctx.Err() != nil {
		return nil
	}

	runs, err := createPackageRuns(targets)

	if err != nil {
		return err
	}

	outcomes := t.runPackages(ctx, goPath, dir, env, runs, onPackage)

	if ctx.Err() != nil {
		removePackageRuns(runs)

		return nil
	}

	result.tested = true

	for i, run := range runs {
		outcome := outcomes[i]
		result.output = append(result.output, outcome.output...)

		if outcome.runErr != nil && result.runErr == nil {
			result.runErr = outcome.runErr
		}

		if hasCoverage(run.profile) {
			result.profiles = append(result.profiles, moduleProfile{
				dir:         dir,
				path:        run.profile,
				percentages: outcome.percentages,
				analysisErr: outcome.analysisErr,
			})

			continue
		}

		_ = os.Remove(run.profile)
	}

	return nil
}

// createPackageRuns creates a coverage profile for each target. If one can't be
// created, the ones already created are removed.
func createPackageRuns(targets []string) ([]packageRun, error) {
	runs := make([]packageRun, 0, len(targets))

	for _, target := range targets {
		profile, err := os.CreateTemp("", "coverage-module.out")

		if err != nil {
			removePackageRuns(runs)

			return nil, fmt.Errorf("could not create coverage file: %w", err)
		}

		_ = profile.Close()

		runs = append(runs, packageRun{target: target, profile: profile.Name()})
	}

	return runs, nil
}

// removePackageRuns removes the coverage profiles of the runs.
func removePackageRuns(runs []packageRun) {
	for _, run := range runs {
		_ = os.Remove(run.profile)
	}
}

// runPackages runs go test for each run on a pool of workers, and returns the
// results in the order of runs. onPackage is called, from this goroutine, with
// each result as it arrives. It is not called once ctx is cancelled.
func (t *TestRunner) runPackages(
	ctx context.Context,
	goPath string,
	dir string,
	env []string,
	runs []packageRun,
	onPackage func(pkg packageResult),
) []packageResult {
	workers := min(runtime.NumCPU(), len(runs))
	jobs := make(chan int)
	finished := make(chan indexedPackage)
	flags := t.getGoTestFlags()

	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index := range jobs {
				run := runs[index]
				output, err := runGoTest(ctx, goPath, dir, []string{run.target}, run.profile, env, flags)

				pkg := packageResult{
					dir:         dir,
					profilePath: run.profile,
					output:      output,
					runErr:      err,
					percentages: nil,
					analysisErr: nil,
				}

				// The function coverage is worked out here, in parallel, so the
				// results can be sent without running go tool cover again.
				if ctx.Err() == nil && hasCoverage(run.profile) {
					pkg.percentages, pkg.analysisErr = t.profileFuncCoverage(run.profile, dir)
				}

				finished <- indexedPackage{index: index, pkg: pkg}
			}
		}()
	}

	go func() {
		for index := range runs {
			jobs <- index
		}

		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(finished)
	}()

	outcomes := make([]packageResult, len(runs))

	for item := range finished {
		outcomes[item.index] = item.pkg

		if ctx.Err() == nil {
			onPackage(item.pkg)
		}
	}

	return outcomes
}

// hasCoverage reports whether the coverage profile at path has any content.
// A package that has no tests writes an empty profile.
func hasCoverage(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Size() > 0
}

// runGoTest runs go test on targets in the module in dir. It writes the coverage
// to profile, adds env to the environment, and returns the output. env holds
// the coverage sources, which the tests write. A cached run doesn't execute the
// tests, so with sources the run can't be cached. Without them, a cached run
// gives the same coverage profile, so the test cache is used. flags are the
// extra flags from the configuration. They come after gofutz's own flags, so
// a flag such as -timeout overrides gofutz's value.
func runGoTest(
	ctx context.Context,
	goPath string,
	dir string,
	targets []string,
	profile string,
	env []string,
	flags []string,
) ([]byte, error) {
	args := []string{
		"test",
		"-json",
	}

	if len(env) > 0 {
		args = append(args, "-count=1")
	}

	args = append(args,
		"-timeout",
		"30s",
		"-coverprofile",
		filepath.Clean(profile),
	)
	args = append(args, flags...)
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
	runID uint64,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	_ = outputCallback("Tests stopped by user")

	t.mu.Lock()
	t.lastRunFailed = true
	t.mu.Unlock()

	t.releaseCancel(runID)

	completionCallback()
}

func (t *TestRunner) handleTestFailure(
	runID uint64,
	output []byte,
	err error,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	t.mu.Lock()
	t.lastRunFailed = true
	t.mu.Unlock()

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

	t.releaseCancel(runID)
}

func (t *TestRunner) handleTestSuccess(
	runID uint64,
	output []byte,
	coverageFileName string,
	sourceLines []CoverageLine,
	profiles []moduleProfile,
	startTime time.Time,
	testCompleteCallback func(file File) error,
	outputCallback func(output string) error,
	completionCallback func(),
) {
	defer t.releaseCancel(runID)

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

	t.keepCoverageProfile(filteredCoverageFile)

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
// the modules. The function coverage of each profile was worked out when its
// package finished, in its own module, because go tool cover only finds the
// packages of the module it runs in.
func (t *TestRunner) funcCoverageOfModules(
	profiles []moduleProfile,
) (map[string]map[string]float64, error) {
	percentages := make(map[string]map[string]float64)

	for _, profile := range profiles {
		if profile.analysisErr != nil {
			return nil, profile.analysisErr
		}

		maps.Copy(percentages, profile.percentages)
	}

	return percentages, nil
}

// profileFuncCoverage gets the coverage of each function in the coverage
// profile at path, which belongs to the module in dir. It runs go tool cover
// in dir, on the profile without the excluded files.
func (t *TestRunner) profileFuncCoverage(
	path string,
	dir string,
) (map[string]map[string]float64, error) {
	filtered, err := t.filterCoverageProfile(path)

	if err != nil {
		return nil, err
	}

	percentages, err := t.GetFuncCoveragePercentages(filtered, dir)

	_ = os.Remove(filtered)

	return percentages, err
}
