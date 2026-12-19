#!/bin/sh
# checks/M6.sh — milestone M6 yardstick: saves replay exactly.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M6.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m6-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 600 --save /tmp/opencode/oe-m6-save.json \
	>/tmp/opencode/oe-m6-run.log 2>&1 || die "run --save failed"
grep -q '^survivors: 10$' /tmp/opencode/oe-m6-run.log || die "not all 10 survived"
h=$(grep '^state: ' /tmp/opencode/oe-m6-run.log | cut -d' ' -f2)
[ -n "$h" ] || die "no state hash from the run"
python3 -c "import json; d=json.load(open('/tmp/opencode/oe-m6-save.json')); assert 'seed' in d and d['decisions'] and all('tick' in x for x in d['decisions']) and 'god' in d" \
	|| die "save lacks seed / decisions with tick / god actions"
ok "save holds seed, every decision with its tick, god actions"

"$BIN" replay /tmp/opencode/oe-m6-save.json >/tmp/opencode/oe-m6-replay.log 2>&1 \
	|| die "replay exited non-zero"
grep -q 'replay ok' /tmp/opencode/oe-m6-replay.log || die "no 'replay ok'"
grep -q "state: $h" /tmp/opencode/oe-m6-replay.log || die "replay state hash differs from the run's"
ok "replay: same state hash + 'replay ok'"

# A differing save prints the first tick where the state differs.
python3 - <<'PY' || die "could not tamper the save"
import json
d = json.load(open('/tmp/opencode/oe-m6-save.json'))
d['decisions'][0]['tick'] += 1
json.dump(d, open('/tmp/opencode/oe-m6-bad.json', 'w'))
PY
if "$BIN" replay /tmp/opencode/oe-m6-bad.json >/tmp/opencode/oe-m6-bad.log 2>&1; then
	die "tampered save replayed clean"
fi
grep -qE '^tick [0-9]+ differs$' /tmp/opencode/oe-m6-bad.log \
	|| die "no 'tick N differs' line for the tampered save"
ok "tampered save: first differing tick reported, non-zero exit"

printf 'M6.sh: PASS (all checks)\n' | tee -a "$R"
