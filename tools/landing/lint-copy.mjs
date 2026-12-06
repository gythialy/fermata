#!/usr/bin/env node
// Copy rules for the landing pages, checked rather than remembered.
//
//   node tools/landing/lint-copy.mjs
//
// Three failures this catches, all of which have already happened here:
//   1. A claim stated twice on the same page (the hero caption repeating the
//      lede, the timeline note repeating the section copy).
//   2. Chinese written as a word-for-word translation of the English: the
//      "not just / not only / a kind of" scaffolding, and the borrowed metaphor.
//   3. A number in the copy that the app does not actually do.
//
// The checks are narrow on purpose. A linter that guesses at style produces
// false alarms until it gets switched off; these three rules are mechanical.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const copy = JSON.parse(fs.readFileSync(path.join(root, 'docs/landing/copy.json'), 'utf8'));

const problems = [];
const fail = (where, what) => problems.push(`${where}: ${what}`);

// Flatten a language's copy into [path, string] pairs, skipping metadata.
function strings(node, at = '', out = []) {
  if (typeof node === 'string') out.push([at, node]);
  else if (Array.isArray(node)) node.forEach((v, i) => strings(v, `${at}[${i}]`, out));
  else if (node && typeof node === 'object') {
    for (const [k, v] of Object.entries(node)) if (!k.startsWith('_')) strings(v, at ? `${at}.${k}` : k, out);
  }
  return out;
}

const HAN = /[\u4e00-\u9fff]/;

// --- 1. nothing said twice ------------------------------------------------
for (const lang of ['en', 'zh-Hans']) {
  // Only prose: a URL, an alt text or a caption legitimately shares words with
  // the paragraph beside it, and comparing them buries the real duplicates.
  const PROSE = new Set(['hero.lede', 'rhythm.copy', 'behaviour.copy', 'screens.copy', 'install.copy', 'story.body', 'description']);
  const all = strings(copy[lang]).filter(([p, s]) => PROSE.has(p) && s.length > 12 && !s.includes('<br>'));
  for (let i = 0; i < all.length; i++) {
    for (let j = i + 1; j < all.length; j++) {
      const [pa, a] = all[i];
      const [pb, b] = all[j];
      const words = (s) => (HAN.test(s) ? [...s].filter((c) => HAN.test(c)) : s.toLowerCase().split(/\W+/).filter(Boolean));
      const wa = words(a);
      const wb = new Set(words(b));
      // English: 6 shared words in a row. Chinese: 8 shared characters in a row.
      const run = HAN.test(a) ? 8 : 6;
      let streak = 0;
      let hit = false;
      for (const w of wa) {
        streak = wb.has(w) ? streak + 1 : 0;
        if (streak >= run) { hit = true; break; }
      }
      if (hit) fail(`${lang}`, `${pa} and ${pb} say the same thing`);
    }
  }
}

// --- 2. Chinese that reads like translated English ------------------------
// Each entry is a shape, not a word: "not only X but also Y", "let you…",
// "a kind of…". They are the scaffolding that survives when English is
// transliterated rather than rewritten.
const ZH_SLOP = [
  [/不只是|不仅仅是|不但|不仅/, 'the "not just X but Y" frame'],
  [/让你的|帮你|帮助你|使你/, 'the English "lets you / helps you" frame'],
  [/一种(?!模式)/, '"a kind of" as a filler noun'],
  [/无缝|赋能|沉浸|打造|一站式/, 'marketing vocabulary'],
  [/仪表盘/, '"dashboard" translated literally'],
  [/恰到好处|刚刚好|自然而然|不费力/, 'soft claim with no content'],
  [/同一种/, '"the same <quality>" comparison'],
  // Sentence shapes that survive when English is transliterated instead of
  // rewritten. On 2026-12-06 the whole page was rewritten for exactly these.
  [/[，。][^，。]{0,6}都(能|会|可以)[^，。]{0,3}[。]$/, 'ends on "…all of it can", the English tail'],
  [/就够[。，]/, '"X is enough" as a complete sentence'],
  [/不再[^，。]{0,4}别/, '"nothing else is…" clause'],
  [/再(把|将)[^，。]{2,12}(还|交)(给|回)你/, '"hands it back to you"'],
  [/也算在内/, '"…included" tacked on at the end'],
  [/^所以[^，。]{1,12}的时候[，,]/, 'the "so when you are…," translation opener'],
];
for (const [, s] of strings(copy['zh-Hans'])) {
  for (const [re, why] of ZH_SLOP) if (re.test(s)) fail('zh-Hans', `${why} in "${s}"`);
}

// --- 3. the numbers the copy states ---------------------------------------
// The default rhythm is fixed by the app, so the page's arithmetic is checked
// against it rather than against whatever was typed last.
const DEFAULT = { work: 25, short: 5, rounds: 4, long: 15 };
const cycle = DEFAULT.rounds * (DEFAULT.work + DEFAULT.short) + DEFAULT.work + DEFAULT.long;

for (const lang of ['en', 'zh-Hans']) {
  const legend = copy[lang].rhythm.legend;
  if (!legend.includes(String(cycle))) {
    fail(`${lang}.rhythm.legend`, `does not state the ${cycle}-minute cycle: "${legend}"`);
  }
}
for (const lang of ['en', 'zh-Hans']) {
  const c = copy[lang];
  // Every "N 分钟" / "N minutes" the page prints must be one of the four values
  // the rhythm actually uses, so a stray number cannot reach the page.
  const allowed = new Set([String(DEFAULT.work), String(DEFAULT.short), String(DEFAULT.long), String(cycle)]);
  const texts = strings(c).map(([, s]) => s).join(' ');
  // Pause durations are a different quantity from the rhythm, and the sentence
  // says so; only bare "N minutes" in the rhythm section is checked.
  const rhythmText = [c.rhythm.copy, c.rhythm.legend, c.rhythm.total, c.rhythm.aria].join(' ');
  for (const m of rhythmText.matchAll(/(\d+)\s*(?:分钟|minutes?)/g)) {
    if (!allowed.has(m[1])) fail(lang, `the rhythm section states ${m[1]} minutes, which is not in the default rhythm`);
  }
}

// --- 4. screenshots must exist for both languages ------------------------
const shotPairs = copy.en.screens.shots.map((s) => s.file);
if (shotPairs.join() !== copy['zh-Hans'].screens.shots.map((s) => s.file).join()) {
  fail('screens', 'the two languages do not show the same set of screens');
}
for (const file of [...shotPairs, 'break-mini', 'popover']) {
  for (const dir of ['docs/images', 'docs/images/zh-Hans']) {
    const p = path.join(root, dir, `${file}.png`);
    if (!fs.existsSync(p)) fail('screens', `missing ${path.relative(root, p)}`);
  }
}

// --- 5. no dead copy ------------------------------------------------------
// The generator records every key it reads while rendering (see
// tools/landing/build.mjs writeUsage), so "is this field used" is answered by the
// render itself rather than by guessing at the source with a regex. Guessing
// produced false positives on `c.behaviour[b.title]` and `c.hero.meta.map`.
const usagePath = path.join(root, 'docs/landing/usage.json');
if (fs.existsSync(usagePath)) {
  const usage = JSON.parse(fs.readFileSync(usagePath, 'utf8'));

  const declared = (node, at = '', out = []) => {
    if (typeof node === 'string' || Array.isArray(node)) {
      if (at) out.push(at);
    } else if (node && typeof node === 'object') {
      for (const [k, v] of Object.entries(node)) if (!k.startsWith('_')) declared(v, at ? `${at}.${k}` : k, out);
    }
    return out;
  };

  for (const lang of ['en', 'zh-Hans']) {
    const seen = new Set(usage[lang] || []);
    for (const path of declared(copy[lang])) {
      if (!seen.has(path)) fail(lang, `${path} is never rendered (docs/landing/usage.json)`);
    }
  }
}

// --- 6. type sizes come from the contract's five roles --------------------
// styles.css declared five roles and then set sixteen sizes outside them
// (12/14/15/19/20/26px), so "the contract is the only source" was not true of
// type. Every size now resolves to a role variable; a literal `font-size: Npx`
// is a new role that was not decided, and it fails here first.
{
  const css = fs.readFileSync(path.join(root, 'docs/styles.css'), 'utf8');
  const literals = [...css.matchAll(/^\s*font-size:\s*(\d+)px\s*;/gm)].map((m) => m[1]);
  if (literals.length) {
    fail('docs/styles.css', `font-size is written as a literal (${[...new Set(literals)].join(', ')}px); use a role variable from the contract`);
  }
}

// --- 7. the page ships subsets, not whole families ------------------------
// Both faces are cut to the characters copy.json can set. The Latin side used
// to ship as full 52 KiB TTFs next to a 99 KiB Han subset: 64 KiB a visitor
// paid for that the page never drew. Anything over 40 KiB is a file that was
// not cut, so it is a build mistake rather than a size preference.
{
  const dir = path.join(root, 'docs/fonts');
  if (fs.existsSync(dir)) {
    for (const name of fs.readdirSync(dir)) {
      const abs = path.join(dir, name);
      const kb = fs.statSync(abs).size / 1024;
      if (!name.endsWith('.woff2')) {
        fail('docs/fonts', `${name} is not a subset; run subset.py --landing`);
      } else if (kb > 40 && !name.startsWith('wenkai')) {
        fail('docs/fonts', `${name} is ${kb.toFixed(0)} KiB, too large for a cut Latin face`);
      }
    }
  }
}

// --- 7. docs/images holds only what the page draws ------------------------
// GitHub Pages serves docs/ verbatim, so every file in it is published and
// shipped to each visitor's bandwidth whether or not a page links it. Three
// stills and an animated loop used to live in docs/images while nothing on the
// site embedded them: about 780 KB of dead weight across the two languages.
// Reference stills and the loop now live in docs/media; this keeps them there.
{
  const drawn = new Set([
    'break-mini', 'break-long', 'popover', 'popover-dark',
    ...copy.en.screens.shots.map((s) => s.file),
  ]);
  for (const dir of ['docs/images', 'docs/images/zh-Hans']) {
    const abs = path.join(root, dir);
    if (!fs.existsSync(abs)) continue;
    for (const name of fs.readdirSync(abs)) {
      // The language subdirectory is the other entry in the loop, not a file.
      if (fs.statSync(path.join(abs, name)).isDirectory()) continue;
      const stem = name.replace(/\.png$/, '');
      if (!name.endsWith('.png')) {
        fail(dir, `${name} is not a screenshot the page draws; put it in docs/media`);
      } else if (!drawn.has(stem)) {
        fail(dir, `${name} is never drawn by the page; put it in docs/media instead of shipping it`);
      }
    }
  }
}

if (problems.length) {
  console.log(`copy lint: ${problems.length} problem(s)`);
  for (const p of problems) console.log('  ✗ ' + p);
  process.exit(1);
}
console.log('copy lint: clean');
