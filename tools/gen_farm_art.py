#!/usr/bin/env python3
"""tools/gen_farm_art.py: the art of the rule sizes in web/art/farm.png.

A farm (32x32: a red barn with a hayloft), its site, and a well of one square
(16x16) with its site, each with snow for the winter, and their frames in
web/art/atlas.json. Same palette and outline as tools/gen_archive_art.py. Run
from the repo root; needs Pillow.
"""
import json

from PIL import Image, ImageDraw

LINE, SOIL, SOIL_D = (57, 43, 64), (173, 100, 68), (121, 66, 60)
BARN, BARN_D, CREAM, HAY = (197, 84, 57), (150, 60, 50), (255, 244, 191), (249, 200, 80)
ROOF, ROOF_L, SNOW, SNOW_D = (110, 82, 88), (150, 116, 110), (240, 246, 252), (190, 208, 226)
WOOD, WOOD_D, ASH, ASH_D, WATER = (216, 138, 81), (150, 96, 52), (154, 150, 146), (104, 100, 98), (51, 158, 187)

img = Image.new("RGBA", (96, 64), (0, 0, 0, 0))
d = ImageDraw.Draw(img)


def barn(x, y, winter):
    d.rectangle((x + 4, y + 14, x + 27, y + 30), BARN, LINE)
    for k in (8, 12, 20, 24):
        d.line((x + k, y + 15, x + k, y + 29), BARN_D)
    d.polygon([(x + 15, y + 1), (x + 16, y + 1), (x + 24, y + 6), (x + 30, y + 15), (x + 1, y + 15), (x + 7, y + 6)], ROOF, LINE)
    top, low = (SNOW, SNOW_D) if winter else (ROOF_L, ROOF)
    d.polygon([(x + 15, y + 2), (x + 16, y + 2), (x + 23, y + 7), (x + 8, y + 7)], top)
    d.line((x + 6, y + 9, x + 25, y + 9), top)
    d.line((x + 3, y + 13, x + 28, y + 13), low)
    d.rectangle((x + 13, y + 7, x + 18, y + 12), HAY, LINE)  # the hayloft
    d.rectangle((x + 10, y + 18, x + 21, y + 30), CREAM, LINE)  # the doors, with their crosses
    for a in (11, 16):
        d.rectangle((x + a, y + 19, x + a + 4, y + 29), WOOD)
        d.line((x + a, y + 19, x + a + 4, y + 29), CREAM)
        d.line((x + a, y + 29, x + a + 4, y + 19), CREAM)


def barn_site(x, y):
    d.rectangle((x + 4, y + 26, x + 27, y + 30), SOIL_D, LINE)
    d.line((x + 5, y + 27, x + 26, y + 27), SOIL)
    for k in (5, 15, 25):
        d.rectangle((x + k, y + 12, x + k + 2, y + 28), WOOD, LINE)
    d.rectangle((x + 4, y + 11, x + 28, y + 13), WOOD, LINE)
    d.line((x + 8, y + 24, x + 14, y + 15), WOOD_D)


def well(x, y, winter):
    d.ellipse((x + 1, y + 6, x + 14, y + 15), ASH, LINE)
    d.ellipse((x + 4, y + 7, x + 11, y + 11), WATER, LINE)
    for k in (3, 6, 9, 12):
        d.point((x + k, y + 13), ASH_D)
    d.line((x + 2, y + 3, x + 2, y + 9), WOOD_D)
    d.line((x + 13, y + 3, x + 13, y + 9), WOOD_D)
    d.polygon([(x + 7, y), (x + 8, y), (x + 15, y + 4), (x, y + 4)], SNOW if winter else BARN, LINE)


def well_site(x, y):
    d.ellipse((x + 1, y + 6, x + 14, y + 15), SOIL, LINE)
    d.ellipse((x + 4, y + 8, x + 11, y + 13), SOIL_D, LINE)


barn(0, 0, False)
barn(32, 0, True)
barn_site(0, 32)
well(64, 0, False)
well(80, 0, True)
well_site(64, 16)
img.save("web/art/farm.png")

path = "web/art/atlas.json"
with open(path) as f:
    atlas = json.load(f)
for name, (x, y, n) in {
    "farm": (0, 0, 32), "winter_farm": (32, 0, 32), "farm_site": (0, 32, 32),
    "small_well": (64, 0, 16), "winter_small_well": (80, 0, 16), "small_well_site": (64, 16, 16),
}.items():
    atlas[name] = {"sheet": "farm.png", "x": x, "y": y, "w": n, "h": n}
with open(path, "w") as f:
    json.dump(atlas, f, indent=2)
    f.write("\n")
