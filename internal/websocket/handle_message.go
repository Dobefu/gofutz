package websocket

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gorilla/websocket"
)

// HandleMessage handles a websocket message.
func (h *Handler) HandleMessage(
	ws WsInterface,
	messageType int,
	msg Message,
) error {
	if h.runner == nil {
		return fmt.Errorf("test runner is not initialized")
	}

	files := h.runner.GetFiles()

	if messageType != websocket.TextMessage {
		return nil
	}

	h.startMessageWriter(ws)

	switch msg.GetMethod() {
	case "gofutz:init":
		if !h.runner.GetHasRunTests() {
			go func() {
				time.Sleep(100 * time.Millisecond)
				err := h.handleRunAllTests()

				if err != nil {
					slog.Error(fmt.Sprintf("Could not run all tests: %s", err.Error()))
				}
			}()
		}

		// A page that loads during a run shows the files that are still
		// running as running, as the client that started the run does. The
		// files that have finished show their results.
		shownFiles := files

		if h.runner.GetIsRunning() {
			shownFiles = runningFiles(files, h.runner.GetDoneFiles())
		}

		return h.SendResponse(InitMessage{
			Method: "gofutz:init",
			Error:  "",
			Params: InitParams{
				Files:     shownFiles,
				Coverage:  h.runner.GetCoverage(),
				IsRunning: h.runner.GetIsRunning(),
				Output:    h.runner.GetOutput(),
				Threshold: coverageThreshold,
			},
		})

	case "gofutz:run-all-tests":
		return h.handleRunAllTests()

	case "gofutz:stop-tests":
		return h.handleStopTests()

	case "gofutz:clear-output":
		return h.handleClearOutput()

	default:
		return h.SendResponse(UpdateMessage{
			Method: "error",
			Error:  fmt.Sprintf("Unknown method: %s", msg.GetMethod()),
			Params: UpdateParams{
				Files:     nil,
				Coverage:  h.runner.GetCoverage(),
				IsRunning: h.runner.GetIsRunning(),
			},
		})
	}
}

// handleMessages writes the queued messages to ws, until messages is closed.
// Only this goroutine writes to ws. After a write fails, the remaining messages
// are read and dropped, so SendResponse never waits for a writer that has gone.
func (h *Handler) handleMessages(ws WsInterface, messages <-chan Message) {
	writeFailed := false

	for msg := range messages {
		if writeFailed || ws == nil {
			continue
		}

		data, err := json.Marshal(msg)

		if err != nil {
			continue
		}

		err = ws.WriteMessage(websocket.TextMessage, data)

		if err != nil {
			slog.Error(fmt.Sprintf("Could not send message: %s", err.Error()))

			writeFailed = true
		}
	}
}
