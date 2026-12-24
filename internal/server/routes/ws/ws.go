// Package ws provides a websocket route handler.
package ws

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Dobefu/gofutz/internal/websocket"
	gorillawebsocket "github.com/gorilla/websocket"
)

var (
	upgrader = gorillawebsocket.Upgrader{
		HandshakeTimeout:  time.Second * 5,
		ReadBufferSize:    1024,
		WriteBufferSize:   1024,
		WriteBufferPool:   nil,
		Subprotocols:      []string{},
		Error:             nil,
		CheckOrigin:       func(_ *http.Request) bool { return true },
		EnableCompression: false,
	}
)

// Handle handles the route.
func Handle(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		slog.Error("Could not upgrade websocket connection", "error", err)

		return
	}

	websocketInstance, err := websocket.NewWebsocket(ws)

	if err != nil {
		slog.Error("Could not create websocket", "error", err)

		return
	}

	websocketInstance.AddGoroutine()
	go websocketInstance.HandlePing(ws)

	websocketInstance.AddGoroutine()

	err = websocketInstance.HandleMessages(ws)
	websocketInstance.FinishGoroutine()

	if err != nil {
		slog.Error("Could not handle websocket messages", "error", err)
		websocketInstance.Close()

		return
	}

	websocketInstance.Close()
}
