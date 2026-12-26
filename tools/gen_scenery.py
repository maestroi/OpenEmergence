#!/usr/bin/env python3
"""Regenerate the page's scenery sheet from the repo root with Python and Pillow."""
import json
from pathlib import Path
from PIL import Image, ImageDraw

ART = Path('web/art')
frames = {}


def windows():
    # Pixel centres on village.png and stone.png share the same casements.
    pane = Image.new('RGBA', (32, 32))
    lights = [(7, 21), (22, 21), (15, 14)]
    for y in range(32):
        for x in range(32):
            d = min((x-a)**2 + (y-b)**2 for a, b in lights)
            pane.putpixel((x, y), (255, 155, 48, round(165 * max(0, 1-d/94)**3)))
    pen = ImageDraw.Draw(pane)
    for x, y in lights:
        pen.rectangle((x, y-1, x+2, y+2), '#ffad42')
        pen.rectangle((x, y-1, x+2, y), '#fff4bf')
        pen.line((x, y+2, x+2, y+2), '#ffda71')
    frames['windows'] = pane


def save():
    sheet = Image.new('RGBA', (256, 256))
    atlas = {}
    x = y = row = 0
    for name, image in frames.items():
        w, h = image.size
        if x+w > sheet.width:
            x, y, row = 0, y+row, 0
        assert y+h <= sheet.height
        sheet.paste(image, (x, y))
        atlas[name] = [x, y, w, h]
        x += w
        row = max(row, h)
    sheet.crop((0, 0, sheet.width, y+row)).save(ART/'scenery.png')
    (ART/'scenery.json').write_text(json.dumps(atlas, indent=2)+'\n')


windows()
save()
