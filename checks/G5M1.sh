#!/bin/sh
# checks/G5M1.sh — goal-5 M1 yardstick: the panel appears beside the village
# (ACCEPTANCE M1 + PLAN.md M1 item): serve opens the page and the admin panel
# shows — aside id="admin" with the sections admin-rules, admin-world,
# admin-brain, admin-saves — while goal 4's map still draws (through the real
# web/app.js via tools/oe-mapshot, the headless proxy for render claims) and
# runs (the tick advances). Headless, never a real model, artifacts under
# /tmp/opencode, report to $(git rev-parse --git-dir)/openloop-evidence/G5M1.txt.
# Red until M1 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M1.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8991
BIN=/tmp/opencode/oe-g5-m1
PID=/tmp/opencode/oe-g5-m1.pid
LOG=/tmp/opencode/oe-g5-m1.log
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
( "$BIN" serve --seed 1 --port "$PORT" >"$LOG" 2>&1 & echo $! > "$PID" )
i=0
until curl -sf "http://localhost:$PORT/api/state" >/dev/null 2>&1; do
	i=$((i+1))
	if [ "$i" -ge 50 ]; then kill "$(cat "$PID")" 2>/dev/null; tail -3 "$LOG" >> "$R"; die "the server did not come up (see $LOG)"; fi
	kill -0 "$(cat "$PID")" 2>/dev/null || { tail -3 "$LOG" >> "$R"; die "the server died before it answered (see $LOG)"; }
	sleep 0.2
done

# 1. The admin panel shows: the aside and its four sections are on the page
#    (PLAN's M1 contract: aside id="admin" with admin-rules/admin-world/
#    admin-brain/admin-saves).
PAGE=/tmp/opencode/oe-g5-m1-page.html
curl -sf "http://localhost:$PORT/" -o "$PAGE" || { kill "$(cat "$PID")" 2>/dev/null; die "GET / failed"; }
grep -q 'aside id="admin"' "$PAGE" \
	|| { kill "$(cat "$PID")" 2>/dev/null; die 'the page has no <aside id="admin"> — the admin panel does not show (ACCEPTANCE M1)'; }
for s in admin-rules admin-world admin-brain admin-saves; do
	grep -q "id=\"$s\"" "$PAGE" \
		|| { kill "$(cat "$PID")" 2>/dev/null; die "the admin panel lacks the section $s (PLAN M1)"; }
done
ok 'admin panel: aside id="admin" with admin-rules/admin-world/admin-brain/admin-saves on the page'

# 2. Goal 4's map still draws: the real web/app.js through oe-mapshot against
#    the live /api/state — pixi draw ops present (a greps can't see rendering).
STATE=/tmp/opencode/oe-g5-m1-state.json
curl -sf "http://localhost:$PORT/api/state" -o "$STATE" || { kill "$(cat "$PID")" 2>/dev/null; die "GET /api/state failed"; }
node tools/oe-mapshot web/app.js "$STATE" > /tmp/opencode/oe-g5-m1-shot.json 2>/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "oe-mapshot failed on the live state"; }
jq -e '.pixi.graphics > 0 and .pixi.stageChildren > 0' /tmp/opencode/oe-g5-m1-shot.json >/dev/null \
	|| { kill "$(cat "$PID")" 2>/dev/null; die "the map does not draw through the real app.js (goal 4's map must still draw)"; }
ok "goal 4's map still draws (pixi graphics $(jq '.pixi.graphics' /tmp/opencode/oe-g5-m1-shot.json), stage children $(jq '.pixi.stageChildren' /tmp/opencode/oe-g5-m1-shot.json))"

# 3. Goal 4's map still runs: the tick advances while served.
t1=$(jq -r '.tick' "$STATE")
sleep 1
t2=$(curl -sf "http://localhost:$PORT/api/state" | jq -r '.tick')
kill "$(cat "$PID")" 2>/dev/null
[ "$t2" -gt "$t1" ] || die "the world does not run (tick stayed $t1)"
ok "goal 4's map still runs (tick $t1 -> $t2)"

printf 'G5M1.sh: PASS (all checks)\n' | tee -a "$R"