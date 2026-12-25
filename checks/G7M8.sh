#!/bin/sh
# checks/G7M8.sh — goal-7 M8 yardstick: old worlds unchanged (ACCEPTANCE M8 +
# GOAL outcome 7 / Conventions). The old saves (saves/t1.json, t2.json,
# qa1.json, qa2.json and world-save.json) load with `town` 0 and go on with
# the same state hash as before — the hashes recorded here are the
# pre-goal-7 tree's own, measured 2026-12-25 twice per save (the reference
# for "the pre-goal hash") — also when loaded with --rules rules/thriving.json;
# `town` is 1 in a new world, does nothing while `evolve` is 0, is absent from
# rules/thriving.json, a fresh run replays exactly and stays within 10
# questions per villager per day. Red until M8 closes (the `town` rule does
# not exist yet). Headless, stub only; artifacts under /tmp/opencode; report
# to $(git rev-parse --git-dir)/openloop-evidence/G7M8.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M8.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m8
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# `town` is a rule of the registry, 1 in a new world …
"$BIN" rules | jq -e '.rules[] | select(.name == "town") | .default == 1' >/dev/null 2>&1 \
	|| die "the rules registry carries no rule 'town' with default 1 (GOAL: the rule town, 1 in a new world)"
ok "the rules registry carries 'town' with default 1"
# … and is not in rules/thriving.json.
grep -q '"town"' rules/thriving.json && die "rules/thriving.json carries town (GOAL: absent from it)"
grep -q town rules/thriving.json && die "rules/thriving.json mentions town (GOAL: absent from it)"
ok "rules/thriving.json carries no town"

# The old saves load with town 0 and keep the pre-goal hash, plainly and
# under the thriving rules; the constants are the pre-goal tree's own (both
# modes, measured twice each on 2026-12-25 — the reference, not this
# program's post-goal output).
for pair in "saves/t1.json 717c2967d81d7f06 717c2967d81d7f06" \
	"saves/t2.json 72b8eb5630865a37 72b8eb5630865a37" \
	"saves/qa1.json e3118d8a8e71a2a6 72b8eb5630865a37" \
	"saves/qa2.json 568082ddb4bdd96d e755c7f7c06ba4f4" \
	"world-save.json 1afed34be6bec97a 1afed34be6bec97a"; do
	set -- $pair
	f=$1; h0=$2; h1=$3
	[ -f "$f" ] || die "$f is missing (ACCEPTANCE M8: the old saves)"
	got=$("$BIN" run --load "$f" --ticks 0 2>/dev/null | sed -n 's/^state: //p')
	[ "$got" = "$h0" ] || die "$f: the town-0 load hashes $got, want the pre-goal $h0 (GOAL outcome 7)"
	got=$("$BIN" run --load "$f" --ticks 0 --rules rules/thriving.json 2>/dev/null | sed -n 's/^state: //p')
	[ "$got" = "$h1" ] || die "$f: the thriving-rules load hashes $got, want the pre-goal $h1 (GOAL outcome 7)"
done
ok "saves/t1.json, t2.json, qa1.json, qa2.json and world-save.json load with town 0 at the pre-goal hash, also under rules/thriving.json"

# Same --seed replays exactly, and the ask budget holds (10 per villager per
# day; the stock world has 20 villagers).
"$BIN" run --seed 1 --ticks 1440 --save "$W/oe-g7m8-replay.json" --metrics "$W/oe-g7m8-m.json" >/dev/null 2>&1 \
	|| die "the fresh run failed"
"$BIN" replay "$W/oe-g7m8-replay.json" 2>&1 | grep -q 'replay ok' \
	|| die "the same seed does not replay exactly (ACCEPTANCE M8)"
pd=$(jq -r '.asks.per_day' "$W/oe-g7m8-m.json")
awk -v x="$pd" 'BEGIN { exit !(x <= 200) }' \
	|| die "the world asks $pd questions per day, over 10 per villager for 20 villagers"
ok "a fresh run replays exactly and asks within 10 questions per villager per day ($pd/day)"

# `town` does nothing while `evolve` is 0.
printf '{"rules":[{"name":"evolve","value":0}]}\n' > "$W/oe-g7m8-ev0.json"
printf '{"rules":[{"name":"evolve","value":0},{"name":"town","value":1}]}\n' > "$W/oe-g7m8-ev0t1.json"
h0=$("$BIN" run --seed 1 --ticks 1440 --rules "$W/oe-g7m8-ev0.json" 2>/dev/null | sed -n 's/^state: //p')
h1=$("$BIN" run --seed 1 --ticks 1440 --rules "$W/oe-g7m8-ev0t1.json" 2>/dev/null | sed -n 's/^state: //p')
[ -n "$h0" ] && [ "$h0" = "$h1" ] \
	|| die "town 1 changed the world while evolve is 0 ($h0 vs $h1) (GOAL: town does nothing while evolve is 0)"
ok "town does nothing while evolve is 0"

printf 'G7M8.sh: PASS (all checks)\n' | tee -a "$R"