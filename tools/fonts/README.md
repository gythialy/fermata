# Bundled serif subsets

The break voice is set in two OFL families, committed under
`internal/fonts/assets/`:

| File | Family | Weight |
|---|---|---|
| `spectral-light.ttf` | Spectral | 300 |
| `spectral-regular.ttf` | Spectral | 400 |
| `lxgw-wenkai-light.ttf` | LXGW WenKai | 300 |
| `lxgw-wenkai-regular.ttf` | LXGW WenKai | 400 |

Spectral is the Latin original from Google Fonts. LXGW WenKai (霞鹜文楷) is the
Han face: a Kai-style serif that suits the poems the Chinese break copy is now
set in, cut to the characters in `locales/*.json`, `internal/ideas/assets/*.json`
and the specimen sentences in `subset.py`. The licenses are
`OFL-Spectral.txt` and `OFL-LXGWWenKai.txt` beside the fonts.

It replaced the Noto Serif SC subset on 2026-12-05, when the Chinese break
suggestions became classical poems: a Kai hand reads as writing rather than as
a printed book face, which is what the "held note" voice wants.

## Rebuild

The subset needs Python with fontTools (3.11 in this checkout has it) and the
two source files:

```sh
python3 tools/fonts/subset.py \
  --spectral-light /path/to/Spectral-Light.ttf \
  --spectral-regular /path/to/Spectral-Regular.ttf \
  --wenkai-light ~/Library/Fonts/LXGWWenKai-Light.ttf \
  --wenkai-regular ~/Library/Fonts/LXGWWenKai-Regular.ttf
```

LXGW WenKai ships one TTF per weight. The Noto collection path still works
(`--noto-serif ~/Library/Fonts/NotoSerifCJK.ttc`, indexes 6 and 10) but the app
no longer bundles it.

The script rewrites the family names to `Spectral` / `LXGW WenKai` and keeps the
weights so MyGo's `ui.RegisterFont` picks the right face.

## Landing page subset

`docs/fonts/wenkai-landing-{light,regular}.woff2` is a separate, smaller cut of
the same WenKai faces for the landing pages: 99 + 87 KB against the app's
377 + 325 KB, because the site only sets the characters in
`docs/landing/copy.json`. Add `--landing` to the rebuild command above to write
it; the character set comes from that one file, so a new sentence only needs a
rebuild, not a second list.

`docs/styles.css` restricts the faces to CJK and punctuation with
`unicode-range`, so Latin still comes from Spectral. `tools/landing/verify.mjs`
renders the page title twice — once as written, once forced to `serif` — and
fails when the two are identical, which is what a silently missing subset looks
like.

## Why a subset

A full CJK face is tens of megabytes per weight (Noto Serif CJK SC and LXGW
WenKai alike). The app draws only
suggestion text, the tagline and the canvas specimen in this family, so the
subset is a few hundred kilobytes. `internal/fonts/fonts_test.go` parses the
shipped fonts and checks every character the catalogs can set in the serif; a
new suggestion that misses a glyph fails the test instead of falling back
silently.
