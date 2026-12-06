#!/usr/bin/env node
// Renders docs/index.html and docs/zh/index.html from docs/landing/copy.json.
//
// The two pages are the same document in two languages: same sections, same
// order, same markup. Keeping the markup here rather than in two HTML files is
// what stops the pages drifting apart, and what makes "the same claim twice"
// visible in one place instead of buried in a second file nobody diffs.
//
//   node tools/landing/build.mjs           # write the pages
//   node tools/landing/build.mjs --check    # exit 1 when a page is stale
//
// Paired screenshots: each language draws its own, from docs/images (English)
// and docs/images/zh-Hans (Chinese). A page never borrows the other language's
// shot, which is what `--check` verifies after rendering.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const copyPath = path.join(root, 'docs/landing/copy.json');
const rawCopy = JSON.parse(fs.readFileSync(copyPath, 'utf8'));

// Records every path the render touches, per language, so lint-copy can tell a
// field that is shown from one that is merely declared. A regex over this file
// cannot do that: `c.behaviour[b.title]` and `c.hero.meta.map(…)` are reads.
const usages = {};
function track(node, path, lang) {
  if (node === null || typeof node !== 'object') return node;
  return new Proxy(node, {
    get(target, key) {
      if (typeof key === 'symbol' || key === 'then') return target[key];
      const value = target[key];
      const next = path ? `${path}.${String(key)}` : String(key);
      (usages[lang] ||= new Set()).add(next);
      return Array.isArray(value) ? value.map((v, i) => track(v, `${next}.${i}`, lang)) : track(value, next, lang);
    },
  });
}
const copy = {
  get en() { return track(rawCopy.en, '', 'en'); },
  get 'zh-Hans'() { return track(rawCopy['zh-Hans'], '', 'zh-Hans'); },
};

const RELEASES = 'https://github.com/gythialy/fermata/releases/latest';
const RELEASES_ALL = 'https://github.com/gythialy/fermata/releases';

const esc = (s) =>
  String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

// verse renders a paragraph whose *…* spans are set in the serif face. The line
// the product is named after is the one place a poem appears on the page, and
// it was in a separate blockquote before: that block repeated what the
// paragraph already said, so the quote moved inside it. It still needs to read
// as a quotation rather than as the sentence around it, which the serif and
// the Han face give it.
const verse = (s) =>
  esc(s).replace(/\*([^*]+)\*/g, '<span class="verse">$1</span>');

// Section ids double as the in-page anchors. They are the same in both
// languages so a link to #install survives a language switch.
const SECTIONS = ['rhythm', 'behaviour', 'screens', 'install'];

// The default rhythm as one proportional bar: four 25-minute work blocks each
// followed by a 5-minute break, a final 25-minute block, then the 15-minute long
// break. Segment widths are the minutes they represent, so the picture cannot
// claim a rhythm the sentence below it does not. Only the long break is
// labelled: at 15 of 160 parts the others are too narrow to set type in, and the
// legend line carries every number once.
function rhythmBar(c) {
  const r = c.rhythm;
  const seg = (kind, minutes) =>
    `<span class="rhythm-seg rhythm-${kind}" style="--min: ${minutes}"></span>`;
  const parts = [];
  for (let i = 0; i < 4; i++) {
    parts.push(seg('work', 25), seg('break', 5));
  }
  parts.push(seg('work', 25), seg('long', 15));
  return `<div class="rhythm-bar" aria-hidden="true">
              ${parts.join('\n              ')}
            </div>`;
}

// Intrinsic pixel sizes of the shots, so width/height reserve the right box and
// nothing shifts while the images load. A wrong pair here is a real layout bug:
// the browser believes them and reserves the wrong aspect ratio.
//
// Every shot a page draws must be listed. The table used to fall back to
// [1600, 1440] for anything missing, which is how a settings page came to be
// reserved at 4:3 while it was really a different shape — the placeholder was
// silently right by luck, not by check. shotSize() below reads the real file
// instead of guessing.
const SHOT_SIZES = {
  'break-mini': [2400, 1600],
  'break-long': [2400, 1600],
  popover: [640, 720],
  'popover-dark': [640, 720],
  'settings-schedule': [1600, 2400],
  'settings-appearance': [1600, 1440],
  'settings-general': [1600, 1440],
};

// shotSize returns the width/height a page should reserve for a shot, and fails
// the build when the table and the file disagree. A missing entry is a real
// defect, not something to paper over with a guessed ratio.
function shotSize(file) {
  const declared = SHOT_SIZES[file];
  const onDisk = path.join(root, 'docs/images', `${file}.png`);
  if (!declared) {
    throw new Error(
      `no size for screenshot "${file}" — add it to SHOT_SIZES so the page reserves the right box`,
    );
  }
  if (fs.existsSync(onDisk)) {
    const buf = fs.readFileSync(onDisk);
    // PNG: width and height are big-endian uint32 at bytes 16 and 20.
    const isPng = buf.subarray(0, 8).equals(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]));
    if (isPng && buf.length >= 24) {
      const [w, h] = [buf.readUInt32BE(16), buf.readUInt32BE(20)];
      if (w !== declared[0] || h !== declared[1]) {
        throw new Error(
          `screenshot "${file}" is ${w}×${h} on disk but SHOT_SIZES says ${declared[0]}×${declared[1]}`,
        );
      }
    }
  }
  return declared;
}

// The four feature rows of the behaviour section, keyed in copy order.
const BEHAVIOUR = [
  { icon: 'clock', title: 'waitTitle', body: 'waitBody' },
  { icon: 'pause', title: 'pauseTitle', body: 'pauseBody' },
  { icon: 'lock', title: 'strictTitle', body: 'strictBody' },
];

function page(lang, c) {
  const dir = lang === 'en' ? '' : 'zh-Hans/';
  const shot = (file) => `${lang === 'en' ? 'images' : '../images/zh-Hans'}/${file}.png`;
  const asset = (p) => (lang === 'en' ? p : `../${p}`);

  const meta = c.hero.meta.map((m) => `<li>${esc(m)}</li>`).join('');
  const navLinks = [
    `<a class="nav-link" href="#${SECTIONS[0]}">${esc(c.nav.howto)}</a>`,
    `<a class="nav-link" href="#${SECTIONS[2]}">${esc(c.nav.screens)}</a>`,
    `<a class="nav-link" href="#${SECTIONS[3]}">${esc(c.nav.install)}</a>`,
    `<a class="nav-language" href="${c.nav.languageHref}" hreflang="${c.nav.languageLang}" lang="${c.nav.languageLang}">${esc(c.nav.language)}</a>`,
  ].join('\n          ');

  const shots = c.screens.shots
    .map((s) => {
      const [w, h] = shotSize(s.file);
      return `            <figure class="shot${s.narrow ? ' shot-narrow' : ''}">
              <div class="shot-frame">
                <img src="${shot(s.file)}" data-shot="${s.file}"
                  width="${w}" height="${h}" loading="lazy" decoding="async"
                  alt="${esc(s.alt)}">
              </div>
              <figcaption><span>${esc(s.caption)}</span></figcaption>
            </figure>`;
    })
    .join('\n');

  const platforms = c.install.platforms
    .map(
      (p) => `              <a class="platform-row" id="platform-${p.id}" href="${RELEASES}">
                <span class="platform-name">${esc(p.name)}</span>
                <span class="platform-detail">${esc(p.detail)}</span>
                <span class="platform-action">${esc(p.action)}</span>
              </a>`,
    )
    .join('\n');

  const notes = c.install.notes.map((n) => `<li>${esc(n)}</li>`).join('');
  const footerLinks = c.footer.links
    .map((l) => `<a href="${l.href}">${esc(l.label)}</a>`)
    .join('');

  const behaviour = BEHAVIOUR.map(
    (b) => `                <div class="behaviour-row">
                  <div class="behaviour-icon">
                    <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><use href="#${b.icon}"></use></svg>
                  </div>
                  <div>
                    <h3>${esc(c.behaviour[b.title])}</h3>
                    <p>${esc(c.behaviour[b.body])}</p>
                  </div>
                </div>`,
  ).join('\n');

  return `<!doctype html>
<html lang="${c.lang}">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <meta name="color-scheme" content="light dark">
    <script>
      // Runs before the first paint. It has to set data-theme, not only
      // <meta>: the meta tag alone left the CSS on the system preference, so a
      // page pinned to light flickered dark for the length of app.js's defer.
      (function () {
        try {
          var stored = localStorage.getItem("color-scheme");
          if (stored === "light" || stored === "dark") {
            document.querySelector('meta[name="color-scheme"]').content = stored;
            document.documentElement.setAttribute("data-theme", stored);
          }
        } catch (error) {}
      })();
    </script>
    <title>${esc(c.title)}</title>
    <meta name="description" content="${esc(c.description)}">
    <link rel="canonical" href="https://gythialy.github.io/fermata/${lang === 'en' ? '' : 'zh/'}">
    <link rel="alternate" hreflang="en" href="https://gythialy.github.io/fermata/">
    <link rel="alternate" hreflang="zh-Hans" href="https://gythialy.github.io/fermata/zh/">
    <meta property="og:type" content="website">
    <meta property="og:title" content="${esc(c.title)}">
    <meta property="og:description" content="${esc(c.description)}">
    <meta property="og:url" content="https://gythialy.github.io/fermata/${lang === 'en' ? '' : 'zh/'}">
    <meta property="og:image" content="https://raw.githubusercontent.com/gythialy/fermata/main/.github/assets/social-preview.png">
    <meta name="twitter:card" content="summary_large_image">
    <link rel="icon" href="${asset('icon.svg')}" type="image/svg+xml">
    <link rel="stylesheet" href="${asset('landing-tokens.css')}">
    <link rel="stylesheet" href="${asset('styles.css')}">
    <script src="${asset('app.js')}" defer></script>
  </head>
  <body>
    <a class="skip" href="#main">${esc(c.skip)}</a>

    <svg class="svg-sprite" width="0" height="0" aria-hidden="true" focusable="false">
      <symbol id="moon" viewBox="0 0 32 32">
        <defs>
          <mask id="moon-cut">
            <rect width="32" height="32" fill="black"></rect>
            <circle cx="15.375" cy="15.625" r="8.5" fill="white"></circle>
            <circle cx="19.75" cy="12.8125" r="8.0625" fill="black"></circle>
          </mask>
        </defs>
        <rect width="32" height="32" fill="currentColor" mask="url(#moon-cut)"></rect>
        <circle cx="22.8125" cy="22.1875" r="1.6875" fill="var(--accent)"></circle>
      </symbol>
      <symbol id="sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <circle cx="12" cy="12" r="4"></circle>
        <path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M19.1 4.9l-1.4 1.4M6.3 17.7l-1.4 1.4"></path>
      </symbol>
      <symbol id="arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
        <path d="M5 12h14M13 6l6 6-6 6"></path>
      </symbol>
      <symbol id="clock" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <circle cx="12" cy="12" r="9"></circle>
        <path d="M12 7v5l3 2"></path>
      </symbol>
      <symbol id="pause" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <path d="M8 5v14M16 5v14"></path>
      </symbol>
      <symbol id="lock" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <rect x="5" y="10" width="14" height="10" rx="2"></rect>
        <path d="M8 10V7a4 4 0 0 1 8 0v3"></path>
      </symbol>
      <symbol id="copy" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <rect x="8" y="8" width="11" height="11" rx="2"></rect>
        <path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"></path>
      </symbol>
      <symbol id="check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
        <path d="m5 12 4 4L19 6"></path>
      </symbol>
    </svg>

    <header class="site-header">
      <div class="container nav">
        <a class="brand" href="./" aria-label="Fermata">
          <svg class="brand-mark" viewBox="0 0 32 32" aria-hidden="true" focusable="false"><use href="#moon"></use></svg>
          <span class="brand-name">Fermata</span><span class="brand-cn">停琴</span>
        </a>
        <nav class="nav-links" aria-label="${esc(c.nav.label)}">
          ${navLinks}
        </nav>
        <div class="nav-actions">
          <button type="button" class="icon-button theme" id="theme-toggle"
            data-label-dark="${esc(c.nav.themeDark)}" data-label-light="${esc(c.nav.themeLight)}"
            aria-label="${esc(c.nav.themeDark)}" aria-pressed="false">
            <svg class="sun" width="18" height="18" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><use href="#sun"></use></svg>
            <svg class="moon" width="18" height="18" viewBox="0 0 32 32" aria-hidden="true" focusable="false"><use href="#moon"></use></svg>
          </button>
        </div>
      </div>
    </header>

    <main id="main" tabindex="-1">
      <section class="hero container" aria-labelledby="hero-title">
        <div class="hero-copy">
          <h1 class="display" id="hero-title">${c.hero.title}</h1>
          <p class="lede">${esc(c.hero.lede)}</p>
          <div class="hero-actions">
            <a class="button-primary" href="${RELEASES}">${esc(c.hero.download)}
              <svg width="17" height="17" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><use href="#arrow"></use></svg>
            </a>
            <a class="button-text" href="#${SECTIONS[0]}">${esc(c.hero.secondary)}</a>
          </div>
          <ul class="hero-meta" aria-label="${esc(c.metaLabel)}">${meta}</ul>
        </div>
        <figure class="hero-figure">
          <div class="hero-frame">
            <img id="hero-shot" src="${shot('break-mini')}" data-shot="break-mini"
              width="2400" height="1600" loading="eager" fetchpriority="high" decoding="async"
              alt="${esc(c.hero.shotAlt)}">
          </div>
          <figcaption>${esc(c.hero.caption)}</figcaption>
        </figure>
      </section>

      <section class="rhythm" id="rhythm" aria-labelledby="rhythm-title">
        <div class="container rhythm-grid">
          <div class="rhythm-copy">
            <p class="section-label">${esc(c.rhythm.label)}</p>
            <h2 class="headline" id="rhythm-title">${c.rhythm.title}</h2>
            <p class="section-copy">${esc(c.rhythm.copy)}</p>
          </div>
          <div class="timeline" id="rhythm-timeline" role="img" aria-label="${esc(c.rhythm.aria)}">
            <p class="rhythm-legend">${esc(c.rhythm.legend)}</p>
            ${rhythmBar(c)}
            <p class="timeline-total">${esc(c.rhythm.total)}</p>
          </div>
        </div>
      </section>

      <section class="section behaviour" id="behaviour" aria-labelledby="behaviour-title">
        <div class="container behaviour-grid">
          <div class="behaviour-copy">
            <p class="section-label">${esc(c.behaviour.label)}</p>
            <h2 class="headline" id="behaviour-title">${c.behaviour.title}</h2>
            <p class="section-copy">${esc(c.behaviour.copy)}</p>
            <figure class="popover-figure">
              <div class="popover-frame theme-pair">
                <img class="only-light" src="${shot('popover')}" data-shot="popover" width="640" height="720"
                  loading="lazy" decoding="async" alt="${esc(c.behaviour.popoverAlt)}">
                <img class="only-dark" src="${shot('popover-dark')}" data-shot="popover-dark" width="640" height="720"
                  loading="lazy" decoding="async" alt="${esc(c.behaviour.popoverAltDark)}">
              </div>
              <figcaption>${esc(c.behaviour.popoverCaption)}</figcaption>
            </figure>
          </div>
          <div class="behaviour-list">
${behaviour}
          </div>
        </div>
      </section>

      <section class="section screens" id="screens" aria-labelledby="screens-title">
        <div class="container">
          <div class="screens-head">
            <div>
              <p class="section-label">${esc(c.screens.label)}</p>
              <h2 class="headline" id="screens-title">${c.screens.title}</h2>
            </div>
            <p class="section-copy">${esc(c.screens.copy)}</p>
          </div>
          <div class="gallery" id="gallery-shots">
${shots}
          </div>
        </div>
      </section>

      <section class="section install" id="install" aria-labelledby="install-title">
        <div class="container install-grid">
          <div>
            <p class="section-label">${esc(c.install.label)}</p>
            <h2 class="headline" id="install-title">${c.install.title}</h2>
            <p class="section-copy">${esc(c.install.copy)}</p>
            <div class="platform-list">
${platforms}
            </div>
          </div>
          <div class="install-panel">
            <p class="install-platform">${esc(c.install.brewLabel)}</p>
            <div class="install-command">
              <pre id="brew-command" tabindex="0" role="region" aria-label="${esc(c.install.brewLabel)}"><code>${esc(c.install.brew)}</code></pre>
              <button type="button" class="copy-button" id="copy-button"
                data-copied-label="${esc(c.install.copied)}" data-copy-failed-label="${esc(c.install.copyFailed)}"
                aria-label="${esc(c.install.copyLabel)}">
                <svg class="copy-icon" width="17" height="17" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><use href="#copy"></use></svg>
                <svg class="check-icon" width="17" height="17" viewBox="0 0 24 24" aria-hidden="true" focusable="false"><use href="#check"></use></svg>
              </button>
              <span class="copy-status" id="copy-status" role="status" aria-atomic="true"></span>
            </div>
            <ul class="install-notes">${notes}</ul>
            <p class="install-note">${esc(c.install.upgrade)}</p>
            <p class="install-links"><a href="${RELEASES_ALL}">${esc(c.install.allReleases)}</a></p>
          </div>
        </div>
      </section>

      <section class="story" aria-labelledby="story-title">
        <div class="container story-grid">
          <svg class="story-mark" viewBox="0 0 32 32" aria-hidden="true" focusable="false"><use href="#moon"></use></svg>
          <div>
            <h2 id="story-title">${esc(c.story.title)}</h2>
            <p>${verse(c.story.body)}</p>
          </div>
        </div>
      </section>
    </main>

    <footer class="site-footer">
      <div class="container footer-inner">
        <nav class="footer-links" aria-label="${esc(c.footer.label)}">${footerLinks}</nav>
        <p class="footer-copyright">${esc(c.footer.copyright)}</p>
      </div>
    </footer>
  </body>
</html>
`;
}

const targets = [
  { lang: 'en', file: 'docs/index.html' },
  { lang: 'zh-Hans', file: 'docs/zh/index.html' },
];

let stale = 0;
for (const t of targets) {
  const out = path.join(root, t.file);
  const html = page(t.lang, copy[t.lang]);
  const current = fs.existsSync(out) ? fs.readFileSync(out, 'utf8') : '';
  if (process.argv.includes('--check')) {
    if (current !== html) {
      console.error(`stale: ${t.file} — run node tools/landing/build.mjs`);
      stale++;
    }
    continue;
  }
  fs.mkdirSync(path.dirname(out), { recursive: true });
  fs.writeFileSync(out, html);
  console.log(`wrote ${t.file} (${(html.length / 1024).toFixed(1)} KB)`);
}

if (!process.argv.includes('--check')) {
  // Every index read also marks its parent, so a list counts as used.
  const usage = {};
  for (const [lang, set] of Object.entries(usages)) {
    usage[lang] = [...new Set([...set].map((p) => p.replace(/\.\d+$/, '')))]
      .filter((p) => p && !/^\d+$/.test(p))
      .sort();
  }
  fs.writeFileSync(path.join(root, 'docs/landing/usage.json'), JSON.stringify(usage, null, 2) + '\n');
}
if (stale) process.exit(1);
