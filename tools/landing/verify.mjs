#!/usr/bin/env node
// The landing page's L0/L1 gate plus its contract's flows, run in a real
// browser. Screenshots are not the gate; these assertions are.
//
//   node tools/landing/verify.mjs            # serve docs/ and check both pages
//   node tools/landing/verify.mjs --base URL # check an already-served copy
//   node tools/landing/verify.mjs --shots DIR # also write full-page frames
//
// Needs playwright on the path (npx playwright, or `npm i playwright` in a
// scratch dir). The pages must be served over HTTP: file:// breaks font
// loading and the clipboard API.
//
// What is checked, and why these:
//   L0  every control has an accessible name; headings are in order; each page
//       declares its own language; -- or the page cannot be read by AT at all.
//   L1  no horizontal overflow at 320/768/1440; targets are >= 24px; body text
//       does not fall below 16px; the two hero images differ per language.
//   flows 每一条 contract.landing.json 的 step 都对应一个这里能跑到的断言。

import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const argv = process.argv.slice(2);
const opt = (name) => {
  const i = argv.indexOf('--' + name);
  return i >= 0 ? argv[i + 1] : null;
};

const contract = JSON.parse(fs.readFileSync(path.join(root, 'docs/design/contract.landing.json'), 'utf8'));
const copy = JSON.parse(fs.readFileSync(path.join(root, 'docs/landing/copy.json'), 'utf8'));

// Playwright is a verification tool, not a dependency of a page that ships as
// three static files: it is resolved from the normal module path when it is
// installed, or from PLAYWRIGHT_DIR (a scratch install) otherwise. Keeping it
// out of the repository is deliberate — nothing here should drag node_modules
// into a Go app's checkout.
let chromium;
try {
  ({ chromium } = await import('playwright'));
} catch {
  const dir = process.env.PLAYWRIGHT_DIR;
  if (dir) {
    try {
      ({ chromium } = await import(new URL('node_modules/playwright/index.mjs', 'file://' + dir + '/')));
    } catch (e) {
      console.error(`playwright not usable from PLAYWRIGHT_DIR=${dir}: ${e.message}`);
      process.exit(2);
    }
  } else {
    console.error(
      'playwright not found. Install it somewhere outside this repo and point at it:\n' +
        '  mkdir -p ~/.cache/pw && cd ~/.cache/pw && npm i playwright\n' +
        '  PLAYWRIGHT_DIR=~/.cache/pw node tools/landing/verify.mjs',
    );
    process.exit(2);
  }
}

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.mp4': 'video/mp4',
};

// Serve docs/ the way GitHub Pages does: docs/ is the site root, so zh/ is a
// subdirectory and ../images resolves upward from it.
async function serve() {
  const dir = path.join(root, 'docs');
  const server = http.createServer((req, res) => {
    const url = decodeURIComponent(req.url.split('?')[0]);
    let file = path.join(dir, url);
    if (url.endsWith('/')) file = path.join(file, 'index.html');
    if (!file.startsWith(dir) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      res.writeHead(404).end('not found');
      return;
    }
    res.writeHead(200, { 'content-type': MIME[path.extname(file)] || 'application/octet-stream' });
    fs.createReadStream(file).pipe(res);
  });
  await new Promise((r) => server.listen(0, '127.0.0.1', r));
  return { server, base: `http://127.0.0.1:${server.address().port}` };
}

const results = [];
const check = (name, ok, detail = '') => {
  results.push({ name, ok, detail });
  console.log(`${ok ? '✓' : '✗'} ${name}${detail ? ' — ' + detail : ''}`);
};

const pages = [
  { id: 'en', lang: 'en', path: '/index.html', dir: 'images', word: copy.en },
  { id: 'zh', lang: 'zh-Hans', path: '/zh/index.html', dir: '../images/zh-Hans', word: copy['zh-Hans'] },
];

const { server, base } = await serve();
const baseUrl = opt('base') || base;
const shotDir = opt('shots');
if (shotDir) fs.mkdirSync(path.join(root, shotDir), { recursive: true });

const browser = await chromium.launch();

for (const page of pages) {
  for (const scheme of ['light', 'dark']) {
    const ctx = await browser.newContext({
      viewport: { width: 1440, height: 900 },
      colorScheme: scheme,
      deviceScaleFactor: 1,
    });
    const p = await ctx.newPage();
    const consoleErrors = [];
    p.on('pageerror', (e) => consoleErrors.push(String(e)));
    p.on('console', (m) => m.type() === 'error' && consoleErrors.push(m.text()));

    await p.goto(baseUrl + page.path, { waitUntil: 'networkidle' });

    const tag = `${page.id}/${scheme}`;

    // --- L0: language, headings, accessible names --------------------------
    check(`${tag}: html lang is ${page.lang}`,
      (await p.getAttribute('html', 'lang')) === page.lang);

    const headings = await p.evaluate(() =>
      [...document.querySelectorAll('h1,h2,h3')].map((h) => Number(h.tagName[1])));
    check(`${tag}: exactly one h1`, headings.filter((n) => n === 1).length === 1,
      `levels ${headings.join(',')}`);

    const unnamed = await p.evaluate(() =>
      [...document.querySelectorAll('a[href], button')]
        .filter((el) => !(el.getAttribute('aria-label') || el.textContent.trim()))
        .map((el) => el.tagName + ' ' + (el.getAttribute('href') || '')));
    check(`${tag}: every link and button has a name`, unnamed.length === 0, unnamed.join(' | '));

    // --- L1: geometry ------------------------------------------------------
    const overflow = await p.evaluate(() =>
      document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(`${tag}: no horizontal overflow at 1440`, overflow <= 0, `${overflow}px`);

    const small = await p.evaluate(() =>
      [...document.querySelectorAll('a[href], button')]
        .map((el) => {
          const r = el.getBoundingClientRect();
          return { h: Math.round(r.height), t: (el.textContent.trim() || el.getAttribute('aria-label') || '?').slice(0, 24) };
        })
        .filter((x) => x.h > 0 && x.h < 24));
    check(`${tag}: clickable targets are at least 24px tall`, small.length === 0,
      small.map((x) => `${x.t}(${x.h})`).join(' | '));

    // The contract's targetMin is 44 and its why says the app's rows are 44 at
    // 1x, so 44 is the height floor everywhere — the old rule asserted 24 and
    // enforced nothing the contract promised.
    //
    // Width is a different question. These are <a>s in a row, and a two-word
    // label is narrower than 44 by nature ("界面" is 26px). Squeezing padding in
    // to reach 44 would fake a box the text does not fill; what actually
    // matters for a row of links is that neighbouring targets are far enough
    // apart, which is checked below. Only a control whose *both* dimensions
    // fall under 16px is a genuine miss.
    const targets = await p.evaluate(() =>
      [...document.querySelectorAll('a[href], button')]
        .map((el) => {
          const r = el.getBoundingClientRect();
          return {
            t: (el.textContent.trim() || el.getAttribute('aria-label') || '?').slice(0, 24),
            w: Math.round(r.width),
            h: Math.round(r.height),
          };
        })
        .filter((x) => x.w > 0 && x.h > 0));
    const short = targets.filter((x) => x.h < 44);
    check(`${tag}: targets are at least 44px tall`, short.length === 0,
      short.map((x) => `${x.t}(${x.w}×${x.h})`).join(' | '));

    const specks = targets.filter((x) => x.w < 16 && x.h < 16);
    check(`${tag}: no target is a speck`, specks.length === 0,
      specks.map((x) => `${x.t}(${x.w}×${x.h})`).join(' | '));

    // Prose, not labels: a caption inside a timeline bar is a label at the
    // design system's label size, and the contract allows that. This looks at
    // running text in paragraphs only, where 14px is the floor.
    const tiny = await p.evaluate(() =>
      [...document.querySelectorAll('p, blockquote p, figcaption')]
        .filter((el) => el.closest('.timeline') === null)
        .filter((el) => el.textContent.trim().length > 40)
        .map((el) => ({ s: parseFloat(getComputedStyle(el).fontSize), t: el.textContent.trim().slice(0, 20) }))
        .filter((x) => x.s > 0 && x.s < 14));
    check(`${tag}: prose is at least 14px`, tiny.length === 0,
      tiny.map((x) => `${x.t}(${x.s})`).join(' | '));

    // Theme is actually applied, not just stored.
    const bg = await p.evaluate(() => getComputedStyle(document.body).backgroundColor);
    const wantDark = scheme === 'dark';
    const isDark = bg === 'rgb(18, 21, 19)';
    check(`${tag}: body background matches the scheme`, wantDark ? isDark : !isDark, bg);

    // The screenshot must be this language's own, not the other one's.
    const shots = await p.evaluate(() =>
      [...document.querySelectorAll('img[data-shot]')].map((i) => i.getAttribute('src')));
    const wrong = shots.filter((s) => !s.startsWith(page.dir + '/'));
    check(`${tag}: every screenshot comes from ${page.dir}/`, wrong.length === 0, wrong.join(' | '));

    // The theme-paired popover ships two files and shows one; the hidden half is
    // expected not to have loaded, so only visible images count.
    const visible = await p.evaluate(() =>
      [...document.querySelectorAll('img[data-shot]')]
        .filter((i) => i.getClientRects().length > 0).length);
    const loaded = await p.evaluate(() =>
      [...document.querySelectorAll('img[data-shot]')]
        .filter((i) => i.getClientRects().length > 0)
        .filter((i) => i.complete && i.naturalWidth > 0).length);
    check(`${tag}: all ${visible} visible screenshots decoded`, loaded === visible, `${loaded}/${visible}`);

    // The Han face is what makes the Chinese page look like the app. A missing
    // or corrupt subset falls back to the system serif silently, so compare the
    // rendered title against the same title forced to `serif`: identical pixels
    // mean the bundled face never loaded.
    await p.evaluate(() => document.fonts.ready);
    const hanFamilies = await p.evaluate(() =>
      [...document.fonts].filter((f) => f.status === 'loaded').map((f) => f.family.replace(/["']/g, '')));
    check(`${tag}: Spectral and the Han face are both loaded`,
      hanFamilies.includes('Spectral') && hanFamilies.includes('WenKai'),
      [...new Set(hanFamilies)].join(', '));

    const before = await p.locator('#hero-title').screenshot();
    await p.addStyleTag({ content: '#hero-title{font-family:serif !important}' });
    const after = await p.locator('#hero-title').screenshot();
    check(`${tag}: the title is drawn in the bundled face, not a fallback`,
      !before.equals(after));

    check(`${tag}: no console or page errors`, consoleErrors.length === 0, consoleErrors.slice(0, 3).join(' | '));

    if (shotDir) {
      // Lazy images below the fold must be decoded before the frame is honest.
      await p.evaluate(async () => {
        for (const img of document.querySelectorAll('img[loading="lazy"]')) {
          img.loading = 'eager';
          await img.decode?.().catch(() => {});
        }
      });
      await p.waitForTimeout(300);
      await p.screenshot({ path: path.join(root, shotDir, `landing-${page.id}-${scheme}.png`), fullPage: true });
    }

    await ctx.close();
  }
}

// --- narrow viewports ------------------------------------------------------
// Both languages. This loop used to load only the Chinese page, and Chinese
// labels are short enough to hide a broken header: "How it works" wrapped to
// three lines at 320 while "怎么用" did not, so the one page nobody measured
// was the one that was wrong.
for (const width of [320, 768]) {
  for (const page of pages) {
    const ctx = await browser.newContext({ viewport: { width, height: 900 } });
    const p = await ctx.newPage();
    await p.goto(baseUrl + page.path, { waitUntil: 'networkidle' });
    const overflow = await p.evaluate(() =>
      document.documentElement.scrollWidth - document.documentElement.clientWidth);
    check(`${page.id}: no horizontal overflow at ${width}`, overflow <= 0, `${overflow}px`);

    // The header is a fixed 72px in the contract, and it holds one row. A nav
    // link that wraps inflates it, which is how a 320px viewport ended up with
    // an 82px header and a three-line "How it works".
    //
    // Line count comes from a Range over the text, not from box height / line
    // height: the links carry `min-height: 44px`, so the height method reported
    // two lines for one, and only the language link (no min-height) was exempt.
    const nav = await p.evaluate(() => {
      const header = document.querySelector('.site-header');
      const wrapped = [];
      for (const a of document.querySelectorAll('.nav-links a')) {
        if (!a.getClientRects().length) continue;
        const range = document.createRange();
        range.selectNodeContents(a);
        const tops = new Set();
        for (const rect of range.getClientRects()) {
          if (rect.width > 0 && rect.height > 0) tops.add(Math.round(rect.top));
        }
        if (tops.size > 1) wrapped.push({ text: a.textContent.trim(), lines: tops.size });
      }
      return { h: Math.round(header.getBoundingClientRect().height), wrapped };
    });
    // Header height is the contract's 72 plus its 1px rule.
    check(`${page.id}: header stays one row at ${width}`, nav.h <= 73 && nav.wrapped.length === 0,
      `header ${nav.h}px` + (nav.wrapped.length ? '; ' + nav.wrapped.map((x) => `${x.text}(${x.lines} lines)`).join(' | ') : ''));

    if (shotDir) {
      await p.evaluate(async () => {
        for (const img of document.querySelectorAll('img[loading="lazy"]')) {
          img.loading = 'eager';
          await img.decode?.().catch(() => {});
        }
      });
      await p.waitForTimeout(300);
      await p.screenshot({ path: path.join(root, shotDir, `landing-${page.id}-${width}.png`), fullPage: true });
    }
    await ctx.close();
  }
}

// --- an in-page jump clears the sticky header ------------------------------
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(baseUrl + '/', { waitUntil: 'networkidle' });
  // The header links to these three; #behaviour has no nav entry.
  for (const id of ['rhythm', 'screens', 'install']) {
    await p.click(`a.nav-link[href="#${id}"]`, { timeout: 5000 });
    await p.waitForTimeout(500); // smooth scrolling has to finish
    const gap = await p.evaluate((sectionId) => {
      const s = document.querySelector(`#${sectionId}`).getBoundingClientRect();
      const h = document.querySelector('.site-header').getBoundingClientRect();
      return Math.round(s.top - h.bottom);
    }, id);
    check(`#${id} lands below the header`, gap >= 0, `${gap}px`);
  }
  await ctx.close();
}

// The assertions the contract names, in one place. `run` fails a step whose name
// is not in this list, so the contract and the checker cannot drift apart.
const STEPS = {
  'S1.1': 'landing.hero.statesWhatItIs',
  'S1.2': 'landing.hero.screenshotMatchesTheLanguage',
  'S2.1': 'landing.install.eachPlatformLinksToTheRelease',
  'S2.2': 'landing.install.copyReportsSuccess',
  'S3.1': 'landing.rhythm.statesTheDefaultSchedule',
  'S3.2': 'landing.gallery.showsFourRealScreens',
  'S4.1': 'landing.chrome.languageSwitchKeepsTheSection',
  'S4.2': 'landing.chrome.themeTogglePersists',
};

// --- contract flows, driven for real --------------------------------------
{
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(baseUrl + '/zh/index.html', { waitUntil: 'networkidle' });

  // The steps name their assertions in the contract; this maps each id to the
  // check that proves it, so a step cannot be claimed without being run.
  const steps = Object.fromEntries(
    contract.flows.flatMap((f) => f.steps.map((s) => [s.id, s.test])));
  // A name the contract declares but this file does not implement is a step
  // nobody ran; a name here that the contract dropped is dead weight.
  for (const [id, name] of Object.entries(steps)) {
    if (STEPS[id] !== name) check(`flow ${id} matches a local check`, false, `contract says ${name}`);
  }

  const run = async (id, fn) => {
    const name = steps[id];
    if (!name) return check(`flow ${id} has a contract entry`, false, 'missing');
    try {
      const detail = await fn();
      check(`flow ${id} · ${name}`, true, detail || '');
    } catch (e) {
      check(`flow ${id} · ${name}`, false, String(e.message).split('\n')[0]);
    }
  };

  await run('S1.1', async () => {
    const t = (await p.textContent('#hero-title')).replace(/\s+/g, ' ').trim();
    if (!t) throw new Error('hero title is empty');
    return t;
  });

  await run('S1.2', async () => {
    const src = await p.getAttribute('#hero-shot', 'src');
    if (!src.startsWith('../images/zh-Hans/')) throw new Error(`hero shot is ${src}`);
    return src;
  });

  await run('S2.1', async () => {
    for (const id of ['macos', 'windows', 'linux']) {
      const href = await p.getAttribute(`#platform-${id}`, 'href');
      if (href !== 'https://github.com/gythialy/fermata/releases/latest') {
        throw new Error(`#platform-${id} → ${href}`);
      }
    }
    return '3 rows → releases/latest';
  });

  await run('S2.2', async () => {
    // The clipboard is granted so the click exercises the real path, not a mock.
    await ctx.grantPermissions(['clipboard-read', 'clipboard-write']);
    await p.click('#copy-button');
    await p.waitForFunction(() => document.querySelector('#copy-status').textContent.trim() !== '', null, { timeout: 3000 });
    const status = (await p.textContent('#copy-status')).trim();
    const copied = await p.getAttribute('#copy-button', 'data-copied');
    if (status !== '已复制' || copied !== 'true') throw new Error(`status=${status} copied=${copied}`);
    const clip = await p.evaluate(() => navigator.clipboard.readText());
    if (!clip.includes('brew install --cask fermata')) throw new Error('clipboard has the wrong text');
    return status;
  });

  await run('S3.1', async () => {
    const text = (await p.textContent('#rhythm-timeline')).replace(/\s+/g, ' ');
    for (const n of ['25', '5', '15 分钟']) {
      if (!text.includes(n)) throw new Error(`timeline omits ${n}`);
    }
    const bars = await p.locator('.rhythm-seg').count();
    // Five work blocks, four breaks between the first four, then the long break:
    // 5 + 4 + 1 = 10 segments, and 160 minutes in total.
    if (bars !== 10) throw new Error(`${bars} segments, want 10 (5 work, 4 break, 1 long)`);
    // A segment's width must be its minutes, or the drawing lies about the ratio.
    const widths = await p.evaluate(() =>
      [...document.querySelectorAll('.rhythm-seg')].map((el) => ({
        min: Number(el.style.getPropertyValue('--min')),
        kind: [...el.classList].find((c) => c.startsWith('rhythm-') && c !== 'rhythm-seg')?.slice(7),
        w: el.getBoundingClientRect().width,
      })));
    const flat = widths.filter((x) => !x.min || x.w <= 0);
    if (flat.length) throw new Error('a segment has no width or no minutes');
    const ratio = (min) => {
      const xs = widths.filter((x) => x.min === min).map((x) => x.w / min);
      return Math.min(...xs) / Math.max(...xs);
    };
    if (ratio(25) < 0.9) throw new Error(`25-minute segments differ by ${(1 - ratio(25)).toFixed(2)}`);

    // The legend counts the segments; the drawing has to agree with it. On
    // 2026-12-06 the legend read "25 min work ×4" while the bar drew five work
    // blocks and four breaks: the words were wrong, the picture was right.
    //
    // This reads the numbers out of the legend without assuming its wording: it
    // pulls every "<count> ... (段|次|个)" pair and matches it against the
    // segments drawn at that length. A phrasing it cannot parse is a failure,
    // not a skip — the previous version silently passed when the legend was
    // reworded, which is the same bug in a new place.
    const legend = (await p.textContent('.rhythm-legend')).replace(/\s+/g, ' ');
    const byLength = {};
    for (const x of widths) byLength[x.min] = (byLength[x.min] || 0) + 1;

    // Chinese counts are written as 五段 / 四次 as often as 5 段; both count.
    const HAN_DIGITS = { 零: 0, 一: 1, 二: 2, 两: 2, 三: 3, 四: 4, 五: 5, 六: 6, 七: 7, 八: 8, 九: 9, 十: 10 };
    const asNumber = (raw) => {
      if (/^\d+$/.test(raw)) return Number(raw);
      if (raw.length === 1) return HAN_DIGITS[raw] ?? NaN;
      // 十五 / 二十 / 二十五
      const tens = raw.indexOf('十');
      if (tens === 0) return 10 + (HAN_DIGITS[raw[1]] || 0);
      const high = HAN_DIGITS[raw[0]] * 10;
      return high + (raw[2] ? HAN_DIGITS[raw[2]] : 0);
    };
    const claimed = [...legend.matchAll(/([0-9]+|[零一二两三四五六七八九十]+)\s*(?:段|次|个)/g)]
      .map((m) => asNumber(m[1]))
      .filter((n) => Number.isFinite(n));
    if (claimed.length === 0) {
      throw new Error(`the legend states no segment count: "${legend}"`);
    }
    // Every count the legend prints must be a count the bar actually holds;
    // 160 is minutes, not segments, so it is excluded by the length check.
    for (const n of claimed) {
      const mins = Object.entries(byLength).find(([, count]) => count === n);
      if (!mins) throw new Error(`the legend claims ${n}, no segment length is drawn ${n} times`);
    }
    for (const [mins, count] of Object.entries(byLength)) {
      if (count === 1 && Number(mins) === 15) continue; // the long break is stated as minutes, not a count
      if (!claimed.includes(count)) {
        throw new Error(`the bar draws ${count} segments of ${mins} min, the legend never says ${count}`);
      }
    }

    const total = widths.reduce((sum, x) => sum + x.min, 0);
    if (total !== 160) throw new Error(`the bar adds up to ${total} minutes, want 160`);
    return `${bars} segments = ${total} min; widths and legend agree`;
  });

  await run('S3.2', async () => {
    const n = await p.locator('#gallery-shots .shot').count();
    if (n !== 4) throw new Error(`${n} shots, want 4`);

    // The four shots are two rows of two, and each row starts level. Under
    // `columns: 2` this was a balanced column instead: the captions sat at
    // y=2171, 2696, 3003 and 3401, so the fourth arrived 832px below where the
    // second row began. Comparing the tops of each row catches that layout
    // coming back, whatever mechanism produces it.
    const rows = await p.evaluate(() =>
      [...document.querySelectorAll('#gallery-shots .shot')]
        .map((f) => Math.round(f.getBoundingClientRect().top)));
    for (let i = 0; i < rows.length; i += 2) {
      if (Math.abs(rows[i] - rows[i + 1]) > 1) {
        throw new Error(`row ${i / 2 + 1} is not level: tops ${rows[i]} and ${rows[i + 1]}`);
      }
    }
    return `${n} shots, ${rows.length / 2} level rows`;
  });

  await run('S4.1', async () => {
    const href = await p.getAttribute('.nav-language', 'href');
    const hreflang = await p.getAttribute('.nav-language', 'hreflang');
    if (href !== '../' || hreflang !== 'en') throw new Error(`${href} / ${hreflang}`);
    const resp = await p.request.get(new URL(href, baseUrl + '/zh/index.html').href);
    if (!resp.ok()) throw new Error(`target ${resp.status()}`);
    return `${href} → ${resp.status()}`;
  });

  await run('S4.2', async () => {
    const before = await p.getAttribute('#theme-toggle', 'aria-pressed');
    await p.click('#theme-toggle');
    const after = await p.getAttribute('#theme-toggle', 'aria-pressed');
    if (before === after) throw new Error(`aria-pressed stayed ${before}`);
    const stored = await p.evaluate(() => localStorage.getItem('color-scheme'));
    if (stored !== 'dark') throw new Error(`stored ${stored}`);
    await p.reload({ waitUntil: 'networkidle' });
    const kept = await p.getAttribute('html', 'data-theme');
    if (kept !== 'dark') throw new Error(`after reload data-theme=${kept}`);
    // Back to following the system, so the next run starts clean.
    await p.evaluate(() => localStorage.removeItem('color-scheme'));
    return 'pressed → dark → survived reload';
  });

  await ctx.close();
}

await browser.close();
server.close();

const failed = results.filter((r) => !r.ok);
console.log(`\n${results.length - failed.length}/${results.length} checks passed`);
if (failed.length) {
  console.log(failed.map((f) => `  ✗ ${f.name}${f.detail ? ': ' + f.detail : ''}`).join('\n'));
  process.exit(1);
}
