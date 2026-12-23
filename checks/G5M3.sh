#!/bin/sh
# checks/G5M3.sh — goal-5 M3 yardstick: rules file round-trips, the identity
# leg only (ACCEPTANCE M3 + PLAN.md M3 item and §Rulings: the refusal leg —
# unknown name / out-of-range refused naming rule and bound — is M3b rung's
# check, no two items share a check): `openemergence rules` prints every game
# number with name/unit/default/range, and a valid file (the printed defaults)
# replays identically — the world it produces has the same state hash as the
# plain run. Headless, never a real model, artifacts under /tmp/opencode,
# report to $(git rev-parse --git-dir)/openloop-evidence/G5M3.txt. Red until
# M3 closes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G5M3.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g5-m3
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# 1. The rules command prints the machine-readable truth.
"$BIN" rules > /tmp/opencode/oe-g5-m3-rules.json 2>/tmp/opencode/oe-g5-m3-rules.log \
	|| { sed -n '1,3p' /tmp/opencode/oe-g5-m3-rules.log >> "$R"; die "openemergence rules exited non-zero"; }
jq -e '.rules|length >= 10 and all(.[]; has("name") and has("unit") and has("default") and has("min") and has("max"))' \
	/tmp/opencode/oe-g5-m3-rules.json >/dev/null \
	|| die "the rules document lacks a game number's name/unit/default/min/max (PLAN M3a)"
ok "rules prints $(jq '.rules|length' /tmp/opencode/oe-g5-m3-rules.json) game numbers with name/unit/default/min/max"

# 2. The identity leg: the printed defaults replay identically — the same
#    state hash as the plain run (ACCEPTANCE M3: "a valid file replays
#    identically"; the ruling keeps the refusal leg at M3b).
h1=$("$BIN" run --seed 1 --ticks 144 2>/dev/null | sed -n 's/^state: //p')
[ -n "$h1" ] || die "the plain run printed no state hash"
"$BIN" run --seed 1 --ticks 144 --rules /tmp/opencode/oe-g5-m3-rules.json \
	>/tmp/opencode/oe-g5-m3-run.log 2>&1 \
	|| { sed -n '1,3p' /tmp/opencode/oe-g5-m3-run.log >> "$R"; die "run --rules refused the valid defaults file"; }
h2=$(sed -n 's/^state: //p' /tmp/opencode/oe-g5-m3-run.log)
[ "$h1" = "$h2" ] || die "the defaults file did not replay identically (state $h1 vs $h2)"
ok "the defaults file replays identically (state $h1 both ways)"

printf 'G5M3.sh: PASS (all checks)\n' | tee -a "$R"