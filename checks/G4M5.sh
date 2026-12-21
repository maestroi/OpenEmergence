#!/bin/sh
# checks/G4M5.sh — goal-4 M5 yardstick: children are born. GOAL "Families and
# births" / ACCEPTANCE M5: a long stub run's metrics day rows show births > 0
# (the feed prints `Ana and Oskar have a child: Lio` lines), no death cause
# "old age" ever appears (the GOAL rules out aging deaths; deaths read
# `Tomas died: starved`), and the population never passes the 60 cap. Red
# until M5 closes. Headless, no human action; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G4M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m5
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# The birth lifecycle over 30 game days of the stub village (the same run M1
# gates; M5 adds the visible births/deaths clause it alone asserts).
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m5.json \
	>/tmp/opencode/g4-m5-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m5-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m5.json

# births > 0 across the run (GOAL: a child arrives; the metrics row counts it).
jq -e '[.days[].births] | add > 0' "$M" >/dev/null \
	|| { sed -n '1,5p' "$M" >> "$R"; die "no births in 30 game days (GOAL 'Families and births')"; }
# No aging death, ever (GOAL Non-goals: no aging/dying of old age; deaths are
# caused, `Tomas died: starved`).
jq -e '[.days[].deaths[]?.cause] | index("old age") == null' "$M" >/dev/null \
	|| die "an old-age death appeared (GOAL rules out aging deaths): $(jq -c '[.days[].deaths[]?.cause] | unique' "$M")"
# The feed prints the birth line (GOAL's example: `... have a child: Lio`).
grep -q "have a child" /tmp/opencode/g4-m5-run.log \
	|| die "the feed never printed a 'have a child' line"
# The population cap holds (GOAL: the population can't pass 60).
jq -e '([.days[].population] | max) <= 60' "$M" >/dev/null \
	|| die "population passed the 60 cap: $(jq -c '[.days[].population] | max' "$M")"
ok "births $(jq -c '[.days[].births] | add' "$M") > 0, no old-age death, 'have a child' in the feed, cap 60 held (max $(jq -c '[.days[].population] | max' "$M"))"

printf 'G4M5.sh: PASS (all checks)\n' | tee -a "$R"