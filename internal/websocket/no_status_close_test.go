package websocket

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

// closingWebsocket closes the connection with the given code on the first read.
type closingWebsocket struct {
	mockWebsocket

	code int
}

func (m *closingWebsocket) ReadMessage() (int, []byte, error) {
	return 0, nil, &websocket.CloseError{
		Code: m.code,
		Text: "",
	}
}

// This test replaces the default logger, so it doesn't run in parallel.
func TestHandleMessagesCloseCodes(t *testing.T) { // nolint:paralleltest // changes global state
	tests := []struct {
		name        string
		code        int
		expectedErr bool
	}{
		{name: "no status received on reload", code: websocket.CloseNoStatusReceived, expectedErr: false},
		{name: "normal closure", code: websocket.CloseNormalClosure, expectedErr: false},
		{name: "going away", code: websocket.CloseGoingAway, expectedErr: false},
		{name: "abnormal closure", code: websocket.CloseAbnormalClosure, expectedErr: false},
		{name: "protocol error", code: websocket.CloseProtocolError, expectedErr: true},
	}

	for _, test := range tests { // nolint:paralleltest // changes global state
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer

			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			w := &Websocket{ // nolint:exhaustruct_v5
				close: make(chan struct{}),
				wg:    &sync.WaitGroup{},
			}

			err := w.HandleMessages(&closingWebsocket{
				mockWebsocket: mockWebsocket{}, // nolint:exhaustruct_v5
				code:          test.code,
			})

			if err != nil {
				t.Fatalf("expected no error, got: %s", err.Error())
			}

			logged := strings.Contains(buf.String(), "Could not read message")

			if logged != test.expectedErr {
				t.Fatalf("expected error logged to be %t, got log: %q", test.expectedErr, buf.String())
			}
		})
	}
}
