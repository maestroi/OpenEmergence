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


def cut(file, x, y, w, h):
    with Image.open(ART/file) as image:
        return image.convert('RGBA').crop((x, y, x+w, y+h))


def recolour(image, palette):
    for y in range(image.height):
        for x in range(image.width):
            r, g, b, a = image.getpixel((x, y))
            colour = palette.get(bytes((r, g, b)).hex())
            if colour:
                image.putpixel((x, y), (*bytes.fromhex(colour), a))


def snow(image, ridges):
    # Broken blue undersides with occasional deeper pockets of snow.
    pen = ImageDraw.Draw(image)
    for left, right, y in ridges:
        pen.line((left, y, right, y), '#fbffff')
        if right-left > 2:
            pen.line((left+1, y+1, right-1, y+1), '#c4d9ed')
            for x in range(left+2, right-1, 6):
                pen.point((x, y+2), '#9db4c8')


def cottages(kind, base, season, ridges):
    roofs = ['843747 c55439 fa8c45', '48597a 6d87a3 9db4c8',
             '244850 317368 66ad85', '672e40 98383a e46936']
    stone = int(kind == 'stone_house')
    for i in range(4):
        image = base.copy()
        roof = image.crop((0, 0, 32, 18))
        recolour(roof, dict(zip(roofs[stone].split(), roofs[(stone+i) % 4].split())))
        image.paste(roof, (0, 0))
        pen = ImageDraw.Draw(image)
        ink = '#392b40'
        if i == 1:  # split logs
            for x, y in [(2, 26), (6, 26), (4, 23)]:
                pen.rectangle((x, y, x+4, y+4), ink)
                pen.rectangle((x+1, y+1, x+3, y+3), '#dc9150')
                pen.point((x+2, y+2), '#804035')
        if i == 2:  # coopered barrel
            pen.rectangle((23, 22, 30, 30), ink)
            pen.rectangle((24, 23, 29, 29), '#b6693f')
            pen.line((25, 23, 25, 29), '#dc9150')
            for y in (24, 28):
                pen.line((24, y, 29, y), '#48597a')
        if i == 3:
            pen.rectangle((4, 26, 11, 29), ink)
            pen.line((5, 27, 10, 27), '#dc9150')
            if season != 'winter':
                for x, y in [(5, 25), (8, 24), (10, 25)]:
                    pen.line((x, y, x, 26), '#318056')
                    pen.line((x-1, y, x+1, y), '#e64252')
                    pen.point((x, y-1), '#ffda71')
        if season == 'winter':
            snow(image, ridges + [[], [(4, 7, 23)], [(24, 29, 22)], [(4, 11, 25)]][i])
        frames[f'{season}_{kind}{i}'] = image


def farm(plot):
    pen = ImageDraw.Draw(plot)
    for x in range(3, 60, 6):
        pen.rectangle((x, 9, x+5, 28), '#79423c')
        for y in range(9, 29):
            left = x + (28-y)//10
            pen.line((left, y, left+3, y), '#ad6444')
            if (x+y) % 7:
                pen.point((left, y), '#d88a51')
            if (x*5+y) % 9 == 0:
                pen.point((left+2, y), '#b6693f')
    # Straw hat, button eyes, patched shirt and a single stake.
    colours = dict(o='392b40', h='dc9150', s='ffda71', w='b6693f',
                   r='c55439', t='317368', b='244850')
    for y, row in enumerate([
        '.....ooooo.....', '....oshhhho....', '....orrrrro....',
        '..oossssssssoo..', '....ossssho....',
        '....ososoho....', '....ohhhwwo....',
        '.oooorrrrroooo.', 'oshtttttttttwso', '.oobbtthttbboo.',
        '....ottttbo....', '....otbbtbo....', '.....oohoo.....',
        '......owo......', '......owo......', '.....ooooo.....'
    ]):
        for x, c in enumerate(row):
            if c != '.':
                pen.point((x+25, y+1), '#'+colours[c])


def seasons():
    atlas = json.loads((ART/'atlas.json').read_text())
    tiles = [(9, 22, 2), (7, 24, 5), (5, 13, 8), (18, 26, 8),
             (3, 10, 11), (21, 28, 11), (1, 7, 14), (24, 30, 14)]
    roofs = {
        'house': tiles, 'stone_house': tiles, 'storehouse': tiles,
        'big_storehouse': tiles, 'fishing_hut': tiles,
        'workshop': [(14, 23, 4), (11, 26, 7)],
        'henhouse': [(10, 12, 5), (8, 14, 8)],
        'quarry_pit': [(5, 26, 2)],
        'farm_plot': [(3, 17, 6), (21, 41, 6), (45, 59, 6)] +
                     [(x, x+2, 1) for x in (3, 19, 43, 59)]
    }
    for kind, ridges in roofs.items():
        f = atlas[kind]
        base = cut(f['sheet'], f['x'], f['y'], f['w'], f['h'])
        if kind == 'farm_plot':
            farm(base)
            frames['_farm_plot'] = base
        house = kind in ('house', 'stone_house')
        if house:
            cottages(kind, base, '', ridges)
        for season, shade in [('winter', 'a4bbcf'), ('autumn', '886138')]:
            image = base.copy()
            recolour(image, {'436646': shade, '386947': shade})
            if house:
                cottages(kind, image, season, ridges)
                continue
            if season == 'winter':
                snow(image, ridges)
            frames[season+'_'+kind] = image

    fence = cut('details.png', 48, 0, 16, 16)
    snow(fence, [(1, 3, 1), (12, 14, 0), (5, 10, 4), (5, 10, 10)])
    frames['winter_fence'] = fence
    foliage = '244850 266054 318056 549d4b 86bc49 bed85b'.split()
    spruce = '244351 205857 247362 38965b 64af50 9ccd58'.split()
    for i in range(4):
        for season, colours in [
            ('winter', '385368 65819a 98b7cf c4d9ed e5f4ff fbffff'),
            ('autumn', ['672e40 98383a bc4932 e46936 fa9345 ffce68',
                        '673942 985037 b77431 e69a32 ffc552 ffe69b'][i%2])
        ]:
            tree = cut('grove.png', 32*i, 0, 32, 40)
            recolour(tree, dict(zip(spruce if i%2 else foliage, colours.split())))
            recolour(tree, {'386947': 'a4bbcf' if season == 'winter' else '886138'})
            frames[f'{season}_tree{i}'] = tree


def motion():
    for key, rows, colour in [
        ('wisp', ['..##', '.#..', '.#..', '..#.', '..#.', '.#..'], '#adc4d6'),
        ('leaf', ['.##', '###', '.#.'], '#bc4932'),
        ('gold', ['##.', '###', '.#.'], '#ffce68'),
        ('up', ['##.....##', '..#...#..', '...###...'], '#392b40'),
        ('down', ['...###...', '..#...#..', '.#.....#.'], '#392b40')
    ]:
        image = Image.new('RGBA', (len(rows[0]), len(rows)))
        pen = ImageDraw.Draw(image)
        for y, row in enumerate(rows):
            for x, pixel in enumerate(row):
                if pixel == '#':
                    pen.point((x, y), colour)
        frames[key] = image
    for i in range(4):
        image = Image.new('RGBA', (16, 16))
        pen = ImageDraw.Draw(image)
        pen.line((7-i, 6-i//2, 9+i, 6-i//2), '#b7f4ed')
        pen.line((6-i, 9+i//2, 8+i, 9+i//2), '#76e0e0')
        if i:
            pen.point((5-i, 7), '#b7f4ed')
            pen.point((11+i, 8), '#b7f4ed')
        frames[f'ring{i}'] = image


def save():
    sheet = Image.new('RGBA', (256, 320))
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
seasons()
motion()
save()
