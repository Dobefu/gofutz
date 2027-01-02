package websocket

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// recordingWebsocket records the messages written to it. It fails every write
// when failWrites is set.
type recordingWebsocket struct {
	mockWebsocket

	mu         sync.Mutex
	written    int
	failWrites bool
}

func (r *recordingWebsocket) WriteMessage(_ int, _ []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.failWrites {
		return errors.New("connection closed")
	}

	r.written++

	return nil
}

func (r *recordingWebsocket) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.written
}

// TestHandleMessagesWritesEveryMessage checks that the writer writes each queued
// message, and that it stops once the queue is closed.
func TestHandleMessagesWritesEveryMessage(t *testing.T) {
	t.Parallel()

	ws := &recordingWebsocket{} // nolint:exhaustruct_v5
	handler := &Handler{}       // nolint:exhaustruct_v5
	messages := make(chan Message, 3)

	for range 3 {
		messages <- UpdateMessage{Method: "gofutz:update"} // nolint:exhaustruct_v5
	}

	close(messages)
	handler.handleMessages(ws, messages)

	if ws.count() != 3 {
		t.Fatalf("expected 3 messages written, got %d", ws.count())
	}
}

// TestHandleMessagesDrainsAfterWriteFailure checks that after a write fails the
// writer keeps reading the queue, so SendResponse never waits for it.
func TestHandleMessagesDrainsAfterWriteFailure(t *testing.T) {
	t.Parallel()

	ws := &recordingWebsocket{failWrites: true} // nolint:exhaustruct_v5
	handler := &Handler{}                       // nolint:exhaustruct_v5
	messages := make(chan Message, 5)

	for range 5 {
		messages <- UpdateMessage{Method: "gofutz:update"} // nolint:exhaustruct_v5
	}

	close(messages)

	done := make(chan struct{})

	go func() {
		handler.handleMessages(ws, messages)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the writer did not drain the queue after a write failed")
	}

	if len(messages) != 0 {
		t.Fatalf("expected the queue to be drained, %d left", len(messages))
	}
}

// TestSendResponseDropsWhenFull checks that a full queue drops the message
// instead of blocking, which is what keeps the handler's lock free.
func TestSendResponseDropsWhenFull(t *testing.T) {
	t.Parallel()

	handler := &Handler{ // nolint:exhaustruct_v5
		wsChan: make(chan Message, 1),
	}

	done := make(chan struct{})

	go func() {
		for range 3 {
			_ = handler.SendResponse(UpdateMessage{Method: "gofutz:update"}) // nolint:exhaustruct_v5
		}

		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("SendResponse blocked on a full queue")
	}

	if len(handler.wsChan) != 1 {
		t.Fatalf("expected the queue to keep one message, got %d", len(handler.wsChan))
	}
}

// TestStartMessageWriterOnce checks that the writer starts only once, and that
// it doesn't start for a closed handler.
func TestStartMessageWriterOnce(t *testing.T) {
	t.Parallel()

	ws := &recordingWebsocket{} // nolint:exhaustruct_v5
	handler := &Handler{}       // nolint:exhaustruct_v5

	handler.startMessageWriter(ws)
	first := handler.wsChan

	handler.startMessageWriter(ws)

	if handler.wsChan != first {
		t.Fatalf("expected the message queue to be created once")
	}

	closed := &Handler{isChannelClosed: true} // nolint:exhaustruct_v5
	closed.startMessageWriter(ws)

	if closed.wsChan != nil {
		t.Fatalf("expected no queue for a closed handler")
	}

	close(first)
}
