package websocket

import (
	"testing"

	"github.com/Dobefu/gofutz/internal/testrunner"
	"github.com/gorilla/websocket"
)

// TestHandleMessageNonTextIgnored checks that a binary message is ignored.
func TestHandleMessageNonTextIgnored(t *testing.T) {
	t.Parallel()

	handler := &Handler{runner: &testrunner.TestRunner{}} // nolint:exhaustruct_v5

	err := handler.HandleMessage(&recordingWebsocket{}, websocket.BinaryMessage, UpdateMessage{Method: "gofutz:init"}) // nolint:exhaustruct_v5

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	if handler.wsChan != nil {
		t.Fatalf("expected no message writer for a binary message")
	}
}

// TestHandleMessageUnknownMethod checks that an unknown method is answered with
// an error message, which the writer sends to the connection.
func TestHandleMessageUnknownMethod(t *testing.T) {
	t.Parallel()

	handler := &Handler{ // nolint:exhaustruct_v5
		runner: &testrunner.TestRunner{}, // nolint:exhaustruct_v5
		wsChan: make(chan Message, 10),
	}

	err := handler.HandleMessage(&recordingWebsocket{}, websocket.TextMessage, UpdateMessage{Method: "bogus"}) // nolint:exhaustruct_v5

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	select {
	case msg := <-handler.wsChan:
		if msg.GetMethod() != "error" {
			t.Fatalf("expected an error message, got %s", msg.GetMethod())
		}
	default:
		t.Fatalf("expected an error message to be queued")
	}
}

// TestHandleStopTestsWithoutRunner checks that stopping without a runner is an
// error, not a panic.
func TestHandleStopTestsWithoutRunner(t *testing.T) {
	t.Parallel()

	handler := &Handler{} // nolint:exhaustruct_v5

	if err := handler.handleStopTests(); err == nil {
		t.Fatalf("expected an error without a runner")
	}
}
