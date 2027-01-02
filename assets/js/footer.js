"use strict";

(() => {
  /**
   * Only the lines that contain this text, in lower case, are shown. An empty
   * query shows every line.
   */
  let searchQuery = "";

  function handleGofutzUpdates() {
    renderFooterOutput();
  }

  function renderFooterOutput() {
    /** @type {HTMLPreElement | null} */
    const footerOutput = document.querySelector(".footer__output");

    if (!footerOutput) {
      console.error("Could not find footer output");

      return;
    }

    /** @type {HTMLElement | null} */
    const footer = footerOutput.parentElement;

    if (!footer) {
      console.error("Could not find footer");

      return;
    }

    globalThis.testData.output = globalThis.testData.output
      .map((line) => {
        if (line.startsWith("{") && line.endsWith("}")) {
          try {
            const json = JSON.parse(line);

            if (!("Output" in json)) {
              return "";
            }

            return json.Output.replace(/\n$/, "");
          } catch (error) {
            console.warn("Could not parse line:", line);
            console.warn("Error:", error);

            return "";
          }
        }

        return line;
      })
      .filter((line) => line !== "");

    const visibleLines = globalThis.testData.output.filter((line) =>
      line.toLowerCase().includes(searchQuery),
    );

    const scrollThreshold = 10;
    const scrollPos = footer.scrollTop + footer.clientHeight;
    const shouldScroll = scrollPos >= footer.scrollHeight - scrollThreshold;

    footerOutput.innerText = visibleLines.join("\n");

    if (shouldScroll) {
      footer.scrollTop = footer.scrollHeight;
    }
  }

  function initOutputControls() {
    /** @type {HTMLElement | null} */
    const footer = document.querySelector(".footer");
    /** @type {HTMLInputElement | null} */
    const searchInput = document.querySelector(".footer__search");
    /** @type {HTMLButtonElement | null} */
    const wrapButton = document.querySelector(".footer__btn--wrap");
    /** @type {HTMLButtonElement | null} */
    const clearButton = document.querySelector(".footer__btn--clear");

    if (!footer || !searchInput || !wrapButton || !clearButton) {
      console.error("Could not find the output controls");

      return;
    }

    searchInput.addEventListener("input", () => {
      searchQuery = searchInput.value.toLowerCase();
      renderFooterOutput();
    });

    wrapButton.addEventListener("click", () => {
      const isWrapping = footer.dataset.wrap !== "off";

      footer.dataset.wrap = isWrapping ? "off" : "on";
      wrapButton.setAttribute("aria-pressed", String(!isWrapping));
    });

    // The server empties the buffer and sends it back to every page, so the
    // output clears on all of them.
    clearButton.addEventListener("click", () => {
      globalThis.dispatchEvent(new CustomEvent("gofutz:clear-output"));
    });
  }

  initOutputControls();

  globalThis.addEventListener("gofutz:init", handleGofutzUpdates);
  globalThis.addEventListener("gofutz:output", handleGofutzUpdates);
})();
