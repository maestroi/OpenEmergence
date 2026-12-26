#!/usr/bin/env python3
"""tools/gen_nature_art.py — goal-8 M7: the nature pixel art of web/art/.

Writes roots.png (the three root field frames) and nature.png (sapling,
henhouse, henhouse_site) from the palette the existing sheets count: soil and
greens of crops.png, the dark outline of the buildings, the red roofs of the
village houses. Run from the repo root; regenerate with
`python3 tools/gen_nature_art.py` and eyeball the dump in NOTES.
"""
from PIL import Image

OUTLINE = (57, 43, 64, 255)
SOIL = (173, 100, 68, 255)
SOIL_D = (121, 66, 60, 255)
SOIL_L = (216, 138, 81, 255)
GREEN = (113, 166, 52, 255)
GREEN_D = (70, 94, 57, 255)
GREEN_L = (188, 219, 73, 255)
ROOT_O = (249, 170, 38, 255)
CANOPY = (49, 128, 86, 255)
CANOPY_L = (134, 188, 73, 255)
TRUNK = (149, 82, 56, 255)
TRUNK_L = (185, 102, 57, 255)
ROOF = (197, 84, 57, 255)
ROOF_D = (128, 64, 53, 255)
WOOD = (216, 138, 81, 255)
WOOD_D = (182, 105, 63, 255)
CREAM = (255, 244, 191, 255)
GRASS = (67, 102, 70, 255)
STAKE = (220, 145, 80, 255)
DOOR = (35, 48, 64, 255)
SHADOW = (56, 105, 71, 133)

# --- roots.png: three 16x16 field frames, each a 4x4 block repeated like crops.png ---
def repeat(block, img, ox, oy):
    for by in range(4):
        for bx in range(4):
            for y in range(4):
                for x in range(4):
                    img.putpixel((ox + bx * 4 + x, oy + by * 4 + y), block[y][x])

PLANTED = [
    [SOIL, SOIL, SOIL, SOIL],
    [SOIL_D, SOIL_D, GREEN_D, SOIL_D],  # a sprout in the soil
    [SOIL_D, SOIL_D, SOIL_D, SOIL_D],
    [SOIL_L, SOIL_L, SOIL_L, SOIL_L],
]
GROWING = [
    [SOIL, SOIL, GREEN, GREEN_L],
    [SOIL_L, SOIL_L, GREEN, GREEN_D],
    [SOIL_L, SOIL_L, GREEN, GREEN],
    [SOIL, SOIL, GREEN_D, SOIL],
]
RIPE = [
    [GREEN, GREEN_L, GREEN, SOIL],
    [GREEN_D, GREEN, GREEN, ROOT_O],  # the swollen root shows
    [SOIL_L, GREEN, GREEN_D, ROOT_O],
    [SOIL, SOIL_L, SOIL, SOIL],
]

img = Image.new("RGBA", (48, 16), (0, 0, 0, 0))
for i, block in enumerate((PLANTED, GROWING, RIPE)):
    repeat(block, img, i * 16, 0)
img.save("web/art/roots.png")

# --- nature.png: sapling 16x16 at (0,0), henhouse 32x32 at (0,16), site at (32,16) ---
img = Image.new("RGBA", (64, 48), (0, 0, 0, 0))

# sapling: a thin trunk with a small canopy, a third of the tree's height
SAP = [
    "................",
    ".....CCCC.......",
    "....CLLLCC......",
    "...CLLLLLCC.....",
    "...CLLLLCCL.....",
    "....CLLCC.......",
    ".....TT.........",
    ".....TT.........",
    ".....TL.........",
    ".....TL.........",
    "....TTTT........",
    "....TTTT........",
    ".....SS.........",
    ".....SS.........",
    "....SSSS........",
    "................",
]
sap_pal = {"C": CANOPY, "L": CANOPY_L, "T": TRUNK, "S": SHADOW}
for y, row in enumerate(SAP):
    for x, ch in enumerate(row):
        if ch != ".":
            img.putpixel((x, y), sap_pal[ch])

# henhouse: a wooden coop with a red roof, a dark door and one white hen
HEN = [
    "................................",
    "................................",
    "................................",
    "................................",
    "..............OO................",
    ".............ORRO...............",
    "............ORRRDD..............",
    "...........ORRRRDD.............",
    "..........ORRRRRDD............",
    ".........ORRRRRRRDD...........",
    "........OOOOOOOOOOOOO..........",
    "........OWWWWWWWWWWWO..........",
    "........OWWWWWWWWWWWO..........",
    "........OWWWWWWWWWWWO..........",
    "........OWWWWCCWWWWWO..........",
    "........OWWWWCCOWWWWO..........",
    "........OWWWWWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OWWDDWWWWWWWO..........",
    "........OOOOOOOOOOOOO..........",
    ".......GGGGGGGGGGGGGGG.........",
    "......GGGGGGGGGGGGGGGGG........",
    "......GGGGGGGGGGGGGGGGG........",
    "................................",
    "................................",
    "................................",
]
hen_pal = {"O": OUTLINE, "R": ROOF, "D": ROOF_D, "W": WOOD, "C": CREAM,
           "K": ROOT_O, "G": GRASS}
for y, row in enumerate(HEN):
    for x, ch in enumerate(row):
        if ch != ".":
            img.putpixel((x, 16 + y), hen_pal[ch])

# henhouse_site: the dashed outline and two stakes of the other sites
for y in (16 + 4, 16 + 27):
    for x in range(4, 28, 3):
        for dx in range(2):
            img.putpixel((32 + x + dx, y), OUTLINE)
for y in range(16 + 4, 16 + 28):
    img.putpixel((32 + 4, y), OUTLINE)
    img.putpixel((32 + 27, y), OUTLINE)
for x, y in ((32 + 13, 16 + 18), (32 + 14, 16 + 18), (32 + 13, 16 + 19), (32 + 14, 16 + 19), (32 + 13, 16 + 20)):
    img.putpixel((x, y), STAKE)
img.save("web/art/nature.png")
print("wrote web/art/roots.png and web/art/nature.png")