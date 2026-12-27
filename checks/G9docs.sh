#!/bin/sh
# checks/G9docs.sh — goal-9 [devops] release prep: the docs match the code.
# PLAN's devops item: the README chapter `## Fire and the well` (standing
# after `## No two people alike`) lists each of the 13 new rule names —
# listed in this script — with the default that a freshly built
# `openemergence serve` on port 8938 answers for it at /api/admin/rules;
# the chapter names the four metrics keys (`fires`, `wells`, `knowers`,
# `ruins`) and the `Start a fire` button; CHANGELOG.md carries the
# manifest's version section. Headless; artifacts
# under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G9docs.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/G9docs.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# The 13 new rule names, this script's own list.
RULES="disasters fire fire_burn fire_buckets fire_near fire_chance \
fire_safe_days fire_spread ruin_days fire_deaths idea_chance well_people well_growth"

# The chapter: README from `## Fire and the well` to the next chapter.
awk 'f && /^## / { exit } /^## Fire and the well/ { f = 1 } f' README.md \
	> /tmp/opencode/g9docs-chapter.md
[ -s /tmp/opencode/g9docs-chapter.md ] \
	|| die "README.md has no '## Fire and the well' chapter"
# The chapter stands after `## No two people alike`.
NPL=$(grep -n '^## No two people alike' README.md | cut -d: -f1)
FWL=$(grep -n '^## Fire and the well' README.md | cut -d: -f1)
[ -n "$NPL" ] && [ -n "$FWL" ] && [ "$FWL" -gt "$NPL" ] \
	|| die "the '## Fire and the well' chapter does not stand after '## No two people alike'"
ok "the chapter stands after '## No two people alike'"

# The chapter names the four metrics keys and the admin button.
for k in fires wells knowers ruins; do
	grep -qF "\`$k\`" /tmp/opencode/g9docs-chapter.md \
		|| die "the chapter does not name the metrics key \`$k\`"
done
grep -qF 'Start a fire' /tmp/opencode/g9docs-chapter.md \
	|| die "the chapter does not name the 'Start a fire' button"
ok "the chapter names the four metrics keys and 'Start a fire'"

# A freshly built server on port 8938 answers the defaults.
PORT=8938
BIN=/tmp/opencode/oe-g9docs
PID=/tmp/opencode/oe-g9docs.pid
LOG=/tmp/opencode/oe-g9docs.log
JSON=/tmp/opencode/oe-g9docs-rules.json
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
i=0
until curl -sf "http://localhost:$PORT/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done
S="http://localhost:$PORT"
curl -sf "$S/api/admin/rules" -o "$JSON" \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "GET /api/admin/rules failed"; }

# Every one of the 13 names stands in the chapter with the default the fresh
# server answers for it — one table row carries both.
for name in $RULES; do
	def=$(jq -r --arg n "$name" '.rules[] | select(.name == $n) | .value' "$JSON")
	[ -n "$def" ] && [ "$def" != null ] \
		|| { kill "$(cat "$PID")" 2>/dev/null; die "the fresh server answers no default for '$name'"; }
	grep -qF "| \`$name\` | $def |" /tmp/opencode/g9docs-chapter.md \
		|| { kill "$(cat "$PID")" 2>/dev/null; die "the chapter does not carry '$name' with the default $def the fresh server answers"; }
done
kill "$(cat "$PID")" 2>/dev/null
ok "all 13 rule names stand in the chapter with the defaults a fresh serve on port $PORT answers"

# CHANGELOG: the manifest's version section is present. A `## Unreleased`
# above it is now required, not forbidden: the Discoveries goal's "Done
# means" asks for a line under "Unreleased", and checks/discoveries-
# changelog.sh pins that. The release workflow extracts by heading, so an
# Unreleased section above does not leak into the release notes.
V=$(cat VERSION)
grep -q "^## $V\$" CHANGELOG.md \
	|| die "CHANGELOG.md has no '## $V' section (the manifest's version)"
ok "CHANGELOG.md carries the '## $V' section (the manifest's version)"

printf 'G9docs.sh: PASS (all checks)\n' | tee -a "$R"