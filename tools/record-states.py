#!/usr/bin/env python3
"""Record the exact states again that tests hold of whole villages.

    python3 tools/record-states.py          say which ones moved
    python3 tools/record-states.py --write  put the new ones in the tests and checks

For a change that is meant to alter how villages live, and only after the tests
about how well they live pass. When a change should alter nothing, a moved state
is a fault: don't record it. Only the tests in STATES are played, and only these
numbers change; a test that fails for another reason still fails afterwards.
"""
import re, subprocess, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
STATES = "TestDayTalkOffIsTheOldGame|TestOwnPlansOffIsTheOldGame|TestSpreadOffIsTheOldGame|TestLivesChangeNothing|TestTickHashesUnchanged|TestVillagesWithoutRoomPlayTheSame|TestDiscoveriesSeed6Day100"
out = subprocess.run(["go", "test", "./internal/sim", "./internal/llm", "-count=1", "-run", f"^({STATES})$"], cwd=ROOT, capture_output=True, text=True).stdout
pairs = [(old, new) for new, old in re.findall(r"(?:state|is) (?:0x)?([0-9a-f]{12,16})\b.*(?:want|was) (?:0x)?([0-9a-f]{12,16})\b", out)]
days = re.findall(r"(\w+) found day (\d+), want (\d+)", out)
for old, new in pairs:
    print(old, "->", new)
for key, new, old in days:
    print(key, "day", old, "->", new)
if "--write" in sys.argv:
    files = [*ROOT.glob("internal/**/*_test.go"), *ROOT.glob("cmd/**/*_test.go"), *ROOT.glob("checks/*.sh")]
    for f in files:
        was = text = f.read_text()
        for old, new in pairs:
            text = re.sub(rf"(?<![0-9a-f])0*{old.lstrip('0')}(?![0-9a-f])", lambda m: new if len(m[0]) == 16 and "0x" not in text[max(0, m.start() - 2):m.start()] else new.lstrip("0"), text)
        if f.name == "discoveries_test.go":
            for key, new, old in days:
                text = text.replace(f'"{key}": {old},', f'"{key}": {new},')
        if text != was:
            f.write_text(text)
            print("wrote", f.relative_to(ROOT))
elif pairs or days:
    sys.exit("moved; --write records them")
