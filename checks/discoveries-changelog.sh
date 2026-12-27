#!/bin/sh
# checks/discoveries-changelog.sh — the Discoveries line stands in a
# CHANGELOG.md section above `## 0.11.0`, never in that one: 0.11.0 was
# released before Discoveries. It holds before a release (`## Unreleased`) and
# after it (`## 0.12.0` and later sections on top). Docs only; no build.
set -u
cd "$(dirname "$0")/.." || exit 1

n=$(grep -c '^- \*\*Discoveries\*\*:' CHANGELOG.md)
[ "$n" = 1 ] || { echo "FAIL: $n '- **Discoveries**:' lines in CHANGELOG.md, want 1" >&2; exit 1; }
awk '/^## 0\.11\.0$/ { old = 1; exit } /^## / { s = 1 } s && /^- \*\*Discoveries\*\*:/ { hit = 1 } END { exit !(old && hit) }' CHANGELOG.md \
	|| { echo "FAIL: the Discoveries line is not in a section above '## 0.11.0'" >&2; exit 1; }
echo "PASS: the Discoveries line stands in a section above ## 0.11.0"
