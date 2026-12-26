#!/usr/bin/env python3
"""tools/gen_fire_art.py — goal-9 M2: the fire pixel art of web/art/.

Writes fire.png with the frames smoke_0, smoke_1 (32x32 each, the two smoke
puffs that swap), flame_0, flame_1, flame_2 (32x32 each, the three flames that
swap) and ruin (32x32, the same size as `house`: low broken walls, black beams,
grey ash, no poles or planks so that it is not a building site), and adds them
to web/art/atlas.json. Same palette and outline as tools/gen_nature_art.py —
its colors plus the greys and char of a burnt building. Run from the repo root;
regenerate with `python3 tools/gen_fire_art.py` and eyeball the dump in NOTES.
"""
import json
import os

from PIL import Image

# The palette of tools/gen_nature_art.py (the outline and the fire colors).
OUTLINE = (57, 43, 64, 255)
SOIL_D = (121, 66, 60, 255)
ROOT_O = (249, 170, 38, 255)
ROOF = (197, 84, 57, 255)
ROOF_D = (128, 64, 53, 255)
CREAM = (255, 244, 191, 255)
# The fire's own greys and char, in the same family.
SMOKE = (168, 164, 158, 255)
SMOKE_D = (122, 118, 114, 255)
ASH = (154, 150, 146, 255)
ASH_D = (104, 100, 98, 255)
CHAR = (38, 32, 40, 255)

img = Image.new("RGBA", (96, 96), (0, 0, 0, 0))


def disc(ox, oy, cx, cy, r, color):
    for y in range(cy - r - 1, cy + r + 2):
        for x in range(cx - r - 1, cx + r + 2):
            if (x - cx) ** 2 + (y - cy) ** 2 <= r * r:
                img.putpixel((ox + x, oy + y), color)


def puff(ox, oy, cx, cy, r, dark=False):
    disc(ox, oy, cx, cy, r + 1, OUTLINE)
    disc(ox, oy, cx, cy, r, SMOKE_D if dark else SMOKE)


def flame(ox, oy, cx, tip, base, w, tilt=0):
    """A teardrop flame: outlined dark red body, orange middle, cream core."""
    # body: disc at the base plus a triangle up to the tip
    disc(ox, oy, cx, base, w, OUTLINE)
    for y in range(tip, base + 1):
        k = (y - tip) / max(1, base - tip)
        hw = int(w * k) + (0 if k else 0)
        for x in range(cx - hw + tilt, cx + hw + 1 + tilt):
            img.putpixel((ox + x, oy + y), OUTLINE)
    disc(ox, oy, cx, base, w - 1, ROOF_D)
    for y in range(tip + 1, base + 1):
        k = (y - tip) / max(1, base - tip)
        hw = max(0, int((w - 1) * k))
        for x in range(cx - hw + tilt, cx + hw + 1 + tilt):
            img.putpixel((ox + x, oy + y), ROOF_D)
    disc(ox, oy, cx, base, w - 3, ROOF)
    for y in range(tip + 3, base + 1):
        k = (y - tip) / max(1, base - tip)
        hw = max(0, int((w - 3) * k))
        for x in range(cx - hw + tilt, cx + hw + 1 + tilt):
            img.putpixel((ox + x, oy + y), ROOF)
    disc(ox, oy, cx, base, max(1, w - 5), ROOT_O)
    disc(ox, oy, cx, base - 1, max(1, w - 6), CREAM)


# smoke_0 (0,0) and smoke_1 (32,0): two puffs, the second one elsewhere
puff(0, 0, 12, 18, 6)
puff(0, 0, 20, 10, 5, dark=True)
puff(0, 0, 22, 22, 4)
puff(32, 0, 14, 12, 6, dark=True)
puff(32, 0, 21, 19, 5)
puff(32, 0, 10, 23, 4)
# flame_0 (0,32), flame_1 (32,32), flame_2 (64,32): tall, tilted, short and wide
flame(0, 32, 16, 5, 26, 8)
flame(32, 32, 15, 8, 26, 8, tilt=2)
flame(64, 32, 16, 12, 26, 10)

# ruin (0,64): low broken walls, black beams, grey ash — no poles, no planks
ox, oy = 0, 64
# the ash bed
for y in range(24, 30):
    for x in range(3, 29):
        img.putpixel((ox + x, oy + y), ASH if (x + y) % 3 else ASH_D)
# the low broken walls (jagged tops), outlined
for x0, x1, top in ((4, 9, 15), (22, 27, 17)):
    for y in range(top, 26):
        for x in range(x0, x1 + 1):
            img.putpixel((ox + x, oy + y), SOIL_D if (x + y) % 4 else ASH_D)
    for x in range(x0 - 1, x1 + 2):
        img.putpixel((ox + x, oy + top - 1), OUTLINE)
    for y in range(top - 1, 26):
        img.putpixel((ox + x0 - 1, oy + y), OUTLINE)
        img.putpixel((ox + x1 + 1, oy + y), OUTLINE)
# the black beams: one lying across, two standing charred stubs
for x in range(8, 24):
    img.putpixel((ox + x, oy + 20 + (x % 2)), CHAR)
for x, y0, y1 in ((12, 12, 20), (19, 14, 21)):
    for y in range(y0, y1 + 1):
        img.putpixel((ox + x, oy + y), CHAR)
        img.putpixel((ox + x + 1, oy + y), CHAR)
img.save("web/art/fire.png")

# atlas.json gains the frames (the sheet stays out of manifest.js: the nature
# sheet is not listed there either — the atlas is what art.sprite reads).
path = "web/art/atlas.json"
with open(path) as f:
    atlas = json.load(f)
for name, (x, y) in {
    "smoke_0": (0, 0), "smoke_1": (32, 0),
    "flame_0": (0, 32), "flame_1": (32, 32), "flame_2": (64, 32),
    "ruin": (0, 64),
}.items():
    atlas[name] = {"sheet": "fire.png", "x": x, "y": y, "w": 32, "h": 32}
with open(path, "w") as f:
    json.dump(atlas, f, indent=2)
    f.write("\n")
print("wrote web/art/fire.png and added the fire frames to web/art/atlas.json",
      os.path.getsize("web/art/fire.png"), "bytes")
