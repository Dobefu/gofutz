"use strict";

(() => {
  /** @type {string} */
  const WS_URL = `ws://${globalThis.location.host}/ws`;

  /** @type {WebSocket | null} */
  let wss;
  /** @type {AbortController | null} */
  let abortController;
  /** @type {number | null} */
  let reconnectTimer = null;

  /**
   * Tells the page about the connection. The connection status in the header
   * listens for these events.
   *
   * @param {"connecting" | "connected" | "reconnecting" | "disconnected"} state
   */
  function setConnectionState(state) {
    globalThis.dispatchEvent(
      new CustomEvent("gofutz:connection", { detail: { state } }),
    );
  }

  /**
   * Reconnects after a short delay. A connection that fails both with an error
   * and a close only schedules one reconnect.
   *
   * @param {string} url
   */
  function scheduleReconnect(url) {
    setConnectionState("reconnecting");

    if (reconnectTimer !== null) {
      return;
    }

    reconnectTimer = globalThis.setTimeout(() => {
      reconnectTimer = null;

      if (abortController?.signal.aborted) {
        return;
      }

      console.error("Websocket closed unexpectedly, reconnecting...");
      initWebSocket(url);
    }, 1000);
  }

  /**
   * @param {string} url
   */
  function initWebSocket(url) {
    // If a websocket still exists, clear all event listeners and close it.
    if (wss) {
      wss.onopen = null;
      wss.onmessage = null;
      wss.onclose = null;
      wss.onerror = null;
      wss.close();

      wss = null;
    }

    if (abortController) {
      abortController.abort();
      abortController = null;
    }

    abortController = new AbortController();
    wss = new WebSocket(url);

    wss.onopen = () => {
      if (!wss || !abortController) {
        return;
      }

      setConnectionState("connected");
      wss.send(JSON.stringify({ method: "gofutz:init" }));

      globalThis.addEventListener(
        "gofutz:run-all-tests",
        () => {
          sendMessage("gofutz:run-all-tests");
        },
        { signal: abortController.signal },
      );

      globalThis.addEventListener(
        "gofutz:stop-tests",
        () => {
          sendMessage("gofutz:stop-tests");
        },
        { signal: abortController.signal },
      );

      globalThis.addEventListener(
        "gofutz:clear-output",
        () => {
          sendMessage("gofutz:clear-output");
        },
        { signal: abortController.signal },
      );
    };

    /**
     * @param {MessageEvent} e
     */
    wss.onmessage = (e) => {
      /** @type {InitMessage | UpdateMessage | OutputMessage} */
      const msg = JSON.parse(e.data);

      switch (msg.method) {
        case "gofutz:init":
          if (!("files" in msg.params) || !("output" in msg.params)) {
            return;
          }

          globalThis.testData.files = msg.params.files;
          globalThis.testData.coverage = msg.params.coverage;
          globalThis.testData.isRunning = msg.params.isRunning;
          globalThis.testData.output = msg.params.output;
          globalThis.testData.threshold = msg.params.threshold ?? 0;

          globalThis.dispatchEvent(new CustomEvent("gofutz:init"));

          break;

        case "gofutz:update":
          if ("output" in msg.params) {
            return;
          }

          globalThis.testData.coverage = msg.params.coverage;
          globalThis.testData.isRunning = msg.params.isRunning;

          if (msg.params.files) {
            for (const file of Object.values(msg.params.files)) {
              globalThis.testData.files[file.name] = file;
            }
          }

          globalThis.dispatchEvent(new CustomEvent("gofutz:update"));

          break;

        case "gofutz:output":
          if (!("output" in msg.params)) {
            return;
          }

          globalThis.testData.output = msg.params.output;

          globalThis.dispatchEvent(new CustomEvent("gofutz:output"));

          break;

        default:
          console.log({ "Unknown event": msg });

          break;
      }
    };

    /**
     * @param {CloseEvent} e
     */
    wss.onclose = (e) => {
      if (abortController?.signal.aborted) {
        return;
      }

      if (e.wasClean) {
        setConnectionState("disconnected");

        return;
      }

      scheduleReconnect(url);
    };

    /**
     * @param {Event} e
     */
    wss.onerror = (e) => {
      console.error("Websocket error", e);

      if (abortController?.signal.aborted) {
        return;
      }

      scheduleReconnect(url);
    };
  }

  /**
   * @param {string} method
   */
  function sendMessage(method) {
    if (!wss) {
      console.error("Websocket not found, could not send message");

      return;
    }

    wss.send(JSON.stringify({ method }));
  }

  function closeWebSocket() {
    if (!wss || wss.readyState !== WebSocket.OPEN) {
      return;
    }

    if (abortController) {
      abortController.abort();
      abortController = null;
    }

    wss.close();
    wss = null;
  }

  globalThis.addEventListener("beforeunload", closeWebSocket);
  setConnectionState("connecting");
  initWebSocket(WS_URL);
})();
