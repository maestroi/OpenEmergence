#!/usr/bin/env python3
"""tools/gen_archive_art.py — writing: the archive pixel art of web/art/.

Writes archive.png with the archive (32x32: a stone-and-timber building with
a red roof, a door, and a shelf of books in the window) and archive_site
(32x32: the foundation and timber frame begun, two books on the ground),
and adds them to web/art/atlas.json. Same palette and outline as
tools/gen_fire_art.py. Run from the repo root; regenerate with
`python3 tools/gen_archive_art.py`.
"""
import json
import os

from PIL import Image

OUTLINE = (57, 43, 64, 255)
SOIL = (173, 100, 68, 255)
SOIL_D = (121, 66, 60, 255)
ROOT_O = (249, 170, 38, 255)
ROOF = (197, 84, 57, 255)
ROOF_D = (128, 64, 53, 255)
CREAM = (255, 244, 191, 255)
ASH = (154, 150, 146, 255)
ASH_D = (104, 100, 98, 255)
SMOKE = (168, 164, 158, 255)
CHAR = (38, 32, 40, 255)
WATER = (51, 158, 187, 255)
WOOD = (216, 138, 81, 255)
WOOD_D = (150, 96, 52, 255)
GREEN = (104, 160, 80, 255)

img = Image.new("RGBA", (32, 64), (0, 0, 0, 0))


def px(ox, oy, x, y, color):
    img.putpixel((ox + x, oy + y), color)


def rect(ox, oy, x0, y0, x1, y1, color):
    for y in range(y0, y1 + 1):
        for x in range(x0, x1 + 1):
            px(ox, oy, x, y, color)


def outline_rect(ox, oy, x0, y0, x1, y1, fill):
    rect(ox, oy, x0, y0, x1, y1, OUTLINE)
    rect(ox, oy, x0 + 1, y0 + 1, x1 - 1, y1 - 1, fill)


def bookshelf(ox, oy, x0, y0):
    """A shelf of three books in the window, outlined spines."""
    for i, c in enumerate((ROOT_O, WATER, GREEN)):
        rect(ox, oy, x0 + i * 3, y0, x0 + i * 3 + 2, y0 + 5, c)
        px(ox, oy, x0 + i * 3, y0, OUTLINE)
        px(ox, oy, x0 + i * 3 + 2, y0, OUTLINE)
    rect(ox, oy, x0 - 1, y0 + 6, x0 + 9, y0 + 6, WOOD_D)


def archive(ox, oy):
    # The stone base.
    outline_rect(ox, oy, 4, 22, 27, 29, ASH)
    for x in (9, 15, 21):  # stone seams
        rect(ox, oy, x, 23, x, 28, ASH_D)
    # The timber upper walls.
    outline_rect(ox, oy, 5, 12, 26, 22, CREAM)
    for x in (9, 17, 23):  # timber posts
        rect(ox, oy, x, 13, x + 1, 21, WOOD_D)
    # The window with its shelf of books.
    outline_rect(ox, oy, 12, 15, 21, 21, WATER)
    bookshelf(ox, oy, 13, 16)
    # The red roof, a wide triangle with eaves.
    rows = ((1, 14, 17), (2, 12, 19), (3, 10, 21), (4, 8, 23), (5, 6, 25), (6, 5, 26))
    for y, x0, x1 in rows:
        rect(ox, oy, x0 - 1, y, x1 + 2, y, OUTLINE)
    for y, x0, x1 in rows:
        rect(ox, oy, x0, y, x1, y, ROOF)
    rect(ox, oy, 3, 7, 28, 7, OUTLINE)
    rect(ox, oy, 4, 7, 27, 7, ROOF_D)
    rect(ox, oy, 15, 2, 16, 6, OUTLINE)  # the chimney
    rect(ox, oy, 15, 3, 16, 6, ASH_D)
    # The door, with its step.
    outline_rect(ox, oy, 14, 22, 17, 29, WOOD)
    px(ox, oy, 16, 25, ROOT_O)
    rect(ox, oy, 12, 30, 19, 30, SOIL_D)


def archive_site(ox, oy):
    # The foundation trench: soil, dug, with the stone footings begun.
    rect(ox, oy, 5, 26, 26, 29, SOIL_D)
    rect(ox, oy, 5, 26, 26, 26, SOIL)
    for x in (8, 15, 22):
        rect(ox, oy, x, 27, x + 3, 29, ASH)
    # Two timber posts and a crossbeam: the frame begun, no roof or walls.
    for x in (7, 24):
        rect(ox, oy, x, 13, x + 1, 26, OUTLINE)
        rect(ox, oy, x + 1, 13, x + 1, 26, WOOD)
    rect(ox, oy, 6, 12, 25, 12, OUTLINE)
    rect(ox, oy, 7, 12, 24, 12, WOOD)
    rect(ox, oy, 6, 19, 25, 19, OUTLINE)
    rect(ox, oy, 7, 19, 24, 19, WOOD_D)
    # Two books waiting on the ground beside the foundation.
    rect(ox, oy, 28, 28, 30, 30, OUTLINE)
    rect(ox, oy, 29, 29, 30, 30, ROOT_O)
    rect(ox, oy, 1, 28, 3, 30, OUTLINE)
    rect(ox, oy, 2, 29, 3, 30, WATER)


archive(0, 0)
archive_site(0, 32)
img.save("web/art/archive.png")

# atlas.json gains the frames.
path = "web/art/atlas.json"
with open(path) as f:
    atlas = json.load(f)
for name, (x, y) in {
    "archive": (0, 0), "archive_site": (0, 32),
}.items():
    atlas[name] = {"sheet": "archive.png", "x": x, "y": y, "w": 32, "h": 32}
with open(path, "w") as f:
    json.dump(atlas, f, indent=2)
    f.write("\n")
print("wrote web/art/archive.png and added the archive frames to web/art/atlas.json",
      os.path.getsize("web/art/archive.png"), "bytes")
