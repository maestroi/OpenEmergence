#!/usr/bin/env python3
# SPDX-License-Identifier: CC0-1.0
"""Draw the villagers and work props with Pillow. Run from any directory."""
import json
from pathlib import Path

from PIL import Image, ImageDraw, ImageOps

ART = Path(__file__).resolve().parents[1] / "web" / "art"
DIRECTIONS = ("down", "left", "right", "up")
INK = "#392b40"
SHOE = "#804035"
SKIN = ("#ffbd83", "#ed9a65", "#bd7956", "#87523e")
HAIR = ("#542f36", "#833a31", "#d27a49", "#d5a555")
CLOTH = (
    ("#83e5d6", "#3186a5"), ("#ffda71", "#b84b38"),
    ("#adb85a", "#627c43"), ("#e7a285", "#a75167"),
    ("#97e0fa", "#4d72a8"), ("#c0a3ce", "#836397"),
    ("#f0ab66", "#ae6743"), ("#d5deb2", "#718974"),
)
STRAW, BRASS, RUST = "#fff4bf", "#ffda71", "#b84b38"
WOOD, EDGE, STEEL = "#a26b49", "#dfb078", "#b7c8ce"


def colors(index):
    skin, hair, outfit = index % 4, index // 4 % 4, index // 16
    hat = (skin + hair + outfit) % 4
    light, dark = CLOTH[outfit + (hair % 2) * 4]
    return SKIN[skin], HAIR[hair], light, dark, hat


def headwear(d, x, y, hat, hair, light, dark, direction, style):
    """The head starts at (x, y). The hat can overhang the head by 1 px."""
    if hat == 0:
        d.rectangle((x, y, x + 7, y + 3), fill=hair, outline=INK)
        d.line((x + 1, y + 2, x + 1 + style, y + 2), fill=INK)
        return
    if hat == 1:  # straw hat with a red band
        d.rectangle((x + 1, y - 2, x + 6, y + 1), fill=BRASS, outline=INK)
        d.rectangle((x - 1, y + 1, x + 8, y + 3), fill=STRAW, outline=INK)
        d.line((x + 2, y, x + 5, y), fill=RUST)
    elif hat == 2:  # kerchief, with the knot behind the head
        d.polygon([(x, y + 3), (x, y), (x + 2, y - 1), (x + 6, y - 1),
                   (x + 7, y), (x + 7, y + 3)], fill=dark, outline=INK)
        d.line((x + 1, y + 1, x + 6, y + 1), fill=light)
        if direction == "up":
            d.point((x + 3, y + 3), fill=light)
        elif direction == "right":
            d.line((x, y + 3, x - 1, y + 5), fill=dark)
    else:  # soft cap
        d.polygon([(x - 1, y + 2), (x, y - 1), (x + 6, y - 1),
                   (x + 8, y + 2)], fill=dark, outline=INK)
        d.line((x + 1, y, x + 5, y), fill=light)


def adult(direction, pose, index, elder):
    skin, hair, light, dark, hat = colors(index)
    if direction == "left":
        return ImageOps.mirror(adult("right", pose, index, elder))
    side = direction == "right"
    back = direction == "up"
    hair = ("#c4bab4", "#e4d7bf", "#a8acb5", "#e6e1d3")[index // 4 % 4] if elder else hair
    im = Image.new("RGBA", (16, 24))
    d = ImageDraw.Draw(im)

    # The feet hold the same tile anchor while the shoulders and head lean.
    stride = (0, 1, -1, 0, 0)[pose]
    lean = int(side and pose >= 3)
    dip = int(elder) + (2 if pose == 4 else int(bool(stride)))
    x, y = 4 + lean, 3 + dip
    for foot, step in ((5 + stride, max(0, -stride)), (8 - stride, max(0, stride))):
        d.rectangle((foot, 19 - step, foot + 2, 23 - step), fill=SHOE, outline=INK)
    d.polygon([(4, 12 + dip), (11, 12 + dip), (12, 19), (11, 20),
               (4, 20), (3, 19)], fill=dark, outline=INK)
    d.line((5, 14 + dip, 5, 18), fill=light, width=2)
    if back:  # shoulder seam
        d.line((6, 14 + dip, 10, 14 + dip), fill=light)
    else:  # collar and belt
        d.point((8 + lean, 14 + dip), fill=light)
        d.line((5, 19, 10, 19), fill=SHOE)
    if pose == 3 and side:
        d.rectangle((10, 13 + dip, 14, 15 + dip), fill=light, outline=INK)
        d.point((13, 14 + dip), fill=skin)
    elif not side:
        for arm, offset in ((3, stride), (11, -stride)):
            hand = 15 + dip + (1 if pose == 4 else offset)
            d.rectangle((arm, hand - 1, arm + 2, hand + 1), fill=skin, outline=INK)
    else:
        d.line((7 - stride, 14 + dip, 7 + stride, 16 + dip), fill=light)
        d.point((7 + stride, 17 + dip), fill=skin)

    d.rectangle((x, y + 1, x + 7, y + 8), fill=hair if back else skin, outline=INK)
    if not back:
        d.line((x + 1, y + 3, x + 1, y + 6), fill=hair)
        if not side:
            d.line((x + 6, y + 3, x + 6, y + 6), fill=hair)
        for eye in ((x + 5,) if side else (x + 2, x + 5)):
            d.point((eye, y + 5), fill=INK)
        if elder:  # silver brows and a silver jawline even under a hat
            d.line((x + 2, y + 7, x + (5 if side else 6), y + 7), fill=hair)
            d.point((x + 5, y + 4), fill=hair)
    else:
        d.line((x + 2, y + 6, x + 5, y + 6), fill=hair)
    headwear(d, x, y, hat, hair, light, dark, direction, index // 4 % 4)
    return im


def child_frames():
    manifest = json.loads((ART / "atlas.json").read_text())
    sheet = Image.open(ART / "village.png").convert("RGBA")
    frames = {}
    for direction in DIRECTIONS:
        for pose, name in enumerate(("idle", "step1", "step2")):
            f = manifest[f"child_{direction}_{name}"]
            box = (f["x"], f["y"], f["x"] + f["w"], f["y"] + f["h"])
            frames[direction, pose] = sheet.crop(box)
    return frames


def child(frames, direction, pose, index):
    skin, hair, light, dark, hat = colors(index)
    source = frames[direction, pose if pose < 3 else 0]
    palette = {
        (255, 194, 138): skin, (49, 134, 165): dark, (151, 224, 250): light,
        (128, 64, 53): hair,
    }
    im = Image.new("RGBA", (16, 24))
    d = ImageDraw.Draw(im)
    dip = 1 if pose == 4 else 0
    for y in range(9, source.height):
        for x in range(source.width):
            r, g, b, a = source.getpixel((x, y))
            if a:
                color = palette.get((r, g, b), (r, g, b))
                if y >= 17 and (r, g, b) == (128, 64, 53):
                    color = SHOE
                d.point((x, y + 4 + (dip if y < 16 else 0)), fill=color)
    # Keep the existing stride and face pixels. Refit the headwear above them.
    d.rectangle((2, 10 + dip, 13, 12 + dip), fill=hair, outline=INK)
    headwear(d, 4, 9 + dip, hat, hair, light, dark, direction, index // 4 % 4)
    return im


def draw_people():
    frames = child_frames()
    sheet = Image.new("RGBA", (3 * 4 * 5 * 16, 64 * 24))
    for age in range(3):
        for index in range(64):
            for row, direction in enumerate(DIRECTIONS):
                for pose in range(5):
                    frame = child(frames, direction, pose, index) if age == 1 else adult(direction, pose, index, age == 2)
                    sheet.paste(frame, ((age * 20 + row * 5 + pose) * 16, index * 24))
    sheet.save(ART / "people-poses.png", optimize=True)


def tool_line(d, start, end, color=EDGE):
    d.line((start, end), fill=INK, width=3)
    d.line((start, end), fill=color)


def work(kind, direction, phase):
    # Work is drawn to the side when viewed from behind, leaving the face and
    # feet legible. Facing left mirrors the profile pixels by whole pixels.
    if direction == "left":
        return ImageOps.mirror(work(kind, "right", phase))
    side = direction == "right"
    back = direction == "up"
    im = Image.new("RGBA", (28, 28))
    d = ImageDraw.Draw(im)
    if kind in ("carry", "water"):
        x = 18 if side else 16 if back else 14
        y = (17, 16, 18)[phase] - int(back) * 3
        if kind == "carry":
            d.rectangle((x - 5, y - 3, x + 4, y + 3), fill=WOOD, outline=INK)
            d.line((x - 4, y - 2, x + 3, y - 2), fill=EDGE)
            d.line((x - 4, y + 1, x + 3, y + 1), fill=INK)
            d.line((x - 2, y - 1, x - 2, y + 2), fill=EDGE)
            d.line((x + 2, y - 1, x + 2, y + 2), fill=EDGE)
        else:
            d.arc((x - 3, y - 5, x + 3, y + 1), 180, 360, fill=INK)
            d.polygon([(x - 4, y - 2), (x + 4, y - 2), (x + 3, y + 3),
                       (x - 3, y + 3)], fill=STEEL, outline=INK)
            d.line((x - 3, y - 1, x + 3, y - 1), fill="#3186a5")
        return im

    hand = (19, 17) if side else (17, 16) if back else (16, 19)
    if kind == "fish":
        tip = ((23, 8), (26, 10), (27, 14))[phase] if not back else ((21, 5), (24, 6), (26, 10))[phase]
        tool_line(d, hand, (tip[0] - 3, tip[1] + 2))
        d.line(((tip[0] - 3, tip[1] + 2), tip), fill=EDGE)
        float_x, float_y = tip[0], (22 if back else 26) - int(phase == 1)
        d.line((tip, (float_x, float_y)), fill="#b7c8ce")
        d.point((float_x, float_y), fill=RUST)
        d.point((float_x, float_y + 1), fill=STRAW)
        if phase == 2:
            d.point((float_x - 2, float_y), fill="#97e0fa")
    elif kind == "farm":
        tip = ((21, 12), (24, 20), (24, 24))[phase]
        tool_line(d, hand, tip)
        d.line((tip[0] - 1, tip[1] + 1, tip[0] + 2, tip[1] + 1), fill=INK, width=2)
        d.point((tip[0] + 1, tip[1] + 1), fill=STEEL)
        if phase == 2:
            d.point((tip[0] - 2, tip[1] + 2), fill=EDGE)
    else:
        # Distinct heads sit on the same three wind-up, strike and follow-through beats.
        tip = ((19, 8), (24, 13), (24, 20))[phase]
        if back:
            tip = (tip[0] - 1, tip[1] - 2)
        tool_line(d, hand, tip)
        x, y = tip
        if kind == "chop":
            d.polygon([(x - 1, y - 1), (x + 3, y - 2), (x + 3, y + 3),
                       (x + 1, y + 3), (x - 1, y + 1)], fill=STEEL, outline=INK)
        elif kind == "quarry":
            d.polygon([(x - 4, y + 1), (x - 2, y - 2), (x + 1, y - 2),
                       (x + 3, y + 1), (x + 1, y), (x - 2, y)],
                      fill=STEEL, outline=INK)
        else:
            d.rectangle((x - 2, y - 2, x + 2, y + 1), fill=STEEL, outline=INK)
            d.rectangle((20, 23, 27, 25), fill=WOOD, outline=INK)
            d.line((21, 24, 26, 24), fill=EDGE)
        if phase == 2:
            d.point((x + 2, y + 4), fill=STEEL if kind == "quarry" else BRASS)
            d.point((x - 3, y + 2), fill=EDGE)
    return im


def draw_work():
    kinds = ("fish", "farm", "chop", "quarry", "build", "carry", "water")
    sheet = Image.new("RGBA", (4 * 3 * 28, len(kinds) * 28))
    for row, kind in enumerate(kinds):
        for col, direction in enumerate(DIRECTIONS):
            for phase in range(3):
                sheet.paste(work(kind, direction, phase), ((col * 3 + phase) * 28, row * 28))
    sheet.save(ART / "people-work.png", optimize=True)


if __name__ == "__main__":
    draw_people()
    draw_work()
