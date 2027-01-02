package websocket

// handleClearOutput empties the output buffer, and sends the empty buffer to
// every connected page, so that they all clear together.
func (h *Handler) handleClearOutput() error {
	h.runner.ClearOutput()

	msg := OutputMessage{
		Method: "gofutz:output",
		Error:  "",
		Params: OutputParams{Output: []string{}},
	}

	handlersMutex.RLock()
	defer handlersMutex.RUnlock()

	for _, handler := range activeHandlers {
		err := handler.SendResponse(msg)

		if err != nil {
			return err
		}
	}

	return nil
}
