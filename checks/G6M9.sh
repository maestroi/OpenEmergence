#!/bin/sh
# checks/G6M9.sh — goal-6 M9 yardstick: old goals still hold (ACCEPTANCE M9 +
# GOAL outcome 8). The repo's own suites pass (./verify.sh — refused
# proposals, visible choices, <=10 questions per villager per day, autosave,
# exact replay, settings in save/metrics/state hash) and a save of this
# version loads and replays. Green while the old outcomes hold;
# red again the moment a goal-6 change breaks one. Headless, stub only;
# artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6M9.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M9.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m9
W=/tmp/opencode

# On GitHub ci.yml runs the same tests on the same push, split over machines: in one piece they take over half an hour.
if [ "${GITHUB_ACTIONS:-}" = true ]; then
	echo "verify.sh: left to ci.yml"
else
	./verify.sh > "$W/oe-g6m9-verify.log" 2>&1 \
		|| { tail -5 "$W/oe-g6m9-verify.log" | tee -a "$R"; die "verify.sh failed (ACCEPTANCE M9: the repo's suites must pass)"; }
	ok "verify.sh green (goal-4/5 outcome suites: refusals, choices, ask budget, autosave, exact replay, settings in save/metrics/hash)"
fi

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 2880 --llm stub --save "$W/oe-g6m9-save.json" >/dev/null 2>&1 || die "the village could not be played"
"$BIN" replay "$W/oe-g6m9-save.json" 2>&1 | grep -q 'replay ok' \
	|| die "a save of this version does not load and replay (ACCEPTANCE M9)"
ok "a save of this version loads and replays"

printf 'G6M9.sh: PASS (all checks)\n' | tee -a "$R"
