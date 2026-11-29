(function () {
  var root = document.documentElement;
  var schemeMeta = document.querySelector('meta[name="color-scheme"]');
  var systemScheme = window.matchMedia("(prefers-color-scheme: dark)");
  var override = null;

  function storedTheme() {
    try {
      var stored = localStorage.getItem("color-scheme");
      return stored === "light" || stored === "dark" ? stored : null;
    } catch (error) {
      return null;
    }
  }

  function systemTheme() {
    return systemScheme.matches ? "dark" : "light";
  }

  function labelThemes() {
    var dark = root.dataset.theme === "dark";
    document.querySelectorAll("[data-theme-toggle]").forEach(function (button) {
      var label = dark ? button.dataset.labelLight : button.dataset.labelDark;
      if (label) button.setAttribute("aria-label", label);
      button.setAttribute("aria-pressed", String(dark));
    });
  }

  function renderTheme() {
    root.dataset.theme = override || systemTheme();
    if (schemeMeta) schemeMeta.content = override || "light dark";
    labelThemes();
  }

  function systemChanged() {
    if (!override) renderTheme();
  }

  function watchSystem() {
    if (override) {
      if (systemScheme.removeEventListener)
        systemScheme.removeEventListener("change", systemChanged);
      else if (systemScheme.removeListener)
        systemScheme.removeListener(systemChanged);
    } else {
      if (systemScheme.addEventListener)
        systemScheme.addEventListener("change", systemChanged);
      else if (systemScheme.addListener)
        systemScheme.addListener(systemChanged);
    }
  }

  function applyTheme(nextOverride) {
    override = nextOverride;
    renderTheme();
    watchSystem();
  }

  document.querySelectorAll("[data-theme-toggle]").forEach(function (button) {
    button.addEventListener("click", function () {
      var target = root.dataset.theme === "dark" ? "light" : "dark";
      var nextOverride = target === systemTheme() ? null : target;
      try {
        if (nextOverride) localStorage.setItem("color-scheme", nextOverride);
        else localStorage.removeItem("color-scheme");
      } catch (error) {
        /* The control still works for this page when storage is unavailable. */
      }
      applyTheme(nextOverride);
    });
  });

  window.addEventListener("storage", function (event) {
    if (event.key === "color-scheme" || event.key === null)
      applyTheme(storedTheme());
  });

  applyTheme(storedTheme());

  var copyTimers = new WeakMap();
  var lastCopyMessage = "";

  function reportCopy(button, copied) {
    var status = button.nextElementSibling;
    var message = copied
      ? button.getAttribute("data-copied-label") || "Copied"
      : button.getAttribute("data-copy-failed-label") || "Copy failed";
    if (message === lastCopyMessage) message += "\u00a0";
    lastCopyMessage = message;

    clearTimeout(copyTimers.get(button));
    button.removeAttribute("data-copied");
    button.removeAttribute("data-failed");
    button.setAttribute(copied ? "data-copied" : "data-failed", "");
    if (status) {
      status.textContent = "";
      requestAnimationFrame(function () {
        status.textContent = message;
      });
    }
    copyTimers.set(
      button,
      setTimeout(function () {
        button.removeAttribute("data-copied");
        button.removeAttribute("data-failed");
        if (status) status.textContent = "";
      }, 2000),
    );
  }

  function legacyCopy(text) {
    var previousFocus = document.activeElement;
    var area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.cssText = "position:fixed;inset-block-start:0;opacity:0";
    document.body.appendChild(area);
    area.select();
    try {
      return document.execCommand("copy");
    } finally {
      area.remove();
      if (previousFocus && previousFocus.focus)
        previousFocus.focus({ preventScroll: true });
    }
  }

  async function copyCommand(button, target) {
    if (!target) {
      reportCopy(button, false);
      return;
    }
    var text = target.innerText.trim();
    if (!text) {
      reportCopy(button, false);
      return;
    }
    try {
      if (!navigator.clipboard || !navigator.clipboard.writeText)
        throw new Error("Clipboard unavailable");
      await navigator.clipboard.writeText(text);
      reportCopy(button, true);
    } catch (error) {
      try {
        reportCopy(button, legacyCopy(text));
      } catch (fallbackError) {
        reportCopy(button, false);
      }
    }
  }

  document.addEventListener(
    "command",
    function (event) {
      if (event.command !== "--copy" || !event.source) return;
      var button = event.source.closest("button[command='--copy']");
      if (!button) return;
      copyCommand(
        button,
        document.getElementById(button.getAttribute("commandfor")),
      );
    },
    true,
  );

  if (!("CommandEvent" in window)) {
    document.addEventListener("click", function (event) {
      if (event.defaultPrevented || !event.target.closest) return;
      var button = event.target.closest("button[command='--copy']");
      if (!button) return;
      copyCommand(
        button,
        document.getElementById(button.getAttribute("commandfor")),
      );
    });
  }
})();
