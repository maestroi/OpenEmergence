#!/bin/sh
# checks/school-art.sh — the school has its own picture on the map:
# a finished school draws the `school` sprite and a site the
# `school_site` sprite (art.sprite throws on an unknown frame, so the
# page would break without them). Drives the real web/app.js through
# tools/oe-mapshot on a fixture with a done school and a school site.
set -u
cd "$(dirname "$0")/.." || exit 1
command -v node >/dev/null || exit 1
python3 - <<'EOF' || exit 1
import json
d = json.load(open('checks/fixtures/g4-m3b.json'))
d.setdefault('buildings', []).append(
    {"kind": "school", "x": 30, "y": 10, "done": True, "w": 4, "h": 3,
     "why": "Near homes (5 steps) and a store (6).",
     "gives": "3 pupils learn here in the morning.", "name": ""})
d.setdefault('village', {}).setdefault('sites', []).append(
    {"kind": "school", "x": 40, "y": 30, "progress": 50,
     "need": "wood 0, stone 0", "name": "", "task": "build", "w": 4, "h": 3})
json.dump(d, open('/tmp/opencode/school-art-fixture.json', 'w'))
EOF
out=$(node tools/oe-mapshot web/app.js /tmp/opencode/school-art-fixture.json 2>&1) || exit 1
printf '%s\n' "$out" | python3 -c '
import sys, json
s = sys.stdin.read()
d = json.loads(s[s.find("{"):])
sprites = d.get("sprites", {})
assert sprites.get("school") >= 1, "no school sprite drawn: %s" % sprites
assert sprites.get("school_site") >= 1, "no school_site sprite drawn: %s" % sprites
print("school-art: sprites", sprites.get("school"), "school,", sprites.get("school_site"), "school_site")
' || exit 1
echo "school-art: PASS"
