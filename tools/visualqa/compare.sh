#!/bin/sh
# 07-check-visual's other half: render each contract step board from the one
# canvas, then put it beside the implementation frame of the same board.
#
#   tools/visualqa/compare.sh
#
# Both halves are regenerated, so the evidence can always be rebuilt instead of
# trusted. Needs headless Chrome (the Playwright cache is used when the system
# has none) and ImageMagick's `magick` for the side-by-side.
set -eu
cd "$(dirname "$0")/../.."

root=$PWD
canvas=$root/artifacts/fermata-ui-ux-design/project
out=$root/docs/design/evidence/2026-12-05
manifest=$out/frames.json
[ -f "$manifest" ] || { echo "run the implementation half first: go test -tags visualqa -run TestImplementation ./tools/visualqa" >&2; exit 1; }

chrome=${CHROME_HEADLESS:-}
if [ -z "$chrome" ]; then
	for c in "$HOME/Library/Caches/ms-playwright"/chromium_headless_shell-*/chrome-headless-shell-*/chrome-headless-shell; do
		[ -x "$c" ] && chrome=$c && break
	done
fi
[ -n "$chrome" ] || { echo "no headless Chrome: set CHROME_HEADLESS to one" >&2; exit 1; }

mkdir -p "$out/canvas" "$out/side-by-side"

# read the manifest: board, file, size, and the two implementation frames
python3 - "$manifest" > "$out/.boards.tsv" <<'PY'
import json, sys
m = json.load(open(sys.argv[1]))
for f in m["frames"]:
    print("\t".join([f["board"], f["file"], str(f["size"][0]), str(f["size"][1]), f["light"], f["dark"]]))
PY

	while IFS="$(printf '\t')" read -r board file w h light dark; do
		page=$canvas/$file
		[ -f "$page" ] || { echo "missing canvas board: $file" >&2; exit 1; }
		shot=$out/canvas/$board.png
		"$chrome" --headless --disable-gpu --hide-scrollbars \
			--window-size="$w,$h" --screenshot="$shot" "file://$page" >/dev/null 2>&1
		echo "  $board"
	done < "$out/.boards.tsv"

# The implementation frames are 2x; put both halves at one width and stack them
# side by side with a caption, so nobody has to guess which half is which.
python3 - "$out" <<'PY'
import os, sys
from PIL import Image, ImageDraw

out = sys.argv[1]
boards = [l.split("\t") for l in open(os.path.join(out, ".boards.tsv")).read().splitlines() if l]
HEAD = 34
for board, _file, w, _h, light, dark in boards:
    canvas_png = os.path.join(out, "canvas", board + ".png")
    if not os.path.exists(canvas_png):
        continue
    base = Image.open(canvas_png).convert("RGB")
    for theme in ("light", "dark"):
        impl_png = os.path.join(out, "impl", f"{board}-{theme}.png")
        if not os.path.exists(impl_png):
            continue
        impl = Image.open(impl_png).convert("RGB")
        width = impl.width
        left = base.resize((width, round(base.height * width / base.width)), Image.LANCZOS)
        height = max(left.height, impl.height)
        sheet = Image.new("RGB", (width * 2, height + HEAD), "#ffffff")
        sheet.paste(left, (0, HEAD))
        sheet.paste(impl, (width, HEAD))
        d = ImageDraw.Draw(sheet)
        d.text((10, 10), f"{board} · canvas (left) | implementation {theme} (right)", fill="#333333")
        d.line([(width, 0), (width, height + HEAD)], fill="#cccccc", width=2)
        sheet.save(os.path.join(out, "side-by-side", f"{board}-{theme}.png"), optimize=True)
print("side-by-side:", len(os.listdir(os.path.join(out, "side-by-side"))), "file(s)")
PY

rm -f "$out/.boards.tsv"
echo "wrote $out/canvas and $out/side-by-side"
