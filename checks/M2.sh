#!/bin/sh
# checks/M2.sh — milestone M2 yardstick: the headless world survives.
# GOAL outcome 2: run --seed 1 --ticks 10000 --metrics m.json -> all 10 alive,
# per-day population/food/action counts; stub deterministic from the seed.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M2.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m2-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 10000 --metrics /tmp/opencode/oe-m2-m.json \
	>/tmp/opencode/oe-m2-run1.log 2>&1 \
	|| die "run --seed 1 --ticks 10000 exited non-zero"
grep -q '^survivors: 10$' /tmp/opencode/oe-m2-run1.log || die "not all 10 villagers survived"
grep -q '^state: ' /tmp/opencode/oe-m2-run1.log || die "no 'state: <hex>' line"
grep -Eq '^[A-Za-z]+: [a-z_]+ \(.+\)$' /tmp/opencode/oe-m2-run1.log \
	|| die "no 'Name: action (reason)' feed lines"
ok "run: survivors 10, feed lines with reasons, state hash printed"

python3 - <<'PY' || die "metrics JSON lacks per-day population/food/all eight action counts"
import json
d = json.load(open('/tmp/opencode/oe-m2-m.json'))
days = d['days']
assert days, "no days"
assert days[-1]['population'] == 10, "final population != 10"
need = {'move_to', 'gather', 'plant', 'harvest', 'eat', 'sleep', 'talk', 'idle'}
for day in days:
    assert 'food' in day and 'population' in day
    assert set(day['actions']) == need, "action set mismatch"
PY
ok "metrics: per game day population, food stored, all eight action counts"

"$BIN" run --seed 1 --ticks 10000 >/tmp/opencode/oe-m2-run2.log 2>&1 \
	|| die "second run exited non-zero"
h1=$(grep '^state: ' /tmp/opencode/oe-m2-run1.log | cut -d' ' -f2)
h2=$(grep '^state: ' /tmp/opencode/oe-m2-run2.log | cut -d' ' -f2)
[ -n "$h1" ] && [ "$h1" = "$h2" ] || die "stub not deterministic from seed ($h1 vs $h2)"
ok "determinism: same seed twice -> identical state hash"

printf 'M2.sh: PASS (all checks)\n' | tee -a "$R"
