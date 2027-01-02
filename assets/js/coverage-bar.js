"use strict";

(() => {
  function handleGofutzUpdates() {
    renderCoverage();
    renderThreshold();
  }

  function renderCoverage() {
    /** @type {HTMLDivElement | null} */
    const coveredContainer = document.querySelector(".covered");

    if (!coveredContainer) {
      console.error("Could not find covered container");

      return;
    }

    if (globalThis.testData.coverage >= 0) {
      coveredContainer.style.width = `${globalThis.testData.coverage}%`;
    }
  }

  /**
   * Places the marker for the coverage threshold on the bar. The marker is
   * hidden when there is no threshold.
   */
  function renderThreshold() {
    /** @type {HTMLDivElement | null} */
    const marker = document.querySelector(".coverage-bar__threshold");

    if (!marker) {
      console.error("Could not find the coverage threshold marker");

      return;
    }

    const threshold = globalThis.testData.threshold;

    if (!(threshold > 0)) {
      marker.hidden = true;

      return;
    }

    marker.hidden = false;
    marker.style.left = `${threshold}%`;
    marker.title = `Coverage threshold: ${threshold}%`;
  }

  globalThis.addEventListener("gofutz:init", handleGofutzUpdates);
  globalThis.addEventListener("gofutz:update", handleGofutzUpdates);
})();
