#!/bin/sh
# checks/discoveries-changelog.sh — GOAL "Done means": "a line under
# 'Unreleased' in the CHANGELOG". The Discoveries entry is unreleased
# work on top of the 0.11.0 manifest, so CHANGELOG.md must open with a
# `## Unreleased` section above `## 0.11.0`, holding the Discoveries
# line — not folded into the 0.11.0 section the release workflow
# extracts. Docs only; no build.
set -u
cd "$(dirname "$0")/.." || exit 1

fail() { printf 'FAIL: %s\n' "$1" >&2; exit 1; }

first=$(grep -m 1 '^## ' CHANGELOG.md) \
	|| fail "CHANGELOG.md has no '## ' heading"
[ "$first" = "## Unreleased" ] \
	|| fail "first CHANGELOG section is '$first', want '## Unreleased'"

unrel=$(grep -n '^## Unreleased$' CHANGELOG.md | cut -d: -f1) \
	|| fail "CHANGELOG.md has no '## Unreleased' section"
v011=$(grep -n '^## 0\.11\.0$' CHANGELOG.md | cut -d: -f1) \
	|| fail "CHANGELOG.md has no '## 0.11.0' section"
[ -n "$unrel" ] && [ -n "$v011" ] && [ "$unrel" -lt "$v011" ] \
	|| fail "'## Unreleased' (line $unrel) is not above '## 0.11.0' (line $v011)"

# The Discoveries line belongs to Unreleased, and only to Unreleased.
sed -n "$((unrel + 1)),$((v011 - 1))p" CHANGELOG.md \
	| grep -q '^- \*\*Discoveries\*\*:' \
	|| fail "the Unreleased section holds no '- **Discoveries**:' line"
awk '/^## 0\.11\.0$/{f=1; next} f && /^## /{exit} f' CHANGELOG.md \
	| grep -q '^- \*\*Discoveries\*\*:' \
	&& fail "the Discoveries line is still under '## 0.11.0'"

printf 'PASS: CHANGELOG.md opens with ## Unreleased holding the Discoveries line, above ## 0.11.0\n'
