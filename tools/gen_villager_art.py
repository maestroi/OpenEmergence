#!/usr/bin/env python3
# SPDX-License-Identifier: CC0-1.0
"""Draw the villagers and work props with Pillow. Run from any directory."""
import json
from pathlib import Path

from PIL import Image, ImageDraw, ImageOps

ART = Path(__file__).resolve().parents[1] / "web" / "art"
DIRECTIONS = ("down", "left", "right", "up")
INK = "#392b40"
SHOE = "#925044"
SKIN = (
    ("#ffd19a", "#ed8265"), ("#e99b67", "#c96d58"),
    ("#c57a54", "#b35b51"), ("#965e43", "#b06d59"),
)
HAIR = (
    ("#53354c", "#854459"), ("#833a31", "#c36949"),
    ("#bf5939", "#ff9561"), ("#bf8848", "#e4b45c"),
)
SILVER = (
    ("#9b909d", "#e6dae0"), ("#888a9b", "#d0d5df"),
    ("#ac9892", "#e6d5bd"), ("#b1acaa", "#f0e2d5"),
)
CLOTH = (
    ("#83e5d6", "#3186a5"), ("#ff9261", "#b84b38"),
    ("#add267", "#427f51"), ("#ef92c2", "#a24a83"),
    ("#97e0fa", "#4d72a8"), ("#c0a3ce", "#836397"),
    ("#f0ab66", "#ae6743"), ("#e4ee84", "#8fb93d"),
    ("#ffbe75", "#d47628"), ("#9492fa", "#465cb7"),
    ("#ffc6b4", "#d95083"), ("#d5deb2", "#718974"),
)
STRAW, BRASS, RUST = "#fff4bf", "#ffda71", "#b84b38"
WOOD, EDGE, STEEL = "#a26b49", "#dfb078", "#b7c8ce"

# One entry per original figure: end of the idle head, skin, hair shades,
# and tunic highlight/shade. The crown and face pixels come from villagers.png.
BASE = (
    (15, "ffbd83", ("833a31",), ("83e5d6", "3186a5")),              # straw hat
    (16, "c57a54", ("4b3040",), ("ff9261", "db4142")),              # newsboy cap
    (16, "ffd19a", ("593854", "ad6670"), ("ef92c2", "884799")),    # double braids
    (16, "e99b67", ("3a2941", "634054"), ("83d457", "238164")),    # bandana
    (16, "d68852", ("a63d34",), ("9492fa", "465cb7")),              # curls and headband
    (16, "ffca93", ("e4b45c", "fff6bb"), ("fca3cb", "813a88")),    # bob
    (16, "bc7044", ("383750",), ("ffda71", "d47628")),              # visor
    (16, "ffc28a", ("bf5939", "ff9561"), ("97e0fa", "357eaa")),    # quiff and hair clip
    (16, "da885d", ("613734",), ("e4ee84", "8fb93d")),              # bobble hat
    (16, "ffd5a1", ("473344", "854459"), ("ffc6b4", "d95083")),    # twin buns
)

# Six altered outlines bring the original ten to sixteen. Some styles have a
# layer behind the head (ponytail) or overlapping the shoulder (plait/long hair).
EXTRA = (
    (5, "bonnet"), (5, "long"), (7, "plait"),
    (7, "ponytail"), (5, "topknot"), (7, "crop"),
)


def appearance(index, elder):
    style, variant = index % 16, index // 16
    base, cut = (style, "") if style < 10 else EXTRA[style - 10]
    skin = SKIN[(variant + 3 * style) % len(SKIN)]
    hair = (SILVER if elder else HAIR)[(variant + style // 3) % len(HAIR)]
    cloth = CLOTH[(style * 3 + variant * 5) % len(CLOTH)]
    return base, cut, skin, hair, cloth


def rgb(code):
    return tuple(bytes.fromhex(code.removeprefix("#")))


def recolor(source, split, base, skin, hair, cloth):
    _, original_skin, original_hair, original_cloth = BASE[base]
    face = {rgb(original_skin): rgb(skin[0]), rgb("ed8265"): rgb(skin[1])}
    head_palette = {**face, **dict(zip(map(rgb, original_hair), map(rgb, hair)))}
    body_palette = {**face, **dict(zip(map(rgb, original_cloth), map(rgb, cloth)))}
    im = source.copy()
    for y in range(im.height):
        palette = head_palette if y < split else body_palette
        for x in range(im.width):
            r, g, b, a = source.getpixel((x, y))
            if a and (r, g, b) in palette:
                im.putpixel((x, y), (*palette[r, g, b], a))
    return im


def restyle(im, cut, direction, dy, hair, cloth):
    """Add or replace a few outline pixels around the original face."""
    d = ImageDraw.Draw(im)

    def shape(points, fill=hair[0]):
        d.polygon([(x, y + dy) for x, y in points], fill=fill, outline=INK)

    def stripe(x, y, x2, y2, color):
        d.line((x, y + dy, x2, y2 + dy), fill=color)

    side = direction == "right"
    back = direction == "up"
    if cut == "bonnet":
        shape([(1, 8), (2, 4), (5, 2), (10, 2), (13, 4), (14, 8),
               (12, 11), (11, 8), (4, 8), (3, 11)], cloth[0])
        stripe(5, 4, 10, 4, STRAW)
        stripe(4, 7, 11, 7, STRAW)
        if back:
            stripe(6, 9, 9, 9, cloth[0])
        else:
            stripe(12, 10, 13, 13, STRAW)
    elif cut == "long":
        shape([(2, 8), (4, 8), (4, 16), (5, 17), (4, 19), (1, 18), (1, 12)])
        stripe(2, 11, 2, 17, hair[1])
        if not side:
            shape([(11, 8), (13, 8), (14, 12), (14, 18), (11, 19), (10, 17), (11, 16)])
            stripe(12, 11, 13, 17, hair[1])
    elif cut == "plait":
        x = 1 if not back else 9
        shape([(x, 7), (x + 3, 9), (x + 2, 11), (x + 3, 14),
               (x + 1, 18), (x - 1, 17), (x, 14), (x - 1, 11)])
        stripe(x, 11, x + 1, 12, hair[1])
        stripe(x + 1, 14, x, 15, hair[1])
        stripe(x, 16, x + 1, 16, BRASS)
    elif cut == "ponytail":
        shape([(5, 5), (4, 2), (2, 1), (0, 3), (1, 6), (0, 9),
               (0, 12), (2, 13), (3, 11), (3, 8), (4, 7)])
        stripe(2, 3, 2, 4, hair[1])
        stripe(1, 9, 1, 11, hair[1])
        stripe(3, 5, 4, 5, cloth[0])
    elif cut == "topknot":
        d.rectangle((0, 0, 15, 5 + dy), fill=(0, 0, 0, 0))
        shape([(7, 5), (7, 2), (9, 1), (11, 1), (12, 3), (11, 5),
               (13, 6), (13, 8), (2, 8), (3, 6), (5, 5)])
        stripe(8, 3, 10, 2, hair[1])
        stripe(8, 5, 11, 5, cloth[0])
    elif cut == "crop":
        d.rectangle((0, 0, 15, 7 + dy), fill=(0, 0, 0, 0))
        shape([(1, 8), (2, 5), (4, 5), (5, 3), (7, 3), (8, 4),
               (10, 3), (11, 5), (12, 5), (14, 7), (13, 9),
               (11, 7), (9, 8), (7, 7), (4, 9), (3, 10)])
        stripe(4, 6, 6, 5, hair[1])
        stripe(8, 6, 10, 5, hair[1])


def bend(im, split, dip):
    """Lower the head into the shoulders while keeping both feet anchored."""
    head = im.crop((0, 0, 16, split))
    im.paste((0, 0, 0, 0), (0, 0, 16, split))
    im.alpha_composite(head, (0, dip))


def work_arm(d, direction, pose, skin, cloth, elder):
    dip = int(pose == 4) + int(elder)
    if direction == "right":
        # The tool starts just beyond the cheek. The dark edge frames the
        # hand without adding a band across the chin.
        d.line((11, 16 + dip, 14, 14 + (pose == 4)), fill=INK, width=3)
        d.point((12, 16 + dip), fill=cloth[0])
        d.point((14, 14 + (pose == 4)), fill=skin[0])
    elif direction == "up":
        d.line((12, 17 + dip, 14, 13 + (pose == 4)), fill=INK, width=3)
        d.point((13, 16 + dip), fill=cloth[0])
        d.point((14, 13 + (pose == 4)), fill=skin[0])
    else:
        d.line((12, 17 + dip, 10, 16 + dip), fill=INK, width=3)
        d.point((11, 17 + dip), fill=cloth[0])
        d.point((10, 16 + dip), fill=skin[0])


def original_frames():
    sheet = Image.open(ART / "villagers.png").convert("RGBA")
    frames = {}
    for i in range(len(BASE)):
        for facing, direction in enumerate(DIRECTIONS):
            y = (i * 4 + facing) * 24
            for pose in range(3):
                x = pose * 16
                frames[i, direction, pose] = sheet.crop((x, y, x + 16, y + 24))
    return frames


def adult(frames, direction, pose, index, elder, only_head=False):
    base, cut, skin, hair, cloth = appearance(index, elder)
    if direction == "left" and (cut or elder or pose >= 3):
        return ImageOps.mirror(adult(frames, "right", pose, index, elder, only_head))
    original_pose = pose if pose < 3 else 0
    rise = int(original_pose > 0)
    split = BASE[base][0] - rise
    im = recolor(frames[base, direction, original_pose], split, base, skin, hair, cloth)
    if cut:
        restyle(im, cut, direction, -rise, hair, cloth)
    if base == 5 and direction in ("left", "right"):
        # The bob's side view has space for a single eye and a warm cheek.
        d = ImageDraw.Draw(im)
        eye, cheek = (5, 4) if direction == "left" else (10, 11)
        d.point((eye, 11 - rise), fill=INK)
        d.point((cheek, 12 - rise), fill=skin[1])
    if only_head:
        return im.crop((0, 0, 16, split))

    dip = int(elder) + int(pose == 4)
    if dip:
        bend(im, split, dip)
    d = ImageDraw.Draw(im)
    if elder:
        jaw = split + dip - 2
        if index // 16 in (0, 2) and direction != "up":
            # Use two shades, so a beard reads separately from the face.
            x = 7 if direction == "right" else 5
            d.line((x, jaw - 1, 10, jaw - 1), fill=hair[1])
            d.line((x + 1, jaw, 10, jaw), fill=hair[0])
            d.point((9, jaw), fill=hair[1])
        elif index // 16 == 3 and pose < 3:
            x = 14 if direction == "right" else 1
            d.line((x, 17, x, 23), fill=INK, width=3)
            d.line((x, 18, x, 22), fill=EDGE)
            d.point((x, 18), fill=skin[0])
    if pose >= 3:
        work_arm(d, direction, pose, skin, cloth, elder)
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


def child(frames, originals, direction, pose, index):
    _, _, skin, _, cloth = appearance(index, False)
    source = frames[direction, pose if pose < 3 else 0]
    palette = {
        rgb("ffc28a"): rgb(skin[0]), rgb("3186a5"): rgb(cloth[1]),
        rgb("97e0fa"): rgb(cloth[0]),
    }
    im = Image.new("RGBA", (16, 24))
    # Keep the original child shoulders, steps and shoes. Give the head the
    # same haircut as the adult it will grow into, retaining the round cheeks.
    for y in range(12, source.height):
        for x in range(source.width):
            r, g, b, a = source.getpixel((x, y))
            if a:
                im.putpixel((x, y + 4), (*palette.get((r, g, b), (r, g, b)), a))
    head = adult(originals, direction, pose, index, False, only_head=True)
    head = head.resize((14, 12), Image.Resampling.NEAREST)
    dip = int(pose == 4)
    im.alpha_composite(head, (1, 4 + dip))
    if direction != "up":
        # Nearest-neighbour shrink can drop a one-pixel eye. Keep the
        # original child face pixels at their native size under the hair.
        for y in (9, 10):
            for x in range(3, 13):
                pixel = source.getpixel((x, y))
                if pixel[:3] == rgb("ffc28a"):
                    im.putpixel((x, y + 3 + dip), (*rgb(skin[0]), 255))
                elif y == 9 and x in (4, 5, 10, 11) and pixel[:3] == rgb(INK):
                    im.putpixel((x, y + 3 + dip), pixel)
        cheek_x = (5, 10) if direction == "down" else (5,) if direction == "left" else (10,)
        for x in cheek_x:
            im.putpixel((x, 13 + dip), (*rgb(skin[1]), 255))
    return im


def draw_people():
    frames, originals = child_frames(), original_frames()
    sheet = Image.new("RGBA", (3 * 4 * 5 * 16, 64 * 24))
    for age in range(3):
        for index in range(64):
            for row, direction in enumerate(DIRECTIONS):
                for pose in range(5):
                    frame = child(frames, originals, direction, pose, index) if age == 1 else adult(originals, direction, pose, index, age == 2)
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
