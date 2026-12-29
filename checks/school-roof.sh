#!/bin/sh
# checks/school-roof.sh — the school's blue roof and its cream walls
# join into one whole building: no fully transparent row between the
# roof's eave (row 7) and the walls' top, so no grass shows through
# between roof and walls. The same copied pattern stands in the archive,
# so its red roof and walls are checked the same way.
set -u
cd "$(dirname "$0")/.." || exit 1
python3 - <<'EOF' || exit 1
from PIL import Image

for sheet, frame in (("web/art/school.png", 0), ("web/art/archive.png", 0)):
    img = Image.open(sheet).convert("RGBA")
    gap = []
    for y in range(8, 12):  # between the eave row 7 and the old walls top row 12
        if all(img.getpixel((x, frame * 32 + y))[3] == 0 for x in range(32)):
            gap.append(y)
    assert not gap, "%s frame %d: fully transparent rows %s between roof and walls" % (sheet, frame, gap)
    print(sheet, "roof and walls join: no transparent rows 8-11")
EOF
echo "school-roof: PASS"
