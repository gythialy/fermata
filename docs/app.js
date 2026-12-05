// Landing page behaviour: the theme override and the install command's copy
// button. Everything else on the page works without JavaScript.
//
// The theme is stored as an override only when it differs from the system
// preference; when the two agree again the entry is removed, so the page goes
// back to following the OS instead of being silently pinned to a value the
// person happened to reach. `<meta name="color-scheme">` is the state, and the
// CSS maps it back to `color-scheme` — the meta is only a presentational hint,
// so updating it without the matching CSS rule would do nothing.
(function () {
  var root = document.documentElement;
  var meta = document.querySelector('meta[name="color-scheme"]');
  var system = window.matchMedia('(prefers-color-scheme: dark)');

  function stored() {
    try {
      var v = localStorage.getItem('color-scheme');
      return v === 'light' || v === 'dark' ? v : null;
    } catch (e) {
      return null;
    }
  }

  function systemValue() {
    return system.matches ? 'dark' : 'light';
  }

  function rendered() {
    return meta && (meta.content === 'light' || meta.content === 'dark')
      ? meta.content
      : systemValue();
  }

  function paint() {
    var dark = rendered() === 'dark';
    // The attribute is what the CSS selectors and the screenshots key off; the
    // meta stays the single source so both agree.
    root.dataset.theme = dark ? 'dark' : 'light';
    document.querySelectorAll('[data-theme-toggle], #theme-toggle').forEach(function (b) {
      var label = dark ? b.dataset.labelLight : b.dataset.labelDark;
      if (label) b.setAttribute('aria-label', label);
      b.setAttribute('aria-pressed', String(dark));
    });
  }

  function apply(value) {
    if (meta) meta.content = value === 'system' ? 'light dark' : value;
    paint();
  }

  var button = document.getElementById('theme-toggle');
  if (button) {
    button.addEventListener('click', function () {
      var next = rendered() === 'dark' ? 'light' : 'dark';
      var target = next === systemValue() ? 'system' : next;
      try {
        if (target === 'system') localStorage.removeItem('color-scheme');
        else localStorage.setItem('color-scheme', target);
      } catch (e) {}
      apply(target);
    });
  }

  // Another tab may change the stored override. Re-read it rather than trusting
  // this tab's copy, so two open pages end up on the same scheme.
  window.addEventListener('storage', function (e) {
    if (e.key === 'color-scheme') apply(stored() || 'system');
  });

  system.addEventListener('change', function () {
    if (!stored()) apply('system');
  });

  paint();

  // Copy button: `navigator.clipboard` needs a secure context, which the
  // published site has but a local file:// preview does not. Fall back to a
  // selection + execCommand so the button is never dead, and always report the
  // outcome in #copy-status rather than leaving the person guessing.
  var copy = document.getElementById('copy-button');
  var status = document.getElementById('copy-status');
  var command = document.getElementById('brew-command');
  if (copy && status && command) {
    var reset;
    var say = function (text, copied) {
      status.textContent = text;
      if (copied) copy.setAttribute('data-copied', 'true');
      else copy.removeAttribute('data-copied');
      clearTimeout(reset);
      reset = setTimeout(function () {
        status.textContent = '';
        copy.removeAttribute('data-copied');
      }, 2400);
    };

    copy.addEventListener('click', function () {
      var text = command.textContent.trim();
      var done = function () {
        say(copy.dataset.copiedLabel || 'Copied', true);
      };
      var failed = function () {
        say(copy.dataset.copyFailedLabel || 'Copy failed', false);
      };

      if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(text).then(done, failed);
        return;
      }

      var range = document.createRange();
      range.selectNodeContents(command);
      var selection = window.getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      try {
        document.execCommand('copy') ? done() : failed();
      } catch (e) {
        failed();
      }
      selection.removeAllRanges();
    });
  }
})();
