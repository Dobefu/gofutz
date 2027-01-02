package websocket

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/Dobefu/gofutz/internal/config"
	"github.com/Dobefu/gofutz/internal/exclude"
	"github.com/Dobefu/gofutz/internal/filewatcher"
	"github.com/Dobefu/gofutz/internal/testrunner"
)

var (
	sharedRunner      *testrunner.TestRunner
	sharedRunnerMutex sync.Mutex
	activeHandlers    []*Handler
	handlersMutex     sync.RWMutex
	excluder          *exclude.Matcher
	coverageSources   []config.Source
	goTestFlags       []string
)

// SetExcluder sets the matcher for excluded paths. It must be called before
// the first handler is created.
func SetExcluder(matcher *exclude.Matcher) {
	excluder = matcher
}

// SetCoverageSources sets the coverage sources that the test runs write. It
// must be called before the first handler is created.
func SetCoverageSources(sources []config.Source) {
	coverageSources = sources
}

// SetGoTestFlags sets the extra flags for every go test run. It must be called
// before the first handler is created.
func SetGoTestFlags(flags []string) {
	goTestFlags = flags
}

// Handler defines a websocket handler.
type Handler struct {
	runner          *testrunner.TestRunner
	mu              sync.Mutex
	wsChan          chan Message
	isChannelClosed bool
}

// NewHandler creates a new handler. The shared runner is created by the first
// handler. If that fails, nothing is kept, so a later handler tries again.
func NewHandler() (*Handler, error) {
	runner, err := getSharedRunner()

	if err != nil {
		return nil, err
	}

	handler := &Handler{
		runner:          runner,
		mu:              sync.Mutex{},
		wsChan:          nil,
		isChannelClosed: false,
	}

	handlersMutex.Lock()
	activeHandlers = append(activeHandlers, handler)
	handlersMutex.Unlock()

	return handler, nil
}

// getSharedRunner returns the shared runner, and creates it when it doesn't
// exist yet. A failed creation isn't kept.
func getSharedRunner() (*testrunner.TestRunner, error) {
	sharedRunnerMutex.Lock()
	defer sharedRunnerMutex.Unlock()

	if sharedRunner != nil {
		return sharedRunner, nil
	}

	runner, err := createSharedRunner()

	if err != nil {
		return nil, err
	}

	sharedRunner = runner

	return runner, nil
}

// createSharedRunner collects the files and starts the file watcher, and
// creates the runner that uses them.
func createSharedRunner() (*testrunner.TestRunner, error) {
	files, err := filewatcher.CollectAllFiles(excluder)

	if err != nil {
		return nil, fmt.Errorf("could not collect all files: %s", err.Error())
	}

	sharedWatcher, err := filewatcher.NewFileWatcher(excluder)

	if err != nil {
		return nil, fmt.Errorf("could not create file watcher: %s", err.Error())
	}

	runner, err := testrunner.NewTestRunner(files, sharedWatcher, excluder, func() {
		handlersMutex.RLock()

		for _, handler := range activeHandlers {
			go func(h *Handler) {
				err := h.handleRunAllTests()

				if err != nil {
					slog.Error(
						fmt.Sprintf(
							"Could not run tests on file change: %s",
							err.Error(),
						),
					)
				}
			}(handler)
		}

		handlersMutex.RUnlock()
	})

	if err != nil {
		_ = sharedWatcher.Close()

		return nil, fmt.Errorf("could not initialize runner: %s", err.Error())
	}

	runner.SetCoverageSources(coverageSources)
	runner.SetGoTestFlags(goTestFlags)

	return runner, nil
}

// SendResponse queues a websocket response. It never blocks: when the queue is
// full, the client isn't reading fast enough, and the message is dropped.
// Blocking here would hold the lock that the connection's cleanup needs.
func (h *Handler) SendResponse(msg Message) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.wsChan == nil || h.isChannelClosed {
		return nil
	}

	select {
	case h.wsChan <- msg:
	default:
		slog.Warn("Dropped a message, the client is not reading fast enough")
	}

	return nil
}

// startMessageWriter starts the goroutine that writes the queued messages to
// the connection. It runs once per handler, the first time a message is read.
func (h *Handler) startMessageWriter(ws WsInterface) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.wsChan != nil || h.isChannelClosed {
		return
	}

	h.wsChan = make(chan Message, 1000)

	go h.handleMessages(ws, h.wsChan)
}

func (h *Handler) handleRunAllTests() error {
	if h.runner == nil {
		return fmt.Errorf("test runner is not initialized")
	}

	h.runner.SetHasRunTests(true)
	h.runner.SetIsRunning(true)

	newFiles := runningFiles(h.runner.GetFiles(), nil)

	err := h.SendResponse(UpdateMessage{
		Method: "gofutz:update",
		Error:  "",
		Params: UpdateParams{
			Files:     newFiles,
			Coverage:  -1,
			IsRunning: h.runner.GetIsRunning(),
		},
	})

	if err != nil {
		return err
	}

	h.runner.RunAllTests(func(fileToUpdate testrunner.File) error {
		return h.SendResponse(UpdateMessage{
			Method: "gofutz:update",
			Error:  "",
			Params: UpdateParams{
				Files: map[string]testrunner.File{
					fileToUpdate.Name: fileToUpdate,
				},
				Coverage:  h.runner.GetCoverage(),
				IsRunning: h.runner.GetIsRunning(),
			},
		})
	}, func(output string) error {
		return h.AddOutput(output)
	}, func() {
		h.runner.SetIsRunning(false)
	})

	return nil
}

// runningFiles returns the files as a run shows them while its results come in:
// each file that isn't done is running, with no coverage yet. A done file keeps
// its results. A file without functions keeps its status, as it has nothing to
// run.
func runningFiles(
	files map[string]testrunner.File,
	done map[string]bool,
) map[string]testrunner.File {
	newFiles := make(map[string]testrunner.File, len(files))

	for name, file := range files {
		if done[name] {
			newFiles[name] = file

			continue
		}

		var status testrunner.TestStatus = testrunner.TestStatusRunning

		if len(file.Functions) == 0 {
			status = file.Status
		}

		newFile := testrunner.File{
			Name:            file.Name,
			Functions:       make([]testrunner.Function, len(file.Functions)),
			Code:            file.Code,
			HighlightedCode: file.HighlightedCode,
			Status:          status,
			Coverage:        -1,
			CoveredLines:    []testrunner.Line{},
		}

		for j, function := range file.Functions {
			newFile.Functions[j] = testrunner.Function{
				Name: function.Name,
				Result: testrunner.TestResult{
					Coverage: -1,
				},
			}
		}

		newFiles[name] = newFile
	}

	return newFiles
}

// Close closes the handler.
func (h *Handler) Close() {
	h.mu.Lock()

	if h.wsChan != nil && !h.isChannelClosed {
		h.isChannelClosed = true
		close(h.wsChan)
	}

	h.mu.Unlock()

	handlersMutex.Lock()

	for i, handler := range activeHandlers {
		if handler == h {
			activeHandlers = append(activeHandlers[:i], activeHandlers[i+1:]...)

			break
		}
	}

	handlersMutex.Unlock()
}
