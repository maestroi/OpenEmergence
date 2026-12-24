#!/bin/sh
# checks/G6T4ReplayExact.sh — T4 replay-exact gate (TICKETS T4, bug normal
# 2026-12-24, against GOAL Conventions "replay stays exact"). Every world
# `run --save` records must answer `replay ok` on `replay`, whatever its rules
# and seed: seeds 1-3 at 300/1440/4320 ticks under the default rules,
# rules/thriving.json, the 0.5.4-standard `shifts` 0, `eat_relief` 40 and
# `carry_cap` 5 — 45 pairs. RED until the (T4) fix lands (measured 2026-12-24:
# default seed 1 @1440 `tick 224 differs`, `eat_relief` 40 seed 1 @1440
# `tick 283 differs`; wiki [[Replay parity limit]] diagnoses the cause — the
# synchronous stub day-plan never rides the save). Headless, stub only;
# artifacts under /tmp/opencode/t4; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6T4ReplayExact.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode/t4
R="$EV/G6T4ReplayExact.txt"; : > "$R"

BIN=/tmp/opencode/oe-t4r
W=/tmp/opencode/t4/w.json
go build -o "$BIN" ./cmd/openemergence || { printf 'FAIL: go build failed\n' | tee -a "$R"; exit 1; }

# The rule variants the ticket saw diverge or anchor, each a full rules file
# in the save's shape (the default run passes no --rules at all).
printf '{"rules":[{"name":"eat_relief","value":40}]}' > "$W.eat40.json"
printf '{"rules":[{"name":"carry_cap","value":5}]}'   > "$W.carry5.json"
printf '{"rules":[{"name":"shifts","value":0}]}'      > "$W.shifts0.json"

f=0
for s in 1 2 3; do
	for t in 300 1440 4320; do
		for r in def "$W.shifts0.json" "$W.eat40.json" "$W.carry5.json" rules/thriving.json; do
			case "$r" in
			def) name=default ;;
			"$W.shifts0.json") name=shifts0 ;;
			"$W.eat40.json") name=eat40 ;;
			"$W.carry5.json") name=carry5 ;;
			*) name=thriving ;;
			esac
			if [ "$r" = def ]; then
				"$BIN" run --seed "$s" --ticks "$t" --save "$W" >/dev/null 2>&1 \
					&& "$BIN" replay "$W" 2>&1 | grep -qx 'replay ok' \
					|| { printf 'FAIL seed=%s ticks=%s rules=%s\n' "$s" "$t" "$name" | tee -a "$R"; f=1; }
			else
				"$BIN" run --seed "$s" --ticks "$t" --rules "$r" --save "$W" >/dev/null 2>&1 \
					&& "$BIN" replay "$W" 2>&1 | grep -qx 'replay ok' \
					|| { printf 'FAIL seed=%s ticks=%s rules=%s\n' "$s" "$t" "$name" | tee -a "$R"; f=1; }
			fi
		done
	done
done

if [ "$f" = 0 ]; then
	printf 'G6T4ReplayExact.sh: PASS (all 45 worlds replay ok)\n' | tee -a "$R"
else
	printf 'G6T4ReplayExact.sh: FAIL (%s worlds did not replay ok)\n' \
		"$(grep -c '^FAIL' "$R")" | tee -a "$R"
fi
exit $f