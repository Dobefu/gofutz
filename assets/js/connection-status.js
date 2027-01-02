"use strict";

(() => {
  /** @type {Record<string, string>} */
  const LABELS = {
    connecting: "Connecting",
    connected: "Connected",
    reconnecting: "Connection lost, reconnecting",
    disconnected: "Disconnected",
  };

  /**
   * @param {CustomEvent<{ state: string }>} e
   */
  function handleConnectionChange(e) {
    /** @type {HTMLElement | null} */
    const connectionStatus = document.querySelector(".connection-status");

    if (!connectionStatus) {
      console.error("Could not find the connection status");

      return;
    }

    const state = e.detail.state;

    if (!(state in LABELS)) {
      return;
    }

    connectionStatus.dataset.state = state;
    connectionStatus.textContent = LABELS[state];
  }

  globalThis.addEventListener("gofutz:connection", handleConnectionChange);
})();
